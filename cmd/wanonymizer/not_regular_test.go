package main

import (
	"bytes"
	"path/filepath"
	"testing"
	"time"

	"github.com/stefanoginella/wanonymizer/internal/testutil"
)

// notRegularLimit is how long a run on an input that is not a regular
// file may take: it refuses the input before it opens it, so a run
// blocked on a FIFO or a pipe fails the test instead of hanging it.
const notRegularLimit = 10 * time.Second

// notRegularLine is the error of a FILE that is not a regular file
// (M-011 D-03), with the input as given.
func notRegularLine(input string) string {
	return "wanonymizer: " + input + ": cannot open the input: not a regular file; save the dump to a file first\n"
}

// runWithin runs the command line args as runCLI does, with an empty
// stdin, and fails the test when the run does not end within
// notRegularLimit.
func runWithin(t *testing.T, args []string) result {
	t.Helper()
	done := make(chan result, 1)
	go func() {
		var stdout, stderr bytes.Buffer
		code := run(args, bytes.NewReader(nil), &stdout, &stderr, testutil.SeededReader("m011 not regular"))
		done <- result{code: code, stdout: stdout.Bytes(), stderr: stderr.Bytes()}
	}()
	select {
	case r := <-done:
		return r
	case <-time.After(notRegularLimit):
		t.Fatalf("%s: the run did not end within %v: it waits on its input", describe(args), notRegularLimit)
		return result{}
	}
}

// checkNotRegular runs anonymize on input, a path that is not a regular
// file, twice: to stdout with --report, and with -o and --report. Each
// run must exit 1 within notRegularLimit with the D-03 line on stderr
// and nothing else, and leave no -o or --report file; the run to stdout
// must end its output in the failure line of M-002.AC-04.
func checkNotRegular(t *testing.T, input string) {
	t.Helper()
	dir := t.TempDir()
	report := filepath.Join(dir, "report.json")
	refused := func(args []string) result {
		t.Helper()
		r := runWithin(t, args)
		if r.code != exitFail {
			t.Errorf("%s: exit code %d, want 1; stderr:\n%s", describe(args), r.code, r.stderr)
		}
		if got, want := string(r.stderr), notRegularLine(input); got != want {
			t.Errorf("%s: stderr %q, want %q", describe(args), got, want)
		}
		assertEmptyDir(t, dir)
		return r
	}
	checkFailedRun(t, refused([]string{"anonymize", "--report", report, input}), ";")
	refused([]string{"anonymize", "-o", filepath.Join(dir, "out.sql"), "--report", report, input})
}

// M-011.AC-02 (I-002 D-01, M-011 D-03; risk: never silent), on every
// system: a directory as FILE is refused as not a regular file.
func TestAnonymizeRefusesADirectory(t *testing.T) {
	checkNotRegular(t, t.TempDir())
}
