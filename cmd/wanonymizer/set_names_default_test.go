package main

import (
	"bytes"
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/testutil"
)

// F-86, D-11: a charset of DEFAULT is the server's global
// character_set_client, which can be latin1, where a 0xA0 in valid UTF-8
// ends a word, or a denied charset: SET NAMES DEFAULT and its forms stop
// the run, as SET NAMES latin1 stops on the 0xA0 after it.
func TestReproSetNamesDefaultLetsAUTF8NbspEndAWord(t *testing.T) {
	const dumpLine = "-- MySQL dump 10.13  Distrib 8.4.3, for Linux (x86_64)\n"
	hidden := "INSERT INTO `wp_users` VALUES (7921,'cnrya_login','$P$Bcnrya.hidden.pass'," +
		"'cnrya-hidden-nice','cnrya.hidden@mail.test','https://cnrya-hidden.test','2019-03-04 05:06:07'," +
		"'1700000000:cnrya-hidden-key',0,'Cnrya Hidden Display')"
	body := "DELIMITER ;;\nCREATE PROCEDURE p() REPEAT SELECT 1; UNTIL x\xc2\xa0END REPEAT; " +
		hidden + "; CREATE PROCEDURE q() REPEAT SELECT 1; UNTIL 1 END REPEAT;;\nDELIMITER ;\n"
	for _, c := range []struct {
		name, set string
	}{
		{"SET NAMES DEFAULT", "SET NAMES DEFAULT;\n"},
		{"character_set_client = DEFAULT", "SET character_set_client = DEFAULT;\n"},
		{"SET CHARACTER SET DEFAULT", "SET CHARACTER SET DEFAULT;\n"},
		{"SET CHARSET DEFAULT", "SET CHARSET DEFAULT;\n"},
		{"control SET NAMES latin1", "SET NAMES latin1;\n"},
	} {
		t.Run(c.name, func(t *testing.T) {
			dump := []byte(dumpLine + stopUsersTable + stopUsersRow + c.set + body)
			r := runCLI(t, []string{"anonymize"}, bytes.NewReader(dump), testutil.SeededReader("repro"))
			leaked := bytes.Contains(r.stdout, []byte("cnrya.hidden@mail.test"))
			t.Logf("exit=%d leaked=%v\nstderr:\n%s", r.code, leaked, r.stderr)
			mustExit(t, r, 1)
			if leaked {
				t.Errorf("the raw users row is in the output")
			}
		})
	}
}
