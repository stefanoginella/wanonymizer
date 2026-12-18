//go:build unix

package main

import (
	"bytes"
	"fmt"
	"path/filepath"
	"regexp"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/stefanoginella/wanonymizer/internal/testutil"
)

// F-08, D-28: SIGINT, SIGTERM, or SIGHUP during a run, here while the
// run reads a FILE of signalRows users rows, runs the failure path: exit
// 1 with an error that names the input, no temporary file of -o or
// --report left, and on stdout the failure line after the last whole
// token, with no value of a users row.
func TestASignalRunsTheFailurePath(t *testing.T) {
	bin := buildBinary(t)
	var b strings.Builder
	b.WriteString(stopHeader + stopUsersTable)
	for i := 1; i <= signalRows; i++ {
		fmt.Fprintf(&b, "INSERT INTO `wp_users` VALUES (%d,'rcnry_sig_login%d','$P$Brcnry.sig.pass','rcnry-sig-nice%d',"+
			"'rcnry.sig%d@mail.test','https://rcnry-sig.test','2019-03-04 05:06:07','1700000000:rcnry-sig-key',0,'Rcnry Sig %d');\n",
			i, i, i, i, i)
	}
	file := writeFile(t, t.TempDir(), "dump.sql", []byte(b.String()))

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
				cmd := binCommand(bin, append(args, file)...)
				var stdout, stderr bytes.Buffer
				cmd.Stdout, cmd.Stderr = &stdout, &stderr
				if err := cmd.Start(); err != nil {
					t.Fatal(err)
				}
				waitForTempFiles(t, dir, map[bool]int{true: 2, false: 1}[toFile])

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
				if !hasLinePrefix(stderr.Bytes(), "wanonymizer: "+file+": ") {
					t.Errorf("stderr has no error line that names the input %s; stderr:\n%s", file, stderr.Bytes())
				}
				assertNoCanary(t, "stderr", stderr.Bytes(), ruledCanary)
				assertEmptyDir(t, dir)
				if toFile {
					return
				}
				assertNoCanary(t, "stdout", stdout.Bytes(), ruledCanary)
				end := regexp.MustCompile(`(?:^|\n)-- [^\n]*\n` + regexp.QuoteMeta(failureLine+";") + `\n$`)
				if !end.Match(stdout.Bytes()) {
					t.Errorf("stdout does not end in the failure line; its end:\n%q", stdout.Bytes()[max(0, stdout.Len()-200):])
				}
				if open := testutil.OpenAtEnd(stdout.Bytes()); open != "" {
					t.Errorf("stdout ends inside %s", open)
				}
			})
		}
	}
}

// signalRows is the number of users rows of the FILE of
// TestASignalRunsTheFailurePath: enough that the run takes seconds, so
// that the signal comes while it reads.
const signalRows = 200000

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
