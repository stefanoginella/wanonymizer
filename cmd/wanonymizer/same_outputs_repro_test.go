package main

import (
	"bytes"
	"path/filepath"
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/testutil"
)

// F-10, D-27: -o and --report naming the same file must be refused
// (exit 2), not let the JSON report replace the dump: by file identity
// when the file exists, else by the cleaned absolute path.
func TestSameOutputAndReportRepro(t *testing.T) {
	sep := string(filepath.Separator)
	for _, c := range []struct {
		name   string
		exists bool
		other  func(dir string) string // the --report path
	}{
		{"the same path", false, func(dir string) string { return filepath.Join(dir, "o.sql") }},
		{"another spelling", false, func(dir string) string { return dir + sep + "." + sep + "o.sql" }},
		{"another spelling of an existing file", true, func(dir string) string { return dir + sep + "." + sep + "o.sql" }},
	} {
		t.Run(c.name, func(t *testing.T) {
			dir := t.TempDir()
			in := writeFile(t, dir, "in.sql", readTestdata(t, "mysqldump-8.4.sql"))
			out := filepath.Join(dir, "o.sql")
			if c.exists {
				writeFile(t, dir, "o.sql", []byte("old"))
			}
			r := runCLI(t, []string{"anonymize", in, "-o", out, "--report", c.other(dir)}, nil, testutil.SeededReader("x"))
			got, _ := readIfExists(t, out)
			t.Logf("exit %d; o.sql begins %q", r.code, got[:min(20, len(got))])
			if r.code != exitUsage {
				t.Errorf("exit code %d, want %d", r.code, exitUsage)
			}
			if bytes.HasPrefix(got, []byte("{")) {
				t.Errorf("o.sql holds the JSON report, not the dump")
			}
		})
	}
}
