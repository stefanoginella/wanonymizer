package main

import (
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/testutil"
)

// Repro of Q-007 F-07 (AC-03, D-03): the PayPal session's checkout_form
// holds the posted inputs of another card gateway, named <id>-card-number,
// <id>-card-expiry, and <id>-card-cvc (WC_Payment_Gateway_CC::form
// without tokenization). Each is emptied, and PHP still reads the
// session.
func TestQ007ReproPPCPCheckoutFormCardFieldsAreEmptied(t *testing.T) {
	bt := string(rune(96))
	card := map[string]string{"acme-card-number": "4111 1111 1111 1111", "acme-card-expiry": "12 / 30", "acme-card-cvc": "123"}
	form := phpArr([]phpElem{
		{"billing_email", phpStr("rcnry.billing@mail.test")},
		{"payment_method", phpStr("ppcp-gateway")},
		{"acme-card-number", phpStr(card["acme-card-number"])},
		{"acme-card-expiry", phpStr(card["acme-card-expiry"])},
		{"acme-card-cvc", phpStr(card["acme-card-cvc"])},
	})
	ppcp := phpArr([]phpElem{{"funding_source", phpStr("paypal")}, {"checkout_form", form}})
	value := phpArr([]phpElem{{"ppcp", phpStr(ppcp)}})
	woo := readTestdata(t, wooFixture+".sql")
	in := []byte("SET NAMES utf8mb4;\n" + createTableOf(t, woo, "wp_woocommerce_sessions") +
		"INSERT INTO " + bt + "wp_woocommerce_sessions" + bt + " VALUES (1,'23'," + sqlStrNUL(value) + ",1767225600);\n")
	r, _ := wooRun(t, in, testutil.Realistic, testutil.FileInput, "repro ppcp card")
	mustExit(t, r, 0)
	got := sessionPPCP(t, wooRowByID(t, r.stdout, "wp_woocommerce_sessions", "1")[2])
	for k := range card {
		if v, ok := got["checkout_form/"+k]; !ok || v != "" {
			t.Errorf("checkout_form/%s: %q (present %v), want it emptied", k, v, ok)
		}
	}
}
