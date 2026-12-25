package main

import (
	"strings"
	"testing"
)

// Q-021.AC-03 (Q-021 F-27): a swept value that equals a user's user_nicename holds
// the user's new slug, also when user_nicename comes after every other
// column of the users row: in the table itself, and in the column list
// of the INSERT.
func TestAnonymizeReplacesTheSlugOfAUserWhenItIsTheLastColumn(t *testing.T) {
	const slugColumn = "  `user_nicename` varchar(50) NOT NULL DEFAULT '',\n"
	if !strings.Contains(stopUsersTable, slugColumn) {
		t.Fatal("stopUsersTable has no user_nicename line to move")
	}
	slugLastTable := strings.Replace(strings.Replace(stopUsersTable, slugColumn, "", 1),
		"  PRIMARY KEY", slugColumn+"  PRIMARY KEY", 1)
	row := "(1," + sqlStr(sweptAda.login) + ",'$P$Brcnry.pass.1'," + sqlStr(sweptAda.email) +
		",'','2020-01-02 03:04:05','',0," + sqlStr(sweptAda.name) + "," + sqlStr(sweptAda.nicename) + ")"
	const slugAt = 9 // user_nicename in row

	for name, users := range map[string]string{
		"table": slugLastTable + insert("wp_users", row),
		"column list": stopUsersTable + "INSERT INTO `wp_users` (`ID`, `user_login`, `user_pass`, `user_email`, `user_url`, " +
			"`user_registered`, `user_activation_key`, `user_status`, `display_name`, `user_nicename`) VALUES " + row + ";\n",
	} {
		t.Run(name, func(t *testing.T) {
			r, _, _ := anonymizeDump(t, stopHeader+users+slugTable("varchar(200)", sweptAda.nicename))
			slug := rowCells(t, r.stdout, "wp_users")[0][slugAt].val
			if slug == "" || slug == sweptAda.nicename {
				t.Fatalf("user_nicename = %q, want a new slug", slug)
			}
			if got := rowCells(t, r.stdout, "wp_acme_profiles")[0][0].val; got != slug {
				t.Errorf("profile = %q, want the user's new slug %q", got, slug)
			}
		})
	}
}
