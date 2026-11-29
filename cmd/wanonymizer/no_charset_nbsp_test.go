package main

import (
	"bytes"
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/testutil"
)

// F-88, D-49: a dump that declares no charset may be imported with a
// latin1 client charset, which reads the 0xA0 of a valid UTF-8 character
// as a space: such a byte outside a string, a quoted name, or a comment
// stops the run, also inside valid UTF-8.
func TestReproNoCharsetUTF8NbspEndsAWord(t *testing.T) {
	const dumpLine = "-- MySQL dump 10.13  Distrib 8.4.3, for Linux (x86_64)\n"
	hidden := "INSERT INTO `wp_users` VALUES (7922,'nocs_login','$P$Bnocs.hidden.pass'," +
		"'nocs-hidden-nice','nocs.hidden@mail.test','https://nocs-hidden.test','2019-03-04 05:06:07'," +
		"'1700000000:nocs-hidden-key',0,'Nocs Hidden Display')"
	body := "DELIMITER ;;\nCREATE PROCEDURE p() REPEAT SELECT 1; UNTIL x\xc2\xa0END REPEAT; " +
		hidden + "; CREATE PROCEDURE q() REPEAT SELECT 1; UNTIL 1 END REPEAT;;\nDELIMITER ;\n"
	dump := []byte(dumpLine + stopUsersTable + stopUsersRow + body)
	r := runCLI(t, []string{"anonymize"}, bytes.NewReader(dump), testutil.SeededReader("repro"))
	leaked := bytes.Contains(r.stdout, []byte("nocs.hidden@mail.test"))
	t.Logf("exit=%d leaked=%v\nstderr:\n%s", r.code, leaked, r.stderr)
	mustExit(t, r, 1)
	if leaked {
		t.Errorf("the raw users row is in the output")
	}
}
