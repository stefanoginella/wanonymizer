package main

import "testing"

// Q-021.AC-03 (Q-021 F-19): a swept value equal to the user_nicename of a
// user with an empty login and an empty email holds the slug of that row
// in wp_users, also when a row of another table with a login rule has
// neither one and comes before the users or after them. Two such users get
// two slugs. A value equal to the display name of such a user holds the new
// one.
func TestAnonymizeReplacesTheSlugOfAUserBesideRowsWithNoLogin(t *testing.T) {
	others := map[string]string{
		"wc_customer_lookup": ddl("wp_wc_customer_lookup", []string{
			"`customer_id` bigint NOT NULL", "`user_id` bigint DEFAULT NULL", "`username` varchar(60) NOT NULL",
			"`first_name` varchar(255) NOT NULL", "`last_name` varchar(255) NOT NULL", "`email` varchar(100) DEFAULT NULL",
			"`country` char(2) NOT NULL", "`postcode` varchar(20) NOT NULL", "`city` varchar(100) NOT NULL", "`state` varchar(100) NOT NULL",
		}) + insert("wp_wc_customer_lookup", "(1,NULL,'','','',NULL,'','','','')", "(2,NULL,'','','',NULL,'','','','')"),
		"signups": ddl("wp_signups", []string{
			"`signup_id` bigint NOT NULL", "`domain` varchar(200) NOT NULL", "`path` varchar(100) NOT NULL", "`title` longtext NOT NULL",
			"`user_login` varchar(60) NOT NULL", "`user_email` varchar(100) NOT NULL", "`registered` datetime NOT NULL",
			"`activated` datetime NOT NULL", "`active` tinyint NOT NULL", "`activation_key` varchar(50) NOT NULL", "`meta` longtext",
		}) + insert("wp_signups", "(1,'','','','','','2020-01-02 03:04:05','2020-01-02 03:04:05',1,'',NULL)"),
	}
	users := stopUsersTable + usersInsert(sweptUser{"", "rcnry-ghost", "", "Rcnry Ghost"}, sweptAda, sweptUser{"", "rcnry-ghost-b", "", "Rcnry Bea"})
	for name, other := range others {
		for place, tables := range map[string]string{"before": other + users, "after": users + other} {
			t.Run(name+" "+place, func(t *testing.T) {
				r, _, _ := anonymizeDump(t, stopHeader+tables+slugTable("varchar(200)", "rcnry-ghost", "rcnry-ghost-b", "Rcnry Bea"))
				rows, got := rowCells(t, r.stdout, "wp_users"), rowCells(t, r.stdout, "wp_acme_profiles")
				for i, want := range []string{rows[0][colNice].val, rows[2][colNice].val, rows[2][colName].val} {
					if v := got[i][0].val; v != want || want == "" {
						t.Errorf("profile of row %d = %q, want %q of the users table", i+1, v, want)
					}
				}
				if a, b := rows[0][colNice].val, rows[2][colNice].val; a == b {
					t.Errorf("two users got the slug %q", a)
				}
			})
		}
	}
}
