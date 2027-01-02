package main_test

import (
	"bytes"
	"context"
	"debug/buildinfo"
	"errors"
	"fmt"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"
)

// M-003.AC-12
func TestVersionPrintsTheReleaseVersionSetAtBuildTime(t *testing.T) {
	program := build(t, "-ldflags", "-X main.version=1.2.3")

	checkResult(t, run(t, program, t.TempDir(), "--version"), result{"wanonymizer 1.2.3\n", "", 0})
}

// M-003.AC-12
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

	checkResult(t, run(t, program, t.TempDir(), "--version"), result{"wanonymizer " + recorded + "\n", "", 0})
}

// M-003.AC-12
func TestVersionPrintsDevelWhenTheBuildHasNoVersion(t *testing.T) {
	program := build(t, "-buildvcs=false")

	checkResult(t, run(t, program, t.TempDir(), "--version"), result{"wanonymizer devel\n", "", 0})
}

const usageText = "Usage: wanonymizer <dump> -o <output> [--report <file>] [--force]\n" +
	"       wanonymizer --version\n"

// M-003.AC-12
func TestWrongCallPrintsTheUsageOnStderrAndExitsWith2(t *testing.T) {
	cases := []struct {
		name string
		args []string
	}{
		{"no argument", nil},
		{"unknown option", []string{"--unknown"}},
		{"unknown option after a complete call", []string{"dump.sql", "-o", "copy.sql", "--unknown"}},
		{"dump without -o", []string{"dump.sql"}},
		{"dump and --force without -o", []string{"dump.sql", "--force"}},
		{"-o without a dump", []string{"-o", "copy.sql"}},
		{"-o without a file name", []string{"dump.sql", "-o"}},
		{"second dump", []string{"dump.sql", "-o", "copy.sql", "second.sql"}},
		{"second file name in place of -o", []string{"dump.sql", "copy.sql"}},
		{"file name after --version", []string{"--version", "dump.sql"}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			folder := newFolder(t, map[string]string{"dump.sql": smallDump, "second.sql": smallDump})
			before := filesIn(t, folder)

			r := wanonymizer(t, folder, c.args...)

			if r.code != 2 {
				t.Errorf("exit code = %d, want 2", r.code)
			}
			if r.stdout != "" {
				t.Errorf("stdout = %q, want it empty", r.stdout)
			}
			if !strings.Contains(r.stderr, usageText) {
				t.Errorf("stderr = %q, want it to contain %q", r.stderr, usageText)
			}
			checkFiles(t, folder, before)
		})
	}
}

// M-003.AC-12
func TestOptionsCanStandBeforeOrAfterTheDump(t *testing.T) {
	for _, args := range [][]string{
		{"dump.sql", "-o", "copy.sql", "--force"},
		{"-o", "copy.sql", "--force", "dump.sql"},
		{"--force", "dump.sql", "-o", "copy.sql"},
	} {
		t.Run(strings.Join(args, " "), func(t *testing.T) {
			folder := newFolder(t, map[string]string{"dump.sql": smallDump, "copy.sql": "old"})

			r := wanonymizer(t, folder, args...)

			if r.code != 0 {
				t.Fatalf("exit code = %d, want 0\nstderr:\n%s", r.code, r.stderr)
			}
			checkUsers(t, smallDump, filesIn(t, folder)["copy.sql"], "wp_users (2 rows)")
		})
	}
}

// A result is what a run of the program left behind.
type result struct {
	stdout, stderr string
	code           int
}

// programFolder outlives each single test, so most tests share one build.
var programFolder string

func TestMain(m *testing.M) {
	var err error
	if programFolder, err = os.MkdirTemp("", "wanonymizer"); err != nil {
		panic(err)
	}
	code := m.Run()
	if err := os.RemoveAll(programFolder); err != nil {
		panic(err)
	}
	os.Exit(code)
}

// buildProgram builds the program without the race detector, also when the
// tests run with it.
var buildProgram = sync.OnceValues(func() (string, error) {
	program := filepath.Join(programFolder, "wanonymizer")
	if out, err := exec.Command("go", "build", "-o", program, ".").CombinedOutput(); err != nil {
		return "", fmt.Errorf("go build: %w\n%s", err, out)
	}
	return program, nil
})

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

// wanonymizer runs the program in a folder. The calls name their files
// without a path, so that each printed file name is known.
func wanonymizer(t *testing.T, folder string, args ...string) result {
	t.Helper()
	program, err := buildProgram()
	if err != nil {
		t.Fatal(err)
	}
	return run(t, program, folder, args...)
}

// run starts the program in a folder and stops it after two minutes, so that
// a run that waits for ever fails its own test only.
func run(t *testing.T, program, folder string, args ...string) result {
	t.Helper()
	r, _ := measuredRun(t, program, folder, args...)
	return r
}

// measuredRun also returns the state of the finished program.
func measuredRun(t *testing.T, program, folder string, args ...string) (result, *os.ProcessState) {
	t.Helper()
	ctx, cancel := context.WithTimeout(t.Context(), 2*time.Minute)
	defer cancel()
	cmd := exec.CommandContext(ctx, program, args...)
	cmd.Dir = folder
	cmd.WaitDelay = 10 * time.Second
	var stdout, stderr bytes.Buffer
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	if err := cmd.Run(); err != nil {
		if exit := (*exec.ExitError)(nil); !errors.As(err, &exit) {
			t.Fatalf("the program did not run: %v", err)
		}
	}
	if ctx.Err() != nil {
		t.Fatalf("the program did not end: %v\n%s%s", ctx.Err(), &stdout, &stderr)
	}
	return result{stdout.String(), stderr.String(), cmd.ProcessState.ExitCode()}, cmd.ProcessState
}

func checkResult(t *testing.T, got, want result) {
	t.Helper()
	if got.code != want.code {
		t.Errorf("exit code = %d, want %d", got.code, want.code)
	}
	if got.stdout != want.stdout {
		t.Errorf("stdout = %q, want %q", got.stdout, want.stdout)
	}
	if got.stderr != want.stderr {
		t.Errorf("stderr:\n%s\nwant:\n%s", got.stderr, want.stderr)
	}
}

// newFolder makes a folder with these files.
func newFolder(t *testing.T, files map[string]string) string {
	t.Helper()
	folder := t.TempDir()
	for name, content := range files {
		if err := os.WriteFile(filepath.Join(folder, name), []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	return folder
}

// filesIn returns the content of each file in a folder by its name, also of
// a hidden one. A link counts as the file that it leads to, and an entry
// that is no file has its type as the content.
func filesIn(t *testing.T, folder string) map[string]string {
	t.Helper()
	entries, err := os.ReadDir(folder)
	if err != nil {
		t.Fatal(err)
	}
	files := map[string]string{}
	for _, entry := range entries {
		path := filepath.Join(folder, entry.Name())
		info, err := os.Stat(path)
		if err != nil {
			t.Fatal(err)
		}
		if !info.Mode().IsRegular() {
			files[entry.Name()] = info.Mode().Type().String()
			continue
		}
		content, err := os.ReadFile(path) //nolint:gosec // a file in a folder of the test
		if err != nil {
			t.Fatal(err)
		}
		files[entry.Name()] = string(content)
	}
	return files
}

// checkFiles fails when a folder has other files than before, or when one of
// them changed.
func checkFiles(t *testing.T, folder string, before map[string]string) {
	t.Helper()
	after := filesIn(t, folder)
	for name, content := range after {
		if old, ok := before[name]; !ok {
			t.Errorf("the run left the new file %s", name)
		} else if content != old {
			t.Errorf("the run changed the file %s", name)
		}
	}
	for name := range before {
		if _, ok := after[name]; !ok {
			t.Errorf("the run removed the file %s", name)
		}
	}
}

// anonymize makes the copy of a dump and returns it, together with the text
// that the run printed. The run must succeed and leave no other file.
func anonymize(t *testing.T, dump string) (copied, printed string) {
	t.Helper()
	folder := newFolder(t, map[string]string{"dump.sql": dump})
	r := wanonymizer(t, folder, "dump.sql", "-o", "copy.sql")
	if r.code != 0 {
		t.Fatalf("exit code = %d, want 0\nstderr:\n%s", r.code, r.stderr)
	}
	if r.stdout != "" {
		t.Errorf("stdout = %q, want it empty", r.stdout)
	}
	files := filesIn(t, folder)
	copied, ok := files["copy.sql"]
	if !ok {
		t.Fatal("the run wrote no copy.sql")
	}
	delete(files, "copy.sql")
	if !maps.Equal(files, map[string]string{"dump.sql": dump}) {
		t.Error("the run changed the dump, or left another file")
	}
	return copied, r.stderr
}
