package main

import (
	"bytes"
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/testutil"
)

// F-91, D-48: after a single @, MySQL and MariaDB take the run of alnum,
// ".", "_", and "$" bytes as the name, so @x'41'END is the variable @x,
// the string '41', and END, which closes a block. The reader took the
// X'41' literal, and the END after it, into the name. A hex or bit
// literal right after @ stops the run, in a body and in a SET; no export
// writes one.
func TestReproQuotedLiteralRightAfterAtStops(t *testing.T) {
	row := "INSERT INTO wp_users VALUES (7935,'atlit_login','$P$Batlit.hidden.pass'," +
		"'atlit-hidden-nice','atlit.hidden@mail.test','https://atlit-hidden.test','2019-03-04 05:06:07'," +
		"'1700000000:atlit-hidden-key',0,'Atlit Hidden Display')"
	for _, until := range []string{"@x'41'END", "@b'1'END", "@X'41'END", "@a.x'41'END"} {
		t.Run(until, func(t *testing.T) {
			chunk := "CREATE PROCEDURE p() REPEAT SELECT 1; UNTIL " + until + " REPEAT; " + row +
				"; CREATE PROCEDURE q() REPEAT SELECT 1; UNTIL 1 END REPEAT;;"
			dump := []byte(stopBase + "DELIMITER ;;\n" + chunk + "\nDELIMITER ;\n")
			r := runCLI(t, []string{"anonymize"}, bytes.NewReader(dump), testutil.SeededReader("repro"))
			leaked := bytes.Contains(r.stdout, []byte("atlit.hidden@mail.test"))
			t.Logf("exit=%d leaked=%v\nstderr:\n%s", r.code, leaked, r.stderr)
			mustExit(t, r, 1)
			if leaked {
				t.Errorf("the raw users row is in the output")
			}
		})
	}
	const reason = "SET: a hex or bit literal right after @"
	for _, stmt := range []string{
		"SET @x'41' = '';\n",
		"SET @x = @@SQL_MODE;\nSET sql_mode = @x'41';\n",
		"SET character_set_client = @b'1';\n",
		"SET @a = @0x41;\n",
		"SET @a = @b.x'41';\n",
	} {
		t.Run(stmt, func(t *testing.T) {
			r := runCLI(t, []string{"anonymize"}, bytes.NewReader([]byte(stopBase+stmt)), testutil.SeededReader("repro"))
			mustExit(t, r, 1)
			if !bytes.Contains(r.stderr, []byte(reason)) {
				t.Errorf("stderr lacks %q:\n%s", reason, r.stderr)
			}
		})
	}
	// Without an @, a hex literal after a "." is no variable name.
	t.Run("passes a hex literal after a dot", func(t *testing.T) {
		chunk := "CREATE PROCEDURE p() BEGIN SELECT t.x'41' FROM t; END;;"
		dump := []byte(stopBase + "DELIMITER ;;\n" + chunk + "\nDELIMITER ;\n")
		r := runCLI(t, []string{"anonymize"}, bytes.NewReader(dump), testutil.SeededReader("repro"))
		mustExit(t, r, 0)
		if !bytes.Contains(r.stdout, []byte(chunk)) {
			t.Errorf("the output lacks the body:\n%s", r.stdout)
		}
	})
}
