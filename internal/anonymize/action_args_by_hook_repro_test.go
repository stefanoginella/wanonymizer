package anonymize_test

import (
	"bytes"
	"encoding/json"
	"regexp"
	"strings"
	"testing"
	"unicode/utf8"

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

// M-005 report D-32, the bug of T-10's pack: every deferred email shares
// the queued-email hook, and a fixed path 1.0.customer_note met the
// order ID of a pending order-status email's [filter, [101, {…}],
// locale], so its args were emptied as unreadable; a created-customer
// email short enough for args was emptied too, and a customer note long
// enough for extended_args kept its text. The recursive paths rule the
// note wherever it sits, in args and extended_args alike, and leave
// every other shape kept and swept: the order-status email keeps its
// IDs and its deferred object's type (D-33). The created customer's
// names, login, and email in args are ruled, each replacement fitted
// into the room that the column leaves (D-33).
func TestQueuedEmailArgsRuleTheirFieldsWhereverTheySitAndKeepOtherEmails(t *testing.T) {
	const md5 = "0d9f8e7c6b5a49382716f5e4d3c2b1a0"
	const filter = "woocommerce_order_status_pending_to_processing_notification"
	const note = "Please leave the parcel with Margaret Hollis at the blue door of 14 Quarry Lane, " +
		"behind the bakery; if nobody answers, ring twice and wait, then try the side gate by the garden shed"
	escape := strings.NewReplacer(`"`, `\"`)
	schedule := `'O:28:\"ActionScheduler_NullSchedule\":0:{}'`
	status := `["` + filter + `",[101,{"__woocommerce_deferred_email_object":{"type":"order","id":101}}],"en_US"]`
	created := `["woocommerce_created_customer",[24,{"first_name":"Bo","last_name":"Li","source":"checkout",` +
		`"user_login":"bo_li","user_email":"bo.li@mail.test","role":"customer"},false],"en_US"]`
	long := `["woocommerce_new_customer_note",[{"order_id":102,"customer_note":"` + note + `"}],"en_US"]`
	if len(created) > 191 || len(long) <= 191 {
		t.Fatalf("created-customer args %d, long note args %d: want the first under 191, the second over", len(created), len(long))
	}
	hook := "woocommerce_send_queued_transactional_email"
	out := actionArgsRun(t, strings.Join([]string{
		`(4,'` + hook + `','pending','` + escape.Replace(status) + `',` + schedule + `,NULL)`,
		`(5,'` + hook + `','pending','` + escape.Replace(created) + `',` + schedule + `,NULL)`,
		`(6,'` + hook + `','pending','` + md5 + `',` + schedule + `,'` + escape.Replace(long) + `')`,
	}, ","))

	var order struct {
		Filter string
		Order  float64
		Object struct {
			Type string  `json:"type"`
			ID   float64 `json:"id"`
		} `json:"__woocommerce_deferred_email_object"`
		Locale string
	}
	if err := unmarshalArgs(out["4"][0], &order.Filter, &[]any{&order.Order, &struct {
		Object any `json:"__woocommerce_deferred_email_object"`
	}{&order.Object}}, &order.Locale); err != nil {
		t.Errorf("order-status email args %q: want [filter, [101, {deferred order 101}], locale] (%v)", out["4"][0], err)
	} else if order.Filter != filter || order.Order != 101 || order.Object.ID != 101 || order.Locale != "en_US" {
		t.Errorf("order-status email args %q: the filter, the order IDs, or the locale changed", out["4"][0])
	} else if order.Object.Type != "order" {
		// D-33: the deferred email object's type tells WooCommerce what
		// to load; the sweep's inherited email hint must not replace it.
		t.Errorf("order-status email args %q: the deferred object's type is %q, want \"order\" kept", out["4"][0], order.Object.Type)
	}

	var customerID float64
	var customer map[string]string
	var generated bool
	var locale string
	var cfilter string
	err := unmarshalArgs(out["5"][0], &cfilter, &[]any{&customerID, &customer, &generated}, &locale)
	if err != nil || customerID != 24 || generated || customer["source"] != "checkout" || customer["role"] != "customer" {
		t.Errorf("created-customer args %q: want [filter, [24, {…, checkout, customer}, false], locale] (%v)", out["5"][0], err)
	}
	// D-33: the 178 characters of these args leave too little room for
	// the full replacements of the rules, so each is fitted into what
	// the column leaves; the args stay JSON in 191 characters.
	if n := utf8.RuneCountInString(out["5"][0]); n > 191 {
		t.Errorf("created-customer args %q: %d characters, want 191 at most", out["5"][0], n)
	}
	for field, orig := range map[string]string{"first_name": "Bo", "last_name": "Li", "user_login": "bo_li", "user_email": "bo.li@mail.test"} {
		if got := customer[field]; got == orig {
			t.Errorf("created-customer args %q: %s keeps %q, want it replaced", out["5"][0], field, orig)
		}
	}
	for _, orig := range []string{"bo_li", "bo.li", "mail.test"} {
		if strings.Contains(out["5"][0], orig) {
			t.Errorf("created-customer args %q: holds the original %q", out["5"][0], orig)
		}
	}

	if got := out["6"][0]; !regexp.MustCompile(`^[0-9a-f]{32}$`).MatchString(got) || got == md5 {
		t.Errorf("long note args %q, want a 32-digit hex hash other than the original", got)
	}
	var lfilter, llocale string
	var notes []struct {
		OrderID      float64 `json:"order_id"`
		CustomerNote string  `json:"customer_note"`
	}
	if err := unmarshalArgs(out["6"][1], &lfilter, &notes, &llocale); err != nil || len(notes) != 1 || notes[0].OrderID != 102 {
		t.Fatalf("long note extended_args %q: want [filter, [{order_id 102, customer_note}], locale] (%v)", out["6"][1], err)
	}
	if got := notes[0].CustomerNote; len(got) != len(note) || got == note || strings.Contains(got, "Hollis") {
		t.Errorf("long note extended_args: customer_note %q, want filler of %d bytes", got, len(note))
	}
}

// unmarshalArgs reads the JSON array of a queued email's args, exactly
// its three elements, into filter, args, and locale.
func unmarshalArgs(text string, filter, args, locale any) error {
	return json.Unmarshal([]byte(text), &[]any{filter, args, locale})
}
