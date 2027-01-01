package main_test

import (
	"strings"
	"testing"
)

// Each case puts its problem after a complete users table, so that the
// program has already written a part of the output. That start has 23 lines.
// The line of an error is the line of the statement, and for a row the line
// of that row. The exact text also shows that it holds no value of the dump,
// such as the ones next to the error.
//
// M-003.AC-07, M-004.AC-07
func TestDumpThatCannotBeReadStopsTheRunAndLeavesNoFile(t *testing.T) {
	start := dumpStart + createNotes + createUsers("wp_users") + insertUsers("wp_users", vlasta)
	if lines := strings.Count(start, "\n"); lines != 23 {
		t.Fatalf("the start of the dump has %d lines, want 23", lines)
	}
	narrow := strings.Replace(createUsers("wp2_users"), "`user_email` varchar(100)", "`user_email` varchar(10)", 1)
	packed := pack(t, smallDump)

	cases := []struct {
		name, dump, want string
	}{
		{
			"unknown word after the users table",
			start + "Bozena Odehnal;\n",
			"line 24: unknown statement",
		},
		{
			"unknown statement",
			start + "CALL remember('Bozena Odehnal');\n",
			"line 24: unknown statement",
		},
		{
			"unknown statement inside a conditional comment",
			start + "/*!50003 CALL remember('Bozena Odehnal') */;\n",
			"line 24: unknown statement",
		},
		{
			"table made like another one",
			start + "CREATE TABLE `wp2_users` LIKE `wp_users`;\n",
			"line 24: unknown statement",
		},
		{
			"table made from a query",
			start + "CREATE TABLE `wp2_users` SELECT * FROM `wp_users`;\n",
			"line 24: unknown statement",
		},
		{
			"column renamed before the rows",
			start + "ALTER TABLE `wp_notes` CHANGE `note` `user_email` text NOT NULL;\n" +
				"INSERT INTO `wp_notes` VALUES (1,'bozena@odehnal.test');\n",
			"line 24: unknown statement",
		},
		{
			"column added before the rows",
			start + "ALTER TABLE `wp_notes` ADD COLUMN `user_email` text;\n" +
				"INSERT INTO `wp_notes` VALUES (1,'','bozena@odehnal.test');\n",
			"line 24: unknown statement",
		},
		{
			"table renamed before the rows",
			start + "ALTER TABLE `wp_notes` RENAME TO `wp_people`;\n" +
				"INSERT INTO `wp_people` VALUES (1,'Bozena Odehnal');\n",
			"line 24: unknown statement",
		},
		{
			"value after ON DUPLICATE KEY UPDATE",
			start + "INSERT INTO `wp_notes` VALUES (1,'') ON DUPLICATE KEY UPDATE `note` = 'Bozena Odehnal';\n",
			"line 24: unknown statement",
		},
		{
			"cut inside a text",
			start + "INSERT INTO `wp_notes` VALUES (1,'Bozena Odeh",
			"line 24: the dump ends inside a statement",
		},
		{
			"escaped quote at the end of a text",
			start + "INSERT INTO `wp_notes` VALUES (1,'Bozena Odehnal\\');",
			"line 24: the dump ends inside a statement",
		},
		{
			"cut after a row",
			start + "INSERT INTO `wp_notes` VALUES (1,'Bozena Odehnal')",
			"line 24: the dump ends inside a statement",
		},
		{
			"cut between two rows",
			start + "INSERT INTO `wp_notes` VALUES (1,'Bozena Odehnal'),",
			"line 24: the dump ends inside a statement",
		},
		{
			"cut inside a conditional comment",
			start + "/*!40000 ALTER TABLE `wp_notes` ENABLE KEYS",
			"line 24: the dump ends inside a statement",
		},
		{
			"cut before the delimiter of a trigger",
			start + "DELIMITER ;;\nCREATE TRIGGER `t` BEFORE INSERT ON `wp_notes` FOR EACH ROW BEGIN SET @a = 1; END;",
			"line 25: the dump ends inside a statement",
		},
		{
			"row with more values than columns",
			start + "INSERT INTO `wp_notes` VALUES (1,'Bozena Odehnal',2);\n",
			"line 24: a row does not have one value for each column",
		},
		{
			"row of a user with fewer values than columns",
			start + "INSERT INTO `wp_users` VALUES (2,'bozena','$P$Bmade.up.pass');\n",
			"line 24: a row does not have one value for each column",
		},
		{
			"row with more values than the columns that the INSERT names",
			start + "INSERT INTO `wp_notes` (`note`) VALUES ('Bozena Odehnal',2);\n",
			"line 24: a row does not have one value for each column",
		},
		{
			"wrong row on a later line of its INSERT",
			start + "INSERT INTO `wp_notes` VALUES\n(1,''),\n(2,'Bozena Odehnal',3);\n",
			"line 26: a row does not have one value for each column",
		},
		{
			"rows of a table that the dump does not make",
			start + "INSERT INTO `wp_people` VALUES (1,'Bozena Odehnal');\n",
			"line 24: rows without a CREATE TABLE before them",
		},
		{
			"rows of a table that was dropped",
			start + "DROP TABLE IF EXISTS `wp_notes`;\nINSERT INTO `wp_notes` VALUES (1,'Bozena Odehnal');\n",
			"line 25: rows without a CREATE TABLE before them",
		},
		{
			"rows of a table of another database",
			start + "USE `other`;\nINSERT INTO `wp_notes` VALUES (1,'Bozena Odehnal');\n",
			"line 25: rows without a CREATE TABLE before them",
		},
		{
			"character set gbk",
			start + "SET NAMES gbk;\n",
			"line 24: character set not supported",
		},
		{
			"character set sjis inside a conditional comment",
			start + "/*!50503 SET character_set_client = sjis */;\n",
			"line 24: character set not supported",
		},
		{
			"SQL mode ANSI_QUOTES",
			start + "SET sql_mode = 'ANSI_QUOTES';\n",
			"line 24: SQL mode not supported",
		},
		{
			"SQL mode NO_BACKSLASH_ESCAPES in a list",
			start + "/*!40101 SET @OLD_SQL_MODE=@@SQL_MODE, SQL_MODE='NO_AUTO_VALUE_ON_ZERO,NO_BACKSLASH_ESCAPES' */;\n",
			"line 24: SQL mode not supported",
		},
		{
			"statement of more than 16 MB",
			start + "SET @note = '" + strings.Repeat("a", 17<<20) + "';\n",
			"line 24: a statement is too long",
		},
		{
			"column without room for an address at example.com",
			start + narrow + insertUsers("wp2_users", user{"bozena", "bozena", "vo@odeh.test", "", "Bozena"}),
			"line 37: a value cannot be shortened to fit its column",
		},
		{
			"empty file",
			"",
			"no WordPress users table found",
		},
		{
			"only a table without one of the ten columns",
			dumpStart + strings.Replace(createUsers("wp_users"), "`user_status`", "`status`", 1) +
				insertUsers("wp_users", vlasta) + dumpEnd,
			"no WordPress users table found",
		},
		{
			"only the other tables of WordPress",
			dumpStart + createCore("options", "wp_options") + insertCore("options", "wp_options", option("admin_email", "bozena@odehnal.test")) +
				createCore("comments", "wp_comments") + insertCore("comments", "wp_comments", rowOf{"comment_author": "Bozena Odehnal"}) + dumpEnd,
			"no WordPress users table found",
		},
		{
			"gzip data without its end",
			packed[:len(packed)-10],
			"damaged gzip data",
		},
		{
			"gzip data with a wrong check sum",
			withWrongCheckSum(packed),
			"damaged gzip data",
		},
		{
			"gzip data with a damaged second part",
			packed + packed[:40],
			"damaged gzip data",
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			folder := newFolder(t, map[string]string{"dump.sql": c.dump})

			r := wanonymizer(t, folder, "dump.sql", "-o", "copy.sql")

			checkResult(t, r, result{"", "wanonymizer: dump.sql: " + c.want + "\n", 1})
			checkFiles(t, folder, map[string]string{"dump.sql": c.dump})
		})
	}
}

// withWrongCheckSum changes the check sum, which is in the 8 bytes at the
// end of gzip data.
func withWrongCheckSum(packed string) string {
	changed := []byte(packed)
	changed[len(changed)-8] ^= 1
	return string(changed)
}

// The dumps of the other tests have the character sets utf8, utf8mb4, and
// latin1.
//
// M-003.AC-07
func TestOtherAcceptedCharacterSetsDoNotStopTheRun(t *testing.T) {
	for _, charset := range []string{"utf8mb3", "ascii", "binary"} {
		t.Run(charset, func(t *testing.T) {
			dump := strings.Replace(smallDump, "SET NAMES utf8mb4", "SET NAMES "+charset, 1)

			copied, _ := anonymize(t, dump)

			checkUsers(t, dump, copied, "wp_users (2 rows)")
			checkRest(t, dump, copied)
		})
	}
}
