package main

import (
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/testutil"
)

// gfPayPalOrder is an order_data value of the PayPal Checkout add-on: the
// PayPal Orders v2 object of an entry, whose items hold the names of its
// products and the names of their options. The description of the
// purchase unit is the name of the add-on's feed.
var gfPayPalOrder = phpArr([]phpElem{
	{"id", phpStr("KCNRYPPORDER01")}, {"status", phpStr("COMPLETED")}, {"intent", phpStr("AUTHORIZE")},
	{"purchase_units", gfPHPList(phpArr([]phpElem{
		{"reference_id", phpStr("default")}, {"description", phpStr("Kcnry feed")},
		{"amount", phpArr([]phpElem{{"currency_code", phpStr("USD")}, {"value", phpStr("25.00")}})},
		{"items", gfPHPList(
			phpArr([]phpElem{
				{"name", phpStr("Rcnry-gift caf\u00e9 for Smith")}, {"description", phpStr("options: Rcnry-wrap, Rcnry-card")},
				{"unit_amount", phpArr([]phpElem{{"currency_code", phpStr("USD")}, {"value", phpStr("10.00")}})},
				{"quantity", phpStr("2")},
			}),
			phpArr([]phpElem{
				{"name", phpStr("Rcnry-donation")},
				{"unit_amount", phpArr([]phpElem{{"currency_code", phpStr("USD")}, {"value", phpStr("5.00")}})},
				{"quantity", phpStr("1")},
			}))},
		{"shipping", phpArr([]phpElem{{"name", phpArr([]phpElem{{"full_name", phpStr("Rcnry-ann Smith")}})}})},
	}))},
})

var gfPayPalOrderTexts = []string{
	"purchase_units/0/items/0/name", "purchase_units/0/items/0/description", "purchase_units/0/items/1/name",
}

// Q-022 F-10 (risk: personal data stays in the output, P×I 9): in a
// default and a --strict run, the name and the description of each item in
// the PayPal order of an order_data row, which copy the product and
// option texts of the entry, become filler of their byte length. The
// amounts, the quantities, the IDs, and the feed's name stay.
func TestTheItemTextsOfAGravityFormsPayPalOrderBecomeFiller(t *testing.T) {
	dump := formsDumpOf(t, [][2]string{
		{"wp_gf_entry_meta", "(1,1,1,'order_data'," + sqlStr(gfPayPalOrder) + ",'')"},
		{"wp_gf_form_meta", q008GFFormRow(q008GFForm)},
	})
	const fullName = "purchase_units/0/shipping/name/full_name"
	for _, mode := range q008Modes {
		t.Run(mode.name, func(t *testing.T) {
			r, raw := wooRun(t, dump, testutil.Realistic, testutil.FileInput, "gf paypal order items "+mode.name, mode.extra...)
			mustExit(t, r, 0)
			got := gfMeta(t, r.stdout, "wp_gf_entry_meta")["1"]["order_data"]
			changed := pathsIn(append([]string{fullName}, gfPayPalOrderTexts...)...)
			for _, d := range comparePHP(mustPHP(t, "the input", gfPayPalOrder), mustPHP(t, "order_data", got), "", changed) {
				t.Errorf("order_data %s", d)
			}
			in, out := plainLeaves(t, "the input", gfPayPalOrder), plainLeaves(t, "order_data", got)
			for _, p := range gfPayPalOrderTexts {
				checkQ008Value(t, "order_data "+p, out[p], in[p], false)
			}
			assertNoQ008Canary(t, dump, r, raw)
		})
	}
}
