package main

import (
	"bytes"
	"strings"
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/testutil"
)

// F-78, D-38: the servers match keywords byte-wise in ASCII, so a word
// such as caſe (U+017F) or ıf (U+0131) is a name to them, never CASE or
// IF. A reader that maps it to a keyword opens a block that the server
// does not, stays one block deeper, and a users INSERT after the body in
// the DELIMITER chunk hides from the run: the run must not exit 0 with
// the raw row.
func TestRunStopsOnAStatementAfterABodyWithANonASCIIKeywordLookalike(t *testing.T) {
	row := "INSERT INTO `wp_users` VALUES (7913,'cnryl_login','$P$Bcnryl.hidden.pass'," +
		"'cnryl-hidden-nice','cnryl.hidden@mail.test','https://cnryl-hidden.test','2019-03-04 05:06:07'," +
		"'1700000000:cnryl-hidden-key',0,'Cnryl Hidden Display')"
	const longS = "caſe" // c a U+017F e: 5 bytes
	for _, c := range []struct{ name, body string }{
		{"declare long s", "DECLARE " + longS + " INT DEFAULT 0;"},
		{"select as long s", "SELECT 1 AS " + longS + ";"},
		{"label long s", longS + ": BEGIN SELECT 1; END " + longS + ";"},
		{"label dotless i", labeledLoop("ıf")}, // ı U+0131
		{"control declare ascii", "DECLARE cas INT DEFAULT 0;"},
		{"control select as ascii", "SELECT 1 AS cas;"},
		{"control label ascii", "cas: BEGIN SELECT 1; END cas;"},
		{"control loop label ascii", labeledLoop("lbl")},
	} {
		t.Run(c.name, func(t *testing.T) {
			chunk := "CREATE PROCEDURE p() BEGIN " + c.body + " END; " + row + ";;"
			dump := []byte(stopBase + "DELIMITER ;;\n" + chunk + "\nDELIMITER ;\n")
			r := runCLI(t, []string{"anonymize"}, bytes.NewReader(dump), testutil.SeededReader("repro"))
			leaked := bytes.Contains(r.stdout, []byte("cnryl.hidden@mail.test"))
			t.Logf("exit=%d leaked=%v\nstderr:\n%s", r.code, leaked, r.stderr)
			if r.code == 0 && leaked {
				t.Errorf("exit 0 with the raw users row in the output")
			}
		})
	}
}

// F-78, D-11, D-38: a word such as elſe (U+017F) or ındex (U+0131) is a
// name to the servers, never ELSE or INDEX: a label of a body, or a
// column of a users table. The run reads the dump as they do, and passes
// it with the users row replaced.
func TestRunReadsANonASCIIKeywordLookalikeAsAName(t *testing.T) {
	for _, c := range []struct{ name, dump string }{
		{"body label", stopBase + "DELIMITER ;;\nCREATE PROCEDURE p() BEGIN IF 1 THEN " +
			"elſe: BEGIN SELECT 1; END elſe; END IF; END;;\nDELIMITER ;\n"},
		{"control body label ascii", stopBase + "DELIMITER ;;\nCREATE PROCEDURE p() BEGIN IF 1 THEN " +
			"lbl: BEGIN SELECT 1; END lbl; END IF; END;;\nDELIMITER ;\n"},
		{"users column", stopHeader + strings.Replace(stopUsersTable, "(\n", "(\n  ındex int NOT NULL,\n", 1) +
			strings.Replace(stopUsersRow, "VALUES (", "VALUES (5,", 1)},
	} {
		t.Run(c.name, func(t *testing.T) {
			r := runCLI(t, []string{"anonymize"}, strings.NewReader(c.dump), testutil.SeededReader("repro"))
			if r.code != 0 {
				t.Fatalf("exit %d, want 0\nstderr:\n%s", r.code, r.stderr)
			}
			if bytes.Contains(r.stdout, []byte("rcnry.stop@mail.test")) {
				t.Errorf("the raw users email is in the output")
			}
		})
	}
}

// F-78, D-11: the servers know no charset introducer spelled with a
// letter outside ASCII, such as _bİnary (U+0130), so the run stops on it
// as on any introducer that it does not know.
func TestRunStopsOnAnIntroducerWithANonASCIILetter(t *testing.T) {
	dump := stopBase + "INSERT INTO `wp_users` VALUES (7902,_bİnary 'cnryi_login','p','n'," +
		"'cnryi.hidden@mail.test','u','2019-03-04 05:06:07','k',0,'d');\n"
	r := runCLI(t, []string{"anonymize"}, strings.NewReader(dump), testutil.SeededReader("repro"))
	if r.code == 0 {
		t.Errorf("exit 0, want a stop on the introducer\nstderr:\n%s", r.stderr)
	}
}

// labeledLoop is a labeled LOOP whose first statement is a CASE: the
// reader reads it as a statement only when the label is no block word
// to it.
func labeledLoop(label string) string {
	return label + ": LOOP CASE 1 WHEN 1 THEN LEAVE " + label + "; END CASE; END LOOP " + label + ";"
}
