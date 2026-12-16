package main

import (
	"maps"
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/testutil"
)

// wooSessionRuled are the paths inside a session value that the address
// rules rewrite (D-07): the customer's fields but its id, dates, flags,
// countries, and states, and the session's checkout note. The cart and
// every other field are kept and swept.
var wooSessionRuled = func() map[string]string {
	paths := map[string]string{"store_api_customer_note": ruleReplaced}
	for _, kind := range []string{"billing", "shipping"} {
		for _, f := range []string{"postcode", "city", "address_1", "address", "address_2", "first_name", "last_name",
			"company", "phone"} {
			paths["customer/"+kind+"_"+f] = ruleReplaced
		}
	}
	paths["customer/billing_email"] = ruleReplaced
	return paths
}()

// wooOptionsRuled are the fields that a rule rewrites inside the options
// of the fixture that hold serialized values (Scope: the email recipient
// settings, and the secrets of the gateway, helper, and geolocation
// settings).
var wooOptionsRuled = map[string]map[string]string{
	"woocommerce_new_order_settings": {"recipient": ruleReplaced, "cc": ruleReplaced, "bcc": ruleReplaced},
	"woocommerce_bacs_accounts": {"0/account_name": ruleEmptied, "0/account_number": ruleEmptied,
		"0/sort_code": ruleEmptied, "0/iban": ruleEmptied, "0/bic": ruleEmptied},
	"woocommerce_paypal_settings": {"email": ruleReplaced, "receiver_email": ruleReplaced,
		"identity_token": ruleEmptied, "api_username": ruleEmptied, "api_password": ruleEmptied,
		"api_signature": ruleEmptied, "sandbox_api_username": ruleEmptied, "sandbox_api_password": ruleEmptied,
		"sandbox_api_signature": ruleEmptied},
	"woocommerce_helper_data": {"auth/access_token": ruleEmptied, "auth/access_token_secret": ruleEmptied,
		"auth_user_data/email": ruleReplaced},
	"woocommerce_maxmind_geolocation_settings": {"license_key": ruleEmptied},
}

// M-005.AC-06 (D-07, D-15): run from a FILE, every session value (the
// outer array and the serialized customer and cart strings inside it),
// persistent cart, option and coupon meta value that a rule rewrites
// inside, and the Action Scheduler JSON args of the customer note and the
// customer fields unserializes (or decodes) whole, with each s: length
// its new byte count, to the structure of its input: the same kinds,
// keys, and order, and the same strings and scalars but for the fields
// that a rule rewrites, which hold the rule's value (emptied, or a
// replacement that is not empty); the cart is unchanged. Edges: a cart
// attribute with \' \" and \\ in its SQL literal; JSON args with a \u
// escape; a pending woocommerce_send_queued_transactional_email whose
// args are under 191 bytes, which stay under, and one whose JSON is over
// 191 bytes, in extended_args.
func TestWooCommerceRewrittenSerializedAndJSONValuesKeepTheirStructure(t *testing.T) {
	in := readTestdata(t, wooFixture+".sql")
	for _, style := range wooStyles {
		t.Run(style, func(t *testing.T) {
			r, _ := wooRun(t, in, style, testutil.FileInput, "woo structure "+style)
			mustExit(t, r, 0)
			out := r.stdout
			check := func(what, before, after string, ruled map[string]string) {
				t.Helper()
				iv := mustPHP(t, what+" of the input", before)
				ov := mustPHP(t, what+" of the output", after)
				for _, d := range comparePHP(iv, ov, "", pathsIn(pathsOf(ruled)...)) {
					t.Errorf("%s: %s", what, d)
				}
				il, ol := map[string]string{}, map[string]string{}
				phpLeaves(iv, "", il)
				phpLeaves(ov, "", ol)
				checkRuled(t, what, il, ol, ruled)
			}
			for _, id := range []string{"1", "2"} {
				ruled := maps.Clone(wooSessionRuled)
				if id == "2" {
					delete(ruled, "store_api_customer_note") // the guest wrote none
				}
				check("session "+id, wooRowByID(t, in, "wp_woocommerce_sessions", id)[2],
					wooRowByID(t, out, "wp_woocommerce_sessions", id)[2], ruled)
			}
			umIn, umOut := wooMeta(t, in, "wp_usermeta")["23"], wooMeta(t, out, "wp_usermeta")["23"]
			check("the persistent cart", umIn["_woocommerce_persistent_cart_1"], umOut["_woocommerce_persistent_cart_1"],
				map[string]string{})
			pmIn, pmOut := wooMeta(t, in, "wp_postmeta")["300"], wooMeta(t, out, "wp_postmeta")["300"]
			check("the coupon's customer_email", pmIn["customer_email"], pmOut["customer_email"],
				map[string]string{"0": ruleReplaced})
			optIn, optOut := wooOptions(t, in), wooOptions(t, out)
			for _, name := range sortedKeys(wooOptionsRuled) {
				check("option "+name, optIn[name], optOut[name], wooOptionsRuled[name])
			}

			for _, a := range []struct {
				id, what string
				col      int
				ruled    map[string]string
			}{
				{"1", "args", 6, map[string]string{"1/0/customer_note": ruleReplaced}},
				{"2", "extended_args", 13, map[string]string{"1/1/first_name": ruleReplaced, "1/1/last_name": ruleReplaced,
					"1/1/user_login": ruleReplaced, "1/1/user_email": ruleReplaced}},
			} {
				before := wooRowByID(t, in, "wp_actionscheduler_actions", a.id)[a.col]
				after := wooRowByID(t, out, "wp_actionscheduler_actions", a.id)[a.col]
				what := "action " + a.id + " " + a.what
				for _, d := range compareJSON(before, after, pathsIn(pathsOf(a.ruled)...)) {
					t.Errorf("%s: %s", what, d)
				}
				checkRuled(t, what, jsonStrings(t, before), jsonStrings(t, after), a.ruled)
				for path, v := range jsonStrings(t, after) {
					if _, ruled := a.ruled[path]; ruled && v == jsonStrings(t, before)[path] {
						t.Errorf("%s: %s is still %q, want its rule's replacement", what, path, v)
					}
				}
			}
			if args := wooRowByID(t, out, "wp_actionscheduler_actions", "1")[6]; len(args) > 191 {
				t.Errorf("action 1: args of %d bytes, over the 191 of the column: %q", len(args), args)
			}
		})
	}
}
