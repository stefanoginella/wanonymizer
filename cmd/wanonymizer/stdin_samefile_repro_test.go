package main

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/testutil"
)

// Reproduction: when the input is a file on stdin (`< in.sql`), an -o or
// --report path that names that same file must be refused (D-02, AC-05,
// constitution "Read-only"), and the input file must stay as it is.
func TestStdinFileNamedByOutputIsRefused(t *testing.T) {
	dump := readTestdata(t, "mysqldump-8.4.sql")
	cases := []struct {
		name string
		args func(in string) []string
	}{
		{"--report names the stdin file", func(in string) []string { return []string{"anonymize", "--report", in} }},
		{"-o names the stdin file, with -", func(in string) []string { return []string{"anonymize", "-", "-o", in} }},
		{"-o names the stdin file, no FILE", func(in string) []string { return []string{"anonymize", "-o", in} }},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			dir := t.TempDir()
			in := writeFile(t, dir, "in.sql", dump)
			f, err := os.Open(filepath.Clean(in))
			if err != nil {
				t.Fatal(err)
			}
			defer func() { _ = f.Close() }()
			var stdout, stderr bytes.Buffer
			code := run(c.args(in), f, &stdout, &stderr, testutil.SeededReader(c.name))
			got := readFile(t, in)
			if code != exitUsage {
				t.Errorf("exit code %d, want %d (refused); stderr:\n%.300s", code, exitUsage, stderr.String())
			}
			if !bytes.Equal(got, dump) {
				t.Errorf("the input file on stdin was replaced: %d bytes before, %d after; it now starts with %q", len(dump), len(got), firstN(got, 60))
			}
		})
	}
}

func firstN(b []byte, n int) []byte {
	if len(b) < n {
		return b
	}
	return b[:n]
}
