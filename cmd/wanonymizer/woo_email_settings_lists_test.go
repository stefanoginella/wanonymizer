package main

import (
	"bytes"
	"fmt"
	"strconv"
	"strings"
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/testutil"
)

// wooEmailIDs are the IDs of the core emails of WooCommerce 11.3.1
// (WC_Email), the admin emails and the customer emails, whose settings
// option woocommerce_<id>_settings holds a recipient, a cc, and a bcc.
var wooEmailIDs = []string{
	"new_order",
	"cancelled_order",
	"failed_order",
	"admin_payment_gateway_enabled",
	"order_withdrawal_requested",
	"customer_cancelled_order",
	"customer_completed_order",
	"customer_failed_order",
	"customer_fulfillment_created",
	"customer_fulfillment_deleted",
	"customer_fulfillment_updated",
	"customer_invoice",
	"customer_new_account",
	"customer_note",
	"customer_on_hold_order",
	"customer_order_withdrawal_requested",
	"customer_partially_refunded_order",
	"customer_pos_completed_order",
	"customer_pos_refunded_order",
	"customer_processing_order",
	"customer_refunded_order",
	"customer_reset_password",
	"customer_review_request",
	"customer_stock_notification",
	"customer_stock_notification_verified",
	"customer_stock_notification_verify",
	"customer_verify_email",
}

// F-50: the recipient, cc, and bcc of every core email's settings
// (docs/woocommerce.md "each address on its own", D-45) are lists of addresses: each
// address gets its own run replacement, the one that the from and
// reply-to options of the same address get, the ", " kept. The lists
// hold .test addresses, which the sweep keeps, so a field that no
// email-list rule names keeps them; a field ruled `email` gets one
// replacement for the whole list (M-005.AC-02).
func TestWooCommerceEmailSettingsListsKeepEachAddressReplacement(t *testing.T) {
	const from, reply = "rcnry.shop@mail.test", "rcnry.reply@mail.test"
	lists := map[string][2]string{
		"recipient": {from, reply},
		"cc":        {reply, from},
		"bcc":       {from, reply},
	}
	fields := []string{"recipient", "cc", "bcc"}
	in := readTestdata(t, wooFixture+".sql")
	old := bytes.Index(in, []byte("(12,'woocommerce_new_order_settings','"))
	if old < 0 {
		t.Fatal("fixture option not found")
	}
	end := bytes.Index(in[old:], []byte("','on')"))
	if end < 0 {
		t.Fatal("fixture option end not found")
	}
	var rows []string
	for i, id := range wooEmailIDs {
		php := fmt.Sprintf(`a:%d:{s:7:"enabled";s:3:"yes";`, len(fields)+1)
		for _, f := range fields {
			l := lists[f][0] + ", " + lists[f][1]
			php += `s:` + strconv.Itoa(len(f)) + `:"` + f + `";s:` + strconv.Itoa(len(l)) + `:"` + l + `";`
		}
		php += "}"
		rowID := 12
		if i > 0 {
			rowID = 900 + i
		}
		rows = append(rows, fmt.Sprintf("(%d,'woocommerce_%s_settings','%s','on')",
			rowID, id, strings.ReplaceAll(php, `"`, `\"`)))
	}
	in = append(append(append([]byte{}, in[:old]...), strings.Join(rows, ",")...), in[old+end+len("','on')"):]...)
	for _, style := range wooStyles {
		t.Run(style, func(t *testing.T) {
			r, _ := wooRun(t, in, style, testutil.FileInput, "woo email settings lists "+style)
			mustExit(t, r, 0)
			opts := wooOptions(t, r.stdout)
			repl := map[string]string{
				from:  opts["woocommerce_email_from_address"],
				reply: opts["woocommerce_email_reply_to_address"],
			}
			if repl[from] == repl[reply] || !reAnyEmail[style].MatchString(repl[from]) ||
				!reAnyEmail[style].MatchString(repl[reply]) {
				t.Fatalf("from %q and reply-to %q are not two distinct replacements", repl[from], repl[reply])
			}
			for _, id := range wooEmailIDs {
				name := "woocommerce_" + id + "_settings"
				text, ok := opts[name]
				if !ok {
					t.Errorf("%s is not in the output", name)
					continue
				}
				v := mustPHP(t, name, text)
				for _, f := range fields {
					t.Run(id+"/"+f, func(t *testing.T) {
						got, ok := v.get(f)
						if !ok {
							t.Fatalf("%s has no %s", name, f)
						}
						for _, piece := range []string{"rcnry", "mail.test"} {
							if strings.Contains(got.str, piece) {
								t.Errorf("%s %s = %q, still holds %q", name, f, got.str, piece)
							}
						}
						want := repl[lists[f][0]] + ", " + repl[lists[f][1]]
						if got.str != want {
							t.Errorf("%s %s = %q, want %q: each address's run replacement, joined by \", \"",
								name, f, got.str, want)
						}
					})
				}
			}
		})
	}
}
