package main

import (
	"bytes"
	"strings"
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/testutil"
)

// F-87, D-36: MySQL and MariaDB evaluate every value of a SET before they
// assign any, so a restore of sql_mode or of the charset reads a user
// variable as it was before the SET, not as an earlier assignment of the
// same SET sets it: the restore of a denied mode or charset stops, and
// so does one in the next SET.
func TestSameSetUserVariableRestoreRepro(t *testing.T) {
	hidden := "SET @y = 'a\\'; INSERT INTO `wp_users` VALUES (7902,\"rcnry_hide_login\"," +
		"\"$P$Brcnry.hide.pass\",\"rcnry-hide-nice\",\"rcnry.hide@mail.test\",\"https://rcnry-hide.test\"," +
		"\"2019-03-04 05:06:07\",\"\",0,\"Rcnry Hide Display\"); SELECT 1 /* ' */;\n"
	hiddenGBK := strings.Replace(hidden, "'a\\'", "'\x81\\'", 1)
	cases := map[string]string{
		"sql_mode":             "SET @m = 'NO_BACKSLASH_ESCAPES';\nSET @m = '', sql_mode = @m;\n" + hidden,
		"character_set_client": "SET @c = 'gbk';\nSET @c = 'utf8mb4', character_set_client = @c;\n" + hiddenGBK,
		// The assignment takes effect at the SET's end, for the next one.
		"next SET": "SET @m = '';\nSET sql_mode = @m, @m = 'NO_BACKSLASH_ESCAPES';\nSET sql_mode = @m;\n" + hidden,
	}
	for name, tail := range cases {
		t.Run(name, func(t *testing.T) {
			r := runCLI(t, []string{"anonymize"}, strings.NewReader(stopBase+tail), testutil.SeededReader("sameset"))
			raw := bytes.Contains(r.stdout, []byte("rcnry.hide@mail.test"))
			t.Logf("exit %d, raw hidden row on stdout: %v; stderr: %q", r.code, raw, r.stderr)
			if r.code != 1 {
				t.Errorf("exit %d, want 1 (a stop on the restore)", r.code)
			}
			if raw {
				t.Errorf("stdout holds the original email of the hidden users row")
			}
		})
	}
}

// F-87, F-81: a variable that a SET saves from @@character_set_client
// holds the charset from before that SET, so a restore of a UTF-8 one
// saved next to a SET NAMES latin1 passes a word with a UTF-8 0xA0.
func TestSameSetSaveReadsTheCharsetFromBeforeTheSet(t *testing.T) {
	tail := "SET NAMES latin1, @c = @@character_set_client;\nSET character_set_client = @c;\n" +
		"SET @z = x\xc2\xa0y;\n"
	r := runCLI(t, []string{"anonymize"}, strings.NewReader(stopBase+tail), testutil.SeededReader("sameset"))
	mustExit(t, r, 0)
	if !bytes.Contains(r.stdout, []byte(tail)) {
		t.Errorf("the output lacks the SETs:\n%s", r.stdout)
	}
}
