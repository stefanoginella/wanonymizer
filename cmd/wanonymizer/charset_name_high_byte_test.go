package main

import (
	"bytes"
	"strings"
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/testutil"
)

// F-81, D-11, D-49: MariaDB 11.8 trims a trailing 0xFF from a charset
// name under utf8mb4, so SET NAMES big5\xff sets big5, where a backslash
// can sit inside a character and a string ends where the reader does not
// see. A 0xA0 or 0xFF outside a string, a quoted name, or a comment that
// is not part of a valid UTF-8 character stops the run under utf8mb4 too,
// and so does a charset name with a byte other than an ASCII letter, a
// digit, or "_", which the server may read as another charset.
func TestReproCharsetNameWithAHighByteStops(t *testing.T) {
	hidden := "INSERT INTO `wp_users` VALUES (7924,'chn_login','$P$Bchn.hidden.pass'," +
		"'chn-hidden-nice','chn.hidden@mail.test','https://chn-hidden.test','2019-03-04 05:06:07'," +
		"'1700000000:chn-hidden-key',0,'Chn Hidden Display')"
	// In big5, gbk, and sjis, the lead byte joins the backslash after it
	// to one character, so the string ends at the quote after it.
	tail := func(lead string) string {
		return "SET @x = '" + lead + "\\'; " + hidden + "; SET @z = 1 /* ' */;\n"
	}
	for _, c := range []struct{ name, dump string }{
		{"SET NAMES big5 0xFF", "SET NAMES big5\xff;\n" + tail("\xa4")},
		{"SET NAMES 'gbk' 0xFF", "SET NAMES 'gbk\xff';\n" + tail("\x81")},
		{"SET CHARACTER SET sjis 0xFF", "SET CHARACTER SET sjis\xff;\n" + tail("\x81")},
		{"SET CHARSET `big5` 0xA0", "SET CHARSET `big5\xa0`;\n" + tail("\xa4")},
		{"character_set_client gbk 0xC0", "SET character_set_client = 'gbk\xc0';\n" + tail("\x81")},
		{"character_set_client big5 NUL", "SET character_set_client = 'big5\\0';\n" + tail("\xa4")},
		{"restore of sjis 0xFF", "SET @c = 'sjis\xff';\nSET character_set_client = @c;\n" + tail("\x81")},
		{"character_set_connection", "SET character_set_connection = 'big5\xff';\n" + tail("\xa4")},
	} {
		t.Run(c.name, func(t *testing.T) {
			r := runCLI(t, []string{"anonymize"}, strings.NewReader(stopBase+c.dump), testutil.SeededReader("repro"))
			leaked := bytes.Contains(r.stdout, []byte("chn.hidden@mail.test"))
			t.Logf("exit=%d leaked=%v\nstderr:\n%s", r.code, leaked, r.stderr)
			mustExit(t, r, 1)
			if leaked {
				t.Errorf("the raw users row is in the output")
			}
		})
	}
	// A lone 0xA0 or 0xFF in a word, outside a UTF-8 character, stops
	// under utf8mb4: no server reads it as part of the word.
	for name, word := range map[string]string{"0xA0": "x\xa0y", "0xFF": "x\xffy"} {
		t.Run("lone "+name+" in a word", func(t *testing.T) {
			r := runCLI(t, []string{"anonymize"}, strings.NewReader(stopBase+"SET @z = "+word+";\n"), testutil.SeededReader("repro"))
			mustExit(t, r, 1)
			if !bytes.Contains(r.stderr, []byte("SET: a byte 0xA0 or 0xFF outside a string")) {
				t.Errorf("stderr lacks the stop:\n%s", r.stderr)
			}
		})
	}
}
