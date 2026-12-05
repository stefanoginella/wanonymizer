package main

import (
	"bytes"
	"strings"
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/testutil"
)

func usersTableWith(cols string) string {
	return "CREATE TABLE `wp_users` (\n" +
		"  `ID` bigint unsigned NOT NULL AUTO_INCREMENT,\n" +
		"  `user_login` varchar(60) NOT NULL DEFAULT '',\n" +
		"  `user_pass` varchar(255) NOT NULL DEFAULT '',\n" +
		"  `user_nicename` varchar(50) NOT NULL DEFAULT '',\n" +
		cols +
		"  `user_url` varchar(100) NOT NULL DEFAULT '',\n" +
		"  `user_registered` datetime NOT NULL DEFAULT '0000-00-00 00:00:00',\n" +
		"  `user_activation_key` varchar(255) NOT NULL DEFAULT '',\n" +
		"  `user_status` int NOT NULL DEFAULT '0',\n" +
		"  `display_name` varchar(250) NOT NULL DEFAULT '',\n" +
		"  PRIMARY KEY (`ID`)\n" +
		") ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;\n"
}

// The finding: USE does not make the reader forget known columns, so an
// INSERT into db1's wp_users is read with db2's column order.
func TestUseKeepsColumnsOfAnotherDatabaseRepro(t *testing.T) {
	a := "  `user_email` varchar(100) NOT NULL DEFAULT '',\n  `acme_note` varchar(100) NOT NULL DEFAULT '',\n"
	b := "  `acme_note` varchar(100) NOT NULL DEFAULT '',\n  `user_email` varchar(100) NOT NULL DEFAULT '',\n"
	dump := stopHeader +
		"USE `db1`;\n" + usersTableWith(a) +
		"USE `db2`;\n" + usersTableWith(b) +
		"USE `db1`;\n" +
		"INSERT INTO `wp_users` VALUES (7901,'rcnry_alice_login','$P$Brcnry.alice.pass'," +
		"'rcnry-alice-nice','rcnry.alice@mail.test','plain note','https://rcnry-alice.test','2019-03-04 05:06:07'," +
		"'1700000000:rcnry-alice-key',0,'Rcnry Alice Display');\n"
	r := runCLI(t, []string{"anonymize"}, bytes.NewReader([]byte(dump)), testutil.SeededReader("use"))
	t.Logf("exit %d", r.code)
	for _, line := range strings.Split(string(r.stdout), "\n") {
		if strings.HasPrefix(line, "INSERT") {
			t.Logf("out: %s", line)
		}
	}
	if bytes.Contains(r.stdout, []byte("rcnry.alice@mail.test")) {
		t.Fatalf("exit %d: the original email rcnry.alice@mail.test is in the output", r.code)
	}
}
