//go:build unix

package main

import (
	"bytes"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/stefanoginella/wanonymizer/internal/testutil"
)

// F-08, D-28: SIGINT, SIGTERM, or SIGHUP during a run, here while the
// run waits in a read of a pipe that stays open, runs the failure path:
// exit 1 with an error, no temporary file of -o or --report left, and
// on stdout the failure line after the last whole token, with no value
// of the held users row.
func TestASignalRunsTheFailurePath(t *testing.T) {
	bin := buildBinary(t)
	// The run blocks inside a users row, whose values it holds.
	head := stopHeader + stopUsersTable + "INSERT INTO `wp_users` VALUES (7901,'rcnry_sig_login','$P$Brcnry.sig.pass',"

	for _, sig := range []syscall.Signal{syscall.SIGTERM, syscall.SIGINT, syscall.SIGHUP} {
		for _, toFile := range []bool{true, false} {
			name := sig.String() + " with -o"
			if !toFile {
				name = sig.String() + " on stdout"
			}
			t.Run(name, func(t *testing.T) {
				dir := t.TempDir()
				args := []string{"anonymize", "--report", filepath.Join(dir, "report.json")}
				if toFile {
					args = append(args, "-o", filepath.Join(dir, "out.sql"))
				}
				inR, inW, err := os.Pipe()
				if err != nil {
					t.Fatal(err)
				}
				defer func() { _ = inW.Close() }()
				cmd := binCommand(bin, args...)
				cmd.Stdin = inR
				var stdout, stderr bytes.Buffer
				cmd.Stdout, cmd.Stderr = &stdout, &stderr
				if err := cmd.Start(); err != nil {
					t.Fatal(err)
				}
				_ = inR.Close()
				writeUntilStreamed(t, inW, head)
				waitForTempFiles(t, dir, map[bool]int{true: 2, false: 1}[toFile])
				time.Sleep(50 * time.Millisecond) // the run reads the rest of the pipe and waits for more

				if err := cmd.Process.Signal(sig); err != nil {
					t.Fatal(err)
				}
				done := make(chan error, 1)
				go func() { done <- cmd.Wait() }()
				select {
				case err := <-done:
					t.Logf("wait: %v", err) // exit 1 is an error; the checks below read ProcessState
				case <-time.After(10 * time.Second):
					_ = cmd.Process.Kill()
					t.Fatalf("the run did not end after %v", sig)
				}

				ws, _ := cmd.ProcessState.Sys().(syscall.WaitStatus)
				if ws.Signaled() {
					t.Errorf("process killed by %v, want exit 1", ws.Signal())
				}
				if code := cmd.ProcessState.ExitCode(); code != 1 {
					t.Errorf("exit code %d, want 1; stderr:\n%s", code, stderr.Bytes())
				}
				if !hasLinePrefix(stderr.Bytes(), "wanonymizer: stdin: ") {
					t.Errorf("stderr has no error line that names stdin; stderr:\n%s", stderr.Bytes())
				}
				assertNoCanary(t, "stderr", stderr.Bytes(), ruledCanary)
				assertEmptyDir(t, dir)
				if toFile {
					return
				}
				assertNoCanary(t, "stdout", stdout.Bytes(), ruledCanary)
				end := regexp.MustCompile(`\n-- [^\n]*\n` + regexp.QuoteMeta(failureLine+";") + `\n$`)
				if !end.Match(stdout.Bytes()) {
					t.Errorf("stdout does not end in the failure line; its end:\n%q", stdout.Bytes()[max(0, stdout.Len()-200):])
				}
				if open := testutil.OpenAtEnd(stdout.Bytes()); open != "" {
					t.Errorf("stdout ends inside %s", open)
				}
				// Before the failure lines: whole tokens of the input only.
				kept, _, _ := strings.Cut(stdout.String(), "-- wanonymizer: ")
				if !strings.HasPrefix(head, strings.TrimSuffix(kept, "\n")) {
					t.Errorf("stdout before the failure lines is not a prefix of the input:\n%.300s", kept)
				}
			})
		}
	}
}

// heldPadding is the length of the open value after head: more than a
// pipe holds (64 KiB on macOS and by default on Linux, at most 1 MiB)
// plus the 64 KiB that the run peeks at before it loads its packs.
const heldPadding = 4 << 20

// writeUntilStreamed writes head and then an open value of heldPadding
// bytes, and returns once the pipe took them all: the run then streams
// the row of head, past the packs that it loads before it reads on (a
// sleep alone let a signal on a slow runner come while it loaded them,
// before any token was written).
func writeUntilStreamed(t *testing.T, w *os.File, head string) {
	t.Helper()
	done := make(chan error, 1)
	go func() {
		_, err := w.WriteString(head + "'" + strings.Repeat("x", heldPadding))
		done <- err
	}()
	select {
	case err := <-done:
		if err != nil {
			t.Fatal(err)
		}
	case <-time.After(10 * time.Second):
		t.Fatal("the run did not read its input within 10s")
	}
}

// waitForTempFiles waits until dir holds n temporary files of outputs.
func waitForTempFiles(t *testing.T, dir string, n int) {
	t.Helper()
	deadline := time.Now().Add(10 * time.Second)
	for {
		tmp, err := filepath.Glob(filepath.Join(dir, ".*.tmp"))
		if err != nil {
			t.Fatal(err)
		}
		if len(tmp) == n {
			return
		}
		if time.Now().After(deadline) {
			t.Fatalf("the run made %d temporary files, want %d", len(tmp), n)
		}
		time.Sleep(5 * time.Millisecond)
	}
}
