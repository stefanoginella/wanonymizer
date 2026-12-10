package anonymize_test

import (
	"bytes"
	"encoding/json"
	"regexp"
	"strings"
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/anonymize"
	"github.com/stefanoginella/wanonymizer/internal/testutil"
	"github.com/stefanoginella/wanonymizer/packs"
)

// actionRow reads the rows of wp_actionscheduler_actions in the output
// of actionArgsRun: the ID, then the args and the extended_args, SQL
// escapes undone ("" for NULL).
var actionRow = regexp.MustCompile(`\((\d+),'[^']*','[^']*','((?:[^'\\]|\\.)*)','(?:[^'\\]|\\.)*',(NULL|'(?:[^'\\]|\\.)*')\)`)

func actionArgsRun(t *testing.T, rows string) map[string][2]string {
	t.Helper()
	p, err := packs.Builtin()
	if err != nil {
		t.Fatal(err)
	}
	dump := "CREATE TABLE `wp_actionscheduler_actions` (`action_id` bigint, `hook` varchar(191), `status` varchar(20), " +
		"`args` varchar(191), `schedule` longtext, `extended_args` varchar(8000));\n" +
		"INSERT INTO `wp_actionscheduler_actions` VALUES " + rows + ";\n"
	var stdout, stderr bytes.Buffer
	opts := anonymize.Options{Version: "test", Pack: p}
	if err := anonymize.Run(opts, strings.NewReader(dump), &stdout, &stderr, testutil.SeededReader("action args")); err != nil {
		t.Fatalf("run: %v\n%s", err, stderr.String())
	}
	unescape := strings.NewReplacer(`\"`, `"`, `\\`, `\`, `\'`, `'`)
	out := map[string][2]string{}
	for _, m := range actionRow.FindAllStringSubmatch(stdout.String(), -1) {
		ext := strings.TrimSuffix(strings.TrimPrefix(m[3], "'"), "'")
		if m[3] == "NULL" {
			ext = ""
		}
		out[m[1]] = [2]string{unescape.Replace(m[2]), unescape.Replace(ext)}
	}
	if len(out) == 0 {
		t.Fatalf("no action row in the output:\n%s", stdout.String())
	}
	return out
}

// M-005 T-06's probe (report D-30): the args of a hook that the pack
// gives no rules of its own, such as track_partial_download's
// [permission_id, user_id, ip], were emptied as unreadable by the JSON
// rules of the queued emails, and the MD5 that args holds when the JSON
// sits in extended_args was emptied too. They come out kept and swept,
// the IP replaced, and the MD5 a hash of the run key of its length.
func TestActionArgsOfOtherHooksAndLongActionsAreSweptOrHashedNotEmptied(t *testing.T) {
	const md5 = "dbd805e1073d111133293a24654a899b"
	const other = "0f1e2d3c4b5a69788796a5b4c3d2e1f0"
	schedule := `'O:28:\"ActionScheduler_NullSchedule\":0:{}'`
	created := `'[\"woocommerce_created_customer\",[23,{\"first_name\":\"Ada\",\"last_name\":\"Lovelace\",\"source\":\"checkout\",` +
		`\"user_login\":\"ada_l\",\"user_email\":\"ada.lovelace@realmail.org\",\"role\":\"customer\"},true],\"en_US\"]'`
	out := actionArgsRun(t, strings.Join([]string{
		`(1,'track_partial_download','pending','[7,23,\"81.2.69.160\"]',` + schedule + `,NULL)`,
		`(2,'woocommerce_send_queued_transactional_email','pending','` + md5 + `',` + schedule + `,` + created + `)`,
		`(3,'acme_long_job','pending','` + other + `',` + schedule + `,'[\"acme\"]')`,
	}, ","))

	var download []any
	if err := json.Unmarshal([]byte(out["1"][0]), &download); err != nil || len(download) != 3 {
		t.Fatalf("track_partial_download args %q: want a JSON array of 3 (%v)", out["1"][0], err)
	}
	if download[0] != 7.0 || download[1] != 23.0 {
		t.Errorf("track_partial_download args %q: the permission and user IDs changed", out["1"][0])
	}
	if ip, _ := download[2].(string); ip == "" || ip == "81.2.69.160" {
		t.Errorf("track_partial_download args %q: the IP is %q, want it swept to another address", out["1"][0], ip)
	}

	hex32 := regexp.MustCompile(`^[0-9a-f]{32}$`)
	for id, orig := range map[string]string{"2": md5, "3": other} {
		if got := out[id][0]; !hex32.MatchString(got) || got == orig {
			t.Errorf("action %s: args %q, want a 32-digit hex hash other than the original", id, got)
		}
	}
	var long []any
	if err := json.Unmarshal([]byte(out["2"][1]), &long); err != nil {
		t.Fatalf("action 2: extended_args %q is no JSON: %v", out["2"][1], err)
	}
	if strings.Contains(out["2"][1], "ada.lovelace@realmail.org") || strings.Contains(out["2"][1], "ada_l") {
		t.Errorf("action 2: extended_args %q keeps the customer's email or login", out["2"][1])
	}
	if out["3"][1] != `["acme"]` {
		t.Errorf("action 3: extended_args %q, want [\"acme\"] kept", out["3"][1])
	}
}
