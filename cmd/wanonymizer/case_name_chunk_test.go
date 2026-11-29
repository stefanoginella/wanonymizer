package main

import (
	"bytes"
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/testutil"
)

// F-80, D-38: a block word right after @, @@, or "." is a variable name or
// an identifier to the server, never a block word, so @case or t.case
// opens no block and @end or t.end closes none; a hidden INSERT after the
// body of a DELIMITER chunk must still stop the run, and a body that names
// such a variable or column must pass.
func TestRunReadsABlockWordAfterAnAtOrADotAsAName(t *testing.T) {
	row := "INSERT INTO `wp_users` VALUES (7931,'cnrya_login','$P$Bcnrya.hidden.pass'," +
		"'cnrya-hidden-nice','cnrya.hidden@mail.test','https://cnrya-hidden.test','2019-03-04 05:06:07'," +
		"'1700000000:cnrya-hidden-key',0,'Cnrya Hidden Display')"
	for _, c := range []struct{ name, body string }{
		{"user variable @case", "SET @case = 1;"},
		{"qualified column t.case", "SELECT t.case FROM t;"},
		{"system variable @@session.begin", "SET @x = @@session.begin;"},
		{"control user variable @cas", "SET @cas = 1;"},
		{"control qualified column t.cas", "SELECT t.cas FROM t;"},
	} {
		t.Run("hidden row after "+c.name, func(t *testing.T) {
			chunk := "CREATE PROCEDURE p() BEGIN " + c.body + " END; " + row + ";;"
			dump := []byte(stopBase + "DELIMITER ;;\n" + chunk + "\nDELIMITER ;\n")
			r := runCLI(t, []string{"anonymize"}, bytes.NewReader(dump), testutil.SeededReader("repro"))
			leaked := bytes.Contains(r.stdout, []byte("cnrya.hidden@mail.test"))
			t.Logf("exit=%d leaked=%v\nstderr:\n%s", r.code, leaked, r.stderr)
			if r.code == 0 && leaked {
				t.Errorf("exit 0 with the raw users row in the output")
			}
		})
	}
	for _, body := range []string{"SET @end = 1;", "SELECT t.end FROM t;", "SELECT t.if, @loop, @@repeat;"} {
		t.Run("passes "+body, func(t *testing.T) {
			chunk := "CREATE PROCEDURE p() BEGIN " + body + " END;;"
			dump := []byte(stopBase + "DELIMITER ;;\n" + chunk + "\nDELIMITER ;\n")
			r := runCLI(t, []string{"anonymize"}, bytes.NewReader(dump), testutil.SeededReader("repro"))
			mustExit(t, r, 0)
			if !bytes.Contains(r.stdout, []byte(chunk)) {
				t.Errorf("the output lacks the body:\n%s", r.stdout)
			}
		})
	}
}

// F-80, F-75: a DELIMITER chunk whose body ends at the delimiter with a
// compound block still open stops the run, as the reader cannot tell where
// the server ends the body.
func TestRunStopsOnAChunkThatEndsWithABlockOpen(t *testing.T) {
	for name, chunk := range map[string]string{
		"BEGIN":                  "CREATE PROCEDURE p() BEGIN SELECT 1;;",
		"IF in BEGIN":            "CREATE PROCEDURE p() BEGIN IF 1 THEN SELECT 1; END;;",
		"BEGIN at the delimiter": "CREATE PROCEDURE p() BEGIN;;",
	} {
		t.Run(name, func(t *testing.T) {
			dump := []byte(stopBase + "DELIMITER ;;\n" + chunk + "\nDELIMITER ;\n")
			r := runCLI(t, []string{"anonymize"}, bytes.NewReader(dump), testutil.SeededReader("repro"))
			mustExit(t, r, 1)
			if !bytes.Contains(r.stderr, []byte("CREATE PROCEDURE: a body that ends at the delimiter with a compound block still open")) {
				t.Errorf("stderr lacks the stop:\n%s", r.stderr)
			}
		})
	}
}
