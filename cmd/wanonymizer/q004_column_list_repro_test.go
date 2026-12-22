package main

import "testing"

// Q-010.AC-01 (supersedes Q-004.AC-02), edge (review finding F-13):
// with --prefix wp_2_, an
// options INSERT of another prefix whose column list leaves out
// option_id: the key column is option_name by the INSERT's list, not by
// the CREATE TABLE order, so the secret row leaves and the row whose
// value is a secret's name stays.
func TestQ004ColumnListedOptionsOfAnotherPrefixRemoveTheSecretRow(t *testing.T) {
	d := stopHeader + stopUsersTable + stopUsersRow + q004OptionsTable("wp_options") +
		"INSERT INTO `wp_options` (`option_name`, `option_value`, `autoload`) VALUES " +
		"('auth_key','xcnry-q4-auth-key','off'),('blogname','auth_key','on');\n"
	r, _, _ := anonymizeDump(t, d, "--prefix", "wp_2_")
	assertNoCanary(t, "stdout", r.stdout, q004Canary)
	rows := rowValues(t, r.stdout, "wp_options")
	if len(rows) != 1 || len(rows[0]) != 3 || rows[0][0] != "'blogname'" {
		t.Errorf("wp_options rows %q, want only the blogname row", rows)
	}
}
