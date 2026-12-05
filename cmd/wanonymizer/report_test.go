package main

import (
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/testutil"
)

// reportCase is one run whose reports AC-03 checks.
type reportCase struct {
	name        string
	input       string // fixture name
	args        []string
	style       string
	users       []usersTable
	withoutRule []tableWithoutRule
}

func reportCases() []reportCase {
	var cases []reportCase
	for _, fx := range fixtures {
		cases = append(cases, reportCase{
			name: fx.name, input: fx.name, style: testutil.Realistic,
			users: fx.users, withoutRule: fx.withoutRule,
		})
	}
	// With --prefix, the users table of another prefix has no rule (D-13).
	cases = append(cases, reportCase{
		name: "mysqldump-8.4 --prefix wp2_ --style synthetic", input: "mysqldump-8.4",
		args: []string{"--prefix", "wp2_", "--style", "synthetic"}, style: testutil.Synthetic,
		users: []usersTable{{name: "wp2_users", rows: 3}},
		withoutRule: []tableWithoutRule{
			{name: "wp_users", rowsRemoved: 4},
			{name: "wp_acme_visits", rowsRemoved: 3},
		},
	})
	return cases
}

// M-002.AC-03: the text report on stderr and the --report JSON list each
// users table with its row count and its replaced, emptied, kept, and
// not-checked columns, each table without a rule with the rows removed,
// and the lines on what the run did not check; neither holds a value
// from the dump.
func TestAnonymizeReportsEachTableAndWhatItDidNotCheck(t *testing.T) {
	version := versionOf(t)
	for _, c := range reportCases() {
		t.Run(c.name, func(t *testing.T) {
			in := readTestdata(t, c.input+".sql")
			dir := t.TempDir()
			file := writeFile(t, dir, "dump.sql", in)
			reportFile := filepath.Join(dir, "report.json")
			args := append(append([]string{"anonymize"}, c.args...), "--report", reportFile, file)
			r := runCLI(t, args, nil, testutil.SeededReader("report "+c.name))
			mustExit(t, r, 0)
			data := readFile(t, reportFile)

			dates := dateValues(in)
			for what, b := range map[string][]byte{"stderr": r.stderr, "the --report file": data} {
				assertNoCanary(t, what, b, ruledCanary, keptCanary, removedCanary)
				assertNoValue(t, what, b, dates)
			}

			rep := decodeReport(t, data)
			checkJSONReport(t, rep, c, version)
			checkTextReport(t, string(r.stderr), rep, c)
		})
	}
}

func checkJSONReport(t *testing.T, rep jsonReport, c reportCase, version string) {
	t.Helper()
	if rep.Format != 1 {
		t.Errorf("format = %d, want 1", rep.Format)
	}
	if rep.Version != version {
		t.Errorf("version = %q, want %q (the --version line)", rep.Version, version)
	}
	if rep.Style != c.style {
		t.Errorf("style = %q, want %q", rep.Style, c.style)
	}

	if len(rep.UsersTables) != len(c.users) {
		t.Errorf("users_tables lists %d tables, want %d: %+v", len(rep.UsersTables), len(c.users), rep.UsersTables)
	}
	for _, want := range c.users {
		var got *jsonUsersTable
		for i := range rep.UsersTables {
			if rep.UsersTables[i].Name == want.name {
				got = &rep.UsersTables[i]
			}
		}
		if got == nil {
			t.Errorf("users_tables does not list %s", want.name)
			continue
		}
		if got.Rows != want.rows {
			t.Errorf("%s: rows = %d, want %d", want.name, got.Rows, want.rows)
		}
		for _, col := range []struct {
			key       string
			got, want []string
		}{
			{"replaced", got.Replaced, replacedColumns},
			{"emptied", got.Emptied, emptiedColumns},
			{"kept", got.Kept, keptOf(want)},
			{"not_checked", got.NotChecked, want.notChecked},
		} {
			if !sameSet(col.got, col.want) {
				t.Errorf("%s: %s = %q, want %q", want.name, col.key, col.got, col.want)
			}
		}
	}

	if len(rep.TablesWithoutRule) != len(c.withoutRule) {
		t.Errorf("tables_without_rule lists %d tables, want %d: %+v",
			len(rep.TablesWithoutRule), len(c.withoutRule), rep.TablesWithoutRule)
	}
	for _, want := range c.withoutRule {
		found := false
		for _, got := range rep.TablesWithoutRule {
			if got.Name == want.name {
				found = true
				if got.RowsRemoved != want.rowsRemoved {
					t.Errorf("%s: rows_removed = %d, want %d", want.name, got.RowsRemoved, want.rowsRemoved)
				}
			}
		}
		if !found {
			t.Errorf("tables_without_rule does not list %s", want.name)
		}
	}

	if len(rep.NotChecked) == 0 {
		t.Errorf("not_checked holds no line on what the run did not check")
	}
	for _, line := range rep.NotChecked {
		if strings.TrimSpace(line) == "" {
			t.Errorf("not_checked holds an empty line: %q", rep.NotChecked)
		}
	}
}

// checkTextReport checks the text report without its wording: the first
// line that names a table holds its row count (users table) or its rows
// removed (table without a rule); from there to the line that names the
// next table, each column class of a users table is on one line that
// holds no column of another class; and each not_checked line of the
// JSON is in the text.
func checkTextReport(t *testing.T, stderr string, rep jsonReport, c reportCase) {
	t.Helper()
	lines := strings.Split(stderr, "\n")
	var names []string
	for _, u := range c.users {
		names = append(names, u.name)
	}
	for _, w := range c.withoutRule {
		names = append(names, w.name)
	}
	first := map[string]int{}
	for _, name := range names {
		re := word(name)
		first[name] = -1
		for i, l := range lines {
			if re.MatchString(l) {
				first[name] = i
				break
			}
		}
		if first[name] < 0 {
			t.Errorf("the text report does not name %s; stderr:\n%s", name, stderr)
		}
	}
	section := func(name string) []string {
		start := first[name]
		end := len(lines)
		for _, other := range names {
			if i := first[other]; other != name && i > start && i < end {
				end = i
			}
		}
		return lines[start:end]
	}

	for _, w := range c.withoutRule {
		if first[w.name] < 0 {
			continue
		}
		if l := lines[first[w.name]]; !word(strconv.Itoa(w.rowsRemoved)).MatchString(l) {
			t.Errorf("the text report line %q does not hold the %d rows removed from %s", l, w.rowsRemoved, w.name)
		}
	}
	for _, u := range c.users {
		if first[u.name] < 0 {
			continue
		}
		if l := lines[first[u.name]]; !word(strconv.Itoa(u.rows)).MatchString(l) {
			t.Errorf("the text report line %q does not hold the %d rows of %s", l, u.rows, u.name)
		}
		classes := map[string][]string{
			"replaced":    replacedColumns,
			"emptied":     emptiedColumns,
			"kept":        keptOf(u),
			"not checked": u.notChecked,
		}
		sec := section(u.name)
		for class, cols := range classes {
			if len(cols) == 0 {
				continue
			}
			if !classLine(sec, cols, classes, class) {
				t.Errorf("the text report of %s has no line with the %s columns %q and no other column; section:\n%s",
					u.name, class, cols, strings.Join(sec, "\n"))
			}
		}
	}
	for _, line := range rep.NotChecked {
		if !strings.Contains(stderr, line) {
			t.Errorf("the text report does not hold the not_checked line %q; stderr:\n%s", line, stderr)
		}
	}
}

// classLine reports whether one line of sec holds every column of cols
// and no column of another class.
func classLine(sec, cols []string, classes map[string][]string, class string) bool {
	for _, l := range sec {
		ok := true
		for _, col := range cols {
			if !word(col).MatchString(l) {
				ok = false
			}
		}
		for other, ocols := range classes {
			if other == class {
				continue
			}
			for _, col := range ocols {
				if word(col).MatchString(l) {
					ok = false
				}
			}
		}
		if ok {
			return true
		}
	}
	return false
}
