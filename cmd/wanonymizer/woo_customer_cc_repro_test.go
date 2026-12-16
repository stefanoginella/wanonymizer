package main

import (
	"bytes"
	"strconv"
	"strings"
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/testutil"
)

// F-49: a customer email's cc and bcc (WooCommerce 11.3.1 WC_Email,
// supports_cc_bcc true by default) are email recipient settings: each
// address gets the run's email replacement (M-005 Scope, AC-02). Red at 13f274a.
func TestWooCommerceCustomerEmailCcGetsReplacement(t *testing.T) {
	in := readTestdata(t, wooFixture+".sql")
	name := []byte("'woocommerce_new_order_settings'")
	cc := []byte("s:18:\\\"rcnry.cc@mail.test\\\"")
	if !bytes.Contains(in, name) || !bytes.Contains(in, cc) {
		t.Fatal("fixture option not found")
	}
	list := "sales&billing@shopco.ie, anna@bäckerei-k.de"
	in = bytes.Replace(in, name, []byte("'woocommerce_customer_completed_order_settings'"), 1)
	in = bytes.Replace(in, cc, []byte("s:"+strconv.Itoa(len(list))+":\\\""+list+"\\\""), 1)
	for _, style := range wooStyles {
		t.Run(style, func(t *testing.T) {
			r, _ := wooRun(t, in, style, testutil.FileInput, "woo customer cc "+style)
			mustExit(t, r, 0)
			opts := wooOptions(t, r.stdout)
			v := mustPHP(t, "customer completed settings", opts["woocommerce_customer_completed_order_settings"])
			got, ok := v.get("cc")
			if !ok {
				t.Fatal("no cc")
			}
			for _, orig := range []string{"sales&", "shopco.ie", "bäckerei-k.de", "anna@"} {
				if strings.Contains(got.str, orig) {
					t.Errorf("cc = %q, still holds %q", got.str, orig)
				}
			}
		})
	}
}
