//go:build unix

package main

import (
	"bytes"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"syscall"
	"testing"
	"time"

	"github.com/stefanoginella/wanonymizer/internal/testutil"
)

// mkfifo makes a FIFO in a temporary folder and returns its path. At the
// end of the test it opens the FIFO for reading and writing once, so
// that a run that blocked in its open (a failed test) wakes up and ends.
func mkfifo(t *testing.T) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "dump.fifo")
	if err := syscall.Mkfifo(path, 0o600); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if fd, err := syscall.Open(path, syscall.O_RDWR|syscall.O_NONBLOCK, 0); err == nil {
			_ = syscall.Close(fd)
		}
	})
	return path
}

// readAllWithin reads r to its end, and fails the test when that takes
// more than notRegularLimit.
func readAllWithin(t *testing.T, what string, r io.Reader) []byte {
	t.Helper()
	type read struct {
		b   []byte
		err error
	}
	done := make(chan read, 1)
	go func() {
		b, err := io.ReadAll(r)
		done <- read{b, err}
	}()
	select {
	case got := <-done:
		if got.err != nil {
			t.Fatalf("%s: %v", what, got.err)
		}
		return got.b
	case <-time.After(notRegularLimit):
		t.Fatalf("%s: no end within %v", what, notRegularLimit)
		return nil
	}
}

// M-011.AC-02 (I-002 D-01, M-011 D-03, D-04; risks: never silent, a run
// that hangs on a FIFO): anonymize exits 1 at once, prints the D-03 line
// with the input as given, reads no byte of the input, leaves no -o or
// --report file, and ends stdout in the failure line of M-002.AC-04, when
// FILE names the read end of a pipe as /dev/fd/N (its bytes still unread
// after the runs), a FIFO with no writer, a FIFO with a writer (its bytes
// still unread after the runs), /dev/null, /dev/stdin, /dev/fd/N of a
// regular dump file (its offset still 0 after the runs), a symlink to
// /dev/null, or a symlink to a FIFO with no writer.
func TestAnonymizeRefusesAnInputThatIsNotARegularFile(t *testing.T) {
	dump := []byte(stopBase)

	t.Run("a pipe as /dev/fd/N", func(t *testing.T) {
		r, w, err := os.Pipe()
		if err != nil {
			t.Fatal(err)
		}
		defer func() { _ = r.Close() }()
		if _, err := w.Write(dump); err != nil {
			t.Fatal(err)
		}
		if err := w.Close(); err != nil {
			t.Fatal(err)
		}
		checkNotRegular(t, fmt.Sprintf("/dev/fd/%d", r.Fd()))
		if got := readAllWithin(t, "the pipe", r); !bytes.Equal(got, dump) {
			t.Errorf("the pipe holds %d bytes after the runs, want the %d written: the run read from it", len(got), len(dump))
		}
	})

	t.Run("a FIFO with no writer", func(t *testing.T) {
		checkNotRegular(t, mkfifo(t))
	})

	t.Run("a FIFO with a writer", func(t *testing.T) {
		fifo := mkfifo(t)
		wrote := make(chan error, 1)
		go func() {
			f, err := os.OpenFile(fifo, os.O_WRONLY, 0) //nolint:gosec // G304: the test's own FIFO
			if err != nil {
				wrote <- err
				return
			}
			_, err = f.Write(dump)
			if cerr := f.Close(); err == nil {
				err = cerr
			}
			wrote <- err
		}()
		checkNotRegular(t, fifo)
		// The writer waits for a reader: this one, which holds what the
		// writer wrote until it reads it.
		r, err := os.OpenFile(fifo, os.O_RDONLY|syscall.O_NONBLOCK, 0) //nolint:gosec // G304: the test's own FIFO
		if err != nil {
			t.Fatal(err)
		}
		defer func() { _ = r.Close() }()
		select {
		case err := <-wrote:
			if err != nil {
				t.Fatalf("the writer: %v", err)
			}
		case <-time.After(notRegularLimit):
			t.Fatalf("the writer did not write within %v", notRegularLimit)
		}
		if got := readAllWithin(t, "the FIFO", r); !bytes.Equal(got, dump) {
			t.Errorf("the FIFO gave %d bytes after the runs, want the %d written: the run read from it", len(got), len(dump))
		}
	})

	t.Run("/dev/null", func(t *testing.T) {
		checkNotRegular(t, "/dev/null")
	})

	t.Run("/dev/stdin", func(t *testing.T) {
		checkNotRegular(t, "/dev/stdin")
	})

	t.Run("/dev/fd/N of a regular dump file", func(t *testing.T) {
		f, err := os.Open(filepath.Clean(writeFile(t, t.TempDir(), "dump.sql", dump)))
		if err != nil {
			t.Fatal(err)
		}
		defer func() { _ = f.Close() }()
		checkNotRegular(t, fmt.Sprintf("/dev/fd/%d", f.Fd()))
		if off, err := f.Seek(0, io.SeekCurrent); err != nil || off != 0 {
			t.Errorf("the dump file's offset is %d (%v) after the runs, want 0: the run read from it", off, err)
		}
	})

	t.Run("a symlink to /dev/null", func(t *testing.T) {
		link := filepath.Join(t.TempDir(), "dump.sql")
		if err := os.Symlink("/dev/null", link); err != nil {
			t.Fatal(err)
		}
		checkNotRegular(t, link)
	})

	t.Run("a symlink to a FIFO with no writer", func(t *testing.T) {
		link := filepath.Join(t.TempDir(), "dump.sql")
		if err := os.Symlink(mkfifo(t), link); err != nil {
			t.Fatal(err)
		}
		checkNotRegular(t, link)
	})
}

// M-011.AC-02, edge: a symlink to a regular dump file outside /dev is
// read as that file: the output dump and the text report are those of a
// run on the dump's own path under the same seeded run key, byte for
// byte.
func TestAnonymizeReadsASymlinkToARegularFileAsThatFile(t *testing.T) {
	dir := t.TempDir()
	file := writeFile(t, dir, "dump.sql", readTestdata(t, "wp-single-7.1.sql"))
	link := filepath.Join(dir, "link.sql")
	if err := os.Symlink(file, link); err != nil {
		t.Fatal(err)
	}
	want := runCLI(t, []string{"anonymize", file}, nil, testutil.SeededReader("m011 symlink"))
	mustExit(t, want, 0)
	got := runCLI(t, []string{"anonymize", link}, nil, testutil.SeededReader("m011 symlink"))
	mustExit(t, got, 0)
	assertSameBytes(t, "the dump through the symlink", want.stdout, got.stdout)
	assertSameBytes(t, "the text report through the symlink", want.stderr, got.stderr)
}
