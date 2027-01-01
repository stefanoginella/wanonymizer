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
	errExists     = errors.New("the output exists; use --force to replace it")
	errSameFile   = errors.New("the output is the input file")
	errNotRegular = errors.New("not a regular file")
)

// CopyFile copies a dump to another file, and changes and removes rows as the
// rules say. It stops at a dump without a users table, because an output with
// no changed user would look finished. It reads gzip data too, and packs the
// output when its name ends with .gz. With force, it replaces an old output.
// If that is a link, the file that the link leads to stays.
//
// The output gets its name only when it is complete. After an error, or a
// signal that ends the program, there is no new file, and an old output is
// still there. Each error starts with the name of the file that it is about.
func CopyFile(input, output string, force bool, rules Rules) (Report, error) {
	signals := make(chan os.Signal, 1)
	for _, s := range []os.Signal{os.Interrupt, syscall.SIGTERM, syscall.SIGHUP, syscall.SIGQUIT} {
		if !signal.Ignored(s) { // nohup ignores SIGHUP
			signal.Notify(signals, s)
		}
	}
	defer signal.Stop(signals)

	// This is before the open, because the open of a pipe can wait for ever.
	info, err := os.Stat(input)
	if err == nil && !info.Mode().IsRegular() {
		err = errNotRegular
	}
	if err != nil {
		return Report{}, inFile(input, err)
	}
	if err := checkOutput(output, info, force); err != nil {
		return Report{}, inFile(output, err)
	}
	in, err := os.Open(input) //nolint:gosec // the user names the file
	if err != nil {
		return Report{}, inFile(input, err)
	}
	defer func() { _ = in.Close() }()

	// Only the owner can read a file of CreateTemp.
	unfinished, err := os.CreateTemp(filepath.Dir(output), "wanonymizer-unfinished-*")
	if err != nil {
		return Report{}, inFile(output, err)
	}
	defer func() {
		_ = unfinished.Close()
		_ = os.Remove(unfinished.Name()) // A complete output has another name now.
	}()

	report, err := copyPacked(unfinished, strings.HasSuffix(output, ".gz"), source{in, signals}, rules)
	if err == nil && !slices.ContainsFunc(report.Objects, func(o Object) bool { return o.Rules != nil && o.Rules.Users }) {
		err = errNoUsers
	}
	if err != nil {
		if e := (*fs.PathError)(nil); errors.As(err, &e) && e.Path == unfinished.Name() {
			return Report{}, inFile(output, err)
		}
		return Report{}, inFile(input, err)
	}
	if err := cmp.Or(unfinished.Sync(), unfinished.Close()); err != nil {
		return Report{}, inFile(output, err)
	}
	if err := stopSignal(signals); err != nil {
		return Report{}, inFile(input, err)
	}
	// Another program can have made a file with this name during the run.
	if err := checkOutput(output, info, force); err != nil {
		return Report{}, inFile(output, err)
	}
	if err := os.Rename(unfinished.Name(), output); err != nil {
		return Report{}, inFile(output, err)
	}
	return report, nil
}

// checkOutput stops at an output that the run must not replace.
func checkOutput(output string, input fs.FileInfo, force bool) error {
	if old, err := os.Stat(output); err == nil {
		if os.SameFile(old, input) {
			return errSameFile
		}
		if !old.Mode().IsRegular() {
			return errNotRegular
		}
	}
	// A link that leads to no file exists too.
	_, err := os.Lstat(output)
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	if err == nil && !force {
		return errExists
	}
	return err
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
