package main

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/testutil"
)

// M-002.AC-04 (repro): when the --report file cannot be saved, the run
// exits 1, so it must leave no -o file and, on stdout, end with the
// failure line. The trigger: --report names an existing, non-empty
// directory, so the rename of the report's temporary file fails, after
// the dump is committed.
func TestReproReportCommitFailureLeavesNoOutput(t *testing.T) {
	dir := t.TempDir()
	file := writeFile(t, dir, "dump.sql", []byte(stopBase))

	reportDir := func(t *testing.T, outDir string) string {
		t.Helper()
		rep := filepath.Join(outDir, "rep")
		if err := os.Mkdir(rep, 0o700); err != nil {
			t.Fatal(err)
		}
		writeFile(t, rep, "keep", []byte("x"))
		return rep
	}

	t.Run("-o", func(t *testing.T) {
		outDir := t.TempDir()
		rep := reportDir(t, outDir)
		out := filepath.Join(outDir, "out.sql")

		r := runCLI(t, []string{"anonymize", file, "-o", out, "--report", rep}, nil, testutil.SeededReader("repro -o"))
		t.Logf("exit %d; stderr:\n%s", r.code, r.stderr)
		if r.code != 1 {
			t.Fatalf("exit code %d, want 1", r.code)
		}
		if _, err := os.Stat(out); err == nil {
			t.Errorf("a failed run (exit 1) left the -o file %s (%d bytes)", out, len(readFile(t, out)))
		}
	})

	t.Run("stdout", func(t *testing.T) {
		outDir := t.TempDir()
		rep := reportDir(t, outDir)

		r := runCLI(t, []string{"anonymize", file, "--report", rep}, nil, testutil.SeededReader("repro stdout"))
		t.Logf("exit %d; stderr:\n%s", r.code, r.stderr)
		t.Logf("stdout end: %q", r.stdout[max(0, len(r.stdout)-120):])
		checkFailedRun(t, r, ";")
	})

	// D-29: the dump commit fails after the report is saved (-o names an
	// existing, non-empty directory): the saved report is removed.
	t.Run("dump commit fails after the report", func(t *testing.T) {
		outDir := t.TempDir()
		out := reportDir(t, outDir)
		rep := filepath.Join(outDir, "report.json")

		r := runCLI(t, []string{"anonymize", file, "-o", out, "--report", rep}, nil, testutil.SeededReader("repro dump"))
		t.Logf("exit %d; stderr:\n%s", r.code, r.stderr)
		if r.code != 1 {
			t.Fatalf("exit code %d, want 1", r.code)
		}
		if _, err := os.Stat(rep); err == nil {
			t.Errorf("a failed run (exit 1) left the --report file %s", rep)
		}
		entries, err := os.ReadDir(outDir)
		if err != nil {
			t.Fatal(err)
		}
		for _, e := range entries {
			if e.Name() != "rep" {
				t.Errorf("a failed run left %s", e.Name())
			}
		}
	})
}
