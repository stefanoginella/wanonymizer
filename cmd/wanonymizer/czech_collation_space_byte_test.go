package main

import (
	"bytes"
	"fmt"
	"strings"
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/testutil"
)

// F-93, D-49, D-53: latin2_czech_cs reads 0x88 to 0x8C and 0x9F as
// spaces, so END\x88; ends a body for the server. Under a charset other
// than UTF-8, or none declared, any byte of 0x80 or more in a word,
// outside a string, a quoted name, or a comment, stops the run.
func TestReproCzechCollationSpaceByteEndsABody(t *testing.T) {
	const dumpLine = "-- MySQL dump 10.13  Distrib 8.4.3, for Linux (x86_64)\n"
	const header = "/*!40101 SET NAMES latin2 COLLATE latin2_czech_cs */;\n"
	hidden := "INSERT INTO wp_users VALUES (7999,'czx_login','$P$Bczx.hidden.pass'," +
		"'czx-hidden-nice','czx.hidden@mail.test','https://czx-hidden.test','2019-03-04 05:06:07'," +
		"'1700000000:czx-hidden-key',0,'Czx Hidden Display')"
	for _, sep := range []string{"\x88", "\x89", "\x8a", "\x8b", "\x8c", "\x9f", " "} {
		t.Run(fmt.Sprintf("END %q", sep), func(t *testing.T) {
			tail := "DELIMITER ;;\nCREATE PROCEDURE p() BEGIN SELECT 1; END" + sep + "; " +
				hidden + "; END;;\nDELIMITER ;\n"
			dump := []byte(dumpLine + header + stopUsersTable + stopUsersRow + tail)
			r := runCLI(t, []string{"anonymize"}, bytes.NewReader(dump), testutil.SeededReader("repro"))
			leaked := bytes.Contains(r.stdout, []byte("czx.hidden@mail.test"))
			t.Logf("exit=%d leaked=%v\nstderr:\n%s", r.code, leaked, r.stderr)
			if r.code == 0 && leaked {
				t.Errorf("exit 0 with the raw users row in the output")
			}
		})
	}
}

// F-93: a high byte in a word stops in every class but UTF-8, whatever
// the byte; in a UTF-8 dump, a valid UTF-8 name passes.
func TestHighByteInAWordStopsOutsideUTF8(t *testing.T) {
	const (
		dumpLine = "-- MySQL dump 10.13  Distrib 8.4.3, for Linux (x86_64)\n"
		names    = "CREATE TABLE caf\xc3\xa9 (id int);\nINSERT INTO caf\xc3\xa9 VALUES (1);\n"
	)
	for _, c := range []struct {
		name, dump string
		stop       bool
	}{
		{"utf8mb4 passes", stopBase + names, false},
		{"no charset stops", dumpLine + stopUsersTable + stopUsersRow + names, true},
		{"latin1 stops", dumpLine + "/*!40101 SET NAMES latin1 */;\n" + stopUsersTable + stopUsersRow + names, true},
		{"latin2 0x80 stops", dumpLine + "/*!40101 SET NAMES latin2 */;\n" + stopUsersTable + stopUsersRow +
			strings.ReplaceAll(names, "\xc3\xa9", "\x80"), true},
	} {
		t.Run(c.name, func(t *testing.T) {
			r := runCLI(t, []string{"anonymize"}, strings.NewReader(c.dump), testutil.SeededReader("repro"))
			if c.stop {
				mustExit(t, r, 1)
				if !bytes.Contains(r.stderr, []byte("CREATE TABLE: a byte of 0x80 or more outside a string")) {
					t.Errorf("stderr lacks the stop:\n%s", r.stderr)
				}
				return
			}
			mustExit(t, r, 0)
			if !bytes.Contains(r.stdout, []byte("CREATE TABLE caf\xc3\xa9 (id int);")) {
				t.Errorf("the output lacks the table:\n%s", r.stdout)
			}
		})
	}
}
