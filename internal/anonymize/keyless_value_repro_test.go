package anonymize_test

import (
	"bytes"
	"strings"
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/anonymize"
	"github.com/stefanoginella/wanonymizer/internal/testutil"
)

// An INSERT into wp_usermeta whose column list leaves out meta_key must
// not write its meta_value under the rule of the previous row's key.
func TestKeylessUsermetaValueDoesNotLeak(t *testing.T) {
	in := "CREATE TABLE `wp_usermeta` (`umeta_id` bigint, `user_id` bigint, `meta_key` varchar(255), `meta_value` longtext);\n" +
		"INSERT INTO `wp_usermeta` VALUES (1,1,'rich_editing','true');\n" +
		"INSERT INTO `wp_usermeta` (`umeta_id`,`user_id`,`meta_value`) VALUES (2,1,'CANARY-SESSION-SECRET1');\n"
	var out, errb bytes.Buffer
	err := anonymize.Run(anonymize.Options{Version: "test"}, strings.NewReader(in), &out, &errb, testutil.SeededReader("x"))
	t.Logf("err=%v\nstdout:\n%s\nstderr:\n%s", err, out.String(), errb.String())
	if err == nil && strings.Contains(out.String(), "CANARY-SESSION-SECRET1") {
		t.Fatalf("run exited 0 and the output holds the canary")
	}
	// The rule of a value comes from its key: with no key column, the run
	// stops, with a reason that names the cause.
	if err == nil {
		t.Fatalf("the run did not stop at an INSERT of values without their keys")
	}
	for _, wrong := range []string{"users row", "unknown rule"} {
		if strings.Contains(err.Error(), wrong) {
			t.Errorf("the error %q names %q", err, wrong)
		}
	}
	if strings.Contains(out.String(), "CANARY-SESSION-SECRET1") || strings.Contains(err.Error(), "CANARY") {
		t.Errorf("the output or the error holds the canary")
	}
}
