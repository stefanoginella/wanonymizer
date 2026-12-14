package main

import (
	"strings"
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/testutil"
)

// M-007 F-12 (risk: a pack misses a key, P×I 9; D-01): a Stripe charge
// names the payment methods that a payment generated, a SEPA debit from
// an iDEAL, Bancontact, or SOFORT payment and a card from a card-present
// one, as pm_ IDs under payment_method_details: each is emptied, as
// every payment method ID, and the charge ID beside them is kept.
func TestStripeWebhookArgsEmptyTheGeneratedPaymentMethods(t *testing.T) {
	ids := map[string]string{
		"payment_method_details/ideal/generated_sepa_debit":      "pm_rcnryGenSepa01",
		"payment_method_details/bancontact/generated_sepa_debit": "pm_rcnryGenSepa02",
		"payment_method_details/card_present/generated_card":     "pm_rcnryGenCard01",
	}
	event := `{"type":"charge.succeeded","data":{"order_id":111},"notification":{"id":"evt_kcnry10",` +
		`"type":"charge.succeeded","data":{"object":{"id":"ch_kcnry10","object":"charge",` +
		`"payment_method_details":{"type":"ideal","ideal":{"bank":"ing","generated_sepa_debit":"pm_rcnryGenSepa01"},` +
		`"bancontact":{"generated_sepa_debit":"pm_rcnryGenSepa02"},` +
		`"card_present":{"generated_card":"pm_rcnryGenCard01"}}}}}}`
	in := extWithActions(t, extAction{9, "wc_stripe_deferred_webhook", event})
	r, _ := wooRun(t, in, testutil.Realistic, testutil.FileInput, "stripe generated methods")
	mustExit(t, r, 0)
	got := jsonStrings(t, extArgs(t, r.stdout, "9"))
	const obj = "notification/data/object/"
	for path, id := range ids {
		if strings.Contains(string(r.stdout), id) {
			t.Errorf("the output holds the payment method ID %s %q", path, id)
		}
		if v, ok := got[obj+path]; !ok || v != "" {
			t.Errorf("%s: %q, want it emptied", path, v)
		}
	}
	if v := got[obj+"id"]; v != "ch_kcnry10" {
		t.Errorf("the charge ID is %q, want ch_kcnry10 kept", v)
	}
}
