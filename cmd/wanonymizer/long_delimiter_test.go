package main_test

import (
	"fmt"
	"strings"
	"testing"
)

// Under a longer delimiter, a semicolon ends a statement only for the
// server. The rows behind it would stay as they are. No export tool writes
// this, but a person can join or change dumps by hand.
//
// M-003.AC-01, M-003.AC-07 (F-08)
func TestRowsBehindAnotherStatementUnderALongDelimiterStopTheRun(t *testing.T) {
	bozena := user{"bozena-odehnal", "bozena-odehnal", "bozena@odehnal.test", "", "Bozena Odehnal"}
	rows := strings.TrimSuffix(strings.Replace(insertUsers("wp_users", bozena), "(1,", "(2,", 1), ";\n")
	for _, first := range []string{
		"LOCK TABLES wp_users WRITE",
		"UNLOCK TABLES",
		"SET @a = 1",
		"SET NAMES utf8mb4",
		"TRUNCATE TABLE wp_users",
		"DROP TABLE IF EXISTS wp_other",
		"DROP TRIGGER IF EXISTS wp_other",
		"ALTER TABLE wp_users ENGINE=InnoDB",
		"ALTER TABLE wp_users ADD KEY (`user_email`)",
		"CREATE DATABASE IF NOT EXISTS other",
		"CREATE TABLE `wp_other` (`id` int)",
		"CREATE TABLE `wp_other` (`id` int) ENGINE=InnoDB",
		"CREATE VIEW `wp_other` AS SELECT 1",
		"CREATE SEQUENCE `wp_other` START WITH 1",
		"INSERT INTO `wp_users` (`ID`) VALUES (3)",
	} {
		t.Run(first, func(t *testing.T) {
			start := dumpStart + createUsers("wp_users") + insertUsers("wp_users", vlasta) + "DELIMITER ;;\n"

			checkStops(t, start+first+"; "+rows+";;\nDELIMITER ;\n"+dumpEnd,
				fmt.Sprintf("line %d: unknown statement", strings.Count(start, "\n")+1))
		})
	}
}
