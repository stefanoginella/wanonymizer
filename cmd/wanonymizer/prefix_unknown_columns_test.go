package main

import (
	"bytes"
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/testutil"
)

// F-11, D-26, M-002.AC-04: with --prefix, rows of a users-named table of
// another prefix whose columns are unknown also stop the run.
func TestPrefixStillStopsOnAUsersTableWithUnknownColumns(t *testing.T) {
	for _, stmt := range []string{
		"INSERT INTO `wp_users` VALUES (1);\n",
		"INSERT INTO `blog_users` VALUES (7905,'rcnry_nocols_login','$P$Brcnry.nocols.pass');\n",
	} {
		t.Run(stmt, func(t *testing.T) {
			dump := []byte(stopHeader + stmt)
			r := runCLI(t, []string{"anonymize", "--prefix", "wp2_"}, bytes.NewReader(dump), testutil.SeededReader("prefix"))
			checkFailedRun(t, r, ";")
			checkStatementError(t, r.stderr, "stdin", 3, "INSERT")
		})
	}
}
