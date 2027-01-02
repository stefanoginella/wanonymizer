package main_test

import (
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
)

// unreadable is a dump that would stop the run with another reason. So a
// run that gives the reason of a wrong file has not read it.
var unreadable = "Bozena Odehnal;\n" + smallDump

// checkStopped fails when a run did not stop with this reason. It leaves the
// printed file name open, because some reasons are about two files.
func checkStopped(t *testing.T, r result, reason string) {
	t.Helper()
	if r.code != 1 {
		t.Errorf("exit code = %d, want 1", r.code)
	}
	if r.stdout != "" {
		t.Errorf("stdout = %q, want it empty", r.stdout)
	}
	if !strings.HasPrefix(r.stderr, "wanonymizer: ") || !strings.HasSuffix(r.stderr, ": "+reason+"\n") ||
		strings.Count(r.stderr, "\n") != 1 {
		t.Errorf("stderr = %q, want one line with the reason %q", r.stderr, reason)
	}
}

// M-003.AC-08
func TestExistingOutputStopsTheRunWithoutForce(t *testing.T) {
	folder := newFolder(t, map[string]string{"dump.sql": unreadable, "copy.sql": "old copy"})
	before := filesIn(t, folder)

	r := wanonymizer(t, folder, "dump.sql", "-o", "copy.sql")

	checkStopped(t, r, "the output exists; use --force to replace it")
	checkFiles(t, folder, before)
}

// M-003.AC-08
func TestForceReplacesTheOldOutput(t *testing.T) {
	folder := newFolder(t, map[string]string{"dump.sql": smallDump, "copy.sql": "old copy"})

	r := wanonymizer(t, folder, "dump.sql", "-o", "copy.sql", "--force")

	if r.code != 0 {
		t.Fatalf("exit code = %d, want 0\nstderr:\n%s", r.code, r.stderr)
	}
	copied := filesIn(t, folder)["copy.sql"]
	checkUsers(t, smallDump, copied, "wp_users (2 rows)")
	checkFiles(t, folder, map[string]string{"dump.sql": smallDump, "copy.sql": copied})
}

// M-003.AC-08
func TestStoppedRunWithForceKeepsTheOldOutput(t *testing.T) {
	cut := strings.TrimSuffix(smallDump, ";\n"+dumpEnd)
	folder := newFolder(t, map[string]string{"dump.sql": cut, "copy.sql": "old copy"})
	before := filesIn(t, folder)

	r := wanonymizer(t, folder, "dump.sql", "-o", "copy.sql", "--force")

	checkStopped(t, r, "the dump ends inside a statement")
	checkFiles(t, folder, before)
}

// The folder has two more names of the dump: a symbolic and a hard link.
//
// M-003.AC-08
func TestOutputThatIsTheInputStopsTheRunUnderAnyName(t *testing.T) {
	cases := []struct {
		name string
		args []string
	}{
		{"same name", []string{"dump.sql", "-o", "dump.sql", "--force"}},
		{"same name in another form", []string{"dump.sql", "-o", "./dump.sql", "--force"}},
		{"symbolic link as the output", []string{"dump.sql", "-o", "symbolic.sql", "--force"}},
		{"symbolic link as the input", []string{"symbolic.sql", "-o", "dump.sql", "--force"}},
		{"hard link as the output", []string{"dump.sql", "-o", "hard.sql", "--force"}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			folder := newFolder(t, map[string]string{"dump.sql": unreadable})
			dump := filepath.Join(folder, "dump.sql")
			if err := os.Symlink("dump.sql", filepath.Join(folder, "symbolic.sql")); err != nil {
				t.Fatal(err)
			}
			if err := os.Link(dump, filepath.Join(folder, "hard.sql")); err != nil {
				t.Fatal(err)
			}
			before := filesIn(t, folder)

			r := wanonymizer(t, folder, c.args...)

			checkStopped(t, r, "the output is the input file")
			checkFiles(t, folder, before)
		})
	}
}

// Without --force, the file that exists is also a right reason.
//
// M-003.AC-08
func TestOutputThatIsTheInputStopsTheRunWithoutForce(t *testing.T) {
	folder := newFolder(t, map[string]string{"dump.sql": smallDump})
	before := filesIn(t, folder)

	r := wanonymizer(t, folder, "dump.sql", "-o", "dump.sql")

	if r.code != 1 {
		t.Errorf("exit code = %d, want 1\nstderr:\n%s", r.code, r.stderr)
	}
	checkFiles(t, folder, before)
}

// M-003.AC-08
func TestInputThatIsNoRegularFileStopsTheRun(t *testing.T) {
	cases := []struct {
		name string
		make func(path string) error
	}{
		{"folder", func(path string) error { return os.Mkdir(path, 0o700) }},
		// Nothing writes to the pipe, so a run that opens it never ends.
		{"pipe", func(path string) error { return syscall.Mkfifo(path, 0o600) }},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			folder := t.TempDir()
			if err := c.make(filepath.Join(folder, "dump.sql")); err != nil {
				t.Fatal(err)
			}
			before := filesIn(t, folder)

			r := wanonymizer(t, folder, "dump.sql", "-o", "copy.sql")

			checkStopped(t, r, "not a regular file")
			checkFiles(t, folder, before)
		})
	}
}
