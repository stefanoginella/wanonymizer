package main

import (
	"bytes"
	"strings"
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/testutil"
)

// F-82, D-23, D-36: MySQL 8.4 finds system and user variables under
// utf8mb3_general_ci, which ignores accents and trailing spaces and reads
// ſ as s, so sql_mödé, ſql_mode, or `sql_mode ` is sql_mode to it, and
// @öld_sql_mode is @old_sql_mode. A variable name with a byte of 0x80 or
// more, or a quoted one that starts or ends with a space, in a SET, in a
// body, or in a value that a restore reads, stops the run.
func TestRunStopsOnAVariableNameThatTheServerFoldsToAnother(t *testing.T) {
	hidden := "SET @x = 'a\\'; INSERT INTO `wp_users` VALUES (7902,\"rcnry_hide_login\"," +
		"\"$P$Brcnry.hide.pass\",\"rcnry-hide-nice\",\"rcnry.hide@mail.test\",\"https://rcnry-hide.test\"," +
		"\"2019-03-04 05:06:07\",\"\",0,\"Rcnry Hide Display\"); SELECT 1 /* ' */;\n"
	// Under gbk, 0x81 0x5C is one character, so the string ends at the
	// quote after it.
	hiddenGBK := strings.Replace(hidden, "'a\\'", "'\x81\\'", 1)
	row := strings.Replace(stopUsersRow, "7901,", "7903,", 1)
	const (
		mode    = "SET: a sql_mode that turns on NO_BACKSLASH_ESCAPES"
		charset = "SET: the charset gbk can hold a backslash byte"
		odd     = ": a variable name with a byte of 0x80 or more, or a quoted one that starts or ends with a space"
	)
	cases := map[string]struct{ tail, reason string }{
		"control sql_mode": {"SET sql_mode = 'NO_BACKSLASH_ESCAPES';\n" + hidden, mode},
		"accents sql_mödé": {"SET sql_mödé = 'NO_BACKSLASH_ESCAPES';\n" + hidden, "SET" + odd},
		"long s ſql_mode":  {"SET ſql_mode = 'NO_BACKSLASH_ESCAPES';\n" + hidden, "SET" + odd},
		"trailing space":   {"SET @@`sql_mode ` = 'NO_BACKSLASH_ESCAPES';\n" + hidden, "SET" + odd},
		"session accents":  {"SET @@SESSION.sql_mödé = 'NO_BACKSLASH_ESCAPES';\n" + hidden, "SET" + odd},
		"user var restore": {"SET @OLD_SQL_MODE=@@SQL_MODE;\nSET @öld_sql_mode = 'NO_BACKSLASH_ESCAPES';\n" +
			"SET SQL_MODE=@OLD_SQL_MODE;\n" + hidden, "SET" + odd},
		"restore from an accented name": {"SET @OLD_SQL_MODE=@@SQL_MODE;\nSET SQL_MODE=@öld_sql_mode;\n" + hidden, "SET" + odd},
		"body user var restore": {"SET @OLD_SQL_MODE=@@SQL_MODE;\n" +
			"CREATE TRIGGER `t` BEFORE INSERT ON `wp_users` FOR EACH ROW SET @öld_sql_mode = 'NO_BACKSLASH_ESCAPES';\n" +
			row + "SET SQL_MODE=@OLD_SQL_MODE;\n" + hidden, "CREATE TRIGGER" + odd},
		"body system var": {"CREATE TRIGGER `t` BEFORE INSERT ON `wp_users` FOR EACH ROW SET @@SESSION.sql_mödé = '';\n",
			"CREATE TRIGGER" + odd},
		"leading space":           {"SET @@` sql_mode` = '';\n", "SET" + odd},
		"control charset":         {"SET character_set_client = 'gbk';\n" + hiddenGBK, charset},
		"accents character_set_c": {"SET character_set_cliént = 'gbk';\n" + hiddenGBK, "SET" + odd},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			dump := stopBase + c.tail
			r := runCLI(t, []string{"anonymize"}, strings.NewReader(dump), testutil.SeededReader("collname"))
			raw := bytes.Contains(r.stdout, []byte("rcnry.hide@mail.test"))
			t.Logf("exit %d, raw hidden row on stdout: %v", r.code, raw)
			if r.code != 1 {
				t.Errorf("exit %d, want 1 (a stop on the mode, the charset, or the name); stderr:\n%s", r.code, r.stderr)
			}
			if raw {
				t.Errorf("stdout holds the original email of the hidden users row")
			}
			if !bytes.Contains(r.stderr, []byte(c.reason)) {
				t.Errorf("stderr lacks %q:\n%s", c.reason, r.stderr)
			}
		})
	}
}
