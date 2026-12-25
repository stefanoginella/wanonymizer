package anonymize_test

import (
	"bytes"
	"encoding/json"
	"fmt"
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/anonymize"
	"github.com/stefanoginella/wanonymizer/internal/cp1252"
	"github.com/stefanoginella/wanonymizer/internal/pseudo"
	"github.com/stefanoginella/wanonymizer/internal/testutil"
)

// accentName is a display name with an accent.
const accentName = "Rcnry José"

// newAccentName anonymizes, under SET NAMES charset, the value v of a
// column named field, and a users table with a user whose display name is
// accentName. It returns the value of the output and the user's new
// display name, as a UTF-8 connection reads them.
func newAccentName(t *testing.T, charset, field, v string) (value, name string) {
	t.Helper()
	bytesOf, read := func(s string) string { return s }, func(s string) string { return s }
	if charset == "latin1" {
		bytesOf = func(s string) string {
			b, ok := cp1252.Encode(s)
			if !ok {
				t.Fatalf("latin1 does not hold %q", s)
			}
			return b
		}
		read = func(s string) string { return string(fromCP1252([]byte(s))) }
	}
	dump := "SET NAMES " + charset + ";\nCREATE TABLE `wp_acme` (`id` bigint NOT NULL, `" + field + "` longtext NOT NULL);\n" +
		fmt.Sprintf("INSERT INTO `wp_acme` VALUES (1,'%s');\n", sqlQuote.Replace(bytesOf(v))) +
		caseCreate("wp_users") +
		fmt.Sprintf("INSERT INTO `wp_users` VALUES (1,'rcnry_1','$P$hash','rcnry-nice-1','rcnry.1@corp.test','','2020-01-01 00:00:00','',0,'%s');\n", bytesOf(accentName))
	var out, errb bytes.Buffer
	opts := anonymize.Options{Version: "test", Locale: pseudo.LocaleES}
	if err := runDump(t, opts, dump, &out, &errb, testutil.SeededReader("user value")); err != nil {
		t.Fatalf("run failed: %v\nstderr:\n%s", err, errb.String())
	}
	rows := map[string]string{}
	for _, m := range userKeyOut.FindAllStringSubmatch(out.String(), -1) {
		rows[m[1]] = read(sqlUnquote.Replace(m[2]))
	}
	if n := rows["wp_users"]; n == "" || n == accentName {
		t.Fatalf("new display name = %q, want a new one", n)
	}
	return rows["wp_acme"], rows["wp_users"]
}

// checkAccentName checks that a JSON string and a plain column named field
// get the new display name of the user whose name they hold, in UTF-8 and
// in latin1.
func checkAccentName(t *testing.T, field string) {
	t.Helper()
	for _, charset := range []string{"utf8mb4", "latin1"} {
		t.Run(charset+" JSON string", func(t *testing.T) {
			got, want := newAccentName(t, charset, field, `{"`+field+`":"Rcnry Jos\u00e9"}`)
			var doc map[string]string
			if err := json.Unmarshal([]byte(got), &doc); err != nil {
				t.Fatalf("%q is no JSON object of strings: %v", got, err)
			}
			if doc[field] != want {
				t.Errorf("the name in %q, want the user's new display name %q", got, want)
			}
		})
		t.Run(charset+" plain column", func(t *testing.T) {
			if got, want := newAccentName(t, charset, field, accentName); got != want {
				t.Errorf("%s = %q, want the user's new display name %q", field, got, want)
			}
		})
	}
}

// Q-021.AC-02 (Q-021 F-21): a JSON string under username that equals the
// display name of a user, accent included, gets that user's new display
// name, as the same text in a plain column does.
func TestAJSONValueThatIsADisplayNameWithAnAccentGetsTheNewName(t *testing.T) {
	checkAccentName(t, "username")
}

// Q-021 F-55 (M-004.AC-03): the same under a name with no hint, where the
// old name would stay.
func TestAJSONValueWithNoHintThatIsADisplayNameWithAnAccentGetsTheNewName(t *testing.T) {
	checkAccentName(t, "note")
}
