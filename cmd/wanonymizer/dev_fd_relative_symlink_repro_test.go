//go:build unix

package main

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// Review repro, M-011.AC-02 ("or a symlink to one of them"): a relative
// symlink, given as a relative FILE, to /dev/fd/N of a regular dump file
// must be refused like /dev/fd/N itself. It used to be read:
// filepath.EvalSymlinks of a relative path returns a relative path
// ("../../…/dev/fd/N"), which the old /dev check did not make absolute.
func TestReproRelativeSymlinkToDevFdIsRefused(t *testing.T) {
	dir := t.TempDir()
	f, err := os.Open(filepath.Clean(writeFile(t, dir, "dump.sql", []byte(stopBase))))
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = f.Close() }()
	target := strings.Repeat("../", 64) + fmt.Sprintf("dev/fd/%d", f.Fd())
	if err := os.Symlink(target, filepath.Join(dir, "in.sql")); err != nil {
		t.Fatal(err)
	}
	t.Chdir(dir)
	checkNotRegular(t, "in.sql")
	if off, err := f.Seek(0, io.SeekCurrent); err != nil || off != 0 {
		t.Errorf("the dump file offset is %d (%v) after the runs, want 0: the run read from it", off, err)
	}
}

// Control: the same relative symlink given by its absolute path is
// refused. On macOS the old check refused it too, since EvalSymlinks then
// returns "/dev/fd/N".
func TestReproControlAbsolutePathOfTheSameLinkIsRefused(t *testing.T) {
	dir := t.TempDir()
	f, err := os.Open(filepath.Clean(writeFile(t, dir, "dump.sql", []byte(stopBase))))
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = f.Close() }()
	link := filepath.Join(dir, "in.sql")
	target := strings.Repeat("../", 64) + fmt.Sprintf("dev/fd/%d", f.Fd())
	if err := os.Symlink(target, link); err != nil {
		t.Fatal(err)
	}
	checkNotRegular(t, link)
}

// Finding part (b): an absolute symlink to /dev/fd/N of a regular dump
// file, given by its absolute path, is refused. On Linux it used to be
// read: EvalSymlinks follows /dev/fd -> /proc/self/fd and
// /proc/self/fd/N -> the dump file itself, so no path that the old check
// compared was under /dev or /proc.
func TestReproAbsoluteSymlinkToDevFdIsRefused(t *testing.T) {
	dir := t.TempDir()
	f, err := os.Open(filepath.Clean(writeFile(t, dir, "dump.sql", []byte(stopBase))))
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = f.Close() }()
	link := filepath.Join(dir, "in.sql")
	if err := os.Symlink(fmt.Sprintf("/dev/fd/%d", f.Fd()), link); err != nil {
		t.Fatal(err)
	}
	checkNotRegular(t, link)
}
