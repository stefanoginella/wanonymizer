package main

import (
	"bytes"
	"path/filepath"
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/testutil"
)

// F-09, D-21, D-25: a CREATE TABLE ... LIKE is named in both reports,
// also with no rows, and copies the known columns of its source, so an
// INSERT without a column list into a LIKE copy of a users table is
// matched and replaced like its source.
func TestCreateTableLikeIsReportedAndKeepsTheSourceColumns(t *testing.T) {
	dump := stopHeader + stopUsersTable +
		"CREATE TABLE `wp_acme_log` (\n  `id` int NOT NULL\n);\n" +
		"CREATE TABLE `wp_acme_log_copy` LIKE `wp_acme_log`;\n" +
		"CREATE TABLE `wpcopy_users` (LIKE `wp_users`);\n" +
		"INSERT INTO `wpcopy_users` VALUES (7901,'rcnry_like_login','$P$Brcnry.like.pass'," +
		"'rcnry-like-nice','rcnry.like@mail.test','https://rcnry-like.test','2019-03-04 05:06:07'," +
		"'1700000000:rcnry-like-key',0,'Rcnry Like Display');\n"
	reportFile := filepath.Join(t.TempDir(), "report.json")
	r := runCLI(t, []string{"anonymize", "--report", reportFile}, bytes.NewReader([]byte(dump)), testutil.SeededReader("like"))
	mustExit(t, r, 0)
	assertNoCanary(t, "stdout", r.stdout, ruledCanary)
	rep := decodeReport(t, readFile(t, reportFile))

	without := map[string]int{}
	for _, w := range rep.TablesWithoutRule {
		without[w.Name] = w.RowsRemoved
	}
	for _, name := range []string{"wp_acme_log", "wp_acme_log_copy"} {
		if n, ok := without[name]; !ok || n != 0 {
			t.Errorf("tables_without_rule: %s with %d rows removed (listed %v), want 0 rows", name, n, ok)
		}
		if !hasLineWith(r.stderr, "table without a rule "+name+":", "0 rows removed") {
			t.Errorf("the text report has no line for %s with 0 rows removed; stderr:\n%s", name, r.stderr)
		}
	}
	rows := map[string]int{}
	for _, u := range rep.UsersTables {
		rows[u.Name] = u.Rows
	}
	if rows["wpcopy_users"] != 1 || rows["wp_users"] != 0 || len(rows) != 2 {
		t.Errorf("users_tables rows = %v, want wp_users 0 and wpcopy_users 1", rows)
	}
}
