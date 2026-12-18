package main

import (
	"bytes"
	"io"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/testutil"
)

// noFileLine is the usage error of a run with no FILE, or - as its FILE
// (M-011 D-03).
const noFileLine = "wanonymizer: anonymize needs a dump FILE; it does not read stdin"

// countingReader is a stdin that counts the bytes read from it.
type countingReader struct {
	r io.Reader
	n int
}

func (c *countingReader) Read(p []byte) (int, error) {
	n, err := c.r.Read(p)
	c.n += n
	return n, err
}

// M-011.AC-01 (I-002 D-01, M-011 D-03; risk: partial output presented as
// complete, constitution: never silent): anonymize with no FILE, or with
// - as its FILE, exits 2, prints the D-03 line and then the usage of
// anonymize --help to stderr, writes nothing to stdout, reads no byte of
// stdin, and leaves no -o or --report file: with an empty stdin, with a
// dump waiting on stdin, and with -o, --report, and --strict before or
// after it.
func TestAnonymizeWithNoFileOrADashRefusesStdin(t *testing.T) {
	help := runCLI(t, []string{"anonymize", "--help"}, nil, testutil.SeededReader("m011 help"))
	mustExit(t, help, 0)
	dump := readTestdata(t, "mysqldump-8.4.sql")
	for _, c := range []struct {
		name  string
		args  func(out, report string) []string
		stdin []byte
	}{
		{"no FILE", func(_, _ string) []string { return []string{"anonymize"} }, nil},
		{"no FILE, a dump waiting on stdin", func(_, _ string) []string { return []string{"anonymize"} }, dump},
		{"-", func(_, _ string) []string { return []string{"anonymize", "-"} }, nil},
		{"-, a dump waiting on stdin", func(_, _ string) []string { return []string{"anonymize", "-"} }, dump},
		{"no FILE, -o, --report, and --strict", func(out, report string) []string {
			return []string{"anonymize", "-o", out, "--report", report, "--strict"}
		}, dump},
		{"-o, --report, and --strict before -", func(out, report string) []string {
			return []string{"anonymize", "-o", out, "--report", report, "--strict", "-"}
		}, dump},
		{"-o, --report, and --strict after -", func(out, report string) []string {
			return []string{"anonymize", "-", "-o", out, "--report", report, "--strict"}
		}, dump},
		{"-, --report, and --strict, the dump to stdout", func(_, report string) []string {
			return []string{"anonymize", "--strict", "-", "--report", report}
		}, dump},
	} {
		t.Run(c.name, func(t *testing.T) {
			dir := t.TempDir()
			args := c.args(filepath.Join(dir, "out.sql"), filepath.Join(dir, "report.json"))
			stdin := &countingReader{r: bytes.NewReader(c.stdin)}
			var stdout, stderr bytes.Buffer
			code := run(args, stdin, &stdout, &stderr, testutil.SeededReader("m011 no file"))
			if code != exitUsage {
				t.Errorf("%s: exit code %d, want 2; stderr:\n%s", describe(args), code, stderr.Bytes())
			}
			line, usage, _ := strings.Cut(stderr.String(), "\n")
			if line != noFileLine {
				t.Errorf("%s: stderr starts with %q, want %q", describe(args), line, noFileLine)
			}
			if got := strings.TrimLeft(usage, "\n"); got != string(help.stdout) {
				t.Errorf("%s: after its first line, stderr is not the usage of anonymize --help:\n%s", describe(args), usage)
			}
			if stdout.Len() != 0 {
				t.Errorf("%s: %d bytes on stdout, want none", describe(args), stdout.Len())
			}
			if stdin.n != 0 {
				t.Errorf("%s: the run read %d bytes of stdin, want none", describe(args), stdin.n)
			}
			assertEmptyDir(t, dir)
		})
	}
}
