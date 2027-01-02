package main_test

import (
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
	"time"
)

// pausedRun starts the program on a dump of 60 MB, and pauses it as soon as
// there is an unfinished file. The folder then has the dump and this file.
// finish lets the program go on, and returns its exit code.
func pausedRun(t *testing.T, args ...string) (folder string, program *os.Process, finish func() int) {
	t.Helper()
	path, err := buildProgram()
	if err != nil {
		t.Fatal(err)
	}
	notes := strings.Repeat(",(1,'A note about nobody, with some more letters.')", 1_200_000)
	folder = newFolder(t, map[string]string{
		"dump.sql": withUsers(createNotes, "INSERT INTO `wp_notes` VALUES (0,'')"+notes+";\n"),
	})
	cmd := exec.Command(path, append([]string{"dump.sql", "-o", "copy.sql"}, args...)...)
	cmd.Dir = folder
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	ended := make(chan struct{})
	go func() {
		_ = cmd.Wait() // The exit code says more than the error.
		close(ended)
	}()
	finish = func() int {
		_ = cmd.Process.Signal(syscall.SIGCONT) // It fails only when the program has ended.
		<-ended
		return cmd.ProcessState.ExitCode()
	}
	t.Cleanup(func() {
		_ = cmd.Process.Kill()
		<-ended
	})
	for len(otherFiles(t, folder)) == 0 {
		select {
		case <-ended:
			t.Fatalf("the program ended with the exit code %d, and made no unfinished file", cmd.ProcessState.ExitCode())
		case <-time.After(time.Millisecond):
		}
	}
	if err := cmd.Process.Signal(syscall.SIGSTOP); err != nil {
		t.Fatal(err)
	}
	return folder, cmd.Process, finish
}

// otherFiles returns the names of the files in the folder, without the dump.
func otherFiles(t *testing.T, folder string) []string {
	t.Helper()
	entries, err := os.ReadDir(folder)
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, entry := range entries {
		if entry.Name() != "dump.sql" {
			names = append(names, entry.Name())
		}
	}
	return names
}

// M-003 D-14
func TestUnfinishedOutputHasAnotherNameAndOnlyItsOwnerCanReadIt(t *testing.T) {
	folder, _, finish := pausedRun(t)

	names := otherFiles(t, folder)
	if len(names) != 1 || names[0] == "copy.sql" {
		t.Fatalf("the files next to the dump are %q, want one with another name than copy.sql", names)
	}
	info, err := os.Stat(filepath.Join(folder, names[0]))
	if err != nil {
		t.Fatal(err)
	}
	if info.Mode() != 0o600 {
		t.Errorf("the mode of the unfinished file is %v, want -rw-------", info.Mode())
	}
	if code := finish(); code != 0 {
		t.Errorf("exit code = %d, want 0", code)
	}
	if names := otherFiles(t, folder); len(names) != 1 || names[0] != "copy.sql" {
		t.Errorf("the files next to the dump are %q, want only copy.sql", names)
	}
}

// withAndWithout runs a test with and without a report, by the options of the
// call.
func withAndWithout(t *testing.T, name string, test func(t *testing.T, report ...string)) {
	t.Helper()
	t.Run(name, func(t *testing.T) { test(t) })
	t.Run(name+" with a report", func(t *testing.T) { test(t, "--report", "report.json") })
}

// M-003 D-14, M-004.AC-08
func TestSignalStopsTheRunAndLeavesNoFile(t *testing.T) {
	for _, s := range []syscall.Signal{syscall.SIGINT, syscall.SIGTERM, syscall.SIGHUP, syscall.SIGQUIT} {
		withAndWithout(t, s.String(), func(t *testing.T, report ...string) {
			// A shell can make this test ignore a signal, and then the program
			// would ignore it too.
			received := make(chan os.Signal, 1)
			signal.Notify(received, s)
			defer signal.Stop(received)
			folder, program, finish := pausedRun(t, report...)

			// On macOS, a paused program does not get another signal.
			for _, next := range []syscall.Signal{syscall.SIGCONT, s} {
				if err := program.Signal(next); err != nil {
					t.Fatal(err)
				}
			}

			if code := finish(); code != 1 {
				t.Errorf("exit code = %d, want 1", code)
			}
			if names := otherFiles(t, folder); len(names) != 0 {
				t.Errorf("the run left %q", names)
			}
		})
	}
}

// M-003.AC-08, M-004.AC-08
func TestFileThatGetsTheNameOfTheOutputOrReportDuringTheRunStays(t *testing.T) {
	cases := []struct {
		name   string
		report []string
	}{
		{"copy.sql", nil},
		{"report.json", []string{"--report", "report.json"}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			folder, _, finish := pausedRun(t, c.report...)
			path := filepath.Join(folder, c.name)
			if err := os.WriteFile(path, []byte("other"), 0o600); err != nil {
				t.Fatal(err)
			}

			if code := finish(); code != 1 {
				t.Errorf("exit code = %d, want 1", code)
			}
			content, err := os.ReadFile(path) //nolint:gosec // a file of the test
			if err != nil {
				t.Fatal(err)
			}
			if string(content) != "other" {
				t.Errorf("%s holds %.20q, want %q", c.name, content, "other")
			}
		})
	}
}
