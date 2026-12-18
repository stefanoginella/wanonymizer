//go:build linux

package main

import (
	"bytes"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"testing"
)

// M-011.AC-02 (M-011 D-04; risk: never silent), on Linux: anonymize
// refuses as not a regular file a descriptor path under /proc of a
// regular dump file, /proc/self/fd/N, whose offset stays 0, and a
// regular dump file under /dev/shm, which stays as it is: it exits 1 at
// once with the D-03 line, leaves no -o or --report file, and ends
// stdout in the failure line of M-002.AC-04.
func TestAnonymizeRefusesAProcDescriptorAndAFileUnderDevShm(t *testing.T) {
	dump := []byte(stopBase)

	t.Run("/proc/self/fd/N of a regular dump file", func(t *testing.T) {
		f, err := os.Open(filepath.Clean(writeFile(t, t.TempDir(), "dump.sql", dump)))
		if err != nil {
			t.Fatal(err)
		}
		defer func() { _ = f.Close() }()
		checkNotRegular(t, fmt.Sprintf("/proc/self/fd/%d", f.Fd()))
		if off, err := f.Seek(0, io.SeekCurrent); err != nil || off != 0 {
			t.Errorf("the dump file's offset is %d (%v) after the runs, want 0: the run read from it", off, err)
		}
	})

	t.Run("a regular file under /dev/shm", func(t *testing.T) {
		f, err := os.CreateTemp("/dev/shm", "m011-*.sql")
		if err != nil {
			t.Fatal(err)
		}
		path := f.Name()
		t.Cleanup(func() { _ = os.Remove(path) })
		if _, err := f.Write(dump); err != nil {
			t.Fatal(err)
		}
		if err := f.Close(); err != nil {
			t.Fatal(err)
		}
		checkNotRegular(t, path)
		if got := readFile(t, path); !bytes.Equal(got, dump) {
			t.Errorf("the file under /dev/shm changed: %d bytes, want %d", len(got), len(dump))
		}
	})
}
