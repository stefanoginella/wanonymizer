package main

import (
	"strconv"
	"strings"
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/testutil"
)

// M-007 F-12, report D-16 (risk: a pack misses a key, P×I 9; D-01): a
// Stripe event can hold a payment method or a source as a whole object
// in place of its ID, as the payment method of a payment intent's last
// error or the source of a charge. The object's own id (a pm_, src_, or
// card_ payment method ID) is emptied, as the ID is where the property
// holds a string, while the intent and charge IDs around it are kept.
func TestStripeWebhookArgsEmptyThePaymentMethodAndSourceObjects(t *testing.T) {
	cases := []struct {
		name, object string
		emptied      map[string]string // a path under notification/data/object: the payment method ID there
		kept         map[string]string // a path: the value that stays
	}{
		{
			"a payment intent's last error",
			`{"id":"pi_kcnry21","object":"payment_intent","last_payment_error":{"code":"card_declined",` +
				`"payment_method":{"id":"pm_rcnryLastError01","object":"payment_method","type":"card"}}}`,
			map[string]string{"last_payment_error/payment_method/id": "pm_rcnryLastError01"},
			map[string]string{"id": "pi_kcnry21", "last_payment_error/code": "card_declined"},
		},
		{
			"a charge's source",
			`{"id":"ch_kcnry22","object":"charge","source":{"id":"src_rcnrySource01","object":"source",` +
				`"type":"sepa_debit"}}`,
			map[string]string{"source/id": "src_rcnrySource01"},
			map[string]string{"id": "ch_kcnry22"},
		},
	}
	for i, c := range cases {
		id := 21 + i
		event := `{"type":"charge.succeeded","data":{"order_id":111},"notification":{"id":"evt_kcnry` +
			strconv.Itoa(id) + `","type":"charge.succeeded","data":{"object":` + c.object + `}}}`
		in := extWithActions(t, extAction{id, "wc_stripe_deferred_webhook", event})
		r, _ := wooRun(t, in, testutil.Realistic, testutil.FileInput, "stripe method objects")
		mustExit(t, r, 0)
		got := jsonStrings(t, extArgs(t, r.stdout, strconv.Itoa(id)))
		const obj = "notification/data/object/"
		for path, pm := range c.emptied {
			if v, ok := got[obj+path]; !ok || v != "" {
				t.Errorf("%s: %s is %q, want it emptied", c.name, path, v)
			}
			if strings.Contains(string(r.stdout), pm) {
				t.Errorf("%s: the output holds the payment method ID of %s", c.name, path)
			}
		}
		for path, want := range c.kept {
			if v := got[obj+path]; v != want {
				t.Errorf("%s: %s is %q, want %q kept", c.name, path, v, want)
			}
		}
	}
}
