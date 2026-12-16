package main

import (
	"bytes"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/testutil"
)

// M-004.AC-03 (D-03): a swept value equal as a whole, without case, to
// the login, email, display name, or URL of a user of a users table
// holds that user's replacement of that kind. The fixture holds such
// values in a plugin table before wp_users (mysqldump order) and in one
// after it: from a FILE both get the users' replacements; on stdin only
// the values after the users table do, and those before it stay as they
// are (their email is at a reserved domain, so no other detector changes
// it). The login inside a longer value stays in both. The report counts
// the values that a known user changed.
func TestAnonymizeGivesAWholeValueOfAKnownUserThatUsersReplacement(t *testing.T) {
	in := readTestdata(t, "sweep-known-users.sql")
	want := readTestdata(t, "sweep-known-users.want.sql")
	for _, style := range []string{testutil.Realistic, testutil.Synthetic} {
		for _, input := range []string{testutil.FileInput, testutil.StdinInput} {
			t.Run(style+"/"+input, func(t *testing.T) {
				dir := t.TempDir()
				reportFile := filepath.Join(dir, "report.json")
				args := append(append([]string{"anonymize"}, styleFlag(style)...), "--report", reportFile)
				var stdin []byte
				if input == testutil.FileInput {
					args = append(args, writeFile(t, dir, "dump.sql", in))
				} else {
					stdin = in
				}
				r := runCLI(t, args, bytes.NewReader(stdin), testutil.SeededReader("known users "+style))
				mustExit(t, r, 0)
				testutil.MatchGoldenInput(t, want, r.stdout, style, input)

				before := 4
				if input == testutil.StdinInput {
					before = 0
				}
				rep := decodeReport(t, readFile(t, reportFile))
				checkTablesWithoutRule(t, rep, []tableWithoutRule{
					{name: "wp_acme_audit", rows: 5, changed: &jsonCounts{KnownUser: before}},
					{name: "wp_wpforms_entries", rows: 5, changed: &jsonCounts{KnownUser: 4}},
				}, false)
			})
		}
	}
}

// M-004.AC-06 (D-02): with --strict, each core fixture, in each style,
// from a FILE and from stdin, comes out as its strict template: every
// table without a rule keeps its other statements and has no rows; the
// rows of every key without a rule are gone; every string value of a
// column that the pack does not name is empty, its numbers and NULL
// kept; and every value with a rule is swept as in the default mode:
// post content, titles, and excerpts, a widget's serialized text, and
// signups.meta get their replacements, with their s: lengths.
func TestAnonymizeStrictRemovesWhatNoRuleNamesAndSweepsTheRest(t *testing.T) {
	for _, fx := range coreFixtures {
		for _, style := range []string{testutil.Realistic, testutil.Synthetic} {
			for _, input := range []string{testutil.FileInput, testutil.StdinInput} {
				t.Run(fx.name+"/"+style+"/"+input, func(t *testing.T) {
					want := readTestdata(t, fx.name+".strict.want.sql")
					r := coreRun(t, fx, style, input, "strict "+fx.name+" "+style, "--strict")
					mustExit(t, r, 0)
					testutil.MatchGoldenInput(t, want, r.stdout, style, input)
					testutil.CheckSerializedValues(t, r.stdout)
					assertNoCanary(t, "stdout", r.stdout, ruledCanary, sweptCanary)
					assertNoValue(t, "stdout", r.stdout, fx.ips)
					assertNoValue(t, "stdout", r.stdout, sweptValues)
				})
			}
		}
	}
}

// M-004.AC-06 (D-02): the anonymize usage names --strict, and the flag
// takes no value: it goes before or after the FILE.
func TestAnonymizeHelpNamesStrict(t *testing.T) {
	r := runCLI(t, []string{"anonymize", "--help"}, nil, testutil.SeededReader("help strict"))
	mustExit(t, r, 0)
	assertUsage(t, "stdout", r.stdout, []*regexp.Regexp{regexp.MustCompile(`--strict\b`)})

	fx := coreFixtures[0]
	file := writeFile(t, t.TempDir(), "dump.sql", readTestdata(t, fx.name+".sql"))
	var outs [][]byte
	for _, args := range [][]string{{"anonymize", "--strict", file}, {"anonymize", file, "--strict"}} {
		r := runCLI(t, args, nil, testutil.SeededReader("strict position"))
		mustExit(t, r, 0)
		outs = append(outs, r.stdout)
	}
	if !bytes.Equal(outs[0], outs[1]) {
		t.Errorf("--strict before and after the FILE give different outputs")
	}
	testutil.MatchGoldenInput(t, readTestdata(t, fx.name+".strict.want.sql"), outs[0], testutil.Realistic, testutil.FileInput)
}

// M-004.AC-06 (D-02), edge: with --strict, a string value of a users
// column that the pack does not name is empty, a quoted number too; an
// unquoted number and NULL stay; and the report lists the column as
// emptied, not swept.
func TestAnonymizeStrictEmptiesStringsOfUnnamedColumnsAndKeepsNumbersAndNull(t *testing.T) {
	table := strings.Replace(stopUsersTable, "  PRIMARY KEY",
		"  `acme_note` text,\n  `acme_count` int DEFAULT NULL,\n  PRIMARY KEY", 1)
	rows := []string{
		strings.Replace(stopUsersRow, "'Rcnry Stop Display');", "'Rcnry Stop Display','kcnry note',42);", 1),
		strings.Replace(stopUsersRow, "(7901,'rcnry_stop_login'", "(7902,'rcnry_stop_two'", 1),
		strings.Replace(stopUsersRow, "(7901,'rcnry_stop_login'", "(7903,'rcnry_stop_three'", 1),
	}
	rows[1] = strings.Replace(rows[1], "'Rcnry Stop Display');", "'Rcnry Stop Display',NULL,NULL);", 1)
	rows[2] = strings.Replace(rows[2], "'Rcnry Stop Display');", "'Rcnry Stop Display','7',-3);", 1)
	r, rep, _ := anonymizeDump(t, stopHeader+table+strings.Join(rows, ""), "--strict")
	got := rowValues(t, r.stdout, "wp_users")
	if len(got) != 3 {
		t.Fatalf("%d rows in the output, want 3", len(got))
	}
	for i, want := range [][2]string{{"''", "42"}, {"NULL", "NULL"}, {"''", "-3"}} {
		if n := len(got[i]); n != 12 || got[i][10] != want[0] || got[i][11] != want[1] {
			t.Errorf("row %d: acme_note, acme_count = %q; want %s, %s", i+1, got[i][min(10, n):], want[0], want[1])
		}
	}
	assertNoCanary(t, "stdout", r.stdout, keptCanary)
	if len(rep.UsersTables) != 1 || !sameSet(rep.UsersTables[0].Emptied, []string{"user_activation_key", "acme_note", "acme_count"}) ||
		len(rep.UsersTables[0].Swept) != 0 {
		t.Errorf("users_tables = %+v, want acme_note and acme_count emptied, nothing swept", rep.UsersTables)
	}
}
