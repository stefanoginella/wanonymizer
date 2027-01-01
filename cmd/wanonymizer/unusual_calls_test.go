package main_test

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// M-003.AC-12
func TestUnusualWrongCallPrintsTheUsageAndExitsWith2(t *testing.T) {
	cases := []struct {
		name string
		args []string
	}{
		{"empty dump name", []string{"", "-o", "copy.sql"}},
		{"empty output name", []string{"dump.sql", "-o", ""}},
		{"--version after a complete call", []string{"dump.sql", "-o", "copy.sql", "--version"}},
		{"--version with another option", []string{"--version", "--force"}},
		{"option after --", []string{"-o", "copy.sql", "--", "dump.sql", "--force"}},
		{"option in the place of the output name", []string{"dump.sql", "-o", "--force"}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			files := map[string]string{"dump.sql": smallDump}
			folder := newFolder(t, files)

			r := wanonymizer(t, folder, c.args...)

			if r.code != 2 || r.stdout != "" || !strings.HasPrefix(r.stderr, "Usage: ") {
				t.Errorf("result = %+v, want the exit code 2 and only the usage", r)
			}
			checkFiles(t, folder, files)
		})
	}
}

// M-003.AC-12
func TestDumpNameCanStartWithAHyphenAfterTwoHyphens(t *testing.T) {
	folder := newFolder(t, map[string]string{"-dump.sql": smallDump})

	r := wanonymizer(t, folder, "-o", "copy.sql", "--", "-dump.sql")

	if r.code != 0 {
		t.Fatalf("exit code = %d, want 0\nstderr:\n%s", r.code, r.stderr)
	}
	checkUsers(t, smallDump, filesIn(t, folder)["copy.sql"], "wp_users (2 rows)")
}

// The user would not see the warnings, so the run must not look good. But the
// output is complete, so it stays (M-003 D-21).
//
// M-004.AC-06 (M-003 F-28)
func TestRunThatCannotPrintItsTextExitsWith1(t *testing.T) {
	program, err := buildProgram()
	if err != nil {
		t.Fatal(err)
	}
	folder := newFolder(t, map[string]string{"dump.sql": smallDump})
	readOnly, err := os.Open(filepath.Join(folder, "dump.sql")) //nolint:gosec // a file in a folder of the test
	if err != nil {
		t.Fatal(err)
	}
	defer readOnly.Close() //nolint:errcheck // the file was only read
	cmd := exec.Command(program, "dump.sql", "-o", "copy.sql")
	cmd.Dir = folder
	cmd.Stderr = readOnly // a write to it fails

	_ = cmd.Run() // The exit code says more than the error.

	if code := cmd.ProcessState.ExitCode(); code != 1 {
		t.Errorf("exit code = %d, want 1", code)
	}
	copied := filesIn(t, folder)["copy.sql"]
	checkUsers(t, smallDump, copied, "wp_users (2 rows)")
	checkRest(t, smallDump, copied)
}
