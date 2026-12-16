package main

import (
	"bytes"
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/testutil"
)

// Repro: inside a DELIMITER ;; block, a pass-through head followed by
// "; INSERT INTO wp_users ..." before ";;" must not let the row through.
func TestReproDelimiterChunkHidesInsert(t *testing.T) {
	heads := []string{
		"SET @x = 1",
		"COMMIT",
		"LOCK TABLES `wp_users` WRITE",
		"TRUNCATE TABLE `wp_users`",
		"/*!50003 CREATE*/ /*!50003 TRIGGER `t1` BEFORE INSERT ON `wp_users` FOR EACH ROW SET @y = 1 */",
	}
	row := "INSERT INTO `wp_users` VALUES (7911,'rcnry_hidden_login','$P$Brcnry.hidden.pass'," +
		"'rcnry-hidden-nice','rcnry.hidden@mail.test','https://rcnry-hidden.test','2019-03-04 05:06:07'," +
		"'1700000000:rcnry-hidden-key',0,'Rcnry Hidden Display')"
	for _, h := range heads {
		t.Run(h, func(t *testing.T) {
			dump := []byte(stopBase + "DELIMITER ;;\n" + h + "; " + row + ";;\nDELIMITER ;\n")
			r := runCLI(t, []string{"anonymize"}, bytes.NewReader(dump), testutil.SeededReader("repro"))
			leaked := bytes.Contains(r.stdout, []byte("rcnry.hidden@mail.test"))
			t.Logf("exit=%d leaked=%v\nstderr:\n%s", r.code, leaked, r.stderr)
			if r.code == 0 && leaked {
				t.Errorf("exit 0 with the raw users row in the output")
			}
		})
	}
}
