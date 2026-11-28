package main

import (
	"bytes"
	"path/filepath"
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/testutil"
)

// M-002.AC-04: an error "names the input" also when the output cannot
// be written; D-15: "a write error also names the output".
func TestWriteErrorNamesTheInput(t *testing.T) {
	dir := t.TempDir()
	file := writeFile(t, dir, "dump.sql", []byte(stopBase))

	t.Run("-o in a missing folder", func(t *testing.T) {
		out := filepath.Join(dir, "missing", "out.sql")
		r := runCLI(t, []string{"anonymize", file, "-o", out}, nil, testutil.SeededReader("-o"))
		if r.code != 1 {
			t.Errorf("exit code %d, want 1", r.code)
		}
		t.Logf("stderr: %q", r.stderr)
		if !hasLineWith(r.stderr, "wanonymizer: "+file, out) {
			t.Errorf("no error line names the input %s and the output %s; stderr: %q", file, out, r.stderr)
		}
	})

	t.Run("--report in a missing folder, input on stdin", func(t *testing.T) {
		rep := filepath.Join(dir, "missing", "report.json")
		r := runCLI(t, []string{"anonymize", "--report", rep}, bytes.NewReader([]byte(stopBase)), testutil.SeededReader("--report"))
		if r.code != 1 {
			t.Errorf("exit code %d, want 1", r.code)
		}
		if !hasLineWith(r.stderr, "wanonymizer: stdin: "+rep+": ", "") {
			t.Errorf("no error line names stdin and the report %s; stderr: %q", rep, r.stderr)
		}
	})

	t.Run("stdout", func(t *testing.T) {
		var stderr bytes.Buffer
		code := run([]string{"anonymize", file}, bytes.NewReader(nil), &failingWriter{room: 16}, &stderr,
			testutil.SeededReader("stdout"))
		if code != 1 {
			t.Errorf("exit code %d, want 1", code)
		}
		t.Logf("stderr: %q", stderr.Bytes())
		if !hasLineWith(stderr.Bytes(), "wanonymizer: "+file, "stdout") {
			t.Errorf("no error line names the input %s and stdout; stderr: %q", file, stderr.Bytes())
		}
	})
}
