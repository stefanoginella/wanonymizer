package main

import (
	"path/filepath"
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/testutil"
)

// F-09, D-21, AC-03: a users-named CREATE TABLE ... LIKE of an unknown
// source, with no rows, is listed in both reports as a table without a rule.
func TestCreateTableLikeOfUnknownSourceUsersNamedIsReported(t *testing.T) {
	dump := stopHeader + stopUsersTable +
		"CREATE TABLE `wpcopy_users` LIKE `otherdb`.`wp_users`;\n"
	reportFile := filepath.Join(t.TempDir(), "report.json")
	r := runDump(t, []string{"anonymize", "--report", reportFile}, []byte(dump), testutil.SeededReader("likeunknown"))
	mustExit(t, r, 0)
	rep := decodeReport(t, readFile(t, reportFile))
	found := false
	for _, w := range rep.TablesWithoutRule {
		if w.Name == "wpcopy_users" && w.RowsRemoved == 0 {
			found = true
		}
	}
	if !found {
		t.Errorf("tables_without_rule has no wpcopy_users with 0 rows: %+v", rep.TablesWithoutRule)
	}
	if !hasLineWith(r.stderr, "table without a rule wpcopy_users:", "0 rows removed") {
		t.Errorf("the text report has no line for wpcopy_users; stderr:\n%s", r.stderr)
	}
}
