package main

import (
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/testutil"
)

// Q-011.AC-02 (risk: a pack misses a key, P×I 9): the recipient of the
// Subscriptions email "Payment Retry", a list of addresses separated by
// commas in the option woocommerce_payment_retry_settings, gets the
// run's email for each address, with the commas and spaces kept: the
// same replacement as the same address gets in the CC and BCC of the
// email and in the options that hold it alone. The email's other
// settings, their order included, stay. The addresses are at mail.test,
// a reserved domain that the sweep leaves as it is, and the sweep
// changes nothing in wp_options, so each replacement is a rule's work.
func TestPaymentRetryEmailRecipientsGetTheRunsEmail(t *testing.T) {
	const (
		owner   = "rcnry.owner@mail.test"
		billing = "rcnry.billing@mail.test"
		support = "rcnry.support@mail.test"
		name    = "woocommerce_payment_retry_settings"
	)
	for _, tc := range []struct {
		name               string
		recipient, cc, bcc string
		// want returns the three lists after the run, from the run's email
		// of owner, billing, and support.
		want func(o, b, s string) (recipient, cc, bcc string)
	}{
		{"one address", owner, "", "",
			func(o, _, _ string) (string, string, string) { return o, "", "" }},
		{"several addresses with mixed spaces", owner + "," + billing + ",  " + support + " , " + owner, "", "",
			func(o, b, s string) (string, string, string) { return o + "," + b + ",  " + s + " , " + o, "", "" }},
		{"addresses that are also in the CC and BCC", owner + ", " + billing, billing + ", " + support, owner,
			func(o, b, s string) (string, string, string) { return o + ", " + b, b + ", " + s, o }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			settings := phpArr([]phpElem{
				{"enabled", phpStr("yes")},
				{"recipient", phpStr(tc.recipient)},
				{"subject", phpStr("[{site_title}] Automatic payment failed for {order_number}")},
				{"heading", phpStr("Automatic renewal payment failed")},
				{"email_type", phpStr("html")},
				{"cc", phpStr(tc.cc)},
				{"bcc", phpStr(tc.bcc)},
			})
			in := q007OptionsDump(t, []q007Option{
				{"woocommerce_email_from_address", owner},
				{"woocommerce_email_reply_to_address", billing},
				{"woocommerce_pos_store_email", support},
				{name, settings},
			})
			r, raw := wooRun(t, in, testutil.Realistic, testutil.FileInput, "payment retry recipient "+tc.name)
			mustExit(t, r, 0)
			assertNoCanary(t, "stdout", r.stdout, ruledCanary)
			assertKeyTableNotSwept(t, raw, "wp_options")

			opts := wooOptions(t, r.stdout)
			recipient, cc, bcc := tc.want(opts["woocommerce_email_from_address"],
				opts["woocommerce_email_reply_to_address"], opts["woocommerce_pos_store_email"])
			got := plainLeaves(t, name, opts[name])
			for key, want := range map[string]string{"recipient": recipient, "cc": cc, "bcc": bcc} {
				if v, ok := got[key]; !ok || v != want {
					t.Errorf("%s %s: %q (present %v), want %q, the run's email of each address", name, key, v, ok, want)
				}
			}
			if diffs := comparePHP(mustPHP(t, "the input settings", settings), mustPHP(t, "the output settings", opts[name]),
				"", pathsIn("recipient", "cc", "bcc")); len(diffs) > 0 {
				t.Errorf("%s changed beyond its recipient, CC, and BCC: %v", name, diffs)
			}
		})
	}
}
