package anonymize_test

import (
	"bytes"
	"strings"
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/anonymize"
	"github.com/stefanoginella/wanonymizer/internal/testutil"
)

// An INSERT into a table of the rules whose columns name one column
// twice must not copy the second value as it is: the run stops, with a
// reason that names the cause and no value of the dump (F-81).
func TestInsertNamingAColumnTwiceStops(t *testing.T) {
	const usermeta = "CREATE TABLE `wp_usermeta` (`umeta_id` bigint, `user_id` bigint, " +
		"`meta_key` varchar(255), `meta_value` longtext);\n"
	const users = "CREATE TABLE `wp_users` (`ID` bigint, `user_login` varchar(60), `user_pass` varchar(255), " +
		"`user_nicename` varchar(50), `user_email` varchar(100), `user_url` varchar(100), " +
		"`user_registered` datetime, `user_activation_key` varchar(255), `user_status` int, " +
		"`display_name` varchar(250));\n"
	cases := map[string]string{
		"value column of a table of keys": usermeta +
			"INSERT INTO `wp_usermeta` (`umeta_id`,`user_id`,`meta_key`,`meta_value`,`meta_value`) " +
			"VALUES (1,1,'description','x','CANARY-DUP');\n",
		"value column in another case": usermeta +
			"INSERT INTO `wp_usermeta` (`umeta_id`,`user_id`,`meta_key`,`META_VALUE`,`meta_value`) " +
			"VALUES (1,1,'description','x','CANARY-DUP');\n",
		"key column of a table of keys": usermeta +
			"INSERT INTO `wp_usermeta` (`umeta_id`,`user_id`,`meta_key`,`meta_key`,`meta_value`) " +
			"VALUES (1,1,'rich_editing','description','CANARY-DUP');\n",
		"column of a users table": users +
			"INSERT INTO `wp_users` (`ID`,`user_login`,`user_email`,`user_email`,`display_name`) " +
			"VALUES (1,'admin','a@mail.test','CANARY-DUP@mail.test','Admin');\n",
		"column of a ruled table": "CREATE TABLE `wp_comments` (`comment_ID` bigint, `comment_post_ID` bigint, " +
			"`comment_author` tinytext, `comment_author_email` varchar(100), `comment_author_url` varchar(200), " +
			"`comment_author_IP` varchar(100), `comment_date` datetime, `comment_date_gmt` datetime, " +
			"`comment_content` text, `comment_karma` int, `comment_approved` varchar(20), " +
			"`comment_agent` varchar(255), `comment_type` varchar(20), `comment_parent` bigint, `user_id` bigint);\n" +
			"INSERT INTO `wp_comments` (`comment_ID`,`comment_author_email`,`comment_author_email`) " +
			"VALUES (1,'a@mail.test','CANARY-DUP@mail.test');\n",
		"column list without a CREATE TABLE": "INSERT INTO `wp_usermeta` " +
			"(`umeta_id`,`user_id`,`meta_key`,`meta_value`,`meta_value`) " +
			"VALUES (1,1,'description','x','CANARY-DUP');\n",
		"CREATE TABLE naming a column twice": "CREATE TABLE `wp_usermeta` (`umeta_id` bigint, `user_id` bigint, " +
			"`meta_key` varchar(255), `meta_value` longtext, `meta_value` longtext);\n" +
			"INSERT INTO `wp_usermeta` VALUES (1,1,'description','x','CANARY-DUP');\n",
	}
	for name, in := range cases {
		t.Run(name, func(t *testing.T) {
			var out, errb bytes.Buffer
			err := anonymize.Run(anonymize.Options{Version: "test"}, strings.NewReader(in), &out, &errb, testutil.SeededReader("x"))
			if err == nil {
				t.Fatalf("the run did not stop; stdout:\n%s", out.String())
			}
			if !strings.Contains(err.Error(), "names one column twice") {
				t.Errorf("the error %q does not name the cause", err)
			}
			if strings.Contains(out.String(), "CANARY") || strings.Contains(err.Error(), "CANARY") ||
				strings.Contains(errb.String(), "CANARY") {
				t.Errorf("the output, the report, or the error holds the canary")
			}
		})
	}
}
