package main_test

import (
	"strings"
	"testing"
)

// checkStops fails when a run on this dump does not stop with this reason, or
// leaves a file.
func checkStops(t *testing.T, dump, reason string) {
	t.Helper()
	folder := newFolder(t, map[string]string{"dump.sql": dump})
	before := filesIn(t, folder)

	r := wanonymizer(t, folder, "dump.sql", "-o", "copy.sql")

	checkResult(t, r, result{"", "wanonymizer: dump.sql: " + reason + "\n", 1})
	checkFiles(t, folder, before)
}

// With each of these, a server can read a quote or a backslash in another way
// than the program. The first five cases all turn on NO_BACKSLASH_ESCAPES. In
// the fourth one, the server skips the comment, because no server has the
// version 9.99.99.
//
// M-003.AC-07 (F-19, F-28)
func TestSettingThatTheReaderCannotFollowStopsTheRun(t *testing.T) {
	cases := []struct{ name, statement, reason string }{
		{"SQL mode with a character set", "SET sql_mode = _utf8mb4'NO_BACKSLASH_ESCAPES';\n", "SQL mode not supported"},
		{"SQL mode in the national character set", "SET sql_mode = N'NO_BACKSLASH_ESCAPES';\n", "SQL mode not supported"},
		{"SQL mode in hex", "SET sql_mode = x'4e4f5f4241434b534c4153485f45534341504553';\n", "SQL mode not supported"},
		{"SQL mode before a skipped text", "SET sql_mode = 'NO_BACKSLASH_ESCAPES'/*!99999 'x'*/;\n", "SQL mode not supported"},
		{"SQL mode after an allowed text", "SET sql_mode = ''/*!50000 'NO_BACKSLASH_ESCAPES'*/;\n", "unknown statement"},
		{"SQL mode ANSI", "SET sql_mode = 'ANSI';\n", "SQL mode not supported"},
		{"SQL mode as a number", "SET sql_mode = 1048576;\n", "SQL mode not supported"},
		{"SQL mode that no server has", "SET sql_mode = 'STRICT_TRANS_TABLES,MADE_UP';\n", "SQL mode not supported"},
		{"character set before a text", "INSERT INTO `wp_notes` VALUES (1,_gbk 'Bozena Odehnal');\n", "character set not supported"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			start := dumpStart + createNotes + createUsers("wp_users") + insertUsers("wp_users", vlasta)

			checkStops(t, start+c.statement+insertUsers("wp_users", ottokar)+dumpEnd, "line 24: "+c.reason)
		})
	}
}

// mysqldump and mariadb-dump write the SQL mode of each trigger. The second
// list is the default of MySQL 5.7. The others have modes that a user can
// set, and that only MySQL 8.4 or only MariaDB 11.8 has.
//
// M-004.AC-02 (M-003 F-19)
func TestSQLModesThatChangeNothingForTheReaderDoNotStopTheRun(t *testing.T) {
	for _, modes := range []string{
		"",
		"ONLY_FULL_GROUP_BY,STRICT_TRANS_TABLES,NO_ZERO_IN_DATE,NO_ZERO_DATE,ERROR_FOR_DIVISION_BY_ZERO,NO_AUTO_CREATE_USER,NO_ENGINE_SUBSTITUTION",
		"STRICT_TRANS_TABLES,STRICT_ALL_TABLES,NO_ZERO_IN_DATE,NO_ZERO_DATE,ERROR_FOR_DIVISION_BY_ZERO,TRADITIONAL,NO_ENGINE_SUBSTITUTION",
		"PIPES_AS_CONCAT,PAD_CHAR_TO_FULL_LENGTH,TIME_TRUNCATE_FRACTIONAL",
		"EMPTY_STRING_IS_NULL,SIMULTANEOUS_ASSIGNMENT,TIME_ROUND_FRACTIONAL",
	} {
		t.Run(modes, func(t *testing.T) {
			dump := strings.Replace(smallDump, "'NO_AUTO_VALUE_ON_ZERO'", "'"+modes+"'", 1)

			copied, _ := anonymize(t, dump)

			checkUsers(t, dump, copied, "wp_users (2 rows)")
			checkRest(t, dump, copied)
		})
	}
}
