package main

import (
	"strings"
	"testing"
)

// Q-021.AC-03 (Q-021 F-19): a swept value equal to the user_nicename of a
// user with an empty login and an empty email holds the slug of that row
// in wp_users, also when more than one table holds such rows.
func TestAnonymizeReplacesTheSlugOfAUserWithNoLoginAndNoEmail(t *testing.T) {
	ghosts := []sweptUser{{"", "rcnry-ghost", "", "Rcnry Ghost"}, {"", "", "", "Rcnry None"}, {"", "rcnry-ghost-b", "", "Rcnry Ghost Bea"}}
	other := strings.ReplaceAll(stopUsersTable+usersInsert(ghosts[1], sweptUser{"", "rcnry-ghost-c", "", "Rcnry Ghost Cid"}), "wp_users", "old_users")
	in := stopHeader + stopUsersTable + usersInsert(append([]sweptUser{sweptAda}, ghosts...)...) + other +
		slugTable("varchar(200)", sweptAda.nicename, "rcnry-ghost", "rcnry-ghost-b", "rcnry-ghost-c")
	for _, style := range []string{"realistic", "synthetic"} {
		t.Run(style, func(t *testing.T) {
			r, _, _ := anonymizeDump(t, in, styleFlag(style)...)
			users, got := rowCells(t, r.stdout, "wp_users"), rowCells(t, r.stdout, "wp_acme_profiles")
			want := []string{users[0][colNice].val, users[1][colNice].val, users[3][colNice].val, rowCells(t, r.stdout, "old_users")[1][colNice].val}
			for i, w := range want {
				if v := got[i][0].val; v != w || w == "" {
					t.Errorf("profile of row %d = %q, want the new slug %q of the users table", i+1, v, w)
				}
			}
		})
	}
}
