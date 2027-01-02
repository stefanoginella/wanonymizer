package main_test

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
)

// A jsonReport has the fields that the plan names. Another field is a
// mistake, because users read this file with a program. An entry of the six
// lists has a database only when the dump has two or more of them, and when
// its table or object belongs to one (D-16).
type jsonReport struct {
	Format             int                `json:"format"`
	Version            string             `json:"version"`
	Tables             []tableWithRules   `json:"tables"`
	EmptiedTables      []countedName      `json:"emptied_tables"`
	ColumnsWithoutRule []nameInTable      `json:"columns_without_rule"`
	KeysWithoutRule    []nameInTable      `json:"keys_without_rule"`
	NotReadable        []unreadableValues `json:"not_readable"`
	Objects            []otherObject      `json:"objects"`
	Warnings           []string           `json:"warnings"` // without the word warning
}

// The rows of a table are those of the dump, also the removed ones.
type tableWithRules struct {
	Database string     `json:"database"`
	Name     string     `json:"name"`
	Rows     int        `json:"rows"`
	Removed  int        `json:"removed"`
	Columns  []usedRule `json:"columns"`
	Keys     []usedRule `json:"keys"`
}

type usedRule struct {
	Name    string `json:"name"`
	Rule    string `json:"rule"`
	Rows    int    `json:"rows"` // only for a key
	Changed int    `json:"changed"`
}

type countedName struct {
	Database string `json:"database"`
	Name     string `json:"name"`
	Rows     int    `json:"rows"`
}

type nameInTable struct {
	Database string `json:"database"`
	Table    string `json:"table"`
	Name     string `json:"name"`
	Rows     int    `json:"rows"` // only for a key
}

type unreadableValues struct {
	Database string `json:"database"`
	Table    string `json:"table"`
	Key      string `json:"key"`
	Values   int    `json:"values"`
}

type otherObject struct {
	Database string `json:"database"`
	Kind     string `json:"kind"`
	Name     string `json:"name"`
}

// noDatabase finds a field that should be missing. In JSON, a quote in a name
// has an escape, so no name looks like this.
var noDatabase = regexp.MustCompile(`"database":\s*(""|null)`)

func readReport(t *testing.T, text string) jsonReport {
	t.Helper()
	var report jsonReport
	decoder := json.NewDecoder(strings.NewReader(text))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&report); err != nil {
		t.Fatalf("cannot read the report: %v\n%s", err, text)
	}
	if report.Format != 1 {
		t.Errorf("format = %d, want 1", report.Format)
	}
	if noDatabase.MatchString(text) {
		t.Errorf("an entry without a database has the field for it:\n%s", text)
	}
	return report
}

// anonymizeWithReport also returns the text of the report file.
func anonymizeWithReport(t *testing.T, dump string) (copied, printed, report string) {
	t.Helper()
	folder := newFolder(t, map[string]string{"dump.sql": dump})
	r := wanonymizer(t, folder, "dump.sql", "-o", "copy.sql", "--report", "report.json")
	if r.code != 0 {
		t.Fatalf("exit code = %d, want 0\nstderr:\n%s", r.code, r.stderr)
	}
	files := filesIn(t, folder)
	copied, report = files["copy.sql"], files["report.json"]
	checkFiles(t, folder, map[string]string{"dump.sql": dump, "copy.sql": copied, "report.json": report})
	return copied, r.stderr, report
}

// textOf writes the text that belongs to a report. The kind of a table, such
// as usermeta, comes from its columns in the dump.
func textOf(t *testing.T, report jsonReport, dump string) string {
	t.Helper()
	kinds, tables := map[string]string{}, map[string]int{}
	for _, table := range tablesIn(t, dump) {
		if core := coreTableOf(table.columns); core != nil {
			kinds[table.name] = core.name
			tables[core.name]++
		}
	}
	var changed, kept, emptied, options, keys, rest strings.Builder
	named := func(database, name string) string {
		if database != "" {
			name = database + "." + name
		}
		return name
	}
	things, order := map[string]int{}, []string(nil)
	count := func(thing string, n int) {
		if things[thing] == 0 {
			order = append(order, thing)
		}
		things[thing] += n
	}
	for _, table := range report.Tables {
		name, changes := named(table.Database, table.Name), table.Removed
		for _, column := range table.Columns {
			changes += column.Changed
		}
		for _, key := range table.Keys {
			changes += key.Changed
		}
		switch {
		case changes == 0:
			fmt.Fprintf(&kept, "kept by its rules: %s (%s)\n", name, number(table.Rows, "row"))
		case table.Removed == 0:
			fmt.Fprintf(&changed, "changed: %s (%s)\n", name, number(table.Rows, "row"))
		default:
			fmt.Fprintf(&changed, "changed: %s (%s, %d removed)\n", name, number(table.Rows, "row"), table.Removed)
		}
	}
	for _, table := range report.EmptiedTables {
		fmt.Fprintf(&emptied, "emptied, no rule: %s (%s removed)\n", named(table.Database, table.Name), number(table.Rows, "row"))
	}
	for _, column := range report.ColumnsWithoutRule {
		fmt.Fprintf(&emptied, "not changed, no rule: column %s.%s\n", named(column.Database, column.Table), column.Name)
		count("column", 1)
	}
	label := func(database, table, name string) string {
		if kinds[table] != "options" {
			name = kinds[table] + " key " + name
		} else {
			name = "option " + name
		}
		if tables[kinds[table]] > 1 {
			name += " in " + named(database, table)
		}
		return name
	}
	for _, isOption := range []bool{true, false} {
		for _, key := range report.KeysWithoutRule {
			name := label(key.Database, key.Table, key.Name)
			switch {
			case (kinds[key.Table] == "options") != isOption:
			case isOption:
				if key.Rows > 1 {
					name += fmt.Sprintf(" (%d rows)", key.Rows)
				}
				fmt.Fprintf(&options, "not changed, no rule: %s\n", name)
				count("option", 1)
			default:
				fmt.Fprintf(&keys, "not changed, no rule: %s (%s)\n", name, number(key.Rows, "row"))
				count("key", 1)
			}
		}
	}
	for _, object := range report.Objects {
		fmt.Fprintf(&rest, "not changed: %s %s\n", object.Kind, named(object.Database, object.Name))
		count(object.Kind, 1)
	}
	values := 0
	for _, value := range report.NotReadable {
		fmt.Fprintf(&rest, "emptied, not readable: %s (%s)\n", label(value.Database, value.Table, value.Key), number(value.Values, "value"))
		values += value.Values
	}
	for _, warning := range report.Warnings {
		fmt.Fprintf(&rest, "warning: %s\n", warning)
	}
	var check []string
	for _, thing := range order {
		check = append(check, number(things[thing], thing))
	}
	switch {
	case values == 1:
		check = append(check, "1 value that was not readable")
	case values > 1:
		check = append(check, fmt.Sprintf("%d values that were not readable", values))
	}
	if len(check) > 0 {
		rest.WriteString("check: " + strings.Join(check, ", ") + "\n")
	}
	return changed.String() + kept.String() + emptied.String() + options.String() + keys.String() + rest.String()
}

// The dumps have all kinds of lines: two tables of one kind, a trigger, a
// view, columns and keys without a rule, values that cannot be read, and a
// missing last line.
//
// M-004.AC-08
func TestReportHoldsEachFactOfTheText(t *testing.T) {
	cases := map[string]string{
		"core site":     readDump(t, export("mysql-mysqldump")),
		"old plugin":    readDump(t, oldDump("mysqldump-5.7")),
		"two sites":     readDump(t, oldDump("wp-single-7.1")),
		"two databases": dumpStart + inDatabase("shop", shopSite()) + inDatabase("blog", shopSite()) + dumpEnd,
		"cut dump":      strings.TrimSuffix(smallDump, dumpEnd),
	}
	for name, dump := range cases {
		t.Run(name, func(t *testing.T) {
			_, printed, text := anonymizeWithReport(t, dump)

			report := readReport(t, text)
			if len(report.Warnings) == 0 {
				t.Error("the report holds no warning")
			}
			checkText(t, printed, textOf(t, report, dump))
		})
	}
}

// The test counts all numbers itself, from the dump and the output.
//
// M-004.AC-08
func TestReportCountsWhatHappenedToEachColumnAndKeyWithARule(t *testing.T) {
	dump := readDump(t, export("mysql-mysqldump"))

	copied, _, text := anonymizeWithReport(t, dump)

	report := readReport(t, text)
	rules := map[string]string{} // by kind and name
	before, after := tablesIn(t, dump), tablesIn(t, copied)
	if len(report.Tables) != len(before) {
		t.Fatalf("the report has %d tables, want %d", len(report.Tables), len(before))
	}
	for i, table := range before {
		core, got := coreTableOf(table.columns), report.Tables[i]
		kept := slices.DeleteFunc(slices.Clone(table.rows), func(row map[string]cell) bool { return core.removes(t, row) })
		if got.Name != table.name || got.Rows != len(table.rows) || got.Removed != len(table.rows)-len(kept) {
			t.Errorf("table %s with %d rows and %d removed, want %s with %d and %d",
				got.Name, got.Rows, got.Removed, table.name, len(table.rows), len(table.rows)-len(kept))
			continue
		}
		changes := func(column string, of func(key string) bool) (changed int) {
			for n, row := range kept {
				if (core.key == "" || of(row[core.key].value(t))) && row[column].raw != after[i].rows[n][column].raw {
					changed++
				}
			}
			return changed
		}
		var columns []string
		for _, column := range got.Columns {
			columns = append(columns, column.Name)
			rules[core.name+"."+column.Name] = column.Rule
			if want := changes(column.Name, func(string) bool { return true }); column.Changed != want {
				t.Errorf("%s.%s: changed = %d, want %d", table.name, column.Name, column.Changed, want)
			}
		}
		for _, column := range table.columns {
			if slices.Contains(columns, column) == (column == core.value && core.key != "") {
				t.Errorf("%s: the columns of the report are %q, want all except the value of a key", table.name, columns)
				break
			}
		}
		ruleOf := func(key string) int { return bestRule(got.Keys, key) }
		for n, key := range got.Keys {
			rules[core.name+"."+key.Name] = key.Rule
			rows := 0
			for _, row := range table.rows {
				if ruleOf(row[core.key].value(t)) == n {
					rows++
				}
			}
			if key.Rows != rows {
				t.Errorf("%s, key %s: rows = %d, want %d", table.name, key.Name, key.Rows, rows)
			}
			if want := changes(core.value, func(name string) bool { return ruleOf(name) == n }); key.Rule != "remove" && key.Changed != want {
				t.Errorf("%s, key %s: changed = %d, want %d", table.name, key.Name, key.Changed, want)
			}
		}
		for _, row := range table.rows {
			if core.key == "" {
				break
			}
			key := row[core.key].value(t)
			without := slices.ContainsFunc(report.KeysWithoutRule, func(k nameInTable) bool {
				return k.Table == table.name && k.Name == key
			})
			if without == (ruleOf(key) >= 0) {
				t.Errorf("%s: the report has the key %s two times or not at all", table.name, key)
			}
		}
	}
	for name, want := range map[string]string{
		"comments.comment_ID": "keep", "comments.comment_author": "name", "comments.comment_author_email": "email",
		"comments.comment_author_url": "url", "comments.comment_author_IP": "ip", "comments.comment_agent": "browser",
		"users.user_pass": "empty", "options.option_name": "keep", "options.blogname": "keep", "options.admin_email": "email",
		"options.auth_key": "empty", "options.adminhash": "remove", "usermeta.nickname": "name", "usermeta.session_tokens": "remove",
	} {
		if rules[name] != want {
			t.Errorf("the rule of %s is %q, want %q", name, rules[name], want)
		}
	}
}

// bestRule returns the place of the rule for a key, or -1. Its name can be a
// pattern. The exact name wins, and then the longest pattern.
func bestRule(rules []usedRule, key string) int {
	best := -1
	for i, rule := range rules {
		switch {
		case rule.Name == key:
			return i
		case fits(rule.Name, key) && (best < 0 || len(rule.Name) > len(rules[best].Name)):
			best = i
		}
	}
	return best
}

// M-004.AC-08
func TestReportNamesTheVersionOfTheTool(t *testing.T) {
	program := build(t, "-ldflags", "-X main.version=1.2.3")
	folder := newFolder(t, map[string]string{"dump.sql": smallDump})

	r := run(t, program, folder, "dump.sql", "-o", "copy.sql", "--report", "report.json")

	if r.code != 0 {
		t.Fatalf("exit code = %d, want 0\nstderr:\n%s", r.code, r.stderr)
	}
	if got := readReport(t, filesIn(t, folder)["report.json"]).Version; got != "1.2.3" {
		t.Errorf("version = %q, want 1.2.3", got)
	}
}

// Only the owner can read the report, as the output.
//
// M-004.AC-08
func TestReportStandsInItsOwnFileAndChangesNothingElse(t *testing.T) {
	folder := newFolder(t, map[string]string{"dump.sql": smallDump})

	r := wanonymizer(t, folder, "--report", "report.json", "dump.sql", "-o", "copy.sql")

	checkResult(t, r, result{"", "changed: wp_users (2 rows)\n" + endWarning, 0})
	info, err := os.Stat(filepath.Join(folder, "report.json"))
	if err != nil {
		t.Fatal(err)
	}
	if info.Mode() != 0o600 {
		t.Errorf("the mode of the report is %v, want -rw-------", info.Mode())
	}
	files := filesIn(t, folder)
	checkFiles(t, folder, map[string]string{"dump.sql": smallDump, "copy.sql": files["copy.sql"], "report.json": files["report.json"]})
}

// The dump would stop the run with another reason, so the run has not read
// it. The folder has an old output, an old report, and links to the dump and
// to the output.
//
// M-004.AC-08
func TestReportThatCannotBeWrittenStopsTheRunBeforeItReadsTheDump(t *testing.T) {
	cases := []struct {
		name string
		args []string
	}{
		{"existing report", []string{"-o", "new.sql", "--report", "report.json"}},
		{"dump", []string{"-o", "copy.sql", "--force", "--report", "dump.sql"}},
		{"dump in another form", []string{"-o", "copy.sql", "--force", "--report", "./dump.sql"}},
		{"symbolic link to the dump", []string{"-o", "copy.sql", "--force", "--report", "dump-link.json"}},
		{"hard link to the dump", []string{"-o", "copy.sql", "--force", "--report", "dump-hard.json"}},
		{"old output", []string{"-o", "copy.sql", "--force", "--report", "copy.sql"}},
		{"old output in another form", []string{"-o", "copy.sql", "--force", "--report", "./copy.sql"}},
		{"symbolic link to the old output", []string{"-o", "copy.sql", "--force", "--report", "copy-link.json"}},
		{"hard link to the old output", []string{"-o", "copy.sql", "--force", "--report", "copy-hard.json"}},
		{"new output", []string{"-o", "new.sql", "--report", "new.sql"}},
		{"new output in another form", []string{"-o", "new.sql", "--report", "./new.sql"}},
		{"folder", []string{"-o", "new.sql", "--force", "--report", "folder"}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			folder := newFolder(t, map[string]string{"dump.sql": unreadable, "copy.sql": "old copy", "report.json": "old report"})
			for link, file := range map[string]string{"dump-link.json": "dump.sql", "copy-link.json": "copy.sql"} {
				if err := os.Symlink(file, filepath.Join(folder, link)); err != nil {
					t.Fatal(err)
				}
			}
			for link, file := range map[string]string{"dump-hard.json": "dump.sql", "copy-hard.json": "copy.sql"} {
				if err := os.Link(filepath.Join(folder, file), filepath.Join(folder, link)); err != nil {
					t.Fatal(err)
				}
			}
			if err := os.Mkdir(filepath.Join(folder, "folder"), 0o700); err != nil {
				t.Fatal(err)
			}
			before := filesIn(t, folder)

			r := wanonymizer(t, folder, append([]string{"dump.sql"}, c.args...)...)

			if r.code != 1 || r.stdout != "" || !strings.HasPrefix(r.stderr, "wanonymizer: ") || strings.Count(r.stderr, "\n") != 1 {
				t.Errorf("result = %+v, want the exit code 1 and one line with the reason", r)
			}
			if strings.Contains(r.stderr, "unknown statement") {
				t.Errorf("the run has read the dump: %s", r.stderr)
			}
			checkFiles(t, folder, before)
		})
	}
}

// M-004.AC-08
func TestForceReplacesTheOldReport(t *testing.T) {
	folder := newFolder(t, map[string]string{"dump.sql": smallDump, "copy.sql": "old copy", "report.json": "old report"})

	r := wanonymizer(t, folder, "dump.sql", "-o", "copy.sql", "--report", "report.json", "--force")

	if r.code != 0 {
		t.Fatalf("exit code = %d, want 0\nstderr:\n%s", r.code, r.stderr)
	}
	files := filesIn(t, folder)
	if tables := readReport(t, files["report.json"]).Tables; len(tables) != 1 || tables[0].Name != "wp_users" {
		t.Errorf("the report has the tables %v, want wp_users", tables)
	}
	checkUsers(t, smallDump, files["copy.sql"], "wp_users (2 rows)")
	checkFiles(t, folder, map[string]string{"dump.sql": smallDump, "copy.sql": files["copy.sql"], "report.json": files["report.json"]})
}

// The two dumps stop after a part of the output is written, and at the end.
//
// M-004.AC-08
func TestStoppedRunLeavesNoNewReport(t *testing.T) {
	dumps := map[string]string{
		"cut dump":               strings.TrimSuffix(smallDump, ";\n"+dumpEnd),
		"dump without the users": dumpStart + createCore("options", "wp_options") + insertCore("options", "wp_options", option("admin_email", "a@post.test")) + dumpEnd,
	}
	for name, dump := range dumps {
		t.Run(name, func(t *testing.T) {
			folder := newFolder(t, map[string]string{"dump.sql": dump})
			r := wanonymizer(t, folder, "dump.sql", "-o", "copy.sql", "--report", "report.json")
			if r.code != 1 {
				t.Errorf("exit code = %d, want 1\nstderr:\n%s", r.code, r.stderr)
			}
			checkFiles(t, folder, map[string]string{"dump.sql": dump})

			old := map[string]string{"dump.sql": dump, "copy.sql": "old copy", "report.json": "old report"}
			folder = newFolder(t, old)
			r = wanonymizer(t, folder, "dump.sql", "-o", "copy.sql", "--report", "report.json", "--force")
			if r.code != 1 {
				t.Errorf("exit code with --force = %d, want 1\nstderr:\n%s", r.code, r.stderr)
			}
			checkFiles(t, folder, old)
		})
	}
}

// The output is complete, so it stays. But the user has no report, so the run
// is no success, as in D-21 of M-003.
//
// M-004.AC-08
func TestReportThatFailsAtTheEndKeepsTheOutput(t *testing.T) {
	folder := newFolder(t, map[string]string{"dump.sql": smallDump})

	r := wanonymizer(t, folder, "dump.sql", "-o", "copy.sql", "--report", "missing/report.json")

	if r.code != 1 || r.stdout != "" || !strings.Contains("\n"+r.stderr, "\nwanonymizer: missing/report.json: no such file or directory\n") {
		t.Errorf("result = %+v, want the exit code 1 and the reason", r)
	}
	copied := filesIn(t, folder)["copy.sql"]
	checkUsers(t, smallDump, copied, "wp_users (2 rows)")
	checkFiles(t, folder, map[string]string{"dump.sql": smallDump, "copy.sql": copied})
}

// M-004.AC-08
func TestReportWithoutAFileNameIsAWrongCall(t *testing.T) {
	for _, args := range [][]string{
		{"dump.sql", "-o", "copy.sql", "--report"},
		{"dump.sql", "-o", "copy.sql", "--report", ""},
		{"dump.sql", "-o", "copy.sql", "--report", "--force"},
		{"dump.sql", "--report", "report.json"},
		{"--version", "--report", "report.json"},
	} {
		t.Run(strings.Join(args, " "), func(t *testing.T) {
			files := map[string]string{"dump.sql": smallDump}
			folder := newFolder(t, files)

			r := wanonymizer(t, folder, args...)

			if r.code != 2 || r.stdout != "" || !strings.Contains(r.stderr, usageText) {
				t.Errorf("result = %+v, want the exit code 2 and the usage", r)
			}
			checkFiles(t, folder, files)
		})
	}
}
