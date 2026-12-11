package main

import (
	"bytes"
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/testutil"
)

// M-005.AC-02 (D-05): a registered customer who ships a gift has the
// recipient's name saved as her shipping name in user meta. That name is
// not her account name, so it gets a name of its own, the same as the
// gift order's shipping name, and not her new account name.
func TestReproUserMetaGiftShippingNameGetsItsOwnName(t *testing.T) {
	in := readTestdata(t, wooFixture+".sql")
	for _, swap := range [][2]string{
		{"(3034,23,'shipping_first_name','Rcnry-Ada')", "(3034,23,'shipping_first_name','Rcnry-Giftfirst')"},
		{"(3035,23,'shipping_last_name','Rcnry-Lovelace')", "(3035,23,'shipping_last_name','Rcnry-Giftlast')"},
	} {
		if bytes.Count(in, []byte(swap[0])) != 1 {
			t.Fatalf("the fixture has no single %s", swap[0])
		}
		in = bytes.Replace(in, []byte(swap[0]), []byte(swap[1]), 1)
	}
	for _, style := range wooStyles {
		t.Run(style, func(t *testing.T) {
			r, _ := wooRun(t, in, style, testutil.FileInput, "repro gift user meta "+style)
			mustExit(t, r, 0)
			out := r.stdout
			um := wooMeta(t, out, "wp_usermeta")["23"]
			pm := wooMeta(t, out, "wp_postmeta")["102"]
			gift := addressRow(t, out, "102", "shipping")
			ada := personName{um["first_name"], um["last_name"]}
			meta := personName{um["shipping_first_name"], um["shipping_last_name"]}
			hpos := personName{gift[addrFirst], gift[addrLast]}
			posts := personName{pm["_shipping_first_name"], pm["_shipping_last_name"]}
			t.Logf("account new %v; user meta shipping %v; order 102 shipping HPOS %v, posts %v", ada, meta, hpos, posts)
			if meta == ada {
				t.Errorf("user meta shipping names %v are the account's new names; want names of their own (D-05)", meta)
			}
			if meta != hpos || meta != posts {
				t.Errorf("Rcnry-Giftfirst Rcnry-Giftlast: user meta shipping %v, order 102 shipping %v (HPOS) and %v (posts); want one replacement (AC-02)", meta, hpos, posts)
			}
		})
	}
}
