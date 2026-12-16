package anonymize_test

import (
	"bytes"
	"strings"
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/anonymize"
	"github.com/stefanoginella/wanonymizer/internal/testutil"
)

// F-12, D-37: ALTER TABLE IF EXISTS that moves user_email forgets the
// table's columns, so an INSERT without a column list in the new order
// does not keep the original email with exit 0.
func TestAlterTableIfExistsMoveDoesNotLeakTheEmail(t *testing.T) {
	in := "CREATE TABLE `wp_users` (`ID` bigint, `user_login` varchar(60), `user_pass` varchar(255), " +
		"`user_nicename` varchar(50), `user_email` varchar(100), `user_url` varchar(100), `user_registered` datetime, " +
		"`user_activation_key` varchar(255), `user_status` int, `display_name` varchar(250));\n" +
		"ALTER TABLE IF EXISTS `wp_users` MODIFY `user_email` varchar(100) NOT NULL DEFAULT '' AFTER `user_registered`;\n" +
		// The new order: ID, login, pass, nicename, url, registered, email, key, status, display.
		"INSERT INTO `wp_users` VALUES (1,'alice','$P$hash','alice','https://alice.test','2020-01-01 00:00:00'," +
		"'secret.alice@corp.test','',0,'Alice Real');\n"
	var out, errb bytes.Buffer
	err := anonymize.Run(anonymize.Options{Version: "test"}, strings.NewReader(in), &out, &errb, testutil.SeededReader("x"))
	if err == nil && strings.Contains(out.String(), "secret.alice@corp.test") {
		t.Fatalf("run exited 0 and the output holds the original email:\n%s", out.String())
	}
}
