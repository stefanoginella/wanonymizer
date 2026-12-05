package anonymize_test

import (
	"bytes"
	"encoding/hex"
	"strings"
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/anonymize"
	"github.com/stefanoginella/wanonymizer/internal/testutil"
)

// A serialized value that the run rewrites inside keeps the original's
// other bytes, so it keeps the original token's form too: its charset
// introducer, or its hex form, so that the server reads those bytes in
// the same character set.
func TestRewrittenSerializedValueKeepsItsTokenForm(t *testing.T) {
	// A latin1 é (0xE9) in a field that no rule names, and a credit that
	// the rule empties.
	value := "a:2:{s:4:\"file\";s:5:\"caf\xe9x\";s:10:\"image_meta\";a:1:{s:6:\"credit\";s:3:\"Bob\";}}"
	want := "a:2:{s:4:\"file\";s:5:\"caf\xe9x\";s:10:\"image_meta\";a:1:{s:6:\"credit\";s:0:\"\";}}"
	quoted := strings.ReplaceAll(want, `"`, `\"`) // as the writer escapes it
	head := "SET NAMES utf8mb4;\n" +
		"CREATE TABLE `wp_postmeta` (`meta_id` bigint, `post_id` bigint, `meta_key` varchar(255), `meta_value` longtext);\n"
	for name, c := range map[string]struct{ literal, want string }{
		"introducer":            {"_latin1'" + value + "'", "_latin1'" + quoted + "'"},
		"introducer and spaces": {"_latin1  '" + value + "'", "_latin1  '" + quoted + "'"},
		"0x hex":                {"0x" + hex.EncodeToString([]byte(value)), "0x" + strings.ToUpper(hex.EncodeToString([]byte(want)))},
		"X'' hex":               {"X'" + hex.EncodeToString([]byte(value)) + "'", "X'" + strings.ToUpper(hex.EncodeToString([]byte(want))) + "'"},
		"introducer and hex":    {"_binary 0x" + hex.EncodeToString([]byte(value)), "_binary 0x" + strings.ToUpper(hex.EncodeToString([]byte(want)))},
	} {
		in := head + "INSERT INTO `wp_postmeta` VALUES (1,1,'_wp_attachment_metadata'," + c.literal + ");\n"
		var out, errb bytes.Buffer
		if err := anonymize.Run(anonymize.Options{Version: "test"}, strings.NewReader(in), &out, &errb, testutil.SeededReader("x")); err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		if !strings.Contains(out.String(), "(1,1,'_wp_attachment_metadata',"+c.want+")") {
			t.Errorf("%s: the rewritten value lost its token's form:\n%q", name, out.String())
		}
	}
}
