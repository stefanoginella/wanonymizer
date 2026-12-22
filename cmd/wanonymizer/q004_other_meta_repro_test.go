package main

import (
	"testing"
)

// Q-010.AC-01 (supersedes Q-004.AC-02), edge (review finding F-14):
// with --prefix, a keys table
// of another prefix that is not an options or sitemeta table (here
// wp_postmeta) is a table without a rule: a row whose key is on
// core.yaml's secret list, such as a plugin's secret_key meta key,
// stays in the output with its value, not swept by its key's name: only
// the options and sitemeta tables of another prefix lose secrets by
// their keys.
func TestQ004OtherPrefixPostmetaKeepsSecretNamedRow(t *testing.T) {
	dump := stopHeader + stopUsersTable + stopUsersRow +
		"CREATE TABLE `wp_postmeta` (`meta_id` bigint, `post_id` bigint, `meta_key` varchar(255), `meta_value` longtext);\n" +
		"INSERT INTO `wp_postmeta` VALUES (1,5,'secret_key','plugin-meta-value'),(2,5,'acme_color','blue');\n"
	r, _, _ := anonymizeDump(t, dump, "--prefix", "wp_2_")
	rows := rowValues(t, r.stdout, "wp_postmeta")
	if len(rows) != 2 {
		t.Fatalf("wp_postmeta: %d rows, want 2 (the secret_key meta row kept): %q", len(rows), rows)
	}
	q004AssertRow(t, "wp_postmeta", rows, "1", "5", "'secret_key'", "'plugin-meta-value'")
}
