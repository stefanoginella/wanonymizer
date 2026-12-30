package main

import (
	"bytes"
	"debug/buildinfo"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// M-001.AC-01
func TestVersionPrintsTheReleaseVersionSetAtBuildTime(t *testing.T) {
	program := build(t, "-ldflags", "-X main.version=1.2.3")

	checkRun(t, program, []string{"--version"}, "wanonymizer 1.2.3\n", "", 0)
}

// M-001.AC-01
func TestVersionPrintsTheVersionThatGoRecordedWithoutTheV(t *testing.T) {
	program := build(t)
	info, err := buildinfo.ReadFile(program) // what `go version -m` shows
	if err != nil {
		t.Fatal(err)
	}
	recorded, ok := strings.CutPrefix(info.Main.Version, "v")
	if !ok {
		t.Fatalf("Go recorded the version %q; this test needs a git checkout", info.Main.Version)
	}

	checkRun(t, program, []string{"--version"}, "wanonymizer "+recorded+"\n", "", 0)
}

// M-001.AC-01
func TestVersionPrintsDevelWhenTheBuildHasNoVersion(t *testing.T) {
	program := build(t, "-buildvcs=false")

	checkRun(t, program, []string{"--version"}, "wanonymizer devel\n", "", 0)
}

// M-001.AC-01
func TestWrongCallPrintsTheUsageOnStderrAndExitsWith2(t *testing.T) {
	program := build(t)
	cases := []struct {
		name string
		args []string
	}{
		{"no argument", nil},
		{"unknown option", []string{"--unknown"}},
		{"file name", []string{"dump.sql"}},
		{"file name after --version", []string{"--version", "dump.sql"}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			checkRun(t, program, c.args, "", "Usage: wanonymizer --version", 2)
		})
	}
}

// build builds the program with the given build flags and returns its path.
func build(t *testing.T, flags ...string) string {
	t.Helper()
	program := filepath.Join(t.TempDir(), "wanonymizer")
	args := append([]string{"build", "-o", program}, flags...)
	if out, err := exec.Command("go", append(args, ".")...).CombinedOutput(); err != nil {
		t.Fatalf("go build: %v\n%s", err, out)
	}
	return program
}

// checkRun runs the program and checks its exact stdout and its exit code.
// Stderr must contain wantStderr, and must be empty when wantStderr is empty.
func checkRun(t *testing.T, program string, args []string, wantStdout, wantStderr string, wantCode int) {
	t.Helper()
	var stdout, stderr bytes.Buffer
	cmd := exec.Command(program, args...)
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	err := cmd.Run()
	if cmd.ProcessState == nil {
		t.Fatalf("the program did not start: %v", err)
	}
	if got := cmd.ProcessState.ExitCode(); got != wantCode {
		t.Errorf("exit code = %d, want %d", got, wantCode)
	}
	if got := stdout.String(); got != wantStdout {
		t.Errorf("stdout = %q, want %q", got, wantStdout)
	}
	got := stderr.String()
	if wantStderr == "" && got != "" {
		t.Errorf("stderr = %q, want it empty", got)
	}
	if !strings.Contains(got, wantStderr) {
		t.Errorf("stderr = %q, want it to contain %q", got, wantStderr)
	}
}
