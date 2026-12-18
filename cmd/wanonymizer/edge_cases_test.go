package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/dump"
	"github.com/stefanoginella/wanonymizer/internal/testutil"
)

// rowValues returns the raw value tokens of each row of table in the
// dump out, which must read back.
func rowValues(t *testing.T, out []byte, table string) [][]string {
	t.Helper()
	rd := dump.NewReader(bytes.NewReader(out), "out.sql")
	var rows [][]string
	for {
		tok, err := rd.Next()
		if errors.Is(err, io.EOF) {
			return rows
		}
		if err != nil {
			t.Fatalf("the output does not read back: %v", err)
		}
		if tok.Stmt == nil || tok.Stmt.Class != dump.ClassInsert || tok.Stmt.Table != table {
			continue
		}
		switch {
		case tok.Type == dump.TokRowOpen:
			rows = append(rows, nil)
		case tok.Column >= 0:
			rows[len(rows)-1] = append(rows[len(rows)-1], string(tok.Raw))
		}
	}
}

// anonymizeDump runs anonymize on dump as a FILE with --report, and
// returns the result and the decoded report.
func anonymizeDump(t *testing.T, dump string, args ...string) (result, jsonReport, []byte) {
	t.Helper()
	reportFile := filepath.Join(t.TempDir(), "report.json")
	r := runDump(t, append([]string{"anonymize", "--report", reportFile}, args...), []byte(dump), testutil.SeededReader(t.Name()))
	mustExit(t, r, 0)
	raw := readFile(t, reportFile)
	return r, decodeReport(t, raw), raw
}

// The columns of stopUsersTable, by position.
const (
	colLogin = 1
	colPass  = 2
	colNice  = 3
	colEmail = 4
	colName  = 9
)

// F-17 (a), M-004.AC-01 (supersedes M-003.AC-08) and M-002 D-10: an empty or NULL user_login,
// user_nicename, and user_pass stays as it is; a row without a login
// takes its identity from its email, compared without case, and a row
// with neither from a row counter, so that each still gets its own
// slug and display name.
func TestEmptyAndNullValuesStayAndLoginlessRowsGetAnIdentity(t *testing.T) {
	rows := []string{
		"(1,'','$P$Brcnry.p1','rcnry-n1','rcnry.same@mail.test','','2019-03-04 05:06:07','',0,'Rcnry One')",
		"(2,NULL,'','rcnry-n1','RCNRY.Same@mail.test','','2019-03-04 05:06:07','',0,'Rcnry Two')",
		"(3,'',NULL,NULL,'','','2019-03-04 05:06:07','',0,'Rcnry Three')",
		"(4,'','$P$Brcnry.p4','rcnry-n4','','','2019-03-04 05:06:07','',0,'Rcnry Four')",
		"(5,'','$P$Brcnry.p5','rcnry-n5','','','2019-03-04 05:06:07','',0,'Rcnry Five')",
		"(6,'rcnry_six','','','rcnry.six@mail.test','','2019-03-04 05:06:07','',0,'Rcnry Six')",
	}
	dump := stopHeader + stopUsersTable + "INSERT INTO `wp_users` VALUES " + strings.Join(rows, ",") + ";\n"
	r, _, _ := anonymizeDump(t, dump)
	assertNoCanary(t, "stdout", r.stdout, ruledCanary)
	got := rowValues(t, r.stdout, "wp_users")
	if len(got) != len(rows) {
		t.Fatalf("%d rows in the output, want %d", len(got), len(rows))
	}
	for _, c := range []struct {
		row, col int
		want     string
	}{
		{0, colLogin, "''"}, {1, colLogin, "NULL"}, {2, colLogin, "''"},
		{1, colPass, "''"}, {2, colPass, "NULL"}, {5, colPass, "''"},
		{2, colNice, "NULL"}, {5, colNice, "''"},
		{2, colEmail, "''"},
	} {
		if v := got[c.row][c.col]; v != c.want {
			t.Errorf("row %d column %d = %s, want %s as it was", c.row+1, c.col, v, c.want)
		}
	}
	// One email in two cases: one identity.
	if got[0][colNice] != got[1][colNice] || got[0][colName] != got[1][colName] || got[0][colEmail] != got[1][colEmail] {
		t.Errorf("rows 1 and 2 share an email but got %s %s %s and %s %s %s", got[0][colNice], got[0][colName], got[0][colEmail],
			got[1][colNice], got[1][colName], got[1][colEmail])
	}
	// Neither a login nor an email: an identity per row.
	if got[3][colNice] == got[4][colNice] || got[3][colNice] == got[0][colNice] {
		t.Errorf("rows 4 and 5 have neither login nor email but share the slug %s (row 1: %s)", got[3][colNice], got[0][colNice])
	}
}

// F-17 (b), M-004.AC-01 (supersedes M-003.AC-08) and M-002 D-07: a users table that the dump gives only
// through its INSERT's column list, with no CREATE TABLE, is matched,
// and its values are replaced.
func TestAUsersTableKnownOnlyFromItsColumnListIsReplaced(t *testing.T) {
	dump := stopHeader + "INSERT INTO `wp_users` (`ID`, `user_login`, `user_pass`, `user_nicename`, `user_email`, " +
		"`user_url`, `user_registered`, `user_activation_key`, `user_status`, `display_name`) VALUES " +
		"(7901,'rcnry_list_login','$P$Brcnry.list.pass','rcnry-list-nice','rcnry.list@mail.test','https://rcnry-list.test'," +
		"'2019-03-04 05:06:07','1700000000:rcnry-list-key',0,'Rcnry List Display');\n"
	r, rep, _ := anonymizeDump(t, dump)
	assertNoCanary(t, "stdout", r.stdout, ruledCanary)
	if len(rep.UsersTables) != 1 || rep.UsersTables[0].Name != "wp_users" || rep.UsersTables[0].Rows != 1 ||
		!sameSet(rep.UsersTables[0].Replaced, replacedColumns) {
		t.Errorf("users_tables = %+v, want wp_users with 1 row and the replaced columns", rep.UsersTables)
	}
}

// F-17 (c, d), D-21 and M-004.AC-07 (supersedes M-002.AC-03): a
// declared table with no rows is in both reports with 0 rows; the rows
// of a table split over several INSERTs are summed: a table without a
// rule lists its rows swept and none removed (M-004 D-01).
func TestReportsListEmptyTablesAndSumSplitInserts(t *testing.T) {
	row := func(id string) string {
		return "(" + id + ",'rcnry_l" + id + "','$P$Brcnry','rcnry-n" + id + "','rcnry." + id + "@mail.test','','2019-03-04 05:06:07','',0,'Rcnry')"
	}
	other := "CREATE TABLE `wp_acme_log` (\n  `id` int NOT NULL,\n  `note` text\n);\n"
	dump := stopHeader + stopUsersTable + other +
		"CREATE TABLE `blog_users` LIKE `wp_users`;\n" +
		"CREATE TABLE `wp_acme_empty` (\n  `id` int NOT NULL\n);\n" +
		"INSERT INTO `wp_users` VALUES " + row("1") + "," + row("2") + ";\n" +
		"INSERT INTO `wp_acme_log` VALUES (1,'xcnry');\n" +
		"INSERT INTO `wp_users` VALUES " + row("3") + "," + row("4") + "," + row("5") + ";\n" +
		"INSERT INTO `wp_acme_log` VALUES (2,'xcnry'),(3,'xcnry');\n"
	r, rep, _ := anonymizeDump(t, dump)

	users := map[string]int{}
	for _, u := range rep.UsersTables {
		users[u.Name] = u.Rows
	}
	if len(users) != 2 || users["wp_users"] != 5 || users["blog_users"] != 0 {
		t.Errorf("users_tables rows = %v, want wp_users 5 and blog_users 0", users)
	}
	checkTablesWithoutRule(t, rep, []tableWithoutRule{
		{name: "wp_acme_log", rows: 3, changed: &jsonCounts{}},
		{name: "wp_acme_empty", rows: 0, changed: &jsonCounts{}},
	}, false)
	for _, line := range []string{"users table wp_users: 5 rows", "users table blog_users: 0 rows"} {
		if !hasLinePrefix(r.stderr, line) {
			t.Errorf("the text report has no line %q; stderr:\n%s", line, r.stderr)
		}
	}
	lines := strings.Split(string(r.stderr), "\n")
	for name, rows := range map[string]int{"wp_acme_log": 3, "wp_acme_empty": 0} {
		if !countsLine(lines, []string{name}, []string{"swept"}, rows, &jsonCounts{}) {
			t.Errorf("the text report has no line that names %s, says swept, and holds its %d rows; stderr:\n%s", name, rows, r.stderr)
		}
	}
}

// F-17 (e), M-002.AC-04: a users row whose number of values differs from
// its CREATE TABLE, more or fewer, stops the run.
func TestAUsersRowWithAnotherValueCountStops(t *testing.T) {
	for name, row := range map[string]string{
		"one value more":  strings.Replace(stopUsersRow, "'Rcnry Stop Display')", "'Rcnry Stop Display','rcnry_extra')", 1),
		"one value fewer": strings.Replace(stopUsersRow, ",'Rcnry Stop Display')", ")", 1),
	} {
		t.Run(name, func(t *testing.T) {
			file := dumpFile(t, []byte(stopHeader+stopUsersTable+row))
			r := runCLI(t, []string{"anonymize", file}, nil, testutil.SeededReader(name))
			checkFailedRun(t, r, ";")
			checkStatementError(t, r.stderr, file, 16, "INSERT")
			if !bytes.Contains(r.stderr, []byte("a row whose number of values differs from its CREATE TABLE")) {
				t.Errorf("stderr does not give the reason; stderr:\n%s", r.stderr)
			}
		})
	}
}

// F-17 (f), M-004.AC-07 (supersedes M-002.AC-03) and D-13: the
// not-checked lines say what the run did not check, each line only when
// it applies, in both reports: with a plugin column and a table without
// a rule, what the sweep does not find, and no longer that rows were
// removed or columns kept unchecked; each users table's column lists
// are JSON arrays, also when empty.
func TestTheNotCheckedLinesSayWhatTheRunDidNotCheck(t *testing.T) {
	// The topic of each line: a phrase that only that line holds.
	const (
		other      = "every other table"
		statements = "Statements without rows"
		linked     = "/?author=<ID>"
		display    = "another row's original display_name" // D-30
	)
	plugin := strings.Replace(stopUsersTable, "  PRIMARY KEY", "  `acme_note` text,\n  PRIMARY KEY", 1)
	pluginRow := strings.Replace(stopUsersRow, "'Rcnry Stop Display')", "'Rcnry Stop Display','kcnry')", 1)
	for _, c := range []struct {
		name, dump string
		topics     []string
	}{
		{"a users table only", stopHeader + stopUsersTable + stopUsersRow,
			[]string{other, linked, display, statements}},
		{"a plugin column and a table without a rule", stopHeader + plugin + pluginRow +
			"CREATE TABLE `wp_acme` (`id` int);\nINSERT INTO `wp_acme` VALUES (1);\n",
			[]string{other, linked, display, statements}},
		{"no users table", stopHeader + "CREATE TABLE `wp_acme` (`id` int);\n",
			[]string{other, statements}},
	} {
		t.Run(c.name, func(t *testing.T) {
			r, rep, raw := anonymizeDump(t, c.dump)
			if c.name == "a plugin column and a table without a rule" {
				checkSweepLimits(t, rep.NotChecked, false)
			}
			for _, topic := range c.topics {
				n := 0
				for _, line := range rep.NotChecked {
					if strings.Contains(line, topic) {
						n++
					}
				}
				if n != 1 {
					t.Errorf("%d not_checked lines say %q, want 1: %q", n, topic, rep.NotChecked)
				}
			}
			for _, line := range rep.NotChecked {
				if !strings.Contains(string(r.stderr), "  - "+line+"\n") {
					t.Errorf("the text report does not list %q", line)
				}
			}
			var tree struct {
				UsersTables []map[string]json.RawMessage `json:"users_tables"`
			}
			if err := json.Unmarshal(raw, &tree); err != nil {
				t.Fatal(err)
			}
			for _, u := range tree.UsersTables {
				for _, key := range []string{"replaced", "emptied", "kept", "swept"} {
					if v, ok := u[key]; !ok || !bytes.HasPrefix(bytes.TrimSpace(v), []byte("[")) {
						t.Errorf("users table %s: %s is %s, want a JSON array", u["name"], key, v)
					}
				}
			}
		})
	}
}

// F-17 (g), M-004.AC-07 (supersedes M-002.AC-03; D-12): the text report
// labels each column class of a users table with its name, swept for a
// column that the pack does not name.
func TestTheTextReportLabelsEachColumnClass(t *testing.T) {
	plugin := strings.Replace(stopUsersTable, "  PRIMARY KEY", "  `acme_note` text,\n  PRIMARY KEY", 1)
	row := strings.Replace(stopUsersRow, "'Rcnry Stop Display')", "'Rcnry Stop Display','kcnry')", 1)
	r, _, _ := anonymizeDump(t, stopHeader+plugin+row)
	for label, col := range map[string]string{
		"replaced": "user_login", "emptied": "user_activation_key", "kept": "user_registered", "swept": "acme_note",
	} {
		if !hasLineWith(r.stderr, "  "+label+": ", col) {
			t.Errorf("the text report has no line %q with %s; stderr:\n%s", "  "+label+": ", col, r.stderr)
		}
	}
}

// F-17 (h), M-002.AC-04: a failed run with --report leaves no report
// file and no temporary file of it, and its stderr holds no value.
func TestAFailedRunWithReportLeavesNoReportFile(t *testing.T) {
	for _, c := range stopCases() {
		t.Run(c.name, func(t *testing.T) {
			dump := []byte(c.before + c.stmt)
			for _, withO := range []bool{false, true} {
				dir := t.TempDir()
				args := []string{"anonymize", "--report", filepath.Join(dir, "report.json")}
				if withO {
					args = append(args, "-o", filepath.Join(dir, "out.sql"))
				}
				r := runDump(t, args, dump, testutil.SeededReader(c.name))
				if r.code != 1 {
					t.Errorf("exit code %d, want 1", r.code)
				}
				assertNoCanary(t, "stderr", r.stderr, ruledCanary, keptCanary)
				assertEmptyDir(t, dir)
			}
		})
	}
}

// F-17, D-15 and D-14: an error without a line reads
// "wanonymizer: <input>: <reason>", and the failure output ends with the
// comment line of D-14 and the line that makes an import fail.
func TestTheErrorWithoutALineAndTheFailureLinesHaveTheirForm(t *testing.T) {
	gz := gzipMembers(t, []byte(stopBase+strings.Repeat(stopUsersRow, 50)), "")
	cut := writeFile(t, t.TempDir(), "cut.sql.gz", gz[:len(gz)/2])
	r := runCLI(t, []string{"anonymize", cut}, nil, testutil.SeededReader("read"))
	if !hasLinePrefix(r.stderr, "wanonymizer: "+cut+": cannot read the input: ") {
		t.Errorf("the read error is not \"wanonymizer: <input>: <reason>\"; stderr:\n%s", r.stderr)
	}
	const tail = "\n-- wanonymizer: the run failed; this dump is incomplete\nwanonymizer: run failed, dump incomplete;\n"
	if !bytes.HasSuffix(r.stdout, []byte(tail)) {
		t.Errorf("stdout does not end in the failure lines of D-14; its end:\n%q", r.stdout[max(0, len(r.stdout)-120):])
	}
}
