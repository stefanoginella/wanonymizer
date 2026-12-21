package main

import (
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/testutil"
)

// Repro of Q-007 F-20 (AC-03, D-03): the PayPal session's checkout_form
// holds the posted inputs of other payment forms: a SkyVerge-framework
// card gateway's wc-<id>-account-number, wc-<id>-expiry (or
// wc-<id>-exp-month and wc-<id>-exp-year), and wc-<id>-csc, and
// WooCommerce's eCheck form's <id>-account-number and <id>-routing-number.
// Each is emptied. The expiry fields use a gateway ID that does not end in
// card, so the *-card-expiry pattern alone does not reach them.
func TestQ007ReproPPCPCheckoutFormOtherCardAndBankFieldsAreEmptied(t *testing.T) {
	bt := string(rune(96))
	card := map[string]string{
		"wc-acme-credit-card-account-number": "4111 1111 1111 1111",
		"wc-acme-pay-expiry":                 "12 / 30",
		"wc-acme-pay-exp-month":              "12",
		"wc-acme-pay-exp-year":               "2030",
		"wc-acme-credit-card-csc":            "123",
		"acme-echeck-account-number":         "000123456789",
		"acme-echeck-routing-number":         "011000015",
	}
	form := phpArr([]phpElem{
		{"billing_email", phpStr("rcnry.billing@mail.test")},
		{"payment_method", phpStr("ppcp-gateway")},
		{"wc-acme-credit-card-account-number", phpStr(card["wc-acme-credit-card-account-number"])},
		{"wc-acme-pay-expiry", phpStr(card["wc-acme-pay-expiry"])},
		{"wc-acme-pay-exp-month", phpStr(card["wc-acme-pay-exp-month"])},
		{"wc-acme-pay-exp-year", phpStr(card["wc-acme-pay-exp-year"])},
		{"wc-acme-credit-card-csc", phpStr(card["wc-acme-credit-card-csc"])},
		{"acme-echeck-account-number", phpStr(card["acme-echeck-account-number"])},
		{"acme-echeck-routing-number", phpStr(card["acme-echeck-routing-number"])},
	})
	ppcp := phpArr([]phpElem{{"funding_source", phpStr("paypal")}, {"checkout_form", form}})
	value := phpArr([]phpElem{{"ppcp", phpStr(ppcp)}})
	woo := readTestdata(t, wooFixture+".sql")
	in := []byte("SET NAMES utf8mb4;\n" + createTableOf(t, woo, "wp_woocommerce_sessions") +
		"INSERT INTO " + bt + "wp_woocommerce_sessions" + bt + " VALUES (1,'23'," + sqlStrNUL(value) + ",1767225600);\n")
	r, _ := wooRun(t, in, testutil.Realistic, testutil.FileInput, "repro ppcp other card")
	mustExit(t, r, 0)
	got := sessionPPCP(t, wooRowByID(t, r.stdout, "wp_woocommerce_sessions", "1")[2])
	for k := range card {
		if v, ok := got["checkout_form/"+k]; !ok || v != "" {
			t.Errorf("checkout_form/%s: %q (present %v), want it emptied", k, v, ok)
		}
	}
}
