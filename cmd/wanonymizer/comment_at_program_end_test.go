package main_test

import (
	"fmt"
	"strings"
	"testing"
)

// mysqldump, phpMyAdmin, and Adminer write the delimiter on the last line of
// a stored program. When that line ends with a comment, the delimiter is a
// part of the comment, and the next statements look like a part of the
// program: here all of the users table behind it, up to the next program.
// Such a dump does not import completely either. The programs are from
// exports of MySQL 8.4.13.
//
// M-003.AC-01, M-003.AC-07 (F-36)
func TestLineCommentAtTheEndOfAProgramStopsTheRun(t *testing.T) {
	cases := []struct{ name, delimiter, program, next string }{
		{
			"procedure of mysqldump", ";;",
			"CREATE DEFINER=`root`@`localhost` PROCEDURE `count_users`()\nSELECT COUNT(*) FROM wp_users -- for the dashboard ;;\n",
			"CREATE DEFINER=`root`@`localhost` PROCEDURE `one`()\nBEGIN\n  SELECT 1;\nEND ;;\n",
		},
		{
			"procedure of phpMyAdmin", "$$",
			"CREATE DEFINER=`root`@`localhost` PROCEDURE `count_users` ()   SELECT COUNT(*) FROM wp_users -- for the dashboard$$\n\n",
			"CREATE TRIGGER `new_user` BEFORE INSERT ON `wp_users` FOR EACH ROW SET NEW.user_status = 0\n$$\n",
		},
		{
			"event of Adminer", ";;",
			"CREATE DEFINER=`root`@`localhost` EVENT `clean_up` ON SCHEDULE EVERY 1 DAY STARTS '2026-12-31 16:47:21' ON COMPLETION NOT PRESERVE DISABLE DO DELETE FROM wp_zlog -- each night;;\n\n",
			"CREATE TRIGGER `new_user` BEFORE INSERT ON `wp_users` FOR EACH ROW\nSET NEW.user_status = 0;;\n\n",
		},
		{
			"comment with a number sign", ";;",
			"CREATE DEFINER=`root`@`localhost` FUNCTION `one`() RETURNS int\n    DETERMINISTIC\nRETURN 1 # always ;;\n",
			"CREATE DEFINER=`root`@`localhost` PROCEDURE `two`()\nBEGIN\n  SELECT 2;\nEND ;;\n",
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			long, short := "DELIMITER "+c.delimiter+"\n", "DELIMITER ;\n"
			start := dumpStart + createUsers("wp_users_old") + insertUsers("wp_users_old", vlasta) + long

			checkStops(t, start+c.program+short+
				createUsers("wp_users")+insertUsers("wp_users", ottokar)+
				long+c.next+short+dumpEnd,
				fmt.Sprintf("line %d: unknown statement", strings.Count(start, "\n")+1))
		})
	}
}

// These programs end where the delimiter is, so their comments do not matter.
// mariadb-dump writes the delimiter on a line of its own.
//
// M-004.AC-02 (M-003 F-36)
func TestOtherCommentsInAProgramDoNotStopTheRun(t *testing.T) {
	for name, program := range map[string]string{
		"line comments":                    "CREATE PROCEDURE `one`()\nBEGIN\n  -- it's the first; and only one\n  SELECT 1; # one\nEND ;;\n",
		"delimiter in a line comment":      "CREATE PROCEDURE `one`()\nBEGIN\n  -- a ;; b\n  SELECT 1;\nEND ;;\n",
		"block comment at the end":         "CREATE PROCEDURE `one`()\nSELECT 1 /* it's ;; */ ;;\n",
		"line comment before a line end":   "CREATE PROCEDURE `one`()\nSELECT 1 -- one \n;;\n",
		"trigger in a conditional comment": "/*!50003 CREATE*/ /*!50017 DEFINER=`root`@`localhost`*/ /*!50003 TRIGGER `new_user` BEFORE INSERT ON `wp_users` FOR EACH ROW BEGIN\n  -- first\n  SET NEW.user_status = 0; # none\nEND */;;\n",
	} {
		t.Run(name, func(t *testing.T) {
			dump := dumpStart + "DELIMITER ;;\n" + program + "DELIMITER ;\n" +
				createUsers("wp_users") + insertUsers("wp_users", vlasta, ottokar) + dumpEnd

			copied, _ := anonymize(t, dump)

			checkUsers(t, dump, copied, "wp_users (2 rows)")
			checkRest(t, dump, copied)
		})
	}
}
