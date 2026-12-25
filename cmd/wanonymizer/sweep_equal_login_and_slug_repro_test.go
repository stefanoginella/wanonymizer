package main

import "testing"

// Q-021.AC-03 (Q-021 F-10, D-16): under a name with the word nicename, a value that is
// both the login and the slug of a user holds the new slug.
func TestAnonymizeGivesTheNewSlugWhenItEqualsTheLogin(t *testing.T) {
	u := sweptUser{"rcnryjane", "rcnryjane", "rcnry.jane@mail.test", "Rcnry Jane"}
	in := stopHeader + stopUsersTable + usersInsert(u) + optionsDDL("wp_options") +
		insert("wp_options", "(1,'acme_user_nicename','rcnryjane','no')")
	r, _, _ := anonymizeDump(t, in)
	n := newUsers(t, r.stdout, u)[0]
	if got := keyValues(t, r.stdout, "wp_options", 1, 2)["acme_user_nicename"]; got != n.nicename {
		t.Errorf("acme_user_nicename = %q, want the new slug %q (new login %q)", got, n.nicename, n.login)
	}
}
