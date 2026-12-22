//go:build darwin

package main

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"syscall"
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/testutil"
)

// caseInsensitiveDev skips the test when /DEV does not name /dev (a
// case-sensitive root volume).
func caseInsensitiveDev(t *testing.T) {
	t.Helper()
	upper, err := os.Stat("/DEV")
	if err != nil {
		t.Skipf("/DEV: %v", err)
	}
	lower, err := os.Stat("/dev")
	if err != nil || !os.SameFile(upper, lower) {
		t.Skip("/DEV is not /dev on this volume")
	}
}

// Finding repro (M-011.AC-02, D-04): a path under /dev written in another
// letter case names the same device on a case-insensitive volume, and is
// refused as not a regular file before any byte of it is read.
func TestReproDevPathInAnotherCaseIsRefused(t *testing.T) {
	caseInsensitiveDev(t)
	dump := []byte(stopBase)

	for _, dev := range []string{"/DEV", "/Dev"} {
		t.Run(dev+"/fd/N of a regular dump file", func(t *testing.T) {
			f, err := os.Open(filepath.Clean(writeFile(t, t.TempDir(), "dump.sql", dump)))
			if err != nil {
				t.Fatal(err)
			}
			defer func() { _ = f.Close() }()
			checkNotRegular(t, fmt.Sprintf("%s/fd/%d", dev, f.Fd()))
			if off, err := f.Seek(0, io.SeekCurrent); err != nil || off != 0 {
				t.Errorf("the dump file offset is %d (%v) after the runs, want 0: the run read from it", off, err)
			}
		})
	}

	t.Run("/DEV/stdin with a regular dump file on fd 0", func(t *testing.T) {
		f, err := os.Open(filepath.Clean(writeFile(t, t.TempDir(), "dump.sql", dump)))
		if err != nil {
			t.Fatal(err)
		}
		defer func() { _ = f.Close() }()
		saved, err := syscall.Dup(0)
		if err != nil {
			t.Fatal(err)
		}
		if err := syscall.Dup2(int(f.Fd()), 0); err != nil {
			t.Fatal(err)
		}
		defer func() {
			_ = syscall.Dup2(saved, 0)
			_ = syscall.Close(saved)
		}()
		checkNotRegular(t, "/DEV/stdin")
	})
}

// Finding repro, the wrong result: a run on /DEV/fd/N of a regular dump
// file is refused; one that is not must give the dump and the report of
// a plain FILE run under the same seeded run key. Such a run used to be
// read with a wrong result: the open of /DEV/fd/N shares the read offset,
// so the first pass found no user and the known-user values of
// sweep-known-users.sql stayed in the output.
func TestReproDevPathInAnotherCaseKeepsTheFirstPass(t *testing.T) {
	caseInsensitiveDev(t)
	file := writeFile(t, t.TempDir(), "dump.sql", readTestdata(t, "sweep-known-users.sql"))
	want := runCLI(t, []string{"anonymize", file}, nil, testutil.SeededReader("repro dev case"))
	mustExit(t, want, 0)
	f, err := os.Open(filepath.Clean(file))
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = f.Close() }()
	input := fmt.Sprintf("/DEV/fd/%d", f.Fd())
	got := runCLI(t, []string{"anonymize", input}, nil, testutil.SeededReader("repro dev case"))
	if got.code == exitFail && string(got.stderr) == notRegularLine(input) {
		return
	}
	t.Errorf("%s: exit %d, not refused as not a regular file", input, got.code)
	assertSameBytes(t, "the dump through "+input, want.stdout, got.stdout)
	assertSameBytes(t, "the text report through "+input, want.stderr, got.stderr)
}
