package main

import (
	"bytes"
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/testutil"
)

// F-89, D-49: a mysql or mariadb client in latin1, latin2, or cp1250
// takes -- before a 0xA0 (or, in cp852, 0xFF) as a comment, and a
// server takes -- before DEL, or in latin2 and the other ISO charsets
// before a control byte from 0x80 to 0x9F, as one; the client's charset
// is not in the dump. So -- before such a byte outside a string, a quoted name,
// or a comment stops the run, in any charset, while -- before an ASCII
// space starts a comment.
func TestReproDashDashBeforeASpaceByteStops(t *testing.T) {
	hidden := "INSERT INTO `wp_users` VALUES (7923,\"dash_login\",\"$P$Bdash.hidden.pass\"," +
		"\"dash-hidden-nice\",\"dash.hidden@mail.test\",\"https://dash-hidden.test\"," +
		"\"2019-03-04 05:06:07\",\"\",0,\"Dash Hidden Display\");\n"
	for name, sep := range map[string]string{
		"0xA0": "\xa0",
		"0xFF": "\xff",
		"0x85": "\x85",
		"DEL":  "\x7f",
	} {
		t.Run(name, func(t *testing.T) {
			tail := "SET @a = 1 --" + sep + "'\n;\n" + hidden + "SELECT 1 /* ' */;\n"
			r := runCLI(t, []string{"anonymize"}, bytes.NewReader([]byte(stopBase+tail)), testutil.SeededReader("repro"))
			leaked := bytes.Contains(r.stdout, []byte("dash.hidden@mail.test"))
			t.Logf("exit=%d leaked=%v\nstderr:\n%s", r.code, leaked, r.stderr)
			mustExit(t, r, 1)
			if leaked {
				t.Errorf("the raw users row is in the output")
			}
		})
	}
	t.Run("passes -- and a space", func(t *testing.T) {
		tail := "SET @a = 1 -- '\n;\n" + hidden
		r := runCLI(t, []string{"anonymize"}, bytes.NewReader([]byte(stopBase+tail)), testutil.SeededReader("repro"))
		mustExit(t, r, 0)
		if bytes.Contains(r.stdout, []byte("dash.hidden@mail.test")) {
			t.Errorf("the raw users row is in the output")
		}
	})
}
