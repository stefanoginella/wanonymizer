package main

import (
	"path/filepath"
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/testutil"
)

// F-52, D-39: -o and --report paths that do not exist yet and differ
// only in case are refused (exit 2) on every OS: on a case-insensitive
// disk they name one file, and the report would replace the dump.
func TestOutputAndReportThatDifferInCaseAreRefused(t *testing.T) {
	dir := t.TempDir()
	in := writeFile(t, dir, "in.sql", readTestdata(t, "mysqldump-8.4.sql"))
	r := runCLI(t, []string{"anonymize", in, "-o", filepath.Join(dir, "O.sql"), "--report", filepath.Join(dir, "o.SQL")},
		nil, testutil.SeededReader("x"))
	if r.code != exitUsage {
		t.Errorf("exit code %d, want %d; stderr:\n%s", r.code, exitUsage, r.stderr)
	}
	for _, name := range []string{"O.sql", "o.SQL"} {
		if _, ok := readIfExists(t, filepath.Join(dir, name)); ok {
			t.Errorf("the run left %s", name)
		}
	}
}
