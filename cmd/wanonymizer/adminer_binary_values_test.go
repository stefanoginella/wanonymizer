package main_test

import (
	"fmt"
	"strings"
	"testing"
)

// adminerExport is a real export of Adminer 6.3.4 from MySQL 8.4.13. COLUMN
// and ROWS stand for the parts that differ between the cases of the test.
const adminerExport = "-- Adminer 6.3.4 MySQL 8.4.13 dump\n" +
	"\n" +
	"SET NAMES utf8;\n" +
	"SET time_zone = '+00:00';\n" +
	"SET foreign_key_checks = 0;\n" +
	"SET sql_mode = 'NO_AUTO_VALUE_ON_ZERO';\n" +
	"\n" +
	"SET NAMES utf8mb4;\n" +
	"\n" +
	"DROP TABLE IF EXISTS `wp_plugin`;\n" +
	"CREATE TABLE `wp_plugin` (\n" +
	"  `id` int NOT NULL,\n" +
	"  COLUMN DEFAULT NULL,\n" +
	"  PRIMARY KEY (`id`)\n" +
	") ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;\n" +
	"\n" +
	"ROWS" +
	"DROP TABLE IF EXISTS `wp_users`;\n" +
	"CREATE TABLE `wp_users` (\n" +
	"  `ID` bigint unsigned NOT NULL AUTO_INCREMENT,\n" +
	"  `user_login` varchar(60) NOT NULL DEFAULT '',\n" +
	"  `user_pass` varchar(255) NOT NULL DEFAULT '',\n" +
	"  `user_nicename` varchar(50) NOT NULL DEFAULT '',\n" +
	"  `user_email` varchar(100) NOT NULL DEFAULT '',\n" +
	"  `user_url` varchar(100) NOT NULL DEFAULT '',\n" +
	"  `user_registered` datetime NOT NULL DEFAULT '2020-01-01 00:00:00',\n" +
	"  `user_activation_key` varchar(255) NOT NULL DEFAULT '',\n" +
	"  `user_status` int NOT NULL DEFAULT '0',\n" +
	"  `display_name` varchar(250) NOT NULL DEFAULT '',\n" +
	"  PRIMARY KEY (`ID`)\n" +
	") ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;\n" +
	"\n" +
	"INSERT INTO `wp_users` (`ID`, `user_login`, `user_pass`, `user_nicename`, `user_email`, `user_url`, `user_registered`, `user_activation_key`, `user_status`, `display_name`) VALUES\n" +
	"(1,\t'rose',\t'made-up-hash',\t'rose',\t'rose@povidlo.test',\t'https://povidlo.test',\t'2020-01-01 00:00:00',\t'',\t0,\t'Rose Paris');\n" +
	"\n" +
	"-- 2026-12-31 15:53:13 UTC\n"

// The source of Adminer has two more forms: STRING_TO_VECTOR for MySQL 9, and
// GeomFromText for a server before version 8. The table has no rule, so the
// run reads its rows only to leave them out.
//
// M-003.AC-01, M-004.AC-02, M-004.AC-05 (M-003 F-01)
func TestAdminerExportWithBinaryBitSpatialAndVectorValuesIsCopied(t *testing.T) {
	cases := []struct{ name, column, value string }{
		{"text", "`value` varchar(20)", `'plain'`},
		{"blob", "`value` blob", `X'00ff'`},
		{"binary", "`value` binary(16)", `UNHEX('00000000000000000000FFFF7F000001')`},
		{"varbinary", "`value` varbinary(32)", `UNHEX('010203')`},
		{"bit", "`value` bit(1)", `CONVERT(b'1', UNSIGNED)`},
		{"point", "`value` point", `ST_GeomFromText('POINT(1 2)', 0)`},
		{"point of MySQL 5.7", "`value` point", `GeomFromText('POINT(1 2)', 4326)`},
		{"vector of MariaDB", "`value` vector(2)", `VEC_FromText('[1,2]')`},
		{"vector of MySQL 9", "`value` vector(2)", `STRING_TO_VECTOR('[1,2]')`},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			rows := "INSERT INTO `wp_plugin` (`id`, `value`) VALUES\n(1,\t" + c.value + "),\n(2,\tNULL);\n"
			export := strings.Replace(adminerExport, "COLUMN", c.column, 1)

			copied, _ := anonymize(t, strings.Replace(export, "ROWS", rows+"\n", 1))

			// The reader of the tests does not know these function calls.
			if strings.Contains(copied, "INSERT INTO `wp_plugin`") {
				t.Fatal("the output has rows of wp_plugin, a table without a rule")
			}
			withoutRows := strings.Replace(export, "ROWS", "\n", 1)
			checkUsers(t, withoutRows, copied, "wp_users (1 rows)")
			checkRest(t, withoutRows, copied)
		})
	}
}

// Adminer writes UNHEX for a users column of the type varbinary.
//
// M-003.AC-01 (F-01)
func TestUserInACallOfUnhexIsReplaced(t *testing.T) {
	dump := strings.Replace(smallDump, "'vlasta'", "UNHEX('766c61737461')", 1)

	copied, _ := anonymize(t, dump)

	checkUsers(t, smallDump, copied, "wp_users (2 rows)")
	checkRest(t, smallDump, copied)
}

// The value of these calls is not known, and another call could hold any
// value.
//
// M-003.AC-07 (F-01)
func TestOtherCallInARowStopsTheRun(t *testing.T) {
	cases := []struct{ name, old, value string }{
		{"bit in a users column", "'vlasta'", "CONVERT(b'01110110', UNSIGNED)"},
		{"point in a users column", "'vlasta'", "ST_GeomFromText('POINT(1 2)', 0)"},
		{"call that Adminer does not write", "'a note'", "CONCAT('a', ' note')"},
		{"another argument", "'a note'", "UNHEX(CONCAT('6', '1'))"},
		{"another type", "'a note'", "CONVERT('a note', CHAR)"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			dump := dumpStart + createNotes + createUsers("wp_users") + insertUsers("wp_users", vlasta) +
				"INSERT INTO `wp_notes` VALUES (1,'a note');\n" + dumpEnd
			line := strings.Count(dump[:strings.Index(dump, c.old)], "\n") + 1

			checkStops(t, strings.Replace(dump, c.old, c.value, 1), fmt.Sprintf("line %d: unknown statement", line))
		})
	}
}
