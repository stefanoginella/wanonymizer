package main_test

import (
	"fmt"
	"slices"
	"strings"
	"testing"
	"unicode"
)

const (
	cutWarning = "warning: the dump looks cut, because its last line \"-- Dump completed\" is missing\n"
	endWarning = "warning: names and emails inside texts, and data without a rule, can still be in the output. " +
		"Do not share it.\n"
)

// coreNoRule are the names of the core site that no rule of WordPress covers.
// The site has them as a plugin could have them.
const coreNoRule = "not changed, no rule: option email\n" +
	"not changed, no rule: option phone_format\n" +
	"not changed, no rule: option sales_report\n" +
	"not changed, no rule: postmeta key contact_plain (1 row)\n" +
	"not changed, no rule: postmeta key contact_serialized (1 row)\n" +
	"not changed, no rule: postmeta key contact_double (1 row)\n" +
	"not changed, no rule: postmeta key contact_json (1 row)\n"

const coreCheck = "check: 3 options, 4 keys\n"

// coreTablesText returns the lines about the tables of an export of the core
// site. It counts the rows itself, because each build of the site can have
// other ones.
func coreTablesText(t *testing.T, dump string) string {
	t.Helper()
	changed := []string{"wp_comments", "wp_links", "wp_options", "wp_postmeta", "wp_posts", "wp_usermeta", "wp_users"}
	var first, second strings.Builder
	tables := tablesIn(t, dump)
	if len(tables) != 12 {
		t.Fatalf("the reader of the test finds %d tables in the export, want 12", len(tables))
	}
	for _, table := range tables {
		if !slices.Contains(changed, table.name) {
			fmt.Fprintf(&second, "kept by its rules: %s (%s)\n", table.name, number(len(table.rows), "row"))
			continue
		}
		removed := 0
		for _, row := range table.rows {
			if coreTableOf(table.columns).removes(t, row) {
				removed++
			}
		}
		fmt.Fprintf(&first, "changed: %s (%s", table.name, number(len(table.rows), "row"))
		if removed > 0 {
			fmt.Fprintf(&first, ", %d removed", removed)
		}
		first.WriteString(")\n")
	}
	return first.String() + second.String()
}

func number(n int, thing string) string {
	if n == 1 {
		return "1 " + thing
	}
	return fmt.Sprintf("%d %ss", n, thing)
}

func checkText(t *testing.T, got, want string) {
	t.Helper()
	if got != want {
		t.Errorf("the printed text:\n%s\nwant:\n%s", got, want)
	}
}

// The tables have another order in an export of phpMyAdmin.
//
// M-004.AC-06
func TestRunPrintsWhatHappenedToEachPartOfTheCoreSite(t *testing.T) {
	for _, name := range []string{"mysql-mysqldump", "mysql-phpmyadmin", "latin1-phpmyadmin", "mariadb-adminer"} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			dump := readDump(t, export(name))

			_, printed := anonymize(t, dump)

			checkText(t, printed, coreTablesText(t, dump)+coreNoRule+endWarning+coreCheck)
		})
	}
}

// The number of rows is that of the dump, also for a table that loses some.
//
// M-004.AC-06
func TestRunPrintsTheGroupsInTheirOrderAndTheNamesInTheOrderOfTheDump(t *testing.T) {
	cases := []struct{ name, want string }{
		// A view is made two times in this dump: first as a placeholder.
		{"mysqldump-5.7", "changed: wp_comments (2 rows)\n" +
			"changed: wp_links (1 row)\n" +
			"changed: wp_options (13 rows, 2 removed)\n" +
			"changed: wp_posts (3 rows)\n" +
			"changed: wp_usermeta (14 rows, 2 removed)\n" +
			"changed: wp_users (3 rows)\n" +
			"kept by its rules: wp_commentmeta (2 rows)\n" +
			"kept by its rules: wp_postmeta (4 rows)\n" +
			"kept by its rules: wp_term_relationships (1 row)\n" +
			"kept by its rules: wp_term_taxonomy (1 row)\n" +
			"kept by its rules: wp_termmeta (1 row)\n" +
			"kept by its rules: wp_terms (1 row)\n" +
			"emptied, no rule: wp_acme_leads (2 rows removed)\n" +
			"emptied, no rule: wp_acme_members (2 rows removed)\n" +
			"emptied, no rule: wp_acme_visits (3 rows removed)\n" +
			"not changed, no rule: column wp_users.acme_note\n" +
			"not changed, no rule: option acme_settings\n" +
			"not changed, no rule: option acme_log\n" +
			"not changed, no rule: commentmeta key acme_mail (1 row)\n" +
			"not changed, no rule: postmeta key acme_seen_from (1 row)\n" +
			"not changed, no rule: postmeta key acme_reply_to (1 row)\n" +
			"not changed, no rule: termmeta key acme_term_contact (1 row)\n" +
			"not changed, no rule: usermeta key acme_contact (1 row)\n" +
			"not changed, no rule: usermeta key acme_empty (1 row)\n" +
			"not changed: trigger acme_leads_created\n" +
			"not changed: view wp_acme_open_leads\n" +
			endWarning +
			"check: 1 column, 2 options, 6 keys, 1 trigger, 1 view\n"},
		{"mariadb-dump-11.8", "changed: blog_users (2 rows)\n" +
			"changed: wp_users (3 rows)\n" +
			"emptied, no rule: wp_acme_users (2 rows removed)\n" +
			"not changed, no rule: column wp_users.spam\n" +
			"not changed, no rule: column wp_users.deleted\n" +
			"not changed, no rule: column wp_users.acme_flags\n" +
			endWarning +
			"check: 3 columns\n"},
		{"adminer-6.3", "changed: shop_users (2 rows)\n" +
			"changed: wp_users (3 rows)\n" +
			"emptied, no rule: wp_acme_queue (2 rows removed)\n" +
			"not changed, no rule: column wp_users.acme_token\n" +
			"not changed: trigger acme_queue_created\n" +
			endWarning +
			"check: 1 column, 1 trigger\n"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			_, printed := anonymize(t, readDump(t, oldDump(c.name)))

			checkText(t, printed, c.want)
		})
	}
}

// This old dump has the options and keys of WordPress that the core pack of
// the old project knows, and some names of a made-up plugin and of Akismet.
// It has two tables with the data of users, so their lines name the table.
//
// M-004.AC-06
func TestRunNamesOnlyTheKeysThatWordPressItselfDoesNotWrite(t *testing.T) {
	_, printed := anonymize(t, readDump(t, oldDump("wp-single-7.1")))

	var got []string
	for line := range strings.Lines(printed) {
		if name, ok := strings.CutPrefix(line, "not changed, no rule: "); ok {
			got = append(got, strings.TrimSuffix(name, "\n"))
		}
	}
	want := []string{
		"column wp_links.acme_rating",
		"column wp_users.acme_note",
		"option acme_plugin_settings",
		"option widget",
		"option acme_license_code",
		"option acme_smtp_settings",
		"option acme_form_entries",
		"commentmeta key akismet_result (1 row)",
		"commentmeta key akismet_history (1 row)",
		"commentmeta key acme_seen_from (1 row)",
		"postmeta key acme_custom_field (1 row)",
		"postmeta key acme_contact (1 row)",
		"termmeta key acme_term_color (1 row)",
		"termmeta key acme_term_owner (1 row)",
		"termmeta key acme_term_contact (1 row)",
		"usermeta key acme_last_login in wp_usermeta (1 row)",
		"usermeta key acme_profile in wp_usermeta (1 row)",
		"usermeta key acme_billing_phone in wp_usermeta (1 row)",
		"usermeta key acme_notes in wp_usermeta (1 row)",
		"usermeta key acme_double in wp_usermeta (1 row)",
	}
	if !slices.Equal(got, want) {
		t.Errorf("the names without a rule are\n%s\nwant\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
}

// M-004.AC-06
func TestNameOfAnOptionOrKeyIsFollowedByItsTableWhenTheDumpHasTwoOfThem(t *testing.T) {
	dump := withUsers(
		createCore("options", "wp_2_options"), insertCore("options", "wp_2_options",
			option("acme_color", "blue"), option("widget_rss", "no list"), option("_transient_acme", "1")),
		createCore("options", "wp_options"), insertCore("options", "wp_options",
			option("acme_color", "red"), option("acme_size", "9"), option("blogname", "News")),
		createCore("postmeta", "wp_postmeta"), insertCore("postmeta", "wp_postmeta",
			meta("acme_color", "blue"), meta("acme_color", "red")),
	)

	_, printed := anonymize(t, dump)

	checkText(t, printed, "changed: wp_users (2 rows)\n"+
		"changed: wp_2_options (3 rows, 1 removed)\n"+
		"kept by its rules: wp_options (3 rows)\n"+
		"kept by its rules: wp_postmeta (2 rows)\n"+
		"not changed, no rule: option acme_color in wp_2_options\n"+
		"not changed, no rule: option acme_color in wp_options\n"+
		"not changed, no rule: option acme_size in wp_options\n"+
		"not changed, no rule: postmeta key acme_color (2 rows)\n"+
		"emptied, not readable: option widget_rss in wp_2_options (1 value)\n"+
		endWarning+
		"check: 3 options, 1 key, 1 value that was not readable\n")
}

// An empty value has nothing to read, so it does not count.
//
// M-004.AC-04, M-004.AC-06
func TestRunNamesTheKeyOfEachValueThatItCannotRead(t *testing.T) {
	const key = "_wp_attachment_metadata"
	good := string(php("width", 300, "image_meta", php("credit", "Vlasta Odehnal")))
	dump := withUsers(
		createCore("options", "wp_options"), insertCore("options", "wp_options", option("widget_rss", "a:1:{i:2;")),
		createCore("postmeta", "wp_postmeta"), insertCore("postmeta", "wp_postmeta",
			meta(key, good), meta(key, good[:len(good)-1]), meta(key, "Vlasta Odehnal"), meta(key, good+" Vlasta"),
			meta(key, ""), rowOf{"meta_key": key, "meta_value": sql + "NULL"}),
	)

	copied, printed := anonymize(t, dump)

	checkText(t, printed, "changed: wp_users (2 rows)\n"+
		"changed: wp_options (1 row)\n"+
		"changed: wp_postmeta (6 rows)\n"+
		"emptied, not readable: option widget_rss (1 value)\n"+
		"emptied, not readable: postmeta key _wp_attachment_metadata (3 values)\n"+
		endWarning+
		"check: 4 values that were not readable\n")
	if checkCore(t, dump, copied) == 0 {
		t.Error("the run changed nothing")
	}
}

// M-004.AC-06
func TestRunWithNothingToCheckEndsWithTheWarning(t *testing.T) {
	_, printed := anonymize(t, smallDump)

	checkText(t, printed, "changed: wp_users (2 rows)\n"+endWarning)
}

// M-004.AC-06
func TestRunWarnsAboutADumpWithoutItsLastLine(t *testing.T) {
	for _, name := range []string{"mysql-mysqldump", "mariadb-mariadb-dump", "mariadb-wp-cli"} {
		t.Run(name, func(t *testing.T) {
			dump, _, ok := strings.Cut(readDump(t, export(name)), "\n-- Dump completed")
			if !ok {
				t.Fatal("the export has no last line that the test can remove")
			}

			_, printed := anonymize(t, dump)

			checkText(t, printed, coreTablesText(t, dump)+coreNoRule+cutWarning+endWarning+coreCheck)
		})
	}
}

// The last line counts the things in the order of the lines before it.
//
// M-004.AC-06
func TestRunNamesTheKindOfEachThingThatIsNoTable(t *testing.T) {
	// The forms are those of mysqldump and mariadb-dump.
	const others = "CREATE TABLE `wp_orders` (\n" +
		"  `id` int NOT NULL,\n" +
		"  `state` varchar(20) NOT NULL\n" +
		") ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;\n" +
		"INSERT INTO `wp_orders` VALUES (1,'new');\n" +
		"DELIMITER ;;\n" +
		"/*!50003 CREATE*/ /*!50017 DEFINER=`root`@`localhost`*/ /*!50003 TRIGGER `wp_orders_log` " +
		"AFTER INSERT ON `wp_orders` FOR EACH ROW BEGIN\n  SET @last = NEW.id;\nEND */;;\n" +
		"/*!50003 CREATE*/ /*!50017 DEFINER=`root`@`localhost`*/ /*!50003 TRIGGER `wp_orders_old` " +
		"AFTER DELETE ON `wp_orders` FOR EACH ROW BEGIN\n  SET @old = OLD.id;\nEND */;;\n" +
		"/*!50106 CREATE*/ /*!50117 DEFINER=`root`@`localhost`*/ /*!50106 EVENT `wp_orders_tidy` " +
		"ON SCHEDULE EVERY 1 DAY DO DELETE FROM `wp_orders` WHERE `state` = 'old' */ ;;\n" +
		"CREATE DEFINER=`root`@`localhost` FUNCTION `wp_double`(`n` int) RETURNS int\n" +
		"    DETERMINISTIC\nBEGIN\n  RETURN n * 2;\nEND ;;\n" +
		"CREATE DEFINER=`root`@`localhost` PROCEDURE `wp_close_orders`()\n" +
		"BEGIN\n  UPDATE `wp_orders` SET `state` = 'closed';\nEND ;;\n" +
		"DELIMITER ;\n" +
		"CREATE SEQUENCE `wp_ticket` start with 1 minvalue 1 maxvalue 1000 increment by 1 cache 10 nocycle ENGINE=InnoDB;\n" +
		"/*!50001 CREATE ALGORITHM=UNDEFINED */\n" +
		"/*!50013 DEFINER=`root`@`localhost` SQL SECURITY DEFINER */\n" +
		"/*!50001 VIEW `wp_open_orders` AS select `wp_orders`.`id` AS `id` from `wp_orders` */;\n"
	dump := dumpStart + createUsers("wp_users") +
		insertUsers("wp_users", vlasta, ottokar) + insertUsers("wp_users", madeUpUser(1), madeUpUser(2)) +
		others + dumpEnd

	copied, printed := anonymize(t, dump)

	checkText(t, printed, "changed: wp_users (4 rows)\n"+
		"emptied, no rule: wp_orders (1 row removed)\n"+
		"not changed: trigger wp_orders_log\n"+
		"not changed: trigger wp_orders_old\n"+
		"not changed: event wp_orders_tidy\n"+
		"not changed: function wp_double\n"+
		"not changed: procedure wp_close_orders\n"+
		"not changed: sequence wp_ticket\n"+
		"not changed: view wp_open_orders\n"+
		endWarning+
		"check: 2 triggers, 1 event, 1 function, 1 procedure, 1 sequence, 1 view\n")
	checkRest(t, dump, copied)
}

// Such a name could change the screen of a terminal, or look like another
// line of the text.
//
// M-004.AC-06
func TestNameWithUnprintableCharactersIsShownWithEscapes(t *testing.T) {
	dump := dumpStart + createUsers("wp_users") + insertUsers("wp_users", vlasta, ottokar) +
		"CREATE TABLE `wp_odd\n\x1b[2Jname` (\n  `id` int NOT NULL\n) ENGINE=InnoDB;\n" + dumpEnd

	_, printed := anonymize(t, dump)

	lines := strings.Split(printed, "\n")
	if len(lines) != 4 || lines[0] != "changed: wp_users (2 rows)" ||
		!strings.HasPrefix(lines[1], "emptied, no rule: wp_odd") || !strings.HasSuffix(lines[1], "name (0 rows removed)") ||
		lines[2]+"\n" != endWarning || lines[3] != "" {
		t.Errorf("stderr = %q, want one line for each of the two tables, and the warning", printed)
	}
	if strings.ContainsFunc(lines[1], unicode.IsControl) {
		t.Errorf("the line %q holds a control character", lines[1])
	}
}
