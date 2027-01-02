//go:build sites

package main

import (
	"regexp"
	"testing"
)

// One run for all cases, because a run is expensive. Each change is easy to
// miss:
//
//   - a table has lost its primary key and has a second row with an old key
//   - a text key has another letter case, so the database finds the old one
//   - bytes that are no text, and a number that the database prints with only
//     six digits
//   - a column is gone
//   - a serialized value is empty, and the list does not name it. In the same
//     run, two JSON values are empty that the list names.
//   - the name of an option is an email, or holds a hash. The output must
//     not show this part, and no text of a key.
//
// M-004.AC-11
func TestChangeThatIsEasyToMissIsNamedWithoutAPersonalValue(t *testing.T) {
	t.Parallel()
	const export = "latin1-phpmyadmin"
	const hash = "5f2b1c9e8a7d4f6039b8c7d6e5f4a3b2"
	options := func(value string) string {
		return "INSERT INTO `wp_options` (`option_name`, `option_value`, `autoload`) VALUES ('olga@shop.example', " +
			quoted(value) + ", 'off'), ('acme_" + hash + "', " + quoted(value) + ", 'off');\n"
	}
	unchanged := readExport(t, export) + `
CREATE TABLE wp_coupons (code varchar(20) NOT NULL, amount int, PRIMARY KEY (code));
INSERT INTO wp_coupons VALUES ('spring', 5);
CREATE TABLE wp_members (email varchar(99) NOT NULL, level int, PRIMARY KEY (email));
INSERT INTO wp_members VALUES ('olga@shop.example', 1);
CREATE TABLE wp_files (id int NOT NULL, data blob, size float, note text, PRIMARY KEY (id));
INSERT INTO wp_files VALUES (7, X'ff00c3', 1234570, 'A note');
` + options("old") + "-- end\n"
	changed := readExport(t, export) + `
CREATE TABLE wp_coupons (code varchar(20) NOT NULL, amount int);
INSERT INTO wp_coupons VALUES ('spring', 5), ('spring', 9);
CREATE TABLE wp_members (email varchar(99) NOT NULL, level int, PRIMARY KEY (email));
INSERT INTO wp_members VALUES ('Olga@shop.example', 1);
CREATE TABLE wp_files (id int NOT NULL, data blob, size float, PRIMARY KEY (id));
INSERT INTO wp_files VALUES (7, X'ff00c4', 1234571);
UPDATE wp_postmeta SET meta_value = '' WHERE meta_key = 'contact_serialized';
UPDATE wp_posts SET post_content = '' WHERE post_type = 'user_request';
` + options("new") + "-- end\n"
	takeSlot(t)

	r := sitecheck(t, "-build", buildOf(export), coreSite,
		writeFile(t, "unchanged.sql", unchanged), writeFile(t, "changed.sql", changed))

	got := parseReport(t, "changed.sql", r)
	checkFailed(t, got, r, "expected changes", "readable values", "structure")
	if lines := got.detailsOf("failed: readable values"); len(lines) != 1 {
		t.Errorf("%d values are not readable, want 1:\n%s", len(lines), r.stdout)
	}
	for _, want := range []string{
		`\bcoupons\b.*\bnew\b`,
		`\bmembers\b.*\bmissing\b`,
		`\bmembers\b.*\bnew\b`,
		`\bfiles\.data\b`,
		`\bfiles\.size\b`,
		`\bfiles\.note\b.*\bmissing\b`,
		`\bpostmeta\.meta_value\b.*\bcontact_serialized\b`,
		`\boptions\.option_value\b.* \(\*\)`,
		`\boptions\.option_value\b.* \(acme_\*\)`,
	} {
		checkLine(t, r, `^failed: expected changes: .*`+want)
	}
	if regexp.MustCompile(`(?i)shop\.example|` + hash + `|spring`).MatchString(r.stdout + r.stderr) {
		t.Errorf("the output holds a text of a key or a name:\n%s%s", r.stdout, r.stderr)
	}
}
