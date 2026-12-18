package dump

import (
	"bufio"
	"compress/gzip"
	"errors"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

// Input is the dump file to read, with gzip undone.
type Input struct {
	// Name is how errors name the input (D-15): the path as given, or
	// "stdin".
	Name string
	r    io.Reader
	gz   *gzip.Reader
	file *os.File
}

// InputName returns how errors name the input at path (D-15): the path
// as given, or "stdin" when path is "".
func InputName(path string) string {
	if path == "" {
		return "stdin"
	}
	return path
}

// reasonOpen is the reason of an error that opens no input.
const reasonOpen = "cannot open the input"

// errNotRegular is the cause of the refusal of an input that is not a
// regular file (M-011 D-03).
var errNotRegular = errors.New("not a regular file; save the dump to a file first")

// OpenInput opens the dump file at path. It reads only a regular file,
// which the run can read twice: a path under /dev, a descriptor path
// under /proc, and any path that is not a regular file once its links
// are followed (a pipe, a FIFO, a directory, a device) are refused
// before they are opened, so that no byte of them is read and a FIFO
// with no writer cannot block the run; the opened file is checked once
// more, for a path swapped in between (M-011 D-04, I-002 D-01). It
// detects gzip by the input's first two bytes (1f 8b), and then reads
// every gzip member in turn, as UpdraftPlus writes several.
func OpenInput(path string) (*Input, error) {
	in := &Input{Name: InputName(path)}
	if descriptorPath(path) {
		return nil, &Error{Input: in.Name, Reason: reasonOpen, Err: errNotRegular}
	}
	fi, err := os.Stat(path)
	if err != nil {
		return nil, &Error{Input: in.Name, Reason: reasonOpen, Err: unwrapPath(err)}
	}
	if !fi.Mode().IsRegular() {
		return nil, &Error{Input: in.Name, Reason: reasonOpen, Err: errNotRegular}
	}
	f, err := os.Open(path) //nolint:gosec // G304: the user names the input file
	if err != nil {
		return nil, &Error{Input: in.Name, Reason: reasonOpen, Err: unwrapPath(err)}
	}
	in.file = f
	if fi, err = f.Stat(); err != nil || !fi.Mode().IsRegular() {
		_ = f.Close()
		if err == nil {
			err = errNotRegular
		}
		return nil, &Error{Input: in.Name, Reason: reasonOpen, Err: unwrapPath(err)}
	}
	br := bufio.NewReaderSize(f, readBufferSize)
	magic, err := br.Peek(2)
	if err != nil && !errors.Is(err, io.EOF) {
		_ = in.Close()
		return nil, &Error{Input: in.Name, Reason: "cannot read the input", Err: unwrapPath(err)}
	}
	if len(magic) < 2 || magic[0] != 0x1f || magic[1] != 0x8b {
		in.r = br
		return in, nil
	}
	gz, err := gzip.NewReader(br)
	if err != nil {
		_ = in.Close()
		return nil, &Error{Input: in.Name, Reason: "cannot read the gzip input", Err: unwrapPath(err)}
	}
	in.gz, in.r = gz, gz
	return in, nil
}

// Read reads the dump, with gzip undone.
func (in *Input) Read(p []byte) (int, error) { return in.r.Read(p) }

// descriptorPath reports whether path, as given, made absolute, or with
// its links followed, is under /dev, or under /proc and names a
// descriptor (/proc/self/fd/0): an open of such a path can share the
// read offset with every other one, and a regular file under /dev/shm is
// refused too, so that the rule stays one (M-011 D-04).
func descriptorPath(path string) bool {
	paths := []string{path}
	if abs, err := filepath.Abs(path); err == nil {
		paths = append(paths, abs)
	}
	if real, err := filepath.EvalSymlinks(path); err == nil {
		paths = append(paths, real)
	}
	for _, p := range paths {
		p = filepath.ToSlash(filepath.Clean(p))
		if p == "/dev" || strings.HasPrefix(p, "/dev/") ||
			strings.HasPrefix(p, "/proc/") && strings.Contains(p, "/fd/") {
			return true
		}
	}
	return false
}

// Close closes the input file.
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
