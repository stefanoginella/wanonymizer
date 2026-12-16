package anonymize_test

import (
	"bytes"
	"strings"
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/anonymize"
	"github.com/stefanoginella/wanonymizer/internal/testutil"
)

// A value that cannot be replaced outside a users table stops the run
// with a reason that names its row correctly, not "the users row".
func TestReplaceErrorOutsideUsersNamesTheRow(t *testing.T) {
	in := "CREATE TABLE `wp_registration_log` (`ID` bigint, `email` varchar(255), `IP` varchar(8), " +
		"`blog_id` bigint, `date_registered` datetime);\n" +
		"INSERT INTO `wp_registration_log` VALUES (1,'a@mail.test','10.0.0.1',1,'2020-01-01 00:00:00');\n"
	var out, errb bytes.Buffer
	err := anonymize.Run(anonymize.Options{Version: "test"}, strings.NewReader(in), &out, &errb, testutil.SeededReader("x"))
	if err == nil {
		t.Fatalf("the run did not stop at an IP column of 8 characters")
	}
	if strings.Contains(err.Error(), "users row") {
		t.Errorf("the error %q names the users row in wp_registration_log", err)
	}
}
