package dump

import (
	"bufio"
	"compress/gzip"
	"errors"
	"io"
	"io/fs"
	"math"
	"os"
	"path/filepath"
	"runtime"
	"strings"
)

// Input is the dump file to read, with gzip undone.
type Input struct {
	// Name is how errors name the input (D-15): the path as given.
	Name string
	r    io.Reader
	gz   *gzip.Reader
	// file is the opened dump file, which every reader of it reads at its
	// own offset (Again); nil in a reader from Again, which leaves the
	// file to the Input that opened it.
	file *os.File
}

// reasonOpen is the reason of an error that opens no input.
const reasonOpen = "cannot open the input"

// errNotRegular is the cause of the refusal of an input that is not a
// regular file (M-011 D-03).
var errNotRegular = errors.New("not a regular file; save the dump to a file first")

// OpenInput opens the dump file at path. It reads only a regular file,
// which the run can read twice: a path under /dev, a descriptor path
// under /proc, a path whose links lead through one of them, and any
// path that is not a regular file once its links are followed (a pipe,
// a FIFO, a directory, a device) are refused before they are opened, so
// that no byte of them is read and a FIFO with no writer cannot block
// the run; the opened file is checked once more, for a path swapped in
// between (M-011 D-04, I-002 D-01). The file is opened once, and each
// reader of it, this one and those of Again, reads it at its own offset
// (pread), so that no reader moves another's offset, nor that of a
// descriptor that shares the open file. It detects gzip by the input's
// first two bytes (1f 8b), and then reads every gzip member in turn, as
// UpdraftPlus writes several.
func OpenInput(path string) (*Input, error) {
	if devicePath(path) {
		return nil, &Error{Input: path, Reason: reasonOpen, Err: errNotRegular}
	}
	fi, err := os.Stat(path)
	if err != nil {
		return nil, &Error{Input: path, Reason: reasonOpen, Err: unwrapPath(err)}
	}
	if !fi.Mode().IsRegular() {
		return nil, &Error{Input: path, Reason: reasonOpen, Err: errNotRegular}
	}
	f, err := os.Open(path) //nolint:gosec // G304: the user names the input file
	if err != nil {
		return nil, &Error{Input: path, Reason: reasonOpen, Err: unwrapPath(err)}
	}
	if fi, err = f.Stat(); err != nil || !fi.Mode().IsRegular() {
		_ = f.Close()
		if err == nil {
			err = errNotRegular
		}
		return nil, &Error{Input: path, Reason: reasonOpen, Err: unwrapPath(err)}
	}
	in, err := newInput(path, f)
	if err != nil {
		_ = f.Close()
		return nil, err
	}
	in.file = f
	return in, nil
}

// Again returns another reader of the input's file, from its first
// byte, at an offset of its own: the first pass reads the very file that
// the run reads, never a file that a rename put at the path since. Its
// Close leaves the file open; the Input's Close closes it.
func (in *Input) Again() (*Input, error) {
	return newInput(in.Name, in.file)
}

// newInput returns the input named name over f, read from its first
// byte at an offset of its own, with gzip undone.
func newInput(name string, f *os.File) (*Input, error) {
	in := &Input{Name: name}
	br := bufio.NewReaderSize(io.NewSectionReader(f, 0, math.MaxInt64), readBufferSize)
	magic, err := br.Peek(2)
	if err != nil && !errors.Is(err, io.EOF) {
		return nil, &Error{Input: name, Reason: "cannot read the input", Err: unwrapPath(err)}
	}
	if len(magic) < 2 || magic[0] != 0x1f || magic[1] != 0x8b {
		in.r = br
		return in, nil
	}
	gz, err := gzip.NewReader(br)
	if err != nil {
		return nil, &Error{Input: name, Reason: "cannot read the gzip input", Err: unwrapPath(err)}
	}
	in.gz, in.r = gz, gz
	return in, nil
}

// Read reads the dump, with gzip undone.
func (in *Input) Read(p []byte) (int, error) { return in.r.Read(p) }

// maxLinks bounds the links that devicePath follows; a path with more
// fails to open on its own.
const maxLinks = 255

// devicePath reports whether path, or a hop of the chain of its links,
// is under /dev, or under /proc and names a descriptor
// (/proc/self/fd/0): an open of such a path can share the read offset
// with every other one, and a regular file under /dev/shm is refused
// too, so that the rule stays one (M-011 D-04). It follows the links
// one component at a time, each link's target made absolute against
// its folder, and checks each place on the way, so that a relative link
// and a hop through /dev/fd/N to the file behind it are refused too.
// "Under /dev" is by the folder's identity, not its spelling, so that
// /DEV on a case-insensitive volume is /dev. The rule holds only where
// /dev or /proc exists: on Windows, \dev is a folder like any other.
func devicePath(path string) bool {
	if runtime.GOOS == "windows" {
		return false
	}
	g := places{}
	g.dev, _ = os.Stat("/dev")
	g.proc, _ = os.Stat("/proc")
	if g.dev == nil && g.proc == nil {
		return false
	}
	rest := path
	if !filepath.IsAbs(path) {
		wd, err := os.Getwd()
		if err != nil {
			return false // the relative path cannot be opened either
		}
		rest = wd + "/" + path
	}
	resolved, links := "/", 0
	for rest != "" {
		var comp string
		comp, rest, _ = strings.Cut(strings.TrimLeft(rest, "/"), "/")
		switch comp {
		case "", ".":
			continue
		case "..":
			resolved = filepath.Dir(resolved)
			continue
		}
		next := filepath.Join(resolved, comp)
		if g.under(next) {
			return true
		}
		fi, err := os.Lstat(next)
		if err != nil {
			return false // no such place: the open fails on its own
		}
		if fi.Mode()&fs.ModeSymlink == 0 {
			resolved = next
			continue
		}
		if links++; links > maxLinks {
			return false
		}
		target, err := os.Readlink(next)
		if err != nil {
			return false
		}
		if filepath.IsAbs(target) {
			resolved = "/"
		}
		rest = target + "/" + rest
	}
	return false
}

// places are /dev and /proc, nil where one does not exist.
type places struct {
	dev, proc os.FileInfo
}

// under reports whether p, an absolute path whose folders are no links,
// is /dev or under it, or under /proc with an fd folder on the way: by
// its spelling, or by the identity of p or a folder of it.
func (g places) under(p string) bool {
	p = filepath.Clean(p)
	if g.dev != nil && (p == "/dev" || strings.HasPrefix(p, "/dev/")) {
		return true
	}
	if g.proc != nil && strings.HasPrefix(p, "/proc/") && hasFd(strings.TrimPrefix(p, "/proc/")) {
		return true
	}
	for a, below := p, ""; ; a, below = filepath.Dir(a), filepath.Join(filepath.Base(a), below) {
		if fi, err := os.Lstat(a); err == nil {
			if g.dev != nil && os.SameFile(fi, g.dev) ||
				g.proc != nil && os.SameFile(fi, g.proc) && hasFd(below) {
				return true
			}
		}
		if a == "/" {
			return false
		}
	}
}

// hasFd reports whether the relative path rel has a folder or file
// named fd, in any case.
func hasFd(rel string) bool {
	for _, c := range strings.Split(filepath.ToSlash(rel), "/") {
		if strings.EqualFold(c, "fd") {
			return true
		}
	}
	return false
}

// Close closes the input, and its file when it opened it.
func (in *Input) Close() error {
	var err error
	if in.gz != nil {
		err = in.gz.Close()
	}
	if in.file != nil {
		if e := in.file.Close(); err == nil {
			err = e
		}
	}
	return err
}

// unwrapPath returns the cause of a path error, whose text would name
// the path twice in an error that already names the input.
func unwrapPath(err error) error {
	var pe *fs.PathError
	if errors.As(err, &pe) {
		return pe.Err
	}
	return err
}
