package main

import (
	"strings"
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/testutil"
)

// M-007 F-02 (risk: a pack misses a key, P×I 9): a Stripe event in the
// args of wc_stripe_deferred_webhook names its payer under other
// properties than name: the verified name of an iDEAL or Bancontact
// payment, the payer name of a PayPal payment through Stripe, and a
// source owner's verified name. Each gets a name of its own, as the
// billing name does, and no original stays in the output.
func TestStripeWebhookArgsReplaceTheVerifiedAndPayerNames(t *testing.T) {
	names := map[string]string{
		"payment_method_details/ideal/verified_name":      "Rcnry-Vera Rcnry-Ideal",
		"payment_method_details/bancontact/verified_name": "Rcnry-Bea Rcnry-Bancontact",
		"payment_method_details/paypal/payer_name":        "Rcnry-Pat Rcnry-Paypal",
		"source/owner/verified_name":                      "Rcnry-Otto Rcnry-Owner",
		"billing_details/name":                            "Rcnry-Bill Rcnry-Details",
	}
	event := `{"type":"charge.succeeded","data":{"order_id":111},"notification":{"id":"evt_kcnry9",` +
		`"type":"charge.succeeded","data":{"object":{"id":"ch_kcnry9","object":"charge",` +
		`"billing_details":{"name":"Rcnry-Bill Rcnry-Details"},` +
		`"payment_method_details":{"type":"ideal","ideal":{"verified_name":"Rcnry-Vera Rcnry-Ideal"},` +
		`"bancontact":{"verified_name":"Rcnry-Bea Rcnry-Bancontact"},` +
		`"paypal":{"payer_name":"Rcnry-Pat Rcnry-Paypal"}},` +
		`"source":{"object":"source","owner":{"verified_name":"Rcnry-Otto Rcnry-Owner"}}}}}}`
	in := extWithActions(t, extAction{9, "wc_stripe_deferred_webhook", event})
	r, _ := wooRun(t, in, testutil.Realistic, testutil.FileInput, "stripe payer names")
	mustExit(t, r, 0)
	got := jsonStrings(t, extArgs(t, r.stdout, "9"))
	const obj = "notification/data/object/"
	for path, orig := range names {
		if strings.Contains(string(r.stdout), orig) {
			t.Errorf("the output holds the original %s %q", path, orig)
		}
		if v := got[obj+path]; v == "" || v == orig {
			t.Errorf("%s: %q, want a name in place of %q", path, v, orig)
		}
	}
}
