package main_test

import "testing"

// A person who can choose a name in the dump could change the screen of a
// terminal with it, add a line to the text, or turn the order of the letters
// around. Each line that can hold such a name has one here.
//
// M-004.AC-06 (F-36)
func TestNameWithUnprintableCharactersIsShownWithEscapesInEachLine(t *testing.T) {
	const odd, shown = "\n\x1b[2J\x7f\u009b\u202eé", `\n\x1b[2J\x7f\u009b\u202eé`
	dump := withUsers(
		createUsers("wp_old_users"+odd, "`acme_note"+odd+"` text"),
		// Two tables of one kind, so the line of an option names its table.
		createCore("options", "wp_options"+odd), insertCore("options", "wp_options"+odd,
			option("acme_color", "blue"), option("_transient_acme", "1")),
		createCore("options", "wp_2_options"+odd), insertCore("options", "wp_2_options"+odd,
			option("widget_rss", "no list")),
		"CREATE TABLE `wp_notes"+odd+"` (\n  `id` int NOT NULL\n) ENGINE=InnoDB;\n",
		"DELIMITER ;;\n"+
			"CREATE TRIGGER `acme_log"+odd+"` AFTER INSERT ON `wp_users` FOR EACH ROW BEGIN\n"+
			"  SET @last = NEW.ID;\nEND ;;\n"+
			"DELIMITER ;\n",
		"CREATE VIEW `acme_logins"+odd+"` AS select `wp_users`.`ID` AS `ID` from `wp_users`;\n",
	)

	_, printed := anonymize(t, dump)

	want := "changed: wp_users (2 rows)\n" +
		"changed: wp_options" + shown + " (2 rows, 1 removed)\n" +
		"changed: wp_2_options" + shown + " (1 row)\n" +
		"kept by its rules: wp_old_users" + shown + " (0 rows)\n" +
		"emptied, no rule: wp_notes" + shown + " (0 rows removed)\n" +
		"not changed, no rule: column wp_old_users" + shown + ".acme_note" + shown + "\n" +
		"not changed, no rule: option acme_color in wp_options" + shown + "\n" +
		"not changed: trigger acme_log" + shown + "\n" +
		"not changed: view acme_logins" + shown + "\n" +
		"emptied, not readable: option widget_rss in wp_2_options" + shown + " (1 value)\n" +
		endWarning +
		"check: 1 column, 1 option, 1 trigger, 1 view, 1 value that was not readable\n"
	if printed != want { // with escapes, so that the failed test does not change the screen itself
		t.Errorf("the printed text:\n%+q\nwant:\n%+q", printed, want)
	}
}
