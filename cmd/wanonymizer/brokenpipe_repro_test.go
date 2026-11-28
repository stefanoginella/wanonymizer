//go:build unix

package main

import (
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
)

// M-002.AC-04: "the output cannot be written" on the real stdout of the
// binary, when the reader of a pipe closes (a broken pipe), must give
// exit 1 and an error on stderr that names stdout.
func TestReproBrokenPipeStdoutExitsOne(t *testing.T) {
	dir := t.TempDir()
	bin := filepath.Join(dir, "wanonymizer")
	if out, err := exec.Command("go", "build", "-o", bin, ".").CombinedOutput(); err != nil {
		t.Fatalf("build: %v\n%s", err, out)
	}
	var dump strings.Builder
	dump.WriteString(stopHeader + stopUsersTable)
	for i := 1; i <= 40000; i++ {
		fmt.Fprintf(&dump, "INSERT INTO `wp_users` VALUES (%d,'rcnry_stop_login%d',"+
			"'$P$Brcnry.stop.pass','rcnry-stop-nice%d','rcnry.stop%d@mail.test',"+
			"'https://rcnry-stop.test','2019-03-04 05:06:07','1700000000:rcnry-stop-key',"+
			"0,'Rcnry Stop Display');\n", i, i, i, i)
	}
	file := writeFile(t, dir, "big.sql", []byte(dump.String()))
	t.Logf("dump size %d bytes", dump.Len())

	for _, readFirst := range []int{0, 1} {
		t.Run(fmt.Sprintf("reader takes %d byte then closes", readFirst), func(t *testing.T) {
			pr, pw, err := os.Pipe()
			if err != nil {
				t.Fatal(err)
			}
			cmd := exec.Command(bin, "anonymize", file)
			cmd.Stdout = pw
			var stderr bytes.Buffer
			cmd.Stderr = &stderr
			if readFirst == 0 {
				pr.Close()
			}
			if err := cmd.Start(); err != nil {
				t.Fatal(err)
			}
			pw.Close()
			if readFirst > 0 {
				buf := make([]byte, readFirst)
				if _, err := pr.Read(buf); err != nil {
					t.Fatal(err)
				}
				pr.Close()
			}
			_ = cmd.Wait()
			ws := cmd.ProcessState.Sys().(syscall.WaitStatus)
			if ws.Signaled() {
				t.Errorf("process killed by signal %v (shell exit %d), want exit 1", ws.Signal(), 128+int(ws.Signal()))
			}
			if code := cmd.ProcessState.ExitCode(); code != 1 {
				t.Errorf("exit code %d, want 1", code)
			}
			if !hasLineWith(stderr.Bytes(), "wanonymizer: ", "stdout") {
				t.Errorf("stderr has no error line that names stdout; stderr (%d bytes):\n%q", stderr.Len(), stderr.String())
			}
		})
	}

	// D-28: a committed run whose stderr is a closed pipe ignores the
	// failed write of the text report: exit 0 and the -o file saved.
	t.Run("stderr closed after a committed run", func(t *testing.T) {
		pr, pw, err := os.Pipe()
		if err != nil {
			t.Fatal(err)
		}
		pr.Close()
		out := filepath.Join(t.TempDir(), "out.sql")
		cmd := exec.Command(bin, "anonymize", file, "-o", out)
		cmd.Stderr = pw
		if err := cmd.Run(); err != nil {
			if ws, ok := cmd.ProcessState.Sys().(syscall.WaitStatus); ok && ws.Signaled() {
				t.Fatalf("process killed by signal %v, want exit 0", ws.Signal())
			}
			t.Fatalf("run: %v, want exit 0", err)
		}
		pw.Close()
		if fi, err := os.Stat(out); err != nil || fi.Size() == 0 {
			t.Errorf("the -o file is missing or empty (err %v)", err)
		}
	})
}
