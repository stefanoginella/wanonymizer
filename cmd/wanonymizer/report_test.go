package main

import (
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/testutil"
)

// reportCase is one run whose reports M-004.AC-07 checks.
type reportCase struct {
	name        string
	input       string // fixture name
	args        []string
	style       string
	strict      bool // the run has --strict (M-004 D-02)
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
	// With --prefix, the users table of another prefix has no rule (D-13):
	// its rows are swept. A known user changes 2 values (the login of
	// rcnry_shared and the email of rcnry_carol, M-004 D-03, D-23); the
	// name hints change 7: the 4 user_pass by the secret hint pass (D-31)
	// and the 3 other user_email at a reserved domain, in which no
	// detector finds an email (D-23, D-24); display_name and
	// user_activation_key stay.
	cases = append(cases, reportCase{
		name: "mysqldump-8.4 --prefix wp2_ --style synthetic", input: "mysqldump-8.4",
		args: []string{"--prefix", "wp2_", "--style", "synthetic"}, style: testutil.Synthetic,
		users: []usersTable{{name: "wp2_users", rows: 3}},
		withoutRule: []tableWithoutRule{
			{name: "wp_users", rows: 4, changed: &jsonCounts{KnownUser: 2, NameHint: 7}},
			{name: "wp_acme_visits", rows: 3, changed: &jsonCounts{NameHint: 3}},
		},
	})
	return cases
}

// M-004.AC-07 (supersedes M-002.AC-03): the text report on stderr and
// the --report JSON list each users table with its row count and its
// replaced, emptied, kept, and swept columns, what the sweep changed in
// each swept column per detector, each table without a rule with its
// rows swept and what the sweep changed in them, and the lines on what
// the run did not check; neither holds a value from the dump.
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
				assertNoCanary(t, what, b, ruledCanary, keptCanary, removedCanary, sweptCanary)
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
		emptied, swept := emptiedColumns, want.swept
		if c.strict {
			// --strict empties the columns that the pack does not name.
			emptied, swept = slices.Concat(emptiedColumns, want.swept), nil
		}
		for _, col := range []struct {
			key       string
			got, want []string
		}{
			{"replaced", got.Replaced, replacedColumns},
			{"emptied", got.Emptied, emptied},
			{"kept", got.Kept, keptOf(want)},
			{"swept", got.Swept, swept},
		} {
			if !sameSet(col.got, col.want) {
				t.Errorf("%s: %s = %q, want %q", want.name, col.key, col.got, col.want)
			}
		}
		checkSweptColumns(t, rep, want.name, swept, want.changed, nil)
	}
	checkTablesWithoutRule(t, rep, c.withoutRule, c.strict)

	if len(rep.NotChecked) == 0 {
		t.Errorf("not_checked holds no line on what the run did not check")
	}
	for _, line := range rep.NotChecked {
		if strings.TrimSpace(line) == "" {
			t.Errorf("not_checked holds an empty line: %q", rep.NotChecked)
		}
	}
}

// checkSweptColumns checks the swept_columns of the JSON for the swept
// columns of a table: each is listed, with what the sweep changed when
// changed pins it and its rows when rows pins them; with --strict, the
// columns that the pack does not name are not listed (not swept).
func checkSweptColumns(t *testing.T, rep jsonReport, table string, swept []string, changed map[string]jsonCounts, rows map[string]int) {
	t.Helper()
	for _, col := range swept {
		i := slices.IndexFunc(rep.SweptColumns, func(s jsonSweptColumn) bool { return s.Table == table && s.Column == col })
		if i < 0 {
			t.Errorf("swept_columns does not list %s.%s: %+v", table, col, rep.SweptColumns)
			continue
		}
		got := rep.SweptColumns[i]
		if want, ok := changed[col]; ok && got.ValuesChanged != want {
			t.Errorf("swept_columns %s.%s: values_changed = %+v, want %+v", table, col, got.ValuesChanged, want)
		}
		if want, ok := rows[col]; ok && got.Rows != want {
			t.Errorf("swept_columns %s.%s: rows = %d, want %d", table, col, got.Rows, want)
		}
	}
}

// checkTablesWithoutRule checks the tables without a rule in the JSON:
// tables_without_rule lists each with its rows removed (none, but with
// --strict all), and swept_tables lists each with its rows and what the
// sweep changed (none with --strict).
func checkTablesWithoutRule(t *testing.T, rep jsonReport, without []tableWithoutRule, strict bool) {
	t.Helper()
	if len(rep.TablesWithoutRule) != len(without) {
		t.Errorf("tables_without_rule lists %d tables, want %d: %+v", len(rep.TablesWithoutRule), len(without), rep.TablesWithoutRule)
	}
	wantSwept := len(without)
	if strict {
		wantSwept = 0
	}
	if len(rep.SweptTables) != wantSwept {
		t.Errorf("swept_tables lists %d tables, want %d: %+v", len(rep.SweptTables), wantSwept, rep.SweptTables)
	}
	for _, want := range without {
		i := slices.IndexFunc(rep.TablesWithoutRule, func(w jsonTableWithoutRule) bool { return w.Name == want.name })
		removed := 0
		if strict {
			removed = want.rows
		}
		switch {
		case i < 0:
			t.Errorf("tables_without_rule does not list %s", want.name)
		case rep.TablesWithoutRule[i].RowsRemoved != removed:
			t.Errorf("%s: rows_removed = %d, want %d", want.name, rep.TablesWithoutRule[i].RowsRemoved, removed)
		}
		if strict {
			continue
		}
		j := slices.IndexFunc(rep.SweptTables, func(s jsonSweptTable) bool { return s.Name == want.name })
		switch {
		case j < 0:
			t.Errorf("swept_tables does not list %s", want.name)
		case rep.SweptTables[j].Rows != want.rows:
			t.Errorf("swept_tables %s: rows = %d, want %d", want.name, rep.SweptTables[j].Rows, want.rows)
		case want.changed != nil && rep.SweptTables[j].ValuesChanged != *want.changed:
			t.Errorf("swept_tables %s: values_changed = %+v, want %+v", want.name, rep.SweptTables[j].ValuesChanged, *want.changed)
		}
	}
}

// checkTextReport checks the text report without its wording: the first
// line that names a users table holds its row count; from there to the
// line that names the next table, each column class of a users table is
// on one line that holds no column of another class, and each swept
// column is on a line that says swept with what the sweep changed per
// detector; a line names each table without a rule with its rows, and
// says swept with what the sweep changed per detector (default) or holds
// its rows removed (--strict); and each not_checked line of the JSON is
// in the text.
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
		if c.strict {
			if !countsLine(lines, []string{w.name}, []string{"removed"}, w.rows, nil) {
				t.Errorf("no line of the text report names %s with its %d rows removed; stderr:\n%s", w.name, w.rows, stderr)
			}
			continue
		}
		if !countsLine(lines, []string{w.name}, []string{"swept"}, w.rows, w.changed) {
			t.Errorf("no line of the text report names %s, says swept, and holds its %d rows and the values changed %+v per detector; stderr:\n%s",
				w.name, w.rows, w.changed, stderr)
		}
	}
	for _, u := range c.users {
		if first[u.name] < 0 {
			continue
		}
		if l := lines[first[u.name]]; !word(strconv.Itoa(u.rows)).MatchString(l) {
			t.Errorf("the text report line %q does not hold the %d rows of %s", l, u.rows, u.name)
		}
		emptied, swept := emptiedColumns, u.swept
		if c.strict {
			emptied, swept = slices.Concat(emptiedColumns, u.swept), nil
		}
		classes := map[string][]string{
			"replaced": replacedColumns,
			"emptied":  emptied,
			"kept":     keptOf(u),
			"swept":    swept,
		}
		sec := section(u.name)
		for _, col := range swept {
			want, ok := u.changed[col]
			if ok && !countsLine(sec, []string{col}, []string{"swept"}, -1, &want) {
				t.Errorf("the text report of %s has no line that names the swept column %s with the values changed %+v per detector; section:\n%s",
					u.name, col, want, strings.Join(sec, "\n"))
			}
		}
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
