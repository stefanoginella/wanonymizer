package main_test

import "testing"

// M-004.AC-06 (F-05)
func TestTableThatTheDumpMakesAgainHasItsOwnLines(t *testing.T) {
	options := func(rows ...rowOf) string {
		return "DROP TABLE IF EXISTS `wp_options`;\n" + createCore("options", "wp_options") + insertCore("options", "wp_options", rows...)
	}
	dump := withUsers(
		options(option("acme_color", "blue"), option("_transient_acme", "1")),
		options(option("acme_color", "red"), option("blogname", "News"), option("widget_rss", "no list")),
	)

	_, printed := anonymize(t, dump)

	checkText(t, printed, "changed: wp_users (2 rows)\n"+
		"changed: wp_options (2 rows, 1 removed)\n"+
		"changed: wp_options (3 rows)\n"+
		"not changed, no rule: option acme_color in wp_options\n"+
		"not changed, no rule: option acme_color in wp_options\n"+
		"emptied, not readable: option widget_rss in wp_options (1 value)\n"+
		endWarning+"check: 2 options, 1 value that was not readable\n")
}

// A dump makes a view two times, because another view can need it. What stands
// first is only a placeholder.
//
// M-004.AC-06 (F-05)
func TestViewHasOneLineAlsoAfterAPlaceholder(t *testing.T) {
	const view = "CREATE VIEW `wp_open` AS select `wp_users`.`ID` AS `ID` from `wp_users`;\n"
	const table = "CREATE TABLE `wp_open` (\n`ID` bigint unsigned\n);\n"
	for _, c := range []struct{ name, before, lines string }{
		{"view of mysqldump", "/*!50001 CREATE VIEW `wp_open` AS SELECT 1 AS `ID`*/;\n/*!50001 DROP VIEW IF EXISTS `wp_open`*/;\n", ""},
		{"table of phpMyAdmin", table + "DROP TABLE IF EXISTS `wp_open`;\n", ""},
		{"table with rows of an earlier export", table + "INSERT INTO `wp_open` VALUES (1);\nDROP TABLE IF EXISTS `wp_open`;\n",
			"emptied, no rule: wp_open (1 row removed)\n"},
	} {
		t.Run(c.name, func(t *testing.T) {
			_, printed := anonymize(t, withUsers(c.before+view))

			checkText(t, printed, "changed: wp_users (2 rows)\n"+c.lines+"not changed: view wp_open\n"+endWarning+"check: 1 view\n")
		})
	}
}
