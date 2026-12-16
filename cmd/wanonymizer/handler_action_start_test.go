package main

import (
	"bytes"
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/testutil"
)

// F-72, D-44: after a complete handler condition, a token that is no
// comma and cannot start a statement, such as a ".", a string, or a ")",
// is no action. Read as one, it leaves the CASE action a CASE expression,
// and its END CASE opens a second one, so a users INSERT after the body
// hides from the run: the run must not exit 0 with the raw row.
func TestRunStopsOnAHandlerConditionFollowedByNoStatement(t *testing.T) {
	row := "INSERT INTO `wp_users` VALUES (7914,'cnryd_login','$P$Bcnryd.hidden.pass'," +
		"'cnryd-hidden-nice','cnryd.hidden@mail.test','https://cnryd-hidden.test','2019-03-04 05:06:07'," +
		"'1700000000:cnryd-hidden-key',0,'Cnryd Hidden Display')"
	for _, c := range []struct{ name, cond, tail string }{
		{"dotted name", "a.b", ";;"},
		{"dotted name, balanced by AS end", "a.b", "; SELECT 1 AS end;;"},
		{"code and string", "1062 'x'", ";;"},
		{"sqlstate and two strings", "SQLSTATE '230' '00'", ";;"},
		{"code and parenthesis", "1062 )", ";;"},
	} {
		t.Run(c.name, func(t *testing.T) {
			chunk := "CREATE TRIGGER `t` BEFORE INSERT ON `wp_users` FOR EACH ROW BEGIN " +
				"DECLARE CONTINUE HANDLER FOR " + c.cond + " CASE 1 WHEN 1 THEN SET @x = 1; END CASE; END; " +
				row + c.tail
			dump := []byte(stopBase + "DELIMITER ;;\n" + chunk + "\nDELIMITER ;\n")
			r := runCLI(t, []string{"anonymize"}, bytes.NewReader(dump), testutil.SeededReader("repro"))
			leaked := bytes.Contains(r.stdout, []byte("cnryd.hidden@mail.test"))
			t.Logf("exit=%d leaked=%v\nstderr:\n%s", r.code, leaked, r.stderr)
			if r.code == 0 && leaked {
				t.Errorf("exit 0 with the raw users row in the output")
			}
		})
	}
}

// F-72, D-44: the action of a handler may also start with a `quoted`
// label or the ( of a parenthesized SELECT, as in the MySQL and MariaDB
// grammars, and the run passes such a body.
func TestRunPassesAHandlerActionThatStartsWithAQuotedLabelOrParenthesis(t *testing.T) {
	for _, action := range []string{
		"(SELECT 1);",
		"`h`: BEGIN SET @x = 1; END `h`;",
	} {
		t.Run(action, func(t *testing.T) {
			chunk := "CREATE PROCEDURE `p`() BEGIN DECLARE CONTINUE HANDLER FOR SQLEXCEPTION " + action + " SELECT 1; END;;"
			dump := []byte(stopBase + "DELIMITER ;;\n" + chunk + "\nDELIMITER ;\n")
			r := runCLI(t, []string{"anonymize"}, bytes.NewReader(dump), testutil.SeededReader("repro"))
			if r.code != 0 {
				t.Errorf("exit %d, want 0\nstderr:\n%s", r.code, r.stderr)
			}
		})
	}
}
