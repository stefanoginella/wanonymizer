package main

import (
	"bytes"
	"fmt"
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/testutil"
)

// F-89, D-49: MariaDB 11.8 also starts a comment at -- before a control
// byte above 0xA0 of the charsets it accepts (hebrew 0xFD and 0xFE, hp8
// 0xB1, 0xB2, and 0xF2 to 0xF5, latin7 0xA1 and 0xA5, macroman 0xCB and
// 0xE5), and a client may read the dump in another charset than the one
// it declares. So -- before any byte of 0x7F or more outside a string, a
// quoted name, or a comment stops the run, whatever the charset.
func TestReproDashDashBeforeAControlByteOfACharsetStops(t *testing.T) {
	hidden := "INSERT INTO `wp_users` VALUES (7932,'dctl_login','$P$Bdctl.hidden.pass'," +
		"'dctl-hidden-nice','dctl.hidden@mail.test','https://dctl-hidden.test','2019-03-04 05:06:07'," +
		"'1700000000:dctl-hidden-key',0,'Dctl Hidden Display');\n"
	for _, c := range []struct {
		charset string
		bytes   []byte
	}{
		{"hebrew", []byte{0xFD, 0xFE}},
		{"hp8", []byte{0xB1, 0xB2, 0xF2, 0xF3, 0xF4, 0xF5}},
		{"latin7", []byte{0xA1, 0xA5}},
		{"macroman", []byte{0xCB, 0xE5}},
	} {
		for _, b := range c.bytes {
			t.Run(fmt.Sprintf("%s 0x%02X", c.charset, b), func(t *testing.T) {
				tail := "SET NAMES " + c.charset + ";\nSET @a = 1 --" + string([]byte{b}) + "'\n;\n" +
					hidden + "SELECT 1 /* ' */;\n"
				r := runCLI(t, []string{"anonymize"}, bytes.NewReader([]byte(stopBase+tail)), testutil.SeededReader("repro"))
				leaked := bytes.Contains(r.stdout, []byte("dctl.hidden@mail.test"))
				t.Logf("exit=%d leaked=%v\nstderr:\n%s", r.code, leaked, r.stderr)
				mustExit(t, r, 1)
				if leaked {
					t.Errorf("the raw users row is in the output")
				}
			})
		}
	}
}
