//go:build unix

package main

import (
	"bytes"
	"fmt"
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
// run reads a FILE of users rows, runs the failure path: exit 1 with an
// error that names the input, no temporary file of -o or --report left,
// and on stdout the failure line after the last whole token, with no
// value of a users row. With -o the signal comes in the first pass of
// signalRows rows; on stdout, of stdoutRows rows, it comes once the run,
// past its first pass, has written a users row, and the test reads no
// more of stdout until then, so the run waits in a write with a users
// row held and cannot end first.
func TestASignalRunsTheFailurePath(t *testing.T) {
	bin := buildBinary(t)
	var b strings.Builder
	b.WriteString(stopHeader + stopUsersTable)
	var small string
	for i := 1; i <= signalRows; i++ {
		b.WriteString(signalRow(i))
		if i == stdoutRows {
			small = b.String()
		}
	}
	dumps := t.TempDir()
	file := writeFile(t, dumps, "dump.sql", []byte(b.String()))
	smallFile := writeFile(t, dumps, "small.sql", []byte(small))

	for _, sig := range []syscall.Signal{syscall.SIGTERM, syscall.SIGINT, syscall.SIGHUP} {
		for _, toFile := range []bool{true, false} {
			name := sig.String() + " with -o"
			if !toFile {
				name = sig.String() + " on stdout"
			}
			t.Run(name, func(t *testing.T) {
				dir := t.TempDir()
				args := []string{"anonymize", "--report", filepath.Join(dir, "report.json")}
				file := file
				if toFile {
					args = append(args, "-o", filepath.Join(dir, "out.sql"))
				} else {
					file = smallFile
				}
				cmd := binCommand(bin, append(args, file)...)
				var stdout, stderr bytes.Buffer
				cmd.Stdout, cmd.Stderr = &stdout, &stderr
				var pw *os.File
				wrote, resume, drained := make(chan struct{}), make(chan struct{}), make(chan struct{})
				if !toFile {
					var pr *os.File
					var err error
					if pr, pw, err = os.Pipe(); err != nil {
						t.Fatal(err)
					}
					cmd.Stdout = pw
					go readUntilUsersRow(pr, &stdout, wrote, resume, drained)
				}
				if err := cmd.Start(); err != nil {
					t.Fatal(err)
				}
				if !toFile {
					_ = pw.Close()
				}
				waitForTempFiles(t, dir, map[bool]int{true: 2, false: 1}[toFile])
				if !toFile {
					select {
					case <-wrote:
					case <-time.After(10 * time.Second):
						_ = cmd.Process.Kill()
						t.Fatal("the run wrote no users row to stdout within 10s")
					}
				}

				if err := cmd.Process.Signal(sig); err != nil {
					t.Fatal(err)
				}
				close(resume)
				done := make(chan error, 1)
				go func() { done <- cmd.Wait() }()
				select {
				case err := <-done:
					t.Logf("wait: %v", err) // exit 1 is an error; the checks below read ProcessState
				case <-time.After(10 * time.Second):
					_ = cmd.Process.Kill()
					t.Fatalf("the run did not end after %v", sig)
				}
				if !toFile {
					<-drained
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
				end := regexp.MustCompile(`\n-- [^\n]*\n` + regexp.QuoteMeta(failureLine+";") + `\n$`)
				if !end.Match(stdout.Bytes()) {
					t.Errorf("stdout does not end in the failure line; its end:\n%q", stdout.Bytes()[max(0, stdout.Len()-200):])
				}
				if open := testutil.OpenAtEnd(stdout.Bytes()); open != "" {
					t.Errorf("stdout ends inside %s", open)
				}
				// Before the failure lines: whole tokens of the input, its
				// first users row at least, each quoted value in its place
				// (a replaced one differs from the input's).
				kept, _, _ := strings.Cut(stdout.String(), "-- wanonymizer: ")
				got := reQuotedValue.ReplaceAllString(strings.TrimSuffix(kept, "\n"), "''")
				want := reQuotedValue.ReplaceAllString(small, "''")
				first := reQuotedValue.ReplaceAllString(stopHeader+stopUsersTable+signalRow(1), "''")
				if !strings.HasPrefix(want, got) || len(got) < len(first) {
					t.Errorf("stdout before the failure lines is not a prefix of the input with its first users row, "+
						"quoted values aside:\n%.300s", got)
				}
			})
		}
	}
}

// signalRows is the number of users rows of the FILE of
// TestASignalRunsTheFailurePath: enough that the run takes seconds, so
// that the signal comes while it reads.
const signalRows = 200000

// stdoutRows is the number of users rows of the FILE of the runs on
// stdout of TestASignalRunsTheFailurePath: an output many times what
// the run's 64 KiB write buffer, a pipe, and the test's one read hold,
// so that the run waits in a write.
const stdoutRows = 5000

// signalRow is users row i of the FILE of TestASignalRunsTheFailurePath.
func signalRow(i int) string {
	return fmt.Sprintf("INSERT INTO `wp_users` VALUES (%d,'rcnry_sig_login%d','$P$Brcnry.sig.pass','rcnry-sig-nice%d',"+
		"'rcnry.sig%d@mail.test','https://rcnry-sig.test','2019-03-04 05:06:07','1700000000:rcnry-sig-key',0,'Rcnry Sig %d');\n",
		i, i, i, i, i)
}

// reQuotedValue is a single-quoted SQL string, with its backslash
// escapes.
var reQuotedValue = regexp.MustCompile(`'(?:[^'\\]|\\.)*'`)

// readUntilUsersRow reads r into buf. Once buf holds a users INSERT, it
// closes wrote and reads no more until resume is closed; it closes
// drained at the end of r.
func readUntilUsersRow(r *os.File, buf *bytes.Buffer, wrote, resume, drained chan struct{}) {
	defer close(drained)
	defer func() { _ = r.Close() }()
	row := []byte("\nINSERT INTO `wp_users` VALUES (")
	p := make([]byte, 64<<10)
	for {
		n, err := r.Read(p)
		buf.Write(p[:n])
		if wrote != nil && bytes.Contains(buf.Bytes(), row) {
			close(wrote)
			wrote = nil
			<-resume
		}
		if err != nil {
			return
		}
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
