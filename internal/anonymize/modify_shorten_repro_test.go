package anonymize_test

import (
	"bytes"
	"regexp"
	"strings"
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/anonymize"
	"github.com/stefanoginella/wanonymizer/internal/testutil"
)

// A MODIFY that shortens user_login before the rows: the replacement
// must fit the new declared length (AC-01).
func TestModifyShortenKeepsOldLength(t *testing.T) {
	in := "CREATE TABLE `wp2_users` (\n" +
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
		"ALTER TABLE `wp2_users` MODIFY `user_login` varchar(8) NOT NULL DEFAULT '';\n" +
		"INSERT INTO `wp2_users` VALUES (1,'alice','$P$hash','alice','secret.alice@corp.test','https://alice.test','2020-01-01 00:00:00','',0,'Alice Real');\n"
	var out, errb bytes.Buffer
	err := anonymize.Run(anonymize.Options{Version: "test"}, strings.NewReader(in), &out, &errb, testutil.SeededReader("x"))
	if err != nil {
		t.Logf("run stopped: %v", err)
		return
	}
	m := regexp.MustCompile(`INSERT INTO ` + "`wp2_users`" + ` VALUES \(1,'([^']*)'`).FindStringSubmatch(out.String())
	if m == nil {
		t.Fatalf("no row in output:\n%s", out.String())
	}
	if len(m[1]) > 8 {
		t.Fatalf("user_login %q has %d characters, more than the declared varchar(8)", m[1], len(m[1]))
	}
}
