package main

import (
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/testutil"
)

// Reproduction of review finding F-04 (M-005.AC-02, D-05): the pending
// woocommerce_created_customer email of user 23 (action 2) holds her
// original first and last name, which equal her account name, so its
// first_name and last_name must come out as her new account names, as
// its user_login comes out as her new login.
func TestReproCreatedCustomerArgsNamesFollowTheCustomer(t *testing.T) {
	in := readTestdata(t, wooFixture+".sql")
	for _, style := range wooStyles {
		t.Run(style, func(t *testing.T) {
			r, _ := wooRun(t, in, style, testutil.FileInput, "woo one customer "+style)
			mustExit(t, r, 0)
			out := r.stdout
			um := wooMeta(t, out, "wp_usermeta")["23"]
			lookup := wooRowByID(t, out, "wp_wc_customer_lookup", "1")
			created := createdCustomer(t, out)
			first, _ := created["first_name"].(string)
			last, _ := created["last_name"].(string)
			login, _ := created["user_login"].(string)
			t.Logf("usermeta 23: %q %q; lookup 1: %q %q %q; action 2 args: %q %q %q",
				um["first_name"], um["last_name"], lookup[lookupUsername], lookup[lookupFirst], lookup[lookupLast], login, first, last)
			if login != lookup[lookupUsername] {
				t.Errorf("action 2 args: login %q, want the lookup login %q", login, lookup[lookupUsername])
			}
			if first != um["first_name"] || last != um["last_name"] {
				t.Errorf("action 2 args: names %q %q, want the account new names %q %q of user 23 (AC-02, D-05)", first, last, um["first_name"], um["last_name"])
			}
			if first != lookup[lookupFirst] || last != lookup[lookupLast] {
				t.Errorf("action 2 args: names %q %q, but customer lookup 1 holds %q %q", first, last, lookup[lookupFirst], lookup[lookupLast])
			}
		})
	}
}
