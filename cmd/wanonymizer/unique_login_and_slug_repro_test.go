package main

import "testing"

// Q-021 F-15 (D-17, M-004 D-29): the login and the slug of one user stay two different values in
// a UNIQUE column, in both styles, or the import of the copy fails.
func TestAnonymizeKeepsALoginAndASlugOfOneUserDistinctInAUniqueColumn(t *testing.T) {
	const login, slug = "rcnry_ada", "rcnry-ada-mail-test"
	user := insert("wp_users", "(1,"+sqlStr(login)+","+sqlStr("x")+","+sqlStr(slug)+","+sqlStr("rcnry.ada@mail.test")+
		","+sqlStr("")+","+sqlStr("2020-01-02 03:04:05")+","+sqlStr("")+",0,"+sqlStr("Rcnry Ada Lovelace")+")")
	for _, style := range []string{"synthetic", "realistic"} {
		for _, col := range []string{"username", "handle"} {
			t.Run(style+" "+col, func(t *testing.T) {
				in := stopHeader + stopUsersTable + user +
					ddl("wp_acme_logins", []string{"`id` int NOT NULL", "`" + col + "` varchar(200) NOT NULL"}, "UNIQUE KEY `u` (`"+col+"`)") +
					insert("wp_acme_logins", "(1,"+sqlStr(login)+")", "(2,"+sqlStr(slug)+")")
				r, _, _ := anonymizeDump(t, in, "--style", style)
				rows := rowCells(t, r.stdout, "wp_acme_logins")
				if len(rows) != 2 {
					t.Fatalf("%d rows, want 2", len(rows))
				}
				if rows[0][1].val == rows[1][1].val {
					t.Errorf("the login and the slug both became %q in a UNIQUE column", rows[0][1].val)
				}
				if want := rowCells(t, r.stdout, "wp_users")[0][colLogin].val; rows[0][1].val != want {
					t.Errorf("the login became %q, want %q as in wp_users", rows[0][1].val, want)
				}
			})
		}
	}
}
