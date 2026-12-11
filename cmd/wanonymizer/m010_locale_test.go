package main

import (
	"bytes"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/testutil"
)

// localeFixture is a golden fixture of M-010.AC-01: its original IP
// addresses, which no output may hold, and whether its template keeps
// canaries on purpose (the words of known users inside text, M-004
// D-03), so that only the template pins them.
type localeFixture struct {
	name          string
	ips           []string
	keepsCanaries bool
}

// localeFixtures are the WordPress fixtures, whose plugin table holds
// name-hinted columns and fields (wp-single-7.1), and the fixture of the
// known users' whole values.
var localeFixtures = []localeFixture{
	{name: coreFixtures[0].name, ips: coreFixtures[0].ips},
	{name: coreFixtures[1].name, ips: coreFixtures[1].ips},
	{name: "sweep-known-users", keepsCanaries: true},
}

// localeRuns are the --locale values of AC-01 and the locale whose lists
// each run draws from: none (en), en, fr, and es.
var localeRuns = []struct{ flag, locale string }{
	{"", testutil.LocaleEN},
	{testutil.LocaleEN, testutil.LocaleEN},
	{testutil.LocaleFR, testutil.LocaleFR},
	{testutil.LocaleES, testutil.LocaleES},
}

// localeFlag returns the --locale flag of a value; none for "".
func localeFlag(locale string) []string {
	if locale == "" {
		return nil
	}
	return []string{"--locale", locale}
}

// runFixture runs anonymize with args on a fixture of testdata/, as a
// FILE or on stdin, with the seeded run key of seed.
func runFixture(t *testing.T, name, input, seed string, args ...string) result {
	t.Helper()
	in := readTestdata(t, name+".sql")
	args = append([]string{"anonymize"}, args...)
	if input == testutil.FileInput {
		args = append(args, writeFile(t, t.TempDir(), "dump.sql", in))
		return runCLI(t, args, nil, testutil.SeededReader(seed))
	}
	return runCLI(t, args, bytes.NewReader(in), testutil.SeededReader(seed))
}

// M-010.AC-01 (D-02, D-06, D-09; risk: a missed column leaks, P×I 9):
// each golden fixture, as a FILE and on stdin, with --locale en, fr, or
// es, or without --locale, comes out as its template with every realistic
// display name, first and last name, nickname, comment author, login,
// slug, email, known user's value, and name-hint value built from the
// given names and surnames of the run's locale (testutil checks each
// placeholder against that locale's lists), equal originals with equal
// values; an es display name holds a given name and two surnames of the
// list, which its login joins with a hyphen. Two runs with one seed,
// input, and locale write the same bytes; the run without --locale
// writes those of --locale en; the fr and es runs of one seed differ.
// No ruled or swept canary and no original address is left.
func TestAnonymizeDrawsEveryRealisticNameFromTheLocalesLists(t *testing.T) {
	for _, fx := range localeFixtures {
		want := readTestdata(t, fx.name+".want.sql")
		for _, input := range []string{testutil.FileInput, testutil.StdinInput} {
			t.Run(fx.name+"/"+input, func(t *testing.T) {
				seed := "m010 locale " + fx.name
				outs := map[string][]byte{}
				for _, lr := range localeRuns {
					what := "--locale " + lr.flag
					if lr.flag == "" {
						what = "no --locale"
					}
					r := runFixture(t, fx.name, input, seed, localeFlag(lr.flag)...)
					mustExit(t, r, 0)
					reps := testutil.MatchGoldenLocale(t, want, r.stdout, testutil.Realistic, input, lr.locale)
					testutil.CheckSerializedValues(t, r.stdout)
					if !fx.keepsCanaries {
						assertNoCanary(t, what+": stdout", r.stdout, ruledCanary, sweptCanary)
					}
					assertNoValue(t, what+": stdout", r.stdout, fx.ips)
					assertNoValue(t, what+": stdout", r.stdout, sweptValues)
					if lr.locale == testutil.LocaleES {
						checkTwoSurnames(t, reps)
					}
					again := runFixture(t, fx.name, input, seed, localeFlag(lr.flag)...)
					mustExit(t, again, 0)
					assertSameBytes(t, what+": a second run with the same seed", r.stdout, again.stdout)
					outs[lr.flag] = r.stdout
				}
				assertSameBytes(t, "no --locale against --locale en", outs[testutil.LocaleEN], outs[""])
				if bytes.Equal(outs[testutil.LocaleFR], outs[testutil.LocaleES]) {
					t.Error("--locale fr and --locale es wrote the same bytes with one seed")
				}
			})
		}
	}
}

// checkTwoSurnames fails unless every realistic display name and comment
// author of an es run is a given name and two surnames of the es lists
// (D-09), in the UTF-8 of the fixtures.
func checkTwoSurnames(t *testing.T, reps testutil.Replacements) {
	t.Helper()
	n := 0
	for _, v := range reps {
		if v.Kind != testutil.KindName && v.Kind != testutil.KindAuthor {
			continue
		}
		n++
		_, surnames, ok := testutil.SplitDisplayName(testutil.LocaleES, v.Value, testutil.CharsetUTF8)
		if !ok || len(surnames) != 2 {
			t.Errorf("template line %d: %s %q is not a given name and two surnames of the es lists", v.Line, v.Kind, v.Value)
		}
	}
	if n == 0 {
		t.Error("the run holds no display name or comment author")
	}
}

// reasonLine returns the first line of a usage error on stderr: the
// reason before the usage.
func reasonLine(stderr []byte) string {
	line, _, _ := strings.Cut(string(stderr), "\n")
	return line
}

// M-010.AC-02 (D-02; the CLI rule): --locale with any value but en, fr,
// or es, such as de, FR, fr_FR, or an empty one, exits 2 with nothing on
// stdout and a usage error whose reason names en, fr, and es, before or
// after FILE.
func TestAnonymizeLocaleOtherThanEnFrOrEsIsAUsageError(t *testing.T) {
	dir := t.TempDir()
	in := writeFile(t, dir, "d.sql", readTestdata(t, "mysqldump-8.4.sql"))
	names := []*regexp.Regexp{regexp.MustCompile(`\ben\b`), regexp.MustCompile(`\bfr\b`), regexp.MustCompile(`\bes\b`)}
	for _, c := range []struct {
		name string
		args []string
	}{
		{"de", []string{"anonymize", "--locale", "de", in}},
		{"FR", []string{"anonymize", "--locale", "FR", in}},
		{"fr_FR after FILE", []string{"anonymize", in, "--locale", "fr_FR"}},
		{"empty", []string{"anonymize", "--locale=", in}},
	} {
		args := c.args
		t.Run(c.name, func(t *testing.T) {
			r := runCLI(t, args, nil, testutil.SeededReader("m010 locale usage"))
			if r.code != 2 {
				t.Errorf("%s: exit code %d, want 2; stderr:\n%s", describe(args), r.code, r.stderr)
			}
			if len(r.stdout) != 0 {
				t.Errorf("%s: %d bytes on stdout, want none", describe(args), len(r.stdout))
			}
			reason := reasonLine(r.stderr)
			for _, re := range names {
				if !re.MatchString(reason) {
					t.Errorf("%s: the usage error %q does not name %s", describe(args), reason, re)
				}
			}
			assertUsage(t, "stderr", r.stderr, anonymizeUsage)
		})
	}
}

// M-010.AC-02 (D-02): with --style synthetic, --locale fr and --locale
// es change nothing: the output dump, the text report on stderr, and the
// --report JSON are byte for byte those of the run without --locale
// under the same seed, from a FILE and on stdin.
func TestAnonymizeSyntheticStyleWritesTheSameBytesWithAnyLocale(t *testing.T) {
	for _, fx := range localeFixtures {
		for _, input := range []string{testutil.FileInput, testutil.StdinInput} {
			t.Run(fx.name+"/"+input, func(t *testing.T) {
				seed := "m010 synthetic " + fx.name
				run := func(locale string) (result, []byte) {
					report := filepath.Join(t.TempDir(), "report.json")
					args := append([]string{"--style", "synthetic", "--report", report}, localeFlag(locale)...)
					r := runFixture(t, fx.name, input, seed, args...)
					mustExit(t, r, 0)
					return r, readFile(t, report)
				}
				base, baseReport := run("")
				for _, locale := range []string{testutil.LocaleFR, testutil.LocaleES} {
					r, report := run(locale)
					what := "--style synthetic --locale " + locale + " against no --locale"
					assertSameBytes(t, what+": the dump", base.stdout, r.stdout)
					assertSameBytes(t, what+": the text report", base.stderr, r.stderr)
					assertSameBytes(t, what+": the --report JSON", baseReport, report)
				}
			})
		}
	}
}
