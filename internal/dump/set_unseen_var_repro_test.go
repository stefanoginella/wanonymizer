package dump_test

import (
	"errors"
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/dump"
)

// D-23: a restore of sql_mode or character_set_client from a user
// variable that some statement set to a denied mode or charset stops the
// run, also when the reader did not see that assignment as a plain SET.
func TestReaderStopsOnARestoreFromAVariableSetOutOfSight(t *testing.T) {
	cases := map[string]string{
		"control: plain SET": "SET @m = 'NO_BACKSLASH_ESCAPES';\nSET sql_mode = @m;\n",
		"nested :=":          "SET @a = (@m := 'NO_BACKSLASH_ESCAPES');\n/*!50003 SET sql_mode = @m */ ;\n",
		"quoted name":        "SET @'m' = 'NO_BACKSLASH_ESCAPES';\nSET sql_mode = @m;\n",
		"double-quoted name": "SET @\"m\" = 'ANSI_QUOTES';\nSET sql_mode = @m;\n",
		"trigger body": "CREATE TABLE `wp2_users` (`ID` bigint NOT NULL);\n" +
			"DELIMITER ;;\n" +
			"/*!50003 CREATE*/ /*!50003 TRIGGER `t1` BEFORE INSERT ON `wp2_users` FOR EACH ROW BEGIN\n" +
			"  SET @m = 'NO_BACKSLASH_ESCAPES';\n" +
			"END */;;\n" +
			"DELIMITER ;\n" +
			"SET sql_mode = @m;\n",
		"nested charset": "SET @a = (@c := 'sjis');\nSET character_set_client = @c;\n",
	}
	for name, stmt := range cases {
		t.Run(name, func(t *testing.T) {
			res := readAll(t, []byte(stopBase+stmt))
			var e *dump.Error
			if !errors.As(res.err, &e) {
				t.Fatalf("error = %v, want a stop", res.err)
			}
		})
	}
}
