package anonymize_test

import (
	"bytes"
	"strings"
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/anonymize"
	"github.com/stefanoginella/wanonymizer/internal/testutil"
)

// An INSERT without a column list after an ALTER TABLE that moves
// user_email must not keep the original email.
func TestAlterReorderLeaksEmail(t *testing.T) {
	in := "CREATE TABLE `wp_users` (\n" +
		"  `ID` bigint(20) unsigned NOT NULL AUTO_INCREMENT,\n" +
		"  `user_login` varchar(60) NOT NULL DEFAULT '',\n" +
		"  `user_pass` varchar(255) NOT NULL DEFAULT '',\n" +
		"  `user_nicename` varchar(50) NOT NULL DEFAULT '',\n" +
		"  `user_email` varchar(100) NOT NULL DEFAULT '',\n" +
		"  `user_url` varchar(100) NOT NULL DEFAULT '',\n" +
		"  `user_registered` datetime NOT NULL DEFAULT '0000-00-00 00:00:00',\n" +
		"  `user_activation_key` varchar(255) NOT NULL DEFAULT '',\n" +
		"  `user_status` int(11) NOT NULL DEFAULT 0,\n" +
		"  `display_name` varchar(250) NOT NULL DEFAULT '',\n" +
		"  PRIMARY KEY (`ID`)\n" +
		") ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;\n" +
		"ALTER TABLE `wp_users` MODIFY `user_email` varchar(100) NOT NULL DEFAULT '' AFTER `user_registered`;\n" +
		// new order: ID, login, pass, nicename, url, registered, email, key, status, display
		"INSERT INTO `wp_users` VALUES (1,'alice','$P$hash','alice','https://alice.test','2020-01-01 00:00:00','secret.alice@corp.test','',0,'Alice Real');\n"
	var out, errb bytes.Buffer
	err := anonymize.Run(anonymize.Options{Version: "test"}, strings.NewReader(in), &out, &errb, testutil.SeededReader("x"))
	t.Logf("err=%v\nstdout:\n%s\nstderr:\n%s", err, out.String(), errb.String())
	if err == nil && strings.Contains(out.String(), "secret.alice@corp.test") {
		t.Fatalf("run exited 0 and the output holds the original email")
	}
}

// D-37 (replacing D-25's keep): a CREATE TABLE IF NOT EXISTS of a table
// that may exist leaves its columns unknown, since the server keeps the
// earlier table; after a DROP TABLE of it, the new columns hold. A DROP
// TABLE forgets the columns.
func TestCreateIfNotExistsOfAKnownTableStopsAndDropForgetsTheColumns(t *testing.T) {
	create := "CREATE TABLE `wp_users` (`ID` bigint, `user_login` varchar(60), `user_pass` varchar(255), " +
		"`user_nicename` varchar(50), `user_email` varchar(100), `user_url` varchar(100), `user_registered` datetime, " +
		"`user_activation_key` varchar(255), `user_status` int, `display_name` varchar(250));\n"
	// The same columns with user_email and the kept user_registered
	// swapped.
	swapped := strings.Replace(create, "`user_email` varchar(100), `user_url` varchar(100), `user_registered` datetime",
		"`user_registered` datetime, `user_url` varchar(100), `user_email` varchar(100)", 1)
	if swapped == create {
		t.Fatal("the swap does not change the CREATE TABLE")
	}
	swapped = strings.Replace(swapped, "CREATE TABLE", "CREATE TABLE IF NOT EXISTS", 1)
	row := "INSERT INTO `wp_users` VALUES (1,'alice','$P$hash','alice','secret.alice@corp.test','https://alice.test'," +
		"'2020-01-01 00:00:00','',0,'Alice Real');\n"
	swappedRow := "INSERT INTO `wp_users` VALUES (1,'alice','$P$hash','alice','2020-01-01 00:00:00','https://alice.test'," +
		"'secret.alice@corp.test','',0,'Alice Real');\n"

	for name, in := range map[string]string{
		"IF NOT EXISTS of a created table": create + swapped + row,
		"IF NOT EXISTS of an unseen table": swapped + swappedRow,
		"DROP TABLE":                       create + "DROP TABLE IF EXISTS `wp_users`;\n" + row,
	} {
		t.Run(name, func(t *testing.T) {
			var out, errb bytes.Buffer
			err := anonymize.Run(anonymize.Options{Version: "test"}, strings.NewReader(in), &out, &errb, testutil.SeededReader("x"))
			if err == nil || strings.Contains(out.String(), "secret.alice@corp.test") {
				t.Errorf("err %v, want a stop without the original email:\n%s", err, out.String())
			}
		})
	}

	var out, errb bytes.Buffer
	in := create + "DROP TABLE IF EXISTS `WP_USERS`;\n" + swapped + swappedRow
	if err := anonymize.Run(anonymize.Options{Version: "test"}, strings.NewReader(in), &out, &errb, testutil.SeededReader("x")); err != nil {
		t.Fatalf("IF NOT EXISTS after a DROP: %v", err)
	}
	if strings.Contains(out.String(), "secret.alice@corp.test") || strings.Contains(out.String(), "alice.test") {
		t.Errorf("IF NOT EXISTS after a DROP: the output holds an original value:\n%s", out.String())
	}
}
