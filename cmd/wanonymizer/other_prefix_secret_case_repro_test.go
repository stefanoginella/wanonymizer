package main

import (
	"slices"
	"testing"
)

// Q-010.AC-01 (supersedes Q-004.AC-02), edge (review finding F-15):
// with --prefix wp_2_, a
// secret key in another case in an options or sitemeta table of another
// prefix (MySQL's _ci collation makes WordPress read AUTH_KEY as
// auth_key) is still a WordPress secret: its row leaves the output, and
// the table's other rows stay.
func TestSecretKeyInAnotherCaseOfAnotherPrefixIsRemoved(t *testing.T) {
	d := stopHeader + stopUsersTable + stopUsersRow +
		q004OptionsTable("wp_options") +
		"INSERT INTO `wp_options` VALUES (1,'AUTH_KEY','xcnry-q4-upper-auth-key','off')," +
		"(2,'blogname','Kcnry Blog','on'),(3,'Mailserver_Pass','xcnry-q4-mixed-pass','off')," +
		"(4,'Secure_Auth_Salt','xcnry-q4-mixed-salt','off');\n" +
		q004SitemetaTable +
		"INSERT INTO `wp_sitemeta` VALUES (1,1,'site_name','Kcnry Network')," +
		"(2,1,'NONCE_SALT','xcnry-q4-upper-nonce-salt'),(3,1,'Secret_Key','xcnry-q4-mixed-secret');\n"
	r, _, _ := anonymizeDump(t, d, "--prefix", "wp_2_")
	assertNoCanary(t, "stdout", r.stdout, q004Canary)
	for _, c := range []struct {
		table  string
		keyCol int
		want   []string
	}{
		{"wp_options", 1, []string{"'blogname'"}},
		{"wp_sitemeta", 2, []string{"'site_name'"}},
	} {
		var keys []string
		for _, row := range rowValues(t, r.stdout, c.table) {
			if len(row) > c.keyCol {
				keys = append(keys, row[c.keyCol])
			}
		}
		if !slices.Equal(keys, c.want) {
			t.Errorf("%s: the keys of the rows in the output are %q, want %q", c.table, keys, c.want)
		}
	}
}
