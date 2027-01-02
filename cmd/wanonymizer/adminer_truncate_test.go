package main_test

import "testing"

// Adminer writes TRUNCATE without the word TABLE, when its export form has
// the data option TRUNCATE+INSERT.
//
// M-003.AC-01, M-004.AC-02 (M-003 F-02)
func TestAdminerDumpWithTruncateBeforeTheRowsIsCopied(t *testing.T) {
	dump := "-- Adminer 6.3.4 MySQL 8.4.13 dump\n" +
		"\n" +
		"SET NAMES utf8;\n" +
		"SET time_zone = '+00:00';\n" +
		"SET foreign_key_checks = 0;\n" +
		"SET sql_mode = 'NO_AUTO_VALUE_ON_ZERO';\n" +
		"\n" +
		"SET NAMES utf8mb4;\n" +
		"\n" +
		"DROP TABLE IF EXISTS `wp_users`;\n" +
		createUsers("wp_users") +
		"\n" +
		"TRUNCATE `wp_users`;\n" +
		insertUsers("wp_users", vlasta, ottokar) +
		"\n" +
		"-- 2026-12-31 15:40:10 UTC\n"

	copied, _ := anonymize(t, dump)

	checkUsers(t, dump, copied, "wp_users (2 rows)")
	checkRest(t, dump, copied)
}
