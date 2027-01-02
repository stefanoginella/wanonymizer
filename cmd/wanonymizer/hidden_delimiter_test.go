package main_test

import (
	"fmt"
	"strings"
	"testing"
)

// In the SQL mode NO_BACKSLASH_ESCAPES, '\' is a complete text. Adminer and
// phpMyAdmin export such a program without its mode, so its last text or
// comment looks open. It then hides the delimiter and the users table behind
// it, up to the next program. The programs are from exports of MySQL 8.4.13
// with Adminer 6.3.4.
//
// M-003.AC-01, M-003.AC-07 (F-36)
func TestProgramOfAnotherSQLModeStopsTheRun(t *testing.T) {
	const event = "CREATE EVENT `clean_up` ON SCHEDULE EVERY 1 DAY STARTS '2026-12-31 16:54:30' ON COMPLETION NOT PRESERVE DISABLE DO DELETE FROM wp_zlog WHERE note = '\\'"
	const trigger = "CREATE TRIGGER `new_user` BEFORE INSERT ON `wp_users` FOR EACH ROW\nBEGIN\n  %s\n  SET NEW.user_status = 0;\nEND"
	cases := []struct{ name, program, comment, lineEnd string }{
		{"text", event, "-- it's a new user", "\n"},
		{"text with CRLF", event, "-- it's a new user", "\r\n"},
		{"block comment", event + " OR note = '/*'", "/* a new user */", "\n"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			start := dumpStart + createUsers("wp_users_old") + insertUsers("wp_users_old", vlasta) + "DELIMITER ;;\n\n"
			dump := start + c.program + ";;\n\nDELIMITER ;\n\n" +
				createUsers("wp_users") + insertUsers("wp_users", ottokar) +
				"DELIMITER ;;\n\n" + fmt.Sprintf(trigger, c.comment) + ";;\n\nDELIMITER ;\n" + dumpEnd

			checkStops(t, strings.ReplaceAll(dump, "\n", c.lineEnd),
				fmt.Sprintf("line %d: unknown statement", strings.Count(start, "\n")+1))
		})
	}
}

// M-004.AC-02 (M-003 F-36)
func TestLongTextInAProgramDoesNotStopTheRun(t *testing.T) {
	dump := dumpStart + "DELIMITER ;;\nCREATE PROCEDURE `one`()\nBEGIN\n  SELECT 'it\\'s\nthe DELIMITER ;;\n', \"two\nlines\"; /* two\nlines */\nEND ;;\nDELIMITER ;\n" +
		createUsers("wp_users") + insertUsers("wp_users", vlasta, ottokar) + dumpEnd

	copied, _ := anonymize(t, dump)

	checkUsers(t, dump, copied, "wp_users (2 rows)")
	checkRest(t, dump, copied)
}
