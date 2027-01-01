package dump

import (
	"bufio"
	"cmp"
	"compress/flate"
	"compress/gzip"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"os/signal"
	"path/filepath"
	"slices"
	"strings"
	"syscall"
)

var (
	errNoUsers    = errors.New("no WordPress users table found")
	errDamaged    = errors.New("damaged gzip data")
	errTwoNames   = errors.New("the report is the output file")
	errNotRegular = errors.New("not a regular file")
)

// Files are the files of a run.
type Files struct {
	Input  string
	Output string
	Report string // empty for a run without a report file
	Force  bool   // replaces an old output and an old report

	input fs.FileInfo // shows the input also under another name
}

// Copy copies the dump to the output, and changes and removes rows as the
// rules say. It stops at a dump without a users table, because an output with
// no changed user would look finished. It reads gzip data too, and packs the
// output when its name ends with .gz. With Force, it replaces an old output.
// If that is a link, the file that the link leads to stays.
//
// The output gets its name only when it is complete. After an error, or a
// signal that ends the program, there is no new file, and an old output is
// still there. Each error starts with the name of the file that it is about.
//
// Copy writes no report, but it stops before it reads the dump when the
// report has a name that WriteReport would refuse.
func (f *Files) Copy(rules Rules) (Report, error) {
	signals := catchSignals()
	defer signal.Stop(signals)

	// This is before the open, because the open of a pipe can wait for ever.
	info, err := os.Stat(f.Input)
	if err == nil && !info.Mode().IsRegular() {
		err = errNotRegular
	}
	if err != nil {
		return Report{}, inFile(f.Input, err)
	}
	f.input = info
	if err := f.checkOutput(); err != nil {
		return Report{}, inFile(f.Output, err)
	}
	if f.Report != "" {
		if err := f.checkReport(); err != nil {
			return Report{}, inFile(f.Report, err)
		}
	}
	in, err := os.Open(f.Input)
	if err != nil {
		return Report{}, inFile(f.Input, err)
	}
	defer func() { _ = in.Close() }()

	out, err := newFile(f.Output)
	if err != nil {
		return Report{}, inFile(f.Output, err)
	}
	defer out.drop()
	report, err := copyPacked(out, strings.HasSuffix(f.Output, ".gz"), source{in, signals}, rules)
	if err == nil && !slices.ContainsFunc(report.Objects, func(o Object) bool { return o.Rules != nil && o.Rules.Users }) {
		err = errNoUsers
	}
	if err != nil {
		if e := (*fs.PathError)(nil); errors.As(err, &e) && e.Path == out.Name() {
			return Report{}, inFile(f.Output, err)
		}
		return Report{}, inFile(f.Input, err)
	}
	if err := out.finish(f.Output, signals, f.checkOutput); err != nil {
		return Report{}, inFile(f.Output, err)
	}
	return report, nil
}

// WriteReport writes the file of the report, in the same way as the output.
// It runs after Copy.
func (f *Files) WriteReport(text []byte) error {
	signals := catchSignals()
	defer signal.Stop(signals)
	out, err := newFile(f.Report)
	if err != nil {
		return inFile(f.Report, err)
	}
	defer out.drop()
	if _, err := out.Write(text); err != nil {
		return inFile(f.Report, err)
	}
	if err := out.finish(f.Report, signals, f.checkReport); err != nil {
		return inFile(f.Report, err)
	}
	return nil
}

func (f *Files) checkOutput() error { return f.check("output", f.Output) }

func (f *Files) checkReport() error {
	if sameFile(f.Report, f.Output) {
		return errTwoNames
	}
	return f.check("report", f.Report)
}

// check stops at a file that the run must not replace. The kind is for the
// error.
func (f *Files) check(kind, name string) error {
	if old, err := os.Stat(name); err == nil {
		if os.SameFile(old, f.input) {
			return fmt.Errorf("the %s is the input file", kind)
		}
		if !old.Mode().IsRegular() {
			return errNotRegular
		}
	}
	// A link that leads to no file exists too.
	_, err := os.Lstat(name)
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	if err == nil && !f.Force {
		return fmt.Errorf("the %s exists; use --force to replace it", kind)
	}
	return err
}

// sameFile reports whether two names are for the same file. When none of them
// exists yet, it compares their folders and their last parts. There, letter
// case makes no difference, because most folders on macOS have none.
func sameFile(a, b string) bool {
	infoA, _ := os.Stat(a) // nil after an error
	infoB, _ := os.Stat(b)
	if infoA != nil || infoB != nil {
		return os.SameFile(infoA, infoB)
	}
	folderA, nameA := filepath.Split(a)
	folderB, nameB := filepath.Split(b)
	infoA, _ = os.Stat(cmp.Or(folderA, "."))
	infoB, _ = os.Stat(cmp.Or(folderB, "."))
	return os.SameFile(infoA, infoB) && strings.EqualFold(nameA, nameB)
}

// An unfinished file has another name than the file that it becomes.
type unfinished struct{ *os.File }

// newFile makes an unfinished file in the folder of a name. Only the owner
// can read it.
func newFile(name string) (unfinished, error) {
	file, err := os.CreateTemp(filepath.Dir(name), "wanonymizer-unfinished-*")
	return unfinished{file}, err
}

// drop removes the file, unless it is finished.
func (u unfinished) drop() {
	_ = u.Close()
	_ = os.Remove(u.Name()) // A finished file has another name now.
}

// finish gives a complete file its name, unless there was a signal. It checks
// the name again, because another program can have made a file with it during
// the run.
func (u unfinished) finish(name string, signals <-chan os.Signal, check func() error) error {
	if err := cmp.Or(u.Sync(), u.Close()); err != nil {
		return err
	}
	if err := stopSignal(signals); err != nil {
		return err
	}
	if err := check(); err != nil {
		return err
	}
	return os.Rename(u.Name(), name)
}

// catchSignals returns a channel for the signals that end a program.
func catchSignals() chan os.Signal {
	signals := make(chan os.Signal, 1)
	for _, s := range []os.Signal{os.Interrupt, syscall.SIGTERM, syscall.SIGHUP, syscall.SIGQUIT} {
		if !signal.Ignored(s) { // nohup ignores SIGHUP
			signal.Notify(signals, s)
		}
	}
	return signals
}

// copyPacked is Copy for data that can be packed. The input is packed when
// it starts as gzip data.
func copyPacked(w io.Writer, pack bool, r io.Reader, rules Rules) (Report, error) {
	in := bufio.NewReader(r)
	start, err := in.Peek(2)
	if err != nil && !errors.Is(err, io.EOF) {
		return Report{}, err
	}
	r = in
	if string(start) == "\x1f\x8b" {
		if r, err = gzip.NewReader(in); err != nil {
			return Report{}, err
		}
	}
	if !pack {
		return Copy(w, r, rules)
	}
	packed := gzip.NewWriter(w)
	report, err := Copy(packed, r, rules)
	if err != nil {
		return Report{}, err
	}
	return report, packed.Close()
}

// A source is the input file. Its reads fail after a signal.
type source struct {
	file    *os.File
	signals <-chan os.Signal
}

func (s source) Read(b []byte) (int, error) {
	if err := stopSignal(s.signals); err != nil {
		return 0, err
	}
	return s.file.Read(b)
}

// stopSignal returns an error when there was a signal.
func stopSignal(signals <-chan os.Signal) error {
	select {
	case s := <-signals:
		return fmt.Errorf("stopped by a signal (%v)", s)
	default:
		return nil
	}
}

// inFile puts the name of a file before a reason. It leaves out the path
// that an error of the system has, because that can be the unfinished file.
func inFile(file string, reason error) error {
	var system syscall.Errno
	var corrupt flate.CorruptInputError
	switch {
	case errors.As(reason, &system):
		reason = system
	case errors.As(reason, &corrupt), errors.Is(reason, gzip.ErrHeader),
		errors.Is(reason, gzip.ErrChecksum), errors.Is(reason, io.ErrUnexpectedEOF):
		reason = errDamaged
	}
	return fmt.Errorf("%s: %w", file, reason)
}
