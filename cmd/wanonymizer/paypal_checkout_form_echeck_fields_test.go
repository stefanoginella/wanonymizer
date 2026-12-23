package main

import (
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/testutil"
)

// Q-011.AC-03 (risk: a pack misses a key, P×I 9; risk: a rewritten value
// breaks the dump, P×I 6): the checkout form of PayPal Payments' session
// value ppcp holds the posted inputs of another plugin's eCheck form. The
// driver's license number, its state, and the check number,
// wc-<gateway ID>-drivers-license-number, -drivers-license-state, and
// -check-number, are emptied, for a gateway ID of one word and for one
// with hyphens and underscores. PHP still reads the session: its
// structure, its keys, and every other field stay, such as the eCheck
// form's account type, the billing state, and a field whose name goes on
// after a ruled one's. The sweep changes nothing in the session, so each
// field is emptied by a rule.
func TestPayPalCheckoutFormLicenseAndCheckNumberAreEmptied(t *testing.T) {
	form := phpArr([]phpElem{
		{"billing_state", phpStr("CA")},
		{"payment_method", phpStr("ppcp-gateway")},
		{"wc-acme-account-type", phpStr("checking")},
		{"wc-acme-drivers-license-number", phpStr("D1234567")},
		{"wc-acme-drivers-license-state", phpStr("CA")},
		{"wc-acme-check-number", phpStr("1042")},
		{"wc-acme_pay-us_e-check-account-type", phpStr("savings")},
		{"wc-acme_pay-us_e-check-drivers-license-number", phpStr("RCNRY-S530-4600")},
		{"wc-acme_pay-us_e-check-drivers-license-state", phpStr("Rcnry-Illinois")},
		{"wc-acme_pay-us_e-check-check-number", phpStr("rcnry-2077")},
		{"wc-acme-check-number-position", phpStr("top right")},
		{"wc-acme-drivers-license-state-list", phpStr("all states")},
		{"terms", phpStr("on")},
	})
	ppcp := phpArr([]phpElem{
		{"funding_source", phpStr("paypal")},
		{"checkout_form", form},
	})
	value := phpArr([]phpElem{{"ppcp", phpStr(ppcp)}, {"chosen_payment_method", phpStr("ppcp-gateway")}})
	in := []byte("SET NAMES utf8mb4;\n" + createTableOf(t, readTestdata(t, wooFixture+".sql"), "wp_woocommerce_sessions") +
		"INSERT INTO `wp_woocommerce_sessions` VALUES (1,'23'," + sqlStr(value) + ",1767225600);\n")
	r, raw := wooRun(t, in, testutil.Realistic, testutil.FileInput, "ppcp echeck fields")
	mustExit(t, r, 0)
	assertNoCanary(t, "stdout", r.stdout, ruledCanary)
	assertColumnsNotSwept(t, raw, "wp_woocommerce_sessions")

	out := wooRowByID(t, r.stdout, "wp_woocommerce_sessions", "1")[2]
	got := sessionPPCP(t, out)
	emptied := []string{
		"wc-acme-drivers-license-number", "wc-acme-drivers-license-state", "wc-acme-check-number",
		"wc-acme_pay-us_e-check-drivers-license-number", "wc-acme_pay-us_e-check-drivers-license-state",
		"wc-acme_pay-us_e-check-check-number",
	}
	changed := make([]string, len(emptied))
	for i, key := range emptied {
		changed[i] = "ppcp/checkout_form/" + key
		if v, ok := got["checkout_form/"+key]; !ok || v != "" {
			t.Errorf("checkout_form/%s: %q (present %v), want it emptied", key, v, ok)
		}
	}
	if diffs := comparePHP(mustPHP(t, "the input session", value), mustPHP(t, "the output session", out), "",
		pathsIn(changed...)); len(diffs) > 0 {
		t.Errorf("the session does not keep its structure and its other values: %v", diffs)
	}
}
