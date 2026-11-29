package main

import (
	"bytes"
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/testutil"
)

// F-72, D-38: a CASE statement as the statement of a DECLARE ... HANDLER is
// not at the reader's statement start, so it opens a CASE expression,
// and the CASE of its END CASE opens a second one. The reader then stays
// one block deeper than the server, and a top-level ";" followed by a
// hidden INSERT in the DELIMITER chunk must still stop the run.
func TestRunStopsOnAStatementAfterABodyWithAHandlerCase(t *testing.T) {
	row := "INSERT INTO `wp_users` VALUES (7912,'cnryx_login','$P$Bcnryx.hidden.pass'," +
		"'cnryx-hidden-nice','cnryx.hidden@mail.test','https://cnryx-hidden.test','2019-03-04 05:06:07'," +
		"'1700000000:cnryx-hidden-key',0,'Cnryx Hidden Display')"
	for name, tail := range map[string]string{
		"reported, balanced by AS end": "; SELECT 1 AS end;;",
		"unbalanced":                   ";;",
	} {
		t.Run(name, func(t *testing.T) {
			chunk := "CREATE TRIGGER `t` BEFORE INSERT ON `wp_users` FOR EACH ROW BEGIN " +
				"DECLARE CONTINUE HANDLER FOR SQLEXCEPTION CASE 1 WHEN 1 THEN SET @x = 1; END CASE; END; " +
				row + tail
			dump := []byte(stopBase + "DELIMITER ;;\n" + chunk + "\nDELIMITER ;\n")
			r := runCLI(t, []string{"anonymize"}, bytes.NewReader(dump), testutil.SeededReader("repro"))
			leaked := bytes.Contains(r.stdout, []byte("cnryx.hidden@mail.test"))
			t.Logf("exit=%d leaked=%v\nstderr:\n%s", r.code, leaked, r.stderr)
			if r.code == 0 && leaked {
				t.Errorf("exit 0 with the raw users row in the output")
			}
		})
	}
}
