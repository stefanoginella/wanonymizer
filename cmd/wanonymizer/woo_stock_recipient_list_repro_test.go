package main

import (
	"bytes"
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/testutil"
)

// F-48: the stock alert recipient option takes a comma-separated list in
// WooCommerce ("Enter recipients (comma separated)"): each address of it
// gets its own run replacement, the one that the from and reply-to
// options of those addresses get (M-005.AC-02). Red at 13f274a.
func TestWooCommerceStockRecipientListKeepsEachAddressReplacement(t *testing.T) {
	in := readTestdata(t, wooFixture+".sql")
	old := []byte(`'woocommerce_stock_email_recipient','rcnry.stock@mail.test'`)
	list := []byte(`'woocommerce_stock_email_recipient','rcnry.shop@mail.test, rcnry.reply@mail.test'`)
	if !bytes.Contains(in, old) {
		t.Fatal("fixture stock recipient not found")
	}
	in = bytes.Replace(in, old, list, 1)
	for _, style := range wooStyles {
		t.Run(style, func(t *testing.T) {
			r, _ := wooRun(t, in, style, testutil.FileInput, "woo stock recipients "+style)
			mustExit(t, r, 0)
			opts := wooOptions(t, r.stdout)
			from := opts["woocommerce_email_from_address"]
			reply := opts["woocommerce_email_reply_to_address"]
			stock := opts["woocommerce_stock_email_recipient"]
			want := from + ", " + reply
			if stock != want {
				t.Errorf("stock recipient = %q, want %q (from %q, reply-to %q)", stock, want, from, reply)
			}
		})
	}
}
