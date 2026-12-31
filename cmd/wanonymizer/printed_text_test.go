package main_test

import (
	"strings"
	"testing"
	"unicode"
)

const (
	cutWarning = "warning: the dump looks cut, because its last line \"-- Dump completed\" is missing\n"
	endWarning = "warning: this version changes only the users table. " +
		"The output still holds personal data. Do not share it.\n"
)

// coreTables is the text for an export of mysqldump or mariadb-dump of the
// core site.
const coreTables = "changed: wp_users (7 rows)\n" + coreWithoutRule

const coreWithoutRule = "not changed: wp_commentmeta\n" +
	"not changed: wp_comments\n" +
	"not changed: wp_links\n" +
	"not changed: wp_options\n" +
	"not changed: wp_postmeta\n" +
	"not changed: wp_posts\n" +
	"not changed: wp_term_relationships\n" +
	"not changed: wp_term_taxonomy\n" +
	"not changed: wp_termmeta\n" +
	"not changed: wp_terms\n" +
	"not changed: wp_usermeta\n"

// M-003.AC-09
func TestRunPrintsTheChangedTablesThenTheOthersInTheOrderOfTheDump(t *testing.T) {
	cases := []struct{ path, want string }{
		{export("mysql-mysqldump"), coreTables + endWarning},
		// phpMyAdmin has another order, and writes no last line.
		{export("mysql-phpmyadmin"), "changed: wp_users (7 rows)\n" +
			"not changed: wp_commentmeta\n" +
			"not changed: wp_comments\n" +
			"not changed: wp_links\n" +
			"not changed: wp_options\n" +
			"not changed: wp_postmeta\n" +
			"not changed: wp_posts\n" +
			"not changed: wp_termmeta\n" +
			"not changed: wp_terms\n" +
			"not changed: wp_term_relationships\n" +
			"not changed: wp_term_taxonomy\n" +
			"not changed: wp_usermeta\n" +
			endWarning},
		// A view is made two times in this dump: first as a placeholder.
		{oldDump("mysqldump-5.7"), "changed: wp_users (3 rows)\n" +
			"not changed: wp_acme_leads\n" +
			"not changed: trigger acme_leads_created\n" +
			"not changed: wp_acme_members\n" +
			"not changed: view wp_acme_open_leads\n" +
			"not changed: wp_acme_visits\n" +
			coreWithoutRule + endWarning},
		{oldDump("mariadb-dump-11.8"), "changed: blog_users (2 rows)\n" +
			"changed: wp_users (3 rows)\n" +
			"not changed: wp_acme_users\n" +
			endWarning},
	}
	for _, c := range cases {
		t.Run(fixture{path: c.path}.name(), func(t *testing.T) {
			_, printed := anonymize(t, readDump(t, c.path))

			if printed != c.want {
				t.Errorf("stderr:\n%s\nwant:\n%s", printed, c.want)
			}
		})
	}
}

// M-003.AC-09
func TestRunWarnsAboutADumpWithoutItsLastLine(t *testing.T) {
	for _, name := range []string{"mysql-mysqldump", "mariadb-mariadb-dump", "mariadb-wp-cli"} {
		t.Run(name, func(t *testing.T) {
			dump, _, ok := strings.Cut(readDump(t, export(name)), "\n-- Dump completed")
			if !ok {
				t.Fatal("the export has no last line that the test can remove")
			}

			_, printed := anonymize(t, dump)

			if want := coreTables + cutWarning + endWarning; printed != want {
				t.Errorf("stderr:\n%s\nwant:\n%s", printed, want)
			}
		})
	}
}

// M-003.AC-09
func TestRunNamesTheKindOfEachThingThatIsNoTable(t *testing.T) {
	// The forms are those of mysqldump and mariadb-dump.
	const others = "CREATE TABLE `wp_orders` (\n" +
		"  `id` int NOT NULL,\n" +
		"  `state` varchar(20) NOT NULL\n" +
		") ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;\n" +
		"DELIMITER ;;\n" +
		"/*!50003 CREATE*/ /*!50017 DEFINER=`root`@`localhost`*/ /*!50003 TRIGGER `wp_orders_log` " +
		"AFTER INSERT ON `wp_orders` FOR EACH ROW BEGIN\n  SET @last = NEW.id;\nEND */;;\n" +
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

	want := "changed: wp_users (4 rows)\n" +
		"not changed: wp_orders\n" +
		"not changed: trigger wp_orders_log\n" +
		"not changed: event wp_orders_tidy\n" +
		"not changed: function wp_double\n" +
		"not changed: procedure wp_close_orders\n" +
		"not changed: sequence wp_ticket\n" +
		"not changed: view wp_open_orders\n" +
		endWarning
	if printed != want {
		t.Errorf("stderr:\n%s\nwant:\n%s", printed, want)
	}
	checkRest(t, dump, copied)
}

// Such a name could change the screen of a terminal, or look like another
// line of the text.
//
// M-003.AC-09
func TestNameWithUnprintableCharactersIsShownWithEscapes(t *testing.T) {
	dump := dumpStart + createUsers("wp_users") + insertUsers("wp_users", vlasta, ottokar) +
		"CREATE TABLE `wp_odd\n\x1b[2Jname` (\n  `id` int NOT NULL\n) ENGINE=InnoDB;\n" + dumpEnd

	_, printed := anonymize(t, dump)

	lines := strings.Split(printed, "\n")
	if len(lines) != 4 || lines[0] != "changed: wp_users (2 rows)" ||
		!strings.HasPrefix(lines[1], "not changed: wp_odd") || !strings.HasSuffix(lines[1], "name") ||
		lines[2]+"\n" != endWarning || lines[3] != "" {
		t.Errorf("stderr = %q, want one line for each of the two tables, and the warning", printed)
	}
	if strings.ContainsFunc(lines[1], unicode.IsControl) {
		t.Errorf("the line %q holds a control character", lines[1])
	}
}
