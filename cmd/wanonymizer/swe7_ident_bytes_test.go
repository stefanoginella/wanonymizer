package main

import (
	"bytes"
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/testutil"
)

func TestReproSwe7IdentBytesHideAUsersRow(t *testing.T) {
	const dumpLine = "-- MySQL dump 10.13  Distrib 8.4.3, for Linux (x86_64)\n"
	hidden := "INSERT INTO wp_users VALUES (7931,'swsev_login','$P$Bswsev.hidden.pass'," +
		"'swsev-hidden-nice','swsev.hidden@mail.test','https://swsev-hidden.test','2019-03-04 05:06:07'," +
		"'1700000000:swsev-hidden-key',0,'Swsev Hidden Display')"
	for _, c := range []struct{ name, body string }{
		{"backtick after a variable", "SET NAMES swe7;\nSET @a = @x`;\n" + hidden + ";\nSET @b = @y`;\n"},
		{"brace before CASE in a body", "SET NAMES swe7;\nDELIMITER ;;\nCREATE PROCEDURE p() SELECT 1 AS x}CASE; " +
			hidden + "; SELECT 1 AS END;;\nDELIMITER ;\n"},
		{"pipe before CASE after a variable", "SET NAMES swe7;\nDELIMITER ;;\nCREATE PROCEDURE p() SET @v = @x|CASE; " +
			hidden + "; SELECT 1 AS END;;\nDELIMITER ;\n"},
	} {
		t.Run(c.name, func(t *testing.T) {
			dump := []byte(dumpLine + stopUsersTable + stopUsersRow + c.body)
			r := runCLI(t, []string{"anonymize"}, bytes.NewReader(dump), testutil.SeededReader("repro"))
			leaked := bytes.Contains(r.stdout, []byte("swsev.hidden@mail.test"))
			t.Logf("exit=%d leaked=%v\nstderr:\n%s", r.code, leaked, r.stderr)
			if leaked {
				t.Errorf("the raw users row is in the output")
			}
			mustExit(t, r, 1)
		})
	}
}

// F-90, D-11, D-49: swe7 stops in every place that sets a charset, with
// its own reason, and a saved swe7 is no charset that a restore trusts.
func TestSwe7StopsInEveryCharsetSet(t *testing.T) {
	const swe7 = "SET: the charset swe7 reads ASCII punctuation as letters"
	for _, c := range []struct{ name, stmt, reason string }{
		{"SET CHARACTER SET", "SET CHARACTER SET 'swe7';\n", "SET CHARACTER SET: the charset swe7 reads"},
		{"SET CHARSET", "SET CHARSET `SWE7`;\n", "SET CHARSET: the charset swe7 reads"},
		{"character_set_client", "/*!40101 SET character_set_client = swe7 */;\n", swe7},
		{"character_set_connection", "SET character_set_connection = 'swe7';\n", swe7},
		{"character_set_results", "SET @@session.character_set_results = Swe7;\n", swe7},
		{"restore of character_set_client", "SET @c = 'swe7';\nSET character_set_client = @c;\n",
			"SET: a charset value other than a plain name or string"},
	} {
		t.Run(c.name, func(t *testing.T) {
			r := runCLI(t, []string{"anonymize"}, bytes.NewReader([]byte(stopBase+c.stmt)), testutil.SeededReader("repro"))
			mustExit(t, r, 1)
			if !bytes.Contains(r.stderr, []byte(c.reason)) {
				t.Errorf("stderr lacks %q:\n%s", c.reason, r.stderr)
			}
		})
	}
}
