package main

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/testutil"
)

// The usage is copy and is not tested word for word: the root usage
// names the verb, the anonymize usage names its flags.
var (
	rootUsage      = []*regexp.Regexp{regexp.MustCompile(`\banonymize\b`)}
	anonymizeUsage = []*regexp.Regexp{
		regexp.MustCompile(`\banonymize\b`),
		regexp.MustCompile(`(^|[^-\w])-o\b`),
		regexp.MustCompile(`--style\b`),
		regexp.MustCompile(`--prefix\b`),
		regexp.MustCompile(`--report\b`),
	}
)

func assertUsage(t *testing.T, what string, b []byte, usage []*regexp.Regexp) {
	t.Helper()
	for _, re := range usage {
		if !re.Match(b) {
			t.Errorf("%s does not hold the usage (no %s):\n%s", what, re, b)
		}
	}
}

// M-002.AC-05: each usage error exits 2 with the usage on stderr and
// nothing on stdout; when -o or --report names the input, the input
// stays as it is and no output is written.
func TestUsageErrorsExit2WithTheUsageOnStderr(t *testing.T) {
	dir := t.TempDir()
	dump := readTestdata(t, "mysqldump-8.4.sql")
	in := writeFile(t, dir, "d.sql", dump)
	other := writeFile(t, dir, "e.sql", dump)
	out := filepath.Join(dir, "out.sql")
	sep := string(filepath.Separator)
	sameIn := dir + sep + "." + sep + "d.sql" // the input, spelled another way

	cases := []struct {
		name  string
		args  []string
		usage []*regexp.Regexp
	}{
		{"no verb", []string{}, rootUsage},
		{"unknown verb", []string{"scrub", in}, rootUsage},
		{"unknown root flag", []string{"--frobnicate"}, rootUsage},
		{"unknown flag", []string{"anonymize", "--frobnicate", in}, anonymizeUsage},
		{"unknown flag after the file", []string{"anonymize", in, "--frobnicate"}, anonymizeUsage},
		{"-o without its value", []string{"anonymize", in, "-o"}, anonymizeUsage},
		{"--style without its value", []string{"anonymize", in, "--style"}, anonymizeUsage},
		{"--prefix without its value", []string{"anonymize", in, "--prefix"}, anonymizeUsage},
		{"--report without its value", []string{"anonymize", in, "--report"}, anonymizeUsage},
		{"unknown style", []string{"anonymize", "--style", "fancy", in}, anonymizeUsage},
		{"style in another case", []string{"anonymize", "--style", "Synthetic", in}, anonymizeUsage},
		{"second FILE", []string{"anonymize", in, other}, anonymizeUsage},
		{"second FILE after a flag", []string{"anonymize", in, "-o", out, other}, anonymizeUsage},
		{"second FILE after -", []string{"anonymize", "-", other}, anonymizeUsage},
		{"-o names the input", []string{"anonymize", in, "-o", in}, anonymizeUsage},
		{"-o names the input by another path", []string{"anonymize", in, "-o", sameIn}, anonymizeUsage},
		{"--report names the input", []string{"anonymize", "--report", in, in}, anonymizeUsage},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			r := runCLI(t, c.args, bytes.NewReader(dump), testutil.SeededReader(c.name))
			if r.code != 2 {
				t.Errorf("%s: exit code %d, want 2; stderr:\n%s", describe(c.args), r.code, r.stderr)
			}
			if len(r.stdout) != 0 {
				t.Errorf("%s: %d bytes on stdout, want none:\n%s", describe(c.args), len(r.stdout), r.stdout)
			}
			assertUsage(t, "stderr", r.stderr, c.usage)
			if got := readFile(t, in); !bytes.Equal(got, dump) {
				t.Errorf("%s changed the input file", describe(c.args))
			}
			if _, err := os.Stat(out); !errors.Is(err, os.ErrNotExist) {
				t.Errorf("%s wrote %s (err %v)", describe(c.args), out, err)
				_ = os.Remove(out)
			}
		})
	}
}

// M-002.AC-05: both --help forms print the usage to stdout and exit 0.
func TestHelpPrintsTheUsageToStdout(t *testing.T) {
	for _, c := range []struct {
		args  []string
		usage []*regexp.Regexp
	}{
		{[]string{"--help"}, rootUsage},
		{[]string{"-h"}, rootUsage},
		{[]string{"anonymize", "--help"}, anonymizeUsage},
		{[]string{"anonymize", "-h"}, anonymizeUsage},
	} {
		t.Run(strings.Join(c.args, " "), func(t *testing.T) {
			r := runCLI(t, c.args, nil, testutil.SeededReader("help"))
			if r.code != 0 {
				t.Errorf("exit code %d, want 0; stderr:\n%s", r.code, r.stderr)
			}
			assertUsage(t, "stdout", r.stdout, c.usage)
			if len(r.stderr) != 0 {
				t.Errorf("stderr holds %q, want nothing", r.stderr)
			}
		})
	}
}

// M-002.AC-05, M-001.AC-05: --version prints wanonymizer <version>, the
// version the build recorded, and exits 0.
func TestVersionPrintsTheBuildVersion(t *testing.T) {
	for _, v := range []string{"", "9.8.7-test"} {
		t.Run("version="+v, func(t *testing.T) {
			saved := version
			version = v
			t.Cleanup(func() { version = saved })
			want := "wanonymizer " + buildVersion() + "\n"
			if v != "" {
				want = "wanonymizer 9.8.7-test\n"
			}
			r := runCLI(t, []string{"--version"}, nil, nil)
			if r.code != 0 {
				t.Errorf("exit code %d, want 0; stderr:\n%s", r.code, r.stderr)
			}
			if string(r.stdout) != want {
				t.Errorf("stdout = %q, want %q", r.stdout, want)
			}
			if len(r.stderr) != 0 {
				t.Errorf("stderr holds %q, want nothing", r.stderr)
			}
		})
	}
}

// M-002.AC-05: flags parse before and after the file: each order gives
// the same run (D-01, D-08).
func TestAnonymizeFlagsParseBeforeAndAfterTheFile(t *testing.T) {
	dir := t.TempDir()
	in := writeFile(t, dir, "d.sql", readTestdata(t, "mysqldump-8.4.sql"))
	orders := [][]string{
		{"anonymize", "-o", "OUT", "--style", "synthetic", "--prefix", "wp_", "--report", "REPORT", in},
		{"anonymize", in, "-o", "OUT", "--style", "synthetic", "--prefix", "wp_", "--report", "REPORT"},
		{"anonymize", "--style", "synthetic", in, "--prefix", "wp_", "-o", "OUT", "--report", "REPORT"},
	}
	type outcome struct {
		code           int
		stdout         []byte
		output, report []byte
		hasOutput      bool
		hasReport      bool
	}
	var outcomes []outcome
	for i, order := range orders {
		out := filepath.Join(dir, "out"+string(rune('a'+i))+".sql")
		report := filepath.Join(dir, "report"+string(rune('a'+i))+".json")
		args := make([]string, len(order))
		for j, a := range order {
			args[j] = strings.NewReplacer("OUT", out, "REPORT", report).Replace(a)
		}
		r := runCLI(t, args, nil, testutil.SeededReader("flag order"))
		if r.code == 2 {
			t.Fatalf("%s: exit code 2, a usage error; stderr:\n%s", describe(args), r.stderr)
		}
		o := outcome{code: r.code, stdout: r.stdout}
		o.output, o.hasOutput = readIfExists(t, out)
		o.report, o.hasReport = readIfExists(t, report)
		outcomes = append(outcomes, o)
	}
	for i, o := range outcomes[1:] {
		first := outcomes[0]
		what := describe(orders[i+1])
		if o.code != first.code {
			t.Errorf("%s: exit code %d, the first order gave %d", what, o.code, first.code)
		}
		assertSameBytes(t, what+" stdout", first.stdout, o.stdout)
		if o.hasOutput != first.hasOutput || !bytes.Equal(o.output, first.output) {
			t.Errorf("%s: the -o file differs from the first order's (exists %v, %v)", what, o.hasOutput, first.hasOutput)
		}
		if o.hasReport != first.hasReport || !bytes.Equal(o.report, first.report) {
			t.Errorf("%s: the --report file differs from the first order's (exists %v, %v)", what, o.hasReport, first.hasReport)
		}
	}
}

func readIfExists(t *testing.T, path string) ([]byte, bool) {
	t.Helper()
	b, err := os.ReadFile(path) //nolint:gosec // G304: a file that the test itself wrote or named
	if errors.Is(err, os.ErrNotExist) {
		return nil, false
	}
	if err != nil {
		t.Fatal(err)
	}
	return b, true
}
