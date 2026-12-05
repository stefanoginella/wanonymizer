//go:build unix

package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
	"time"
)

// Finding: a signal while a stdout write is blocked on a full pipe does
// not end the run (D-28).
func TestReproSignalWhileStdoutWriteBlocked(t *testing.T) {
	bin := buildBinary(t)
	dir := t.TempDir()
	var b strings.Builder
	b.WriteString(stopHeader + stopUsersTable)
	for i := 1; i <= 20000; i++ {
		fmt.Fprintf(&b, "INSERT INTO `wp_users` VALUES (%d,'login%d','$P$Bpass%d','nice%d','u%d@example.com','','2020-01-01 00:00:00','',0,'Name %d');\n", i, i, i, i, i, i)
	}
	in := filepath.Join(dir, "in.sql")
	if err := os.WriteFile(in, []byte(b.String()), 0o600); err != nil {
		t.Fatal(err)
	}
	outDir := filepath.Join(dir, "o")
	if err := os.Mkdir(outDir, 0o700); err != nil {
		t.Fatal(err)
	}
	pr, pw, err := os.Pipe() // pr is never read until the end
	if err != nil {
		t.Fatal(err)
	}
	cmd := binCommand(bin, "anonymize", in, "--report", filepath.Join(outDir, "r.json"))
	cmd.Stdout = pw
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	_ = pw.Close()
	waitForTempFiles(t, outDir, 1)
	time.Sleep(1 * time.Second) // the run fills the pipe and blocks in a write
	if err := cmd.Process.Signal(syscall.SIGTERM); err != nil {
		t.Fatal(err)
	}
	done := make(chan error, 1)
	go func() { done <- cmd.Wait() }()
	select {
	case err := <-done:
		t.Logf("exited after SIGTERM: %v", err)
		if code := cmd.ProcessState.ExitCode(); code != 1 {
			t.Errorf("exit code %d, want 1", code)
		}
		assertEmptyDir(t, outDir) // D-39: no temporary file left
	case <-time.After(3 * time.Second):
		tmp, _ := filepath.Glob(filepath.Join(outDir, ".*.tmp"))
		t.Errorf("process still alive 3s after SIGTERM while stdout is full; temp files: %v", tmp)
		_ = pr.Close() // unblock: the write gets EPIPE
		select {
		case err := <-done:
			t.Logf("exited only after the pipe reader closed: %v", err)
		case <-time.After(10 * time.Second):
			_ = cmd.Process.Kill()
			t.Fatal("still alive after the reader closed")
		}
	}
	_ = pr.Close()
}
