package main

import (
	"bytes"
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/testutil"
)

// F-72, F-68, D-38: a hex error code and MariaDB's +<code> are handler
// conditions too. A head that the reader does not read as a handler
// makes a CASE action open a CASE expression, and its END CASE a second
// one, so a users INSERT after the body hides from the run: the run
// must not exit 0 with the raw row.
func TestRunStopsOnAStatementAfterAHandlerWithACodeCondition(t *testing.T) {
	row := "INSERT INTO `wp_users` VALUES (7913,'cnryh_login','$P$Bcnryh.hidden.pass'," +
		"'cnryh-hidden-nice','cnryh.hidden@mail.test','https://cnryh-hidden.test','2019-03-04 05:06:07'," +
		"'1700000000:cnryh-hidden-key',0,'Cnryh Hidden Display')"
	for _, cond := range []string{"0x426", "+1062", "0x426, 1062", "1062, 0x427"} {
		t.Run(cond, func(t *testing.T) {
			chunk := "CREATE TRIGGER `t` BEFORE INSERT ON `wp_users` FOR EACH ROW BEGIN " +
				"DECLARE CONTINUE HANDLER FOR " + cond + " CASE 1 WHEN 1 THEN SET @x = 1; END CASE; END; " +
				row + ";;"
			dump := []byte(stopBase + "DELIMITER ;;\n" + chunk + "\nDELIMITER ;\n")
			r := runCLI(t, []string{"anonymize"}, bytes.NewReader(dump), testutil.SeededReader("repro"))
			if r.code == 0 && bytes.Contains(r.stdout, []byte("cnryh.hidden@mail.test")) {
				t.Errorf("exit 0 with the raw users row in the output\nstderr:\n%s", r.stderr)
			}
		})
	}
}
