package main

import (
	"bytes"
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/testutil"
)

// F-21: a new-order email recipient that lists two addresses, as WooCommerce
// allows (comma separated), gets each address's own run replacement:
// the same one that the from address and the stock recipient options of
// those addresses get (M-005.AC-02).
func TestWooCommerceRecipientListKeepsEachAddressReplacement(t *testing.T) {
	in := readTestdata(t, wooFixture+".sql")
	old := []byte(`s:22:\"rcnry.orders@mail.test\"`)
	list := []byte(`s:43:\"rcnry.shop@mail.test, rcnry.stock@mail.test\"`)
	if !bytes.Contains(in, old) {
		t.Fatal("fixture recipient not found")
	}
	in = bytes.Replace(in, old, list, 1)
	for _, style := range wooStyles {
		t.Run(style, func(t *testing.T) {
			r, _ := wooRun(t, in, style, testutil.FileInput, "woo recipients "+style)
			mustExit(t, r, 0)
			opts := wooOptions(t, r.stdout)
			from := opts["woocommerce_email_from_address"]
			stock := opts["woocommerce_stock_email_recipient"]
			v := mustPHP(t, "new order settings", opts["woocommerce_new_order_settings"])
			rec, ok := v.get("recipient")
			if !ok {
				t.Fatal("no recipient")
			}
			want := from + ", " + stock
			if rec.str != want {
				t.Errorf("recipient = %q, want %q (from %q, stock %q)", rec.str, want, from, stock)
			}
		})
	}
}
