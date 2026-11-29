package anonymize_test

import (
	"bytes"
	"strings"
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/anonymize"
	"github.com/stefanoginella/wanonymizer/internal/testutil"
)

// caseCreate is the CREATE TABLE of a users table named name, and
// caseRow a row of it with canary values and no column list.
func caseCreate(name string) string {
	return "CREATE TABLE `" + name + "` (`ID` bigint, `user_login` varchar(60), `user_pass` varchar(255), " +
		"`user_nicename` varchar(50), `user_email` varchar(100), `user_url` varchar(100), `user_registered` datetime, " +
		"`user_activation_key` varchar(255), `user_status` int, `display_name` varchar(250));\n"
}

func caseRow(name string) string {
	return "INSERT INTO `" + name + "` VALUES (1,'canary_login','$P$canaryhash','canary-nicename'," +
		"'canary.email@corp.test','https://canary-url.test','2020-01-01 00:00:00','canarykey',0,'Canary Display');\n"
}

// F-71, D-20: table names compare without case, so a users table named
// with capitals, also in another case in its CREATE TABLE than in its
// INSERT, or with a --prefix in another case, is anonymized: its row is
// written, and no original value reaches the output.
func TestUsersTableNamedWithCapitalsIsAnonymized(t *testing.T) {
	for _, c := range []struct {
		name, create, insert, prefix string
	}{
		{"WP_Users", "WP_Users", "WP_Users", ""},
		{"wp_USERS", "wp_USERS", "wp_USERS", ""},
		{"CREATE in another case than INSERT", "wp_users", "WP_USERS", ""},
		{"lower-case prefix, table with capitals", "WP_Users", "WP_Users", "wp_"},
		{"prefix with capitals, lower-case table", "wp_users", "wp_users", "WP_"},
	} {
		t.Run(c.name, func(t *testing.T) {
			var out, errb bytes.Buffer
			in := caseCreate(c.create) + caseRow(c.insert)
			opts := anonymize.Options{Version: "test", Prefix: c.prefix}
			if err := anonymize.Run(opts, strings.NewReader(in), &out, &errb, testutil.SeededReader("table case")); err != nil {
				t.Fatalf("run failed: %v\nstderr:\n%s", err, errb.String())
			}
			if !strings.Contains(out.String(), "INSERT INTO `"+c.insert+"` VALUES (1,'") ||
				!strings.Contains(out.String(), "'2020-01-01 00:00:00'") {
				t.Fatalf("the users row is not in the output:\n%s", out.String())
			}
			for _, canary := range []string{"canary_login", "canaryhash", "canary-nicename", "canary.email",
				"canary-url", "canarykey", "Canary Display"} {
				if strings.Contains(out.String(), canary) {
					t.Errorf("output holds the original %q:\n%s", canary, out.String())
				}
			}
		})
	}
}
