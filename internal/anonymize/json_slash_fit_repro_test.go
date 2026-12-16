package anonymize_test

import (
	"bytes"
	"regexp"
	"strconv"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/stefanoginella/wanonymizer/internal/anonymize"
	"github.com/stefanoginella/wanonymizer/internal/testutil"
)

// M-010.AC-03, F-50: in a JSON string written with \/ escapes, as PHP's
// json_encode() writes it by default, a known user's URL replacement
// with more slashes than the old URL keeps the value in its column,
// each / counted as the two characters \/ that the walk writes.
func TestKnownURLInSlashEscapedJSONStringFitsColumn(t *testing.T) {
	const payload = `{"site":"https:\/\/jeandupont.com"}`
	limit := utf8.RuneCountInString(payload)
	in := "SET NAMES utf8mb4;\n" +
		"CREATE TABLE `wp_users` (`ID` bigint, `user_login` varchar(60), `user_pass` varchar(255), " +
		"`user_nicename` varchar(50), `user_email` varchar(100), `user_url` varchar(100), " +
		"`user_registered` datetime, `user_activation_key` varchar(255), `user_status` int, `display_name` varchar(250));\n" +
		"INSERT INTO `wp_users` VALUES (1,'jeand','$P$hash','jeand','jean@corp.test'," +
		"'https://jeandupont.com','2020-01-01 00:00:00','',0,'Jean Dupont');\n" +
		"CREATE TABLE `wp_plugin` (`id` bigint NOT NULL, `payload` varchar(" + strconv.Itoa(limit) + ") NOT NULL, PRIMARY KEY (`id`));\n" +
		"INSERT INTO `wp_plugin` VALUES (1,'" + sqlQuote.Replace(payload) + "');\n"
	var out, errb bytes.Buffer
	if err := anonymize.Run(anonymize.Options{Version: "test"}, strings.NewReader(in), &out, &errb, testutil.SeededReader("f50")); err != nil {
		t.Fatalf("run failed: %v\nstderr:\n%s", err, errb.String())
	}
	m := regexp.MustCompile("INSERT INTO `wp_plugin` VALUES \\(1,'((?:[^'\\\\]|\\\\.)*)'\\)").FindStringSubmatch(out.String())
	if m == nil {
		t.Fatalf("no wp_plugin row in the output:\n%s", out.String())
	}
	got := sqlUnquote.Replace(m[1])
	if got == payload {
		t.Fatalf("the sweep did not change the payload %q", got)
	}
	if n := utf8.RuneCountInString(got); n > limit {
		t.Errorf("payload %q is %d characters, longer than varchar(%d) (was %q)", got, n, limit, payload)
	}
}
