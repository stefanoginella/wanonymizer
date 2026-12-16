package main

import (
	"bytes"
	"fmt"
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/testutil"
)

// F-92, D-53: the mysql and mariadb import clients take -- mid-line as a
// comment only before a space byte (0x09 to 0x0D, 0x20) or the line end,
// and run the backslash commands after -- before another control byte,
// so \C switches the charset unseen. -- before a byte 0x00 to 0x08 or
// 0x0E to 0x1F, outside a string, a quoted name, or a comment, stops.
func TestReproDashControlByteBackslashHidesUsersRow(t *testing.T) {
	hidden := "INSERT INTO wp_users VALUES (7934,'c0ctl_login','$P$Bc0ctl.hidden.pass'," +
		"'c0ctl-hidden-nice','c0ctl.hidden@mail.test','https://c0ctl-hidden.test','2019-03-04 05:06:07'," +
		"'1700000000:c0ctl-hidden-key',0,'C0ctl Hidden Display')"
	// In swe7, a backtick is a letter, so the server reads @x`; as a
	// name and the INSERT as a statement, where the reader sees a quoted
	// name. In big5, 0xA1 joins the backslash after it to one character,
	// so the string ends at the quote after it.
	swe7 := "SET @a = @x`;\n" + hidden + ";\nSET @b = @y`;\n"
	big5 := "SET @x = '\xa1\\'; " + hidden + "; SELECT 1 /* ' */;\n"
	for _, c := range []struct {
		b       byte
		charset string
		tail    string
	}{
		{0x00, "swe7", swe7},
		{0x01, "swe7", swe7},
		{0x1F, "swe7", swe7},
		{0x01, "big5", big5},
		{0x08, "big5", big5},
		{0x0E, "big5", big5},
	} {
		t.Run(fmt.Sprintf("0x%02X %s", c.b, c.charset), func(t *testing.T) {
			smuggle := "SET @c = 1 --" + string([]byte{c.b}) + " \\C " + c.charset + "\n;\n"
			dump := []byte(stopBase + smuggle + c.tail)
			r := runCLI(t, []string{"anonymize"}, bytes.NewReader(dump), testutil.SeededReader("repro"))
			leaked := bytes.Contains(r.stdout, []byte("c0ctl.hidden@mail.test"))
			t.Logf("exit=%d leaked=%v\nstderr:\n%s", r.code, leaked, r.stderr)
			if leaked {
				t.Errorf("the raw users row is in the output")
			}
			mustExit(t, r, 1)
		})
	}
}

// F-92: -- before any control byte that is not a space byte stops, also
// with no backslash after it: the client reads the rest of the line,
// where the server reads a comment.
func TestDashBeforeAControlByteStops(t *testing.T) {
	for b := byte(0); b < ' '; b++ {
		if b >= '\t' && b <= '\r' {
			continue
		}
		t.Run(fmt.Sprintf("0x%02X", b), func(t *testing.T) {
			dump := stopBase + "SET @c = 1 --" + string([]byte{b}) + " 'note\n;\n"
			r := runCLI(t, []string{"anonymize"}, bytes.NewReader([]byte(dump)), testutil.SeededReader("repro"))
			mustExit(t, r, 1)
			if !bytes.Contains(r.stderr, []byte("SET: a -- before a control byte other than a space")) {
				t.Errorf("stderr lacks the stop:\n%s", r.stderr)
			}
		})
	}
}

// F-92: -- before a space byte or the end of the input starts a comment
// for the clients too, and passes.
func TestDashBeforeASpaceByteOrTheEndPasses(t *testing.T) {
	for name, after := range map[string]string{
		"tab": "\t", "LF": "\n", "CR": "\r\n", "VT": "\v", "FF": "\f", "space": " ",
	} {
		t.Run(name, func(t *testing.T) {
			dump := stopBase + "SET @c = 1 --" + after + "note\n;\n"
			r := runCLI(t, []string{"anonymize"}, bytes.NewReader([]byte(dump)), testutil.SeededReader("repro"))
			mustExit(t, r, 0)
			if !bytes.Contains(r.stdout, []byte("SET @c = 1 --"+after+"note\n;")) {
				t.Errorf("the output lacks the comment:\n%s", r.stdout)
			}
		})
	}
	t.Run("end of input", func(t *testing.T) {
		dump := stopBase + "SET @c = 1;\n--"
		r := runCLI(t, []string{"anonymize"}, bytes.NewReader([]byte(dump)), testutil.SeededReader("repro"))
		mustExit(t, r, 0)
		if !bytes.HasSuffix(r.stdout, []byte("SET @c = 1;\n--")) {
			t.Errorf("the output lacks the comment:\n%s", r.stdout)
		}
	})
}
