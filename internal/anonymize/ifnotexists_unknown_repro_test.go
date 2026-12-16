package anonymize_test

import (
	"bytes"
	"strings"
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/anonymize"
	"github.com/stefanoginella/wanonymizer/internal/testutil"
)

const reproCreateA = "CREATE TABLE `wp_users` (`ID` bigint, `user_login` varchar(60), `user_pass` varchar(255), " +
	"`user_nicename` varchar(50), `user_email` varchar(100), `user_url` varchar(100), `user_registered` datetime, " +
	"`user_activation_key` varchar(255), `user_status` int, `display_name` varchar(250), `acme_note` varchar(100));\n"

const reproSecret = "secret.alice@corp.test"

func reproRun(t *testing.T, in string) {
	t.Helper()
	var out, errb bytes.Buffer
	err := anonymize.Run(anonymize.Options{Version: "test"}, strings.NewReader(in), &out, &errb, testutil.SeededReader("x"))
	if err == nil && strings.Contains(out.String(), reproSecret) {
		t.Fatalf("run exited 0 and the output holds the original email:\n%s\nstderr:\n%s", out.String(), errb.String())
	}
	t.Logf("err=%v", err)
}

// Run 1: ALTER moves user_email FIRST (forgets), then CREATE TABLE IF NOT
// EXISTS with the old order A; the server keeps the moved order.
func TestReproIfNotExistsAfterAlter(t *testing.T) {
	alter := "ALTER TABLE `wp_users` MODIFY `user_email` varchar(100) FIRST;\n"
	ine := strings.Replace(reproCreateA, "CREATE TABLE", "CREATE TABLE IF NOT EXISTS", 1)
	// moved order: email, ID, login, pass, nicename, url, registered, key, status, display, note
	row := "INSERT INTO `wp_users` VALUES ('" + reproSecret + "',1,'alice','$P$hash','alice','https://a.test','2020-01-01 00:00:00','',0,'Alice Real','n');\n"
	reproRun(t, reproCreateA+alter+ine+row)
}

// Run 2: CREATE TABLE IF NOT EXISTS `WP_USERS` (other case) with
// user_email and acme_note swapped; INSERT into WP_USERS in A order.
func TestReproIfNotExistsOtherCase(t *testing.T) {
	sw := strings.Replace(reproCreateA, "`user_email` varchar(100)", "`TMPX` varchar(100)", 1)
	sw = strings.Replace(sw, "`acme_note` varchar(100)", "`user_email` varchar(100)", 1)
	sw = strings.Replace(sw, "`TMPX` varchar(100)", "`acme_note` varchar(100)", 1)
	sw = strings.Replace(sw, "CREATE TABLE `wp_users`", "CREATE TABLE IF NOT EXISTS `WP_USERS`", 1)
	row := "INSERT INTO `WP_USERS` VALUES (1,'alice','$P$hash','alice','" + reproSecret + "','https://a.test','2020-01-01 00:00:00','',0,'Alice Real','n');\n"
	reproRun(t, reproCreateA+sw+row)
}

// Run 3: CREATE TEMPORARY TABLE IF NOT EXISTS wp_users in the swapped
// order, then an INSERT in that order.
func TestReproTemporaryIfNotExists(t *testing.T) {
	sw := strings.Replace(reproCreateA, "`user_email` varchar(100)", "`TMPX` varchar(100)", 1)
	sw = strings.Replace(sw, "`acme_note` varchar(100)", "`user_email` varchar(100)", 1)
	sw = strings.Replace(sw, "`TMPX` varchar(100)", "`acme_note` varchar(100)", 1)
	sw = strings.Replace(sw, "CREATE TABLE", "CREATE TEMPORARY TABLE IF NOT EXISTS", 1)
	// swapped order: ..., acme_note at index 4, ..., user_email last
	row := "INSERT INTO `wp_users` VALUES (1,'alice','$P$hash','alice','n','https://a.test','2020-01-01 00:00:00','',0,'Alice Real','" + reproSecret + "');\n"
	reproRun(t, reproCreateA+sw+row)
}

// Other: two databases (USE), the second wp_users with swapped columns.
func TestReproIfNotExistsAfterUse(t *testing.T) {
	sw := strings.Replace(reproCreateA, "`user_email` varchar(100)", "`TMPX` varchar(100)", 1)
	sw = strings.Replace(sw, "`acme_note` varchar(100)", "`user_email` varchar(100)", 1)
	sw = strings.Replace(sw, "`TMPX` varchar(100)", "`acme_note` varchar(100)", 1)
	sw = strings.Replace(sw, "CREATE TABLE", "CREATE TABLE IF NOT EXISTS", 1)
	row := "INSERT INTO `wp_users` VALUES (1,'alice','$P$hash','alice','n','https://a.test','2020-01-01 00:00:00','',0,'Alice Real','" + reproSecret + "');\n"
	reproRun(t, "USE `a`;\n"+strings.Replace(reproCreateA, "CREATE TABLE", "CREATE TABLE IF NOT EXISTS", 1)+"USE `b`;\n"+sw+row)
}
