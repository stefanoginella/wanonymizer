package main

import (
	"bytes"
	"maps"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/testutil"
)

// M-007.AC-01 (risk: a pack misses a key, P×I 9; an original in a log or
// a report, 6): run from a FILE in each style, the extensions fixture,
// with a canary in every personal or secret column, key, option field,
// and serialized or JSON field that Scope replaces, empties, removes, or
// turns into filler, and its subscriptions in HPOS and as legacy posts at
// once, leaves no canary marker (replaced, removed, or swept) and no
// original card digits, birth date, phone number, postcode, or IP
// address in the output, on stderr, or in the --report JSON. Edges: the
// canaries inside the private properties of the PayPal order object in
// the session (in its PayPal Payments 4.2.3 shape, the payer's birth
// date a DateTime, D-14), inside the Stripe settings' webhook_data, in a
// Stripe charge's receipt_url (D-12), in Memberships profile fields
// whose slugs hold a name hint (D-10), and in a transient beside its
// timeout row.
func TestExtensionsDumpLeavesNoCanaryInTheOutputOrTheReports(t *testing.T) {
	in := readTestdata(t, extFixture+".sql")
	for _, v := range extValues {
		if !wholeValue(v).Match(in) {
			t.Fatalf("the fixture does not hold the value %q", v)
		}
	}
	for _, id := range []string{extSub, extGuestSub, extGiftSub} {
		if wooRowByID(t, in, "wp_wc_orders", id)[3] != "shop_subscription" || wooRowByID(t, in, "wp_posts", id)[20] != "shop_subscription" {
			t.Fatalf("subscription %s is not in HPOS and in posts at once", id)
		}
	}
	session := wooRowByID(t, in, "wp_woocommerce_sessions", "1")[2]
	const pp = "WooCommerce\\PayPalCommerce\\ApiClient\\Entity\\"
	if !strings.Contains(session, "\x00"+pp+"Order\x00payer") || !strings.Contains(session, "\x00"+pp+"Payer\x00email_address") ||
		!strings.Contains(session, "\x00"+pp+"Payer\x00birthdate\";O:8:\"DateTime\":3:{") {
		t.Fatal("the session holds no PayPal order object with private properties and a DateTime birth date")
	}
	if !strings.Contains(extArgs(t, in, "4"), `"receipt_url":"https://pay.stripe.com/receipts/payment/rcnry`) {
		t.Fatal("the Stripe webhook args hold no canary in receipt_url")
	}
	if !strings.Contains(wooOptions(t, in)["woocommerce_stripe_settings"], `"signing_secret";s:18:"whsec_rcnry`) {
		t.Fatal("the Stripe settings hold no canary inside webhook_data")
	}
	for _, style := range wooStyles {
		t.Run(style, func(t *testing.T) {
			r, rep := wooRun(t, in, style, testutil.FileInput, "ext canaries "+style)
			mustExit(t, r, 0)
			for _, out := range []struct {
				what string
				b    []byte
			}{{"stdout", r.stdout}, {"stderr", r.stderr}, {"the --report JSON", rep}} {
				assertNoCanary(t, out.what, out.b, ruledCanary, removedCanary, sweptCanary)
				assertNoWords(t, out.what, out.b, extValues)
			}
		})
	}
}

// M-007.AC-02: run from a FILE in each style, the extensions fixture
// comes out as its template woocommerce-extensions.want.sql: every field
// of Scope holds its replacement by kind (names by M-005 D-05 with the
// subscription's customer, the fixed company, street, and city values,
// postcodes, emails, phones, IPs, filler of the original's byte length,
// emptied secrets, payment method IDs, and Stripe receipt URL (D-12), the
// fixed staging lock (D-11), the PayPal payer's fixed birth date (D-14),
// the profile fields by their name hints (D-10), removed rows absent),
// one original gets one value of a kind in every table,
// key, and field, every other byte is kept, and every serialized value
// reads whole with its new s: lengths.
func TestExtensionsDumpMatchesItsTemplate(t *testing.T) {
	in := readTestdata(t, extFixture+".sql")
	want := readTestdata(t, extFixture+".want.sql")
	for _, style := range wooStyles {
		t.Run(style, func(t *testing.T) {
			r, _ := wooRun(t, in, style, testutil.FileInput, "ext template "+style)
			mustExit(t, r, 0)
			testutil.MatchGoldenInput(t, want, r.stdout, style, testutil.FileInput)
			testutil.CheckSerializedValues(t, r.stdout)
		})
	}
}

// M-007.AC-02: one customer's email, billing phone, and first and last
// names, which sit in her user meta, both copies of her subscription
// 110, its renewal order 111 and switch order 115, the PayPal payer,
// contact, and billing meta of order 115 (posts and HPOS), the PayPal
// order object and checkout form of her session, the Stripe webhook and
// intent metadata args (over and under 191 characters), and her Stripe
// Link and PayPal tokens, get one replacement each, which differs from
// the original; names by M-005 D-05: her new first and last names, and,
// in a Stripe full-name field, the two joined by a space. Edges: the gift
// recipient's email (subscription 113, posts and HPOS) is her users
// row's new email, not the customer's; the gift's shipping name, a
// guest subscription's names, and a billing name other than the
// account's get names of their own, the same for the same original.
func TestExtensionsGiveOneCustomerOneReplacementEverywhere(t *testing.T) {
	in := readTestdata(t, extFixture+".sql")
	for _, style := range wooStyles {
		t.Run(style, func(t *testing.T) {
			r, _ := wooRun(t, in, style, testutil.FileInput, "ext one customer "+style)
			mustExit(t, r, 0)
			out := r.stdout
			um := wooMeta(t, out, "wp_usermeta")["23"]
			pm, om := wooMeta(t, out, "wp_postmeta"), wooMeta(t, out, "wp_wc_orders_meta")
			tm := wooMeta(t, out, "wp_woocommerce_payment_tokenmeta")
			pp := sessionPPCP(t, wooRowByID(t, out, "wp_woocommerce_sessions", "1")[2])
			deferred := jsonStrings(t, extArgs(t, out, "4"))
			under := jsonStrings(t, extArgs(t, out, "5"))
			metadata := jsonStrings(t, extArgs(t, out, "6"))
			const charge = "notification/data/object/"
			adaOrders := []string{extSub, extRenewal, extSwitch}

			email := map[string]string{
				"wp_users 23 user_email":                      wooRowByID(t, out, "wp_users", "23")[4],
				"usermeta billing_email":                      um["billing_email"],
				"session ppcp payer email_address":            pp["order/payer/email_address"],
				"session ppcp checkout_form billing_email":    pp["checkout_form/billing_email"],
				"Stripe webhook receipt_email":                deferred[charge+"receipt_email"],
				"Stripe webhook billing_details email":        deferred[charge+"billing_details/email"],
				"Stripe webhook under 191 characters email":   under[charge+"email"],
				"Stripe intent metadata customer_email":       metadata["request/metadata/customer_email"],
				"Stripe Link token email (tokenmeta)":         tm["5"]["email"],
				"PayPal Payments token email (tokenmeta)":     tm["3"]["email"],
				"wc_orders_meta 115 _ppcp_paypal_payer_email": om[extSwitch]["_ppcp_paypal_payer_email"],
			}
			phone := map[string]string{
				"usermeta billing_phone":                        um["billing_phone"],
				"session ppcp checkout_form billing_phone":      pp["checkout_form/billing_phone"],
				"Stripe webhook billing_details phone":          deferred[charge+"billing_details/phone"],
				"postmeta 115 _ppcp_paypal_contact_phone":       pm[extSwitch]["_ppcp_paypal_contact_phone"],
				"postmeta 115 _ppcp_paypal_billing_phone":       pm[extSwitch]["_ppcp_paypal_billing_phone"],
				"wc_orders_meta 115 _ppcp_paypal_contact_phone": om[extSwitch]["_ppcp_paypal_contact_phone"],
				"wc_orders_meta 115 _ppcp_paypal_billing_phone": om[extSwitch]["_ppcp_paypal_billing_phone"],
			}
			for _, k := range []string{"_ppcp_paypal_payer_email", "_ppcp_paypal_contact_email", "_ppcp_paypal_billing_email"} {
				email["postmeta 115 "+k] = pm[extSwitch][k]
				email["wc_orders_meta 115 "+k] = om[extSwitch][k]
			}
			for _, id := range adaOrders {
				email["wc_orders "+id+" billing_email"] = wooRowByID(t, out, "wp_wc_orders", id)[orderBillingEmail]
				email["wc_order_addresses "+id+" billing email"] = addressRow(t, out, id, "billing")[addrEmail]
				email["postmeta "+id+" _billing_email"] = pm[id]["_billing_email"]
				phone["wc_order_addresses "+id+" billing phone"] = addressRow(t, out, id, "billing")[addrPhone]
				phone["postmeta "+id+" _billing_phone"] = pm[id]["_billing_phone"]
			}
			sameEverywhere(t, "the email", "rcnry.ada@mail.test", reAnyEmail[style], email)
			sameEverywhere(t, "the billing phone", "+1 201-555-0142", nil, phone)

			ada := personName{um["first_name"], um["last_name"]}
			if ada.first == "" || ada.last == "" || ada == (personName{"Rcnry-Ada", "Rcnry-Lovelace"}) {
				t.Fatalf("user 23: first_name and last_name %v, want the new names of the account", ada)
			}
			names := map[string]personName{
				"session ppcp payer name":             {pp["order/payer/name/given_name"], pp["order/payer/name/surname"]},
				"session ppcp checkout_form billing":  {pp["checkout_form/billing_first_name"], pp["checkout_form/billing_last_name"]},
				"session ppcp checkout_form shipping": {pp["checkout_form/shipping_first_name"], pp["checkout_form/shipping_last_name"]},
			}
			for _, id := range adaOrders {
				for _, kind := range []string{"billing", "shipping"} {
					row := addressRow(t, out, id, kind)
					names["order "+id+" "+kind+" (HPOS)"] = personName{row[addrFirst], row[addrLast]}
					names["order "+id+" "+kind+" (posts)"] = personName{pm[id]["_"+kind+"_first_name"], pm[id]["_"+kind+"_last_name"]}
				}
			}
			for _, at := range sortedKeys(names) {
				if got := names[at]; got != ada {
					t.Errorf("user 23, %s: names %v, want the account's new names %v (M-005 D-05)", at, got, ada)
				}
			}
			full := ada.first + " " + ada.last
			for at, v := range map[string]string{
				"Stripe webhook billing_details name":  deferred[charge+"billing_details/name"],
				"Stripe webhook shipping name":         deferred[charge+"shipping/name"],
				"Stripe intent metadata customer_name": metadata["request/metadata/customer_name"],
			} {
				if v != full {
					t.Errorf("user 23, %s: %q, want the account's new names %q (M-005 D-05)", at, v, full)
				}
			}

			gift := map[string]string{
				"wp_users 25 user_email":                           wooRowByID(t, out, "wp_users", "25")[4],
				"postmeta 113 _recipient_user_email_address":       pm[extGiftSub]["_recipient_user_email_address"],
				"wc_orders_meta 113 _recipient_user_email_address": om[extGiftSub]["_recipient_user_email_address"],
			}
			sameEverywhere(t, "the gift recipient's email", "rcnry.carol@mail.test", reAnyEmail[style], gift)
			if gift["wp_users 25 user_email"] == email["wp_users 23 user_email"] {
				t.Errorf("the gift recipient's email %q is the customer's", gift["wp_users 25 user_email"])
			}

			um24 := wooMeta(t, out, "wp_usermeta")["24"]
			bob := personName{um24["first_name"], um24["last_name"]}
			hpos := func(id, kind string) personName {
				row := addressRow(t, out, id, kind)
				return personName{row[addrFirst], row[addrLast]}
			}
			legacy := func(id, kind string) personName {
				return personName{pm[id]["_"+kind+"_first_name"], pm[id]["_"+kind+"_last_name"]}
			}
			for _, c := range []struct {
				who    string
				orig   personName
				owners []personName // the new names of the customers involved
				at     map[string]personName
			}{
				{"the gift's shipping name", personName{"Rcnry-Giftfirst", "Rcnry-Giftlast"}, []personName{ada, bob}, map[string]personName{
					"subscription 113 shipping (HPOS)":  hpos(extGiftSub, "shipping"),
					"subscription 113 shipping (posts)": legacy(extGiftSub, "shipping"),
					"order 102 shipping (HPOS)":         hpos("102", "shipping"),
					"order 102 shipping (posts)":        legacy("102", "shipping"),
				}},
				{"a billing name other than the account's", personName{"Rcnry-Roberta", "Rcnry-Payer"}, []personName{bob}, map[string]personName{
					"subscription 113 billing (HPOS)":  hpos(extGiftSub, "billing"),
					"subscription 113 billing (posts)": legacy(extGiftSub, "billing"),
				}},
				{"a guest subscription", personName{"Rcnry-Guestfirst", "Rcnry-Guestlast"}, nil, map[string]personName{
					"subscription 112 billing (HPOS)":  hpos(extGuestSub, "billing"),
					"subscription 112 billing (posts)": legacy(extGuestSub, "billing"),
					"order 104 billing (HPOS)":         hpos("104", "billing"),
				}},
			} {
				var first personName
				for i, at := range sortedKeys(c.at) {
					got := c.at[at]
					switch {
					case got.first == "" || got.last == "":
						t.Errorf("%s, %s: names %v, want names of their own", c.who, at, got)
					case got.first == c.orig.first || got.last == c.orig.last:
						t.Errorf("%s, %s: names %v keep an original of %v", c.who, at, got, c.orig)
					case slices.Contains(c.owners, got):
						t.Errorf("%s, %s: names %v are a customer's new names; want names of their own (M-005 D-05)", c.who, at, got)
					case i > 0 && got != first:
						t.Errorf("%s, %s: names %v, but %v elsewhere: want the same names for the same original", c.who, at, got, first)
					}
					if i == 0 {
						first = got
					}
				}
			}
		})
	}
}

// M-007.AC-02 (D-02, Scope): the Stripe caches and transients, the
// PayPal Payments transients, and the Google Calendar token, key, salt,
// and transients of Bookings leave the output, each transient with its
// timeout row, and every other option stays; the legacy plain-text
// account_password of order 111 leaves both copies of the order, and no
// other row of them.
func TestExtensionsRemoveCachesTransientsAndThePlainTextPassword(t *testing.T) {
	in := readTestdata(t, extFixture+".sql")
	r, _ := wooRun(t, in, testutil.Realistic, testutil.FileInput, "ext removed")
	mustExit(t, r, 0)
	inOpts, outOpts := wooOptions(t, in), wooOptions(t, r.stdout)
	for _, name := range extRemovedOptions {
		if _, ok := inOpts[name]; !ok {
			t.Fatalf("the fixture has no option %s", name)
		}
		if _, ok := outOpts[name]; ok {
			t.Errorf("the option %s is still in the output, want it removed (D-02)", name)
		}
	}
	for _, name := range sortedKeys(inOpts) {
		if _, ok := outOpts[name]; !ok && !slices.Contains(extRemovedOptions, name) {
			t.Errorf("the option %s is gone from the output, want it kept", name)
		}
	}
	for _, table := range []string{"wp_postmeta", "wp_wc_orders_meta"} {
		if _, ok := wooMeta(t, in, table)[extRenewal]["account_password"]; !ok {
			t.Fatalf("%s: the fixture has no account_password of order %s", table, extRenewal)
		}
		if _, ok := wooMeta(t, r.stdout, table)[extRenewal]["account_password"]; ok {
			t.Errorf("%s: the account_password of order %s is still in the output, want the row removed", table, extRenewal)
		}
		if b, a := len(wooRows(t, in, table)), len(wooRows(t, r.stdout, table)); a != b-1 {
			t.Errorf("%s: %d rows became %d, want one row removed", table, b, a)
		}
	}
}

// M-007.AC-02 (Scope): the values that Scope empties whole hold no
// string any more, emptied whole or field by field: the PayPal API
// usernames of wcs_paypal_rt_enabled_accounts (JSON), the PayPal profile
// IDs of wcs_paypal_credentials_error_affected_profiles, the OAuth
// connection details of PayPal Payments, and a membership's renewal
// login token (serialized).
func TestExtensionsEmptyWholeSecretsWhateverTheirForm(t *testing.T) {
	in := readTestdata(t, extFixture+".sql")
	r, _ := wooRun(t, in, testutil.Realistic, testutil.FileInput, "ext emptied")
	mustExit(t, r, 0)
	inOpts, outOpts := wooOptions(t, in), wooOptions(t, r.stdout)
	values := map[string][2]string{}
	for _, name := range []string{"wcs_paypal_rt_enabled_accounts", "wcs_paypal_credentials_error_affected_profiles",
		"ppcp_oauth_connection_details"} {
		values["option "+name] = [2]string{inOpts[name], outOpts[name]}
	}
	values["postmeta 120 _renewal_login_token"] = [2]string{wooMeta(t, in, "wp_postmeta")[extMembership]["_renewal_login_token"],
		wooMeta(t, r.stdout, "wp_postmeta")[extMembership]["_renewal_login_token"]}
	for _, at := range sortedKeys(values) {
		v := values[at]
		if emptiedWhole(v[0]) {
			t.Fatalf("%s: the fixture's value %q holds no string to empty", at, v[0])
		}
		if !emptiedWhole(v[1]) {
			t.Errorf("%s: %q, want it emptied: empty, or each of its strings empty", at, v[1])
		}
	}
}

// M-007.AC-02 (Scope, plan: city and postcode by the address rules where
// the value names their country beside them, else emptied): in the
// Stripe webhook args, the billing address with its country GB gets the
// fixed street and city values and a postcode drawn again from CB1 2AB,
// the shipping address keeps Amsterdam, which a tax rate names; edge: in
// an event whose address has no country beside it (args under 191
// characters), the city and postcode are emptied, and the args stay
// under 191 characters.
func TestExtensionsStripeWebhookAddressesFollowTheirCountry(t *testing.T) {
	in := readTestdata(t, extFixture+".sql")
	r, _ := wooRun(t, in, testutil.Realistic, testutil.FileInput, "ext stripe address")
	mustExit(t, r, 0)
	const obj = "notification/data/object/"
	deferred := jsonStrings(t, extArgs(t, r.stdout, "4"))
	for path, want := range map[string]string{
		obj + "billing_details/address/line1":   exampleStreet,
		obj + "billing_details/address/line2":   exampleStreet,
		obj + "billing_details/address/city":    exampleCity,
		obj + "billing_details/address/country": "GB",
		obj + "shipping/address/line1":          exampleStreet,
		obj + "shipping/address/city":           "Amsterdam",
		obj + "shipping/address/country":        "NL",
	} {
		if got := deferred[path]; got != want {
			t.Errorf("action 4: %s is %q, want %q", path, got, want)
		}
	}
	if why := testutil.PostcodeRedrawError("GB", "CB1 2AB", deferred[obj+"billing_details/address/postal_code"]); why != "" {
		t.Errorf("action 4: billing postal_code %q is not one drawn again from CB1 2AB: %s", deferred[obj+"billing_details/address/postal_code"], why)
	}
	args := wooRowByID(t, r.stdout, "wp_actionscheduler_actions", "5")[6]
	under := jsonStrings(t, args)
	for _, path := range []string{obj + "address/city", obj + "address/postal_code"} {
		if before := jsonStrings(t, extArgs(t, in, "5"))[path]; before == "" {
			t.Fatalf("action 5: the fixture has no %s", path)
		}
		if got, ok := under[path]; !ok || got != "" {
			t.Errorf("action 5: %s is %q, want it emptied: no country sits beside it", path, got)
		}
	}
	if len(args) > 191 {
		t.Errorf("action 5: args of %d bytes, over the 191 of the column: %q", len(args), args)
	}
}

// M-007.AC-02 (risk: tax or shipping stops matching, P×I 4): run from a
// FILE, every address of the extensions fixture, the billing and
// shipping addresses of its three subscriptions in HPOS and in posts
// among them, selects the same tax rate for each priority and the same
// shipping zone from the output as from the input, by the reference
// matcher of woo_matching_test.go (R-009), keeps its country and state,
// and each redrawn postcode differs from its original in its shape and
// passes its country's pattern.
func TestExtensionsSubscriptionAddressesKeepTheirTaxRatesAndShippingZone(t *testing.T) {
	in := readTestdata(t, extFixture+".sql")
	r, _ := wooRun(t, in, testutil.Realistic, testutil.FileInput, "ext matching")
	mustExit(t, r, 0)
	rulesIn, rulesOut := wooRulesOf(t, in), wooRulesOf(t, r.stdout)
	inAddr, outAddr := wooAddresses(t, in), wooAddresses(t, r.stdout)
	subs := 0
	for _, key := range sortedKeys(inAddr) {
		a := inAddr[key]
		if a.Postcode == "" {
			continue
		}
		want, ok := wooInputSelections[a.Postcode]
		if !ok {
			t.Fatalf("%s: the postcode %q has no expected selection", key, a.Postcode)
		}
		if got := rulesIn.selection(a); !sameSelection(got, want) {
			t.Fatalf("%s: the reference matcher selects %v for the input %+v, want %v", key, got, a, want)
		}
		for _, id := range []string{extSub, extGuestSub, extGiftSub} {
			if strings.HasPrefix(key, "hpos "+id+" ") || strings.HasPrefix(key, "legacy "+id+" ") {
				subs++
			}
		}
		b, ok := outAddr[key]
		if !ok {
			t.Errorf("%s: the address is gone from the output", key)
			continue
		}
		if got := rulesOut.selection(b); !sameSelection(got, want) {
			t.Errorf("%s: the output address %+v selects rates %v and zone %d; the input %+v selects %v and %d",
				key, b, got.rates, got.zone, a, want.rates, want.zone)
		}
		if b.Country != a.Country || b.State != a.State {
			t.Errorf("%s: country and state %q %q became %q %q", key, a.Country, a.State, b.Country, b.State)
		}
		if wooKeptPostcodes[a.Postcode] {
			continue
		}
		if why := testutil.PostcodeRedrawError(a.Country, a.Postcode, b.Postcode); why != "" {
			t.Errorf("%s: postcode %q is not one drawn again from %q in %s: %s", key, b.Postcode, a.Postcode, a.Country, why)
		}
	}
	if subs != 12 {
		t.Errorf("%d subscription addresses with a postcode, want 12 (3 subscriptions, billing and shipping, HPOS and posts)", subs)
	}
}

// extKeptOrderKeys are the keys of the subscriptions, the renewal, and
// the switch order that M-007 keeps (AC-03): gateway customer, intent,
// setup intent, checkout session, mandate, and refund IDs (a pi_ inside
// a key name too), PayPal order, refund, and tracking IDs, schedule dates
// and billing periods, the links to orders, subscriptions, users, and
// tokens, and the order keys, statuses, payment methods, and transaction
// IDs of M-005.
var extKeptOrderKeys = []string{
	"_order_key", "_customer_user", "_payment_method", "_order_currency", "_order_total", "_order_tax",
	"_transaction_id", "_date_paid", "_cart_hash", "_billing_country", "_billing_state", "_shipping_country",
	"_shipping_state", "_wc_order_attribution_source_type",
	"_schedule_start", "_schedule_trial_end", "_schedule_next_payment", "_schedule_cancelled", "_schedule_end",
	"_schedule_payment_retry", "_billing_period", "_billing_interval", "_requires_manual_renewal",
	"_last_order_date_created", "_subscription_renewal_order_ids_cache", "_subscription_switch_order_ids_cache",
	"_subscription_renewal", "_subscription_switch", "_recipient_user",
	"_stripe_customer_id", "_stripe_intent_id", "_stripe_setup_intent", "_stripe_checkout_session_id",
	"_stripe_mandate_id", "_stripe_refund_id", "_stripe_unexpected_charge_flagged_pi_kcnry111",
	"_stripe_charge_captured", "_stripe_fee", "_stripe_net", "_stripe_currency",
	"_ppcp_paypal_order_id", "_ppcp_paypal_intent", "_ppcp_card_3ds_resume_order", "_ppcp_refunds",
	"_ppcp_paypal_tracking_info_meta_name", "payment_token_id", "_ppcp_is_subscription_renewal",
}

// extKeptUserKeys are the user meta keys that M-007 keeps: the gateway
// customer IDs, the subscription ID cache, the gift recipient's flags,
// and the checkbox and multi-select profile fields, keys without a rule
// whose names hold no name hint, which the default run's sweep keeps
// (D-10).
var extKeptUserKeys = []string{
	"wp__stripe_customer_id", "_ppcp_target_customer_id", "ppcp_customer_id", "_wcs_subscription_ids_cache",
	"wcsg_recipient_activated", "wcsg_update_account", "_wc_memberships_profile_field_newsletter",
	"_wc_memberships_profile_field_interests",
}

// M-007.AC-03: gateway customer, intent, charge, order, and refund IDs
// (a pi_ inside a key name too), subscription schedule dates, membership
// and booking dates, the booking's time zone, statuses, and every link
// between orders, subscriptions, memberships, bookings, users, and
// products keep their bytes: the kept keys of the subscriptions and
// orders in posts and HPOS, every key of the membership, its plan, the
// booking, and the Stripe event but the login token, the kept user meta,
// the order items and their kept meta, the rows of the new orders and
// posts (their post_password, an order key or the membership's lock,
// included) but their personal columns, the operational data and stats,
// the tables of Subscriptions and Bookings but the availability title
// and the health check's message, the payment tokens but the token, the
// scheduled actions of the extensions, the kept IDs inside the Stripe
// webhook args, and the PayPal order and payer IDs, the order's status
// and create time, and the time zone of the payer's birth date in the
// session. The membership's dates and links sit in keys that other
// plugins write too (D-15): kept by the default run, which this is.
func TestExtensionsKeepGatewayIDsDatesStatusesAndLinks(t *testing.T) {
	in := readTestdata(t, extFixture+".sql")
	r, _ := wooRun(t, in, testutil.Realistic, testutil.FileInput, "ext kept")
	mustExit(t, r, 0)
	out := r.stdout
	orders := []string{extSub, extRenewal, extGuestSub, extGiftSub, extSwitch}
	posts := []string{extMembership, extPlan, extBooking, "131", "132", extStripeEvent}
	keep := func(owner, key string) bool {
		switch {
		case slices.Contains(orders, owner):
			return slices.Contains(extKeptOrderKeys, key)
		case slices.Contains(posts, owner):
			return key != "_renewal_login_token"
		}
		return slices.Contains(extKeptUserKeys, key)
	}
	for _, table := range []string{"wp_postmeta", "wp_wc_orders_meta", "wp_usermeta"} {
		before, after := wooMeta(t, in, table), wooMeta(t, out, table)
		n := 0
		for _, owner := range sortedKeys(before) {
			if table != "wp_usermeta" && !slices.Contains(orders, owner) && !slices.Contains(posts, owner) {
				continue
			}
			for _, key := range sortedKeys(before[owner]) {
				if !keep(owner, key) {
					continue
				}
				n++
				if got := after[owner][key]; got != before[owner][key] {
					t.Errorf("%s %s %s: %q became %q, want it kept", table, owner, key, before[owner][key], got)
				}
			}
		}
		if n == 0 {
			t.Errorf("%s: no kept key was checked", table)
		}
	}
	for _, table := range []string{"wp_woocommerce_order_items", "wp_wc_order_operational_data", "wp_wc_order_stats",
		"wp_wc_booking_relationships", "wp_wc_bookings_availabilitymeta", "wp_wcs_payment_retries",
		"wp_woocommerce_subscription_downloads"} {
		assertSameBytes(t, table, insertOf(t, in, table), insertOf(t, out, table))
	}
	assertKeptColumns(t, in, out, "wp_wc_bookings_availability", func(_ []cell, col int) bool { return col != 4 })
	assertKeptColumns(t, in, out, "wp_wcs_health_check_candidates", func(_ []cell, col int) bool { return col != 3 })
	assertKeptColumns(t, in, out, "wp_woocommerce_payment_tokens", func(_ []cell, col int) bool { return col != 2 })
	assertKeptColumns(t, in, out, "wp_woocommerce_order_itemmeta", func(row []cell, col int) bool {
		return col != 3 || row[0].val != "28" && row[0].val != "31"
	})
	assertKeptColumns(t, in, out, "wp_wc_orders", func(row []cell, col int) bool {
		return slices.Contains(orders, row[0].val) &&
			!slices.Contains([]int{orderBillingEmail, orderIP, orderUserAgent, orderNote}, col)
	})
	assertKeptColumns(t, in, out, "wp_posts", func(row []cell, col int) bool {
		return slices.Contains(posts, row[0].val) || slices.Contains(orders, row[0].val) && col != 6
	})
	assertKeptColumns(t, in, out, "wp_actionscheduler_actions", func(row []cell, col int) bool {
		id := row[0].val
		return id == "7" || id == "8" || slices.Contains([]string{"4", "5", "6"}, id) && col != 6 && col != 13
	})
	const obj = "notification/data/object/"
	for id, paths := range map[string][]string{
		"4": {"type", "data/intent_id", "notification/id", "notification/type", obj + "id", obj + "customer",
			obj + "payment_intent", obj + "description", obj + "payment_method_details/card/brand"},
		"6": {"payment_intent_id", "request/description", "request/metadata/site_url", "request/metadata/order_id",
			"request/metadata/order_key", "request/metadata/signature"},
	} {
		before, after := jsonStrings(t, extArgs(t, in, id)), jsonStrings(t, extArgs(t, out, id))
		for _, p := range paths {
			if before[p] == "" || after[p] != before[p] {
				t.Errorf("action %s: %s %q became %q, want it kept", id, p, before[p], after[p])
			}
		}
	}
	ppIn := sessionPPCP(t, wooRowByID(t, in, "wp_woocommerce_sessions", "1")[2])
	ppOut := sessionPPCP(t, wooRowByID(t, out, "wp_woocommerce_sessions", "1")[2])
	for _, p := range []string{"order/id", "order/intent", "order/order_status/status", "order/create_time/date",
		"order/create_time/timezone", "order/payer/payer_id", "order/payer/birthdate/timezone",
		"order/payer/tax_info/type", "order/payer/address/country_code", "created_order_id", "funding_source",
		"checkout_form/payment_method", "checkout_form/terms_note"} {
		if ppIn[p] == "" || ppOut[p] != ppIn[p] {
			t.Errorf("session ppcp %s: %q became %q, want it kept", p, ppIn[p], ppOut[p])
		}
	}
}

// M-007.AC-03 (D-03; supersedes M-003.AC-02 for the membership notes
// that WooCommerce writes): a membership note by WooCommerce (author
// WooCommerce) keeps its author, agent, type, and body, but for an email
// in it, which the sweep replaces; its email gets the core comment rule.
// A note that staff wrote on the membership keeps the core comment
// rules: its body is filler of the original's byte length, its agent is
// emptied, and its author and email are replaced.
func TestExtensionsMembershipNotesByWooCommerceKeepTheirTextAndStaffNotesBecomeFiller(t *testing.T) {
	in := readTestdata(t, extFixture+".sql")
	r, _ := wooRun(t, in, testutil.Realistic, testutil.FileInput, "ext notes")
	mustExit(t, r, 0)
	const author, mail, content, agent, ctype = 2, 3, 8, 11, 12
	b6, a6 := wooRowByID(t, in, "wp_comments", "6"), wooRowByID(t, r.stdout, "wp_comments", "6")
	b7, a7 := wooRowByID(t, in, "wp_comments", "7"), wooRowByID(t, r.stdout, "wp_comments", "7")
	if b6[ctype] != "user_membership_note" || b7[ctype] != "user_membership_note" {
		t.Fatalf("comments 6 and 7 of the fixture are not membership notes: %q, %q", b6[ctype], b7[ctype])
	}
	if a6[author] != "WooCommerce" || a6[agent] != "WooCommerce" || a6[ctype] != "user_membership_note" {
		t.Errorf("note 6 by WooCommerce: author %q, agent %q, type %q, want WooCommerce, WooCommerce, user_membership_note as they are",
			a6[author], a6[agent], a6[ctype])
	}
	if a6[mail] == b6[mail] || !testutil.ReRealisticEmail.MatchString(a6[mail]) {
		t.Errorf("note 6 by WooCommerce: email %q, want the email replacement of %q", a6[mail], b6[mail])
	}
	const prefix, payer = "Membership status changed from Active to Paused; notice sent to ", "scnry.member@scnry-mail.it"
	suffix := strings.TrimPrefix(b6[content], prefix+payer)
	mid, ok := strings.CutPrefix(a6[content], prefix)
	if ok {
		mid, ok = strings.CutSuffix(mid, suffix)
	}
	if !ok || !testutil.ReRealisticEmail.MatchString(mid) {
		t.Errorf("note 6 by WooCommerce: body %q, want %q with the email replaced and every other byte kept", a6[content], b6[content])
	}
	if len(a7[content]) != len(b7[content]) || a7[content] == b7[content] || !reFillerText.MatchString(a7[content]) {
		t.Errorf("note 7 by staff: body %q, want filler of %d bytes (the core comment rule)", a7[content], len(b7[content]))
	}
	if a7[agent] != "" {
		t.Errorf("note 7 by staff: agent %q, want it emptied (the core comment rule)", a7[agent])
	}
	if a7[author] == "" || a7[author] == b7[author] || a7[mail] == b7[mail] || !testutil.ReRealisticEmail.MatchString(a7[mail]) {
		t.Errorf("note 7 by staff: author %q and email %q, want the core comment rules' replacements of %q and %q",
			a7[author], a7[mail], b7[author], b7[mail])
	}
}

// reProfilePhoneNote is the profile field phone_note of user 23 after
// the run: its text kept, its digits drawn again, its email replaced.
var reProfilePhoneNote = regexp.MustCompile(`^Call the kcnry desk on ([0-9]{4}) or write to (.+)$`)

// M-007.AC-03 (D-10 for the user meta form, D-04 for the order item and
// session forms): Memberships profile field values keep every byte that
// the sweep does not replace. In user meta, a profile field key is a key
// without a rule, swept with its name hints: a text field whose slug
// holds the hint phone keeps its text, with its digits drawn again as a
// phone number of the original's shape and its email replaced; a
// date_of_birth and a home_address slug are emptied; a full_name slug
// gets a name; a checkbox yes and a serialized multi-select, whose slugs
// hold no hint, keep their bytes. The profile fields of an order item
// keep their structure, the multi-select's options, and the checkbox,
// the text around the swept email too; and the session's
// member_profile_fields keeps its bytes.
func TestExtensionsProfileFieldsKeepEveryByteThatTheSweepDoesNotReplace(t *testing.T) {
	in := readTestdata(t, extFixture+".sql")
	r, _ := wooRun(t, in, testutil.Realistic, testutil.FileInput, "ext profile fields")
	mustExit(t, r, 0)
	out := r.stdout
	umIn, umOut := wooMeta(t, in, "wp_usermeta")["23"], wooMeta(t, out, "wp_usermeta")["23"]
	for _, key := range extProfileFieldKeys {
		if umIn[key] == "" {
			t.Fatalf("user 23 has no profile field %s in the fixture", key)
		}
	}
	const text = "_wc_memberships_profile_field_phone_note"
	if m := reProfilePhoneNote.FindStringSubmatch(umOut[text]); m == nil || m[1] == "4417" ||
		!testutil.ReRealisticEmail.MatchString(m[2]) || m[2] == "scnry.pf@scnry-mail.it" {
		t.Errorf("user meta %s: %q, want %q with the digits 4417 drawn again, the email replaced, and every other byte kept "+
			"(the phone hint, D-10)", text, umOut[text], umIn[text])
	}
	for _, key := range []string{"_wc_memberships_profile_field_date_of_birth", "_wc_memberships_profile_field_home_address"} {
		if v, ok := umOut[key]; !ok || v != "" {
			t.Errorf("user meta %s: %q, want it emptied by its name hint (D-10)", key, v)
		}
	}
	const full = "_wc_memberships_profile_field_full_name"
	if v := umOut[full]; v == "" || v == umIn[full] || strings.Contains(v, "Rcnry") {
		t.Errorf("user meta %s: %q, want a name in place of %q by its name hint (D-10)", full, v, umIn[full])
	}
	for _, key := range []string{"_wc_memberships_profile_field_newsletter", "_wc_memberships_profile_field_interests"} {
		if umOut[key] != umIn[key] {
			t.Errorf("user meta %s: %q became %q, want it kept", key, umIn[key], umOut[key])
		}
	}
	itemIn := wooRowByID(t, in, "wp_woocommerce_order_itemmeta", "28")[3]
	itemOut := wooRowByID(t, out, "wp_woocommerce_order_itemmeta", "28")[3]
	for _, d := range comparePHP(mustPHP(t, "item profile fields of the input", itemIn), mustPHP(t, "item profile fields of the output", itemOut),
		"", pathsIn("phone_note")) {
		t.Errorf("order item meta _wc_memberships_member_profile_fields: %s", d)
	}
	leaves := plainLeaves(t, "item profile fields of the output", itemOut)
	if v, ok := strings.CutPrefix(leaves["phone_note"], "Call me via "); !ok || !testutil.ReRealisticEmail.MatchString(v) {
		t.Errorf("order item profile field phone_note: %q, want the text kept and the email replaced", leaves["phone_note"])
	}
	field := func(dump []byte) string {
		v, ok := mustPHP(t, "a session value", wooRowByID(t, dump, "wp_woocommerce_sessions", "1")[2]).get("member_profile_fields")
		if !ok {
			t.Fatal("the session has no member_profile_fields")
		}
		return v.str
	}
	if a, b := field(in), field(out); a != b {
		t.Errorf("session member_profile_fields: %q became %q, want it kept", a, b)
	}
}

// M-007.AC-03 (D-10, D-15; constitution: never silent): the Memberships
// profile field keys of user meta and the membership dates and links
// under postmeta keys that other plugins write too (_start_date,
// _end_date, _order_id, _product_id, _subscription_id, and the like), and
// commentmeta notified, are keys without a rule: the default run's
// report names each of them among its table's keys without a rule, and
// --strict removes their rows, while the membership's login token, which
// a rule empties, stays as a row.
func TestExtensionsMembershipKeysWithoutARuleAreReportedAndRemovedUnderStrict(t *testing.T) {
	in := readTestdata(t, extFixture+".sql")
	pmIn := wooMeta(t, in, "wp_postmeta")[extMembership]
	for _, key := range append(slices.Clone(extSharedMembershipKeys), "_renewal_login_token") {
		if _, ok := pmIn[key]; !ok {
			t.Fatalf("membership %s has no postmeta %s in the fixture", extMembership, key)
		}
	}
	if wooMeta(t, in, "wp_commentmeta")["6"]["notified"] == "" {
		t.Fatal("membership note 6 has no commentmeta notified in the fixture")
	}
	t.Run("default", func(t *testing.T) {
		r, raw := wooRun(t, in, testutil.Realistic, testutil.FileInput, "ext keys without a rule")
		mustExit(t, r, 0)
		rep := decodeReport(t, raw)
		for table, keys := range map[string][]string{
			"wp_usermeta":    extProfileFieldKeys,
			"wp_postmeta":    {"_start_date", "_end_date", "_order_id", "_product_id", "_subscription_id"},
			"wp_commentmeta": {"notified"},
		} {
			i := slices.IndexFunc(rep.KeyTables, func(k jsonKeyTable) bool { return k.Name == table })
			if i < 0 {
				t.Errorf("the report has no key table %s", table)
				continue
			}
			var names []string
			for _, k := range rep.KeyTables[i].KeysWithoutRule {
				names = append(names, k.Name)
			}
			for _, k := range keys {
				if !slices.Contains(names, k) {
					t.Errorf("%s: the report's keys without a rule %q do not name %s", table, names, k)
				}
			}
		}
	})
	t.Run("--strict", func(t *testing.T) {
		r, _ := wooRun(t, in, testutil.Realistic, testutil.FileInput, "ext keys without a rule strict", "--strict")
		mustExit(t, r, 0)
		um := wooMeta(t, r.stdout, "wp_usermeta")["23"]
		for _, key := range extProfileFieldKeys {
			if v, ok := um[key]; ok {
				t.Errorf("wp_usermeta 23 %s: %q is still in the output of --strict, want the row removed (D-10)", key, v)
			}
		}
		pm := wooMeta(t, r.stdout, "wp_postmeta")[extMembership]
		for _, key := range extSharedMembershipKeys {
			if v, ok := pm[key]; ok {
				t.Errorf("wp_postmeta %s %s: %q is still in the output of --strict, want the row removed (D-15)", extMembership, key, v)
			}
		}
		if v, ok := wooMeta(t, r.stdout, "wp_commentmeta")["6"]["notified"]; ok {
			t.Errorf("wp_commentmeta 6 notified: %q is still in the output of --strict, want the row removed (D-15)", v)
		}
		if v, ok := pm["_renewal_login_token"]; !ok || !emptiedWhole(v) {
			t.Errorf("wp_postmeta %s _renewal_login_token: %q (row kept: %v), want the row kept and its value emptied by its rule",
				extMembership, v, ok)
		}
	})
}

// M-007.AC-04 (D-05, D-07, D-11): run in each style,
// wc_subscriptions_siteurl and wcs_ignore_duplicate_siteurl_notice, which
// hold two different input URLs (a host, and a host with a path) in
// Subscriptions' stored form, both hold the one fixed URL
// https://example.invalid in the form that Subscriptions 9.5.0 stores,
// word for word: https://example_[wc_subscriptions_siteurl]_.invalid, the
// marker at the midpoint of the URL after its scheme. Edge: an empty
// option stays empty.
func TestExtensionsStagingLockHoldsTheFixedURLInSubscriptionsForm(t *testing.T) {
	in := readTestdata(t, extFixture+".sql")
	opts := wooOptions(t, in)
	lock, notice := opts["wc_subscriptions_siteurl"], opts["wcs_ignore_duplicate_siteurl_notice"]
	if lock == notice || !strings.Contains(lock, "_[wc_subscriptions_siteurl]_") ||
		!strings.Contains(notice, "_[wc_subscriptions_siteurl]_") || lock == extFixedLock || notice == extFixedLock {
		t.Fatalf("the fixture's staging options are not two other URLs in the stored form: %q, %q", lock, notice)
	}
	for _, style := range wooStyles {
		t.Run(style, func(t *testing.T) {
			r, _ := wooRun(t, in, style, testutil.FileInput, "ext staging "+style)
			mustExit(t, r, 0)
			got := wooOptions(t, r.stdout)
			for _, name := range []string{"wc_subscriptions_siteurl", "wcs_ignore_duplicate_siteurl_notice"} {
				if got[name] != extFixedLock {
					t.Errorf("option %s: %q, want %q", name, got[name], extFixedLock)
				}
			}
		})
	}
	t.Run("empty option", func(t *testing.T) {
		if bytes.Count(in, []byte("'"+notice+"'")) != 1 {
			t.Fatalf("the fixture does not hold %q once", notice)
		}
		dump := bytes.Replace(in, []byte("'"+notice+"'"), []byte("''"), 1)
		r, _ := wooRun(t, dump, testutil.Realistic, testutil.FileInput, "ext staging empty")
		mustExit(t, r, 0)
		got := wooOptions(t, r.stdout)
		if v, ok := got["wcs_ignore_duplicate_siteurl_notice"]; !ok || v != "" {
			t.Errorf("the empty option wcs_ignore_duplicate_siteurl_notice became %q, want it empty", v)
		}
		if got["wc_subscriptions_siteurl"] != extFixedLock {
			t.Errorf("option wc_subscriptions_siteurl: %q, want %q", got["wc_subscriptions_siteurl"], extFixedLock)
		}
	})
}

// extStripeRuled are the fields of woocommerce_stripe_settings that
// Scope empties: the keys, secrets, and webhook data, live and test.
var extStripeRuled = func() map[string]string {
	m := map[string]string{}
	for _, p := range []string{"", "test_"} {
		for _, f := range []string{"publishable_key", "secret_key", "webhook_secret", "refresh_token",
			"webhook_data/id", "webhook_data/url", "webhook_data/signing_secret", "webhook_data/secret"} {
			m[p+f] = ruleEmptied
		}
	}
	return m
}()

// extSessionRuled are the paths inside the session of user 23 that a
// rule rewrites: those of the M-005 session, the PayPal payer's names,
// email, birth date (the date of its DateTime, D-14), address, phone,
// and tax ID, and the posted checkout form's address fields.
var extSessionRuled = func() map[string]string {
	m := maps.Clone(wooSessionRuled)
	for _, p := range []string{"name/given_name", "name/surname", "email_address", "address/address_line_1",
		"address/address_line_2", "address/admin_area_2", "address/postal_code", "phone/phone/national_number",
		"birthdate/date"} {
		m["ppcp/order/payer/"+p] = ruleReplaced
	}
	m["ppcp/order/payer/tax_info/tax_id"] = ruleEmptied
	for _, f := range []string{"billing_first_name", "billing_last_name", "billing_company", "billing_address_1",
		"billing_address_2", "billing_city", "billing_postcode", "billing_phone", "billing_email", "shipping_first_name",
		"shipping_last_name", "shipping_address_1", "shipping_city", "shipping_postcode"} {
		m["ppcp/checkout_form/"+f] = ruleReplaced
	}
	return m
}()

// M-007.AC-05 (risk: a rewritten value breaks the dump, P×I 6): run in
// each style, every serialized and JSON value that a rule rewrites inside
// unserializes (or decodes) whole, with each s: length its new byte
// count, to the structure of its input: the same kinds, keys, and order,
// objects with their class names and \0Class\0 property prefixes, and
// the same strings and scalars but at the fields that a rule rewrites or
// the sweep replaces, which hold the rule's value (emptied, or a
// replacement that is not empty): the Stripe settings, the PayPal
// Payments settings, the session of user 23 with its PayPal order object
// and checkout form, the fraud result of order 115 (posts and HPOS), the
// profile fields of an order item, and the Stripe webhook and intent
// metadata args. The PayPal payer's birth date (D-14) stays a readable
// DateTime: its date the fixed 1970-01-01 00:00:00.000000, its
// timezone_type and timezone kept, as is the order's create_time, a
// DateTime that no rule names. Edges: SQL escapes (\0, \\, \', \")
// inside the session strings; a \u escape in the webhook JSON; args over
// 191 characters in extended_args, and args under 191 that stay under.
func TestExtensionsRewrittenSerializedAndJSONValuesKeepTheirStructure(t *testing.T) {
	in := readTestdata(t, extFixture+".sql")
	if !bytes.Contains(insertOf(t, in, "wp_woocommerce_sessions"), []byte(`\0WooCommerce\\PayPalCommerce\\ApiClient\\Entity\\Payer\0`)) ||
		!bytes.Contains(insertOf(t, in, "wp_woocommerce_sessions"), []byte(`Kcnry\'s \"terms\" \\ read`)) {
		t.Fatal("the fixture's session holds no \\0 or quote and backslash escapes")
	}
	if !strings.Contains(extArgs(t, in, "4"), `caf\`+"u00e9") {
		t.Fatal("the fixture's webhook args hold no \\u escape")
	}
	for _, style := range wooStyles {
		t.Run(style, func(t *testing.T) {
			r, _ := wooRun(t, in, style, testutil.FileInput, "ext structure "+style)
			mustExit(t, r, 0)
			out := r.stdout
			check := func(what, before, after string, ruled map[string]string, swept ...string) {
				t.Helper()
				changed := func(p string) bool {
					pp := plainPath(p)
					_, ok := ruled[pp]
					return ok || slices.Contains(swept, pp)
				}
				for _, d := range comparePHP(mustPHP(t, what+" of the input", before), mustPHP(t, what+" of the output", after), "", changed) {
					t.Errorf("%s: %s", what, d)
				}
				checkRuled(t, what, plainLeaves(t, what+" of the input", before), plainLeaves(t, what+" of the output", after), ruled)
			}
			optIn, optOut := wooOptions(t, in), wooOptions(t, out)
			check("option woocommerce_stripe_settings", optIn["woocommerce_stripe_settings"], optOut["woocommerce_stripe_settings"], extStripeRuled)
			check("option woocommerce-ppcp-data-common", optIn["woocommerce-ppcp-data-common"], optOut["woocommerce-ppcp-data-common"],
				map[string]string{"client_id": ruleEmptied, "client_secret": ruleEmptied, "merchant_email": ruleReplaced})
			check("session 1", wooRowByID(t, in, "wp_woocommerce_sessions", "1")[2], wooRowByID(t, out, "wp_woocommerce_sessions", "1")[2],
				extSessionRuled)
			pp := sessionPPCP(t, wooRowByID(t, out, "wp_woocommerce_sessions", "1")[2])
			if got := pp["order/payer/birthdate/date"]; got != "1970-01-01 00:00:00.000000" {
				t.Errorf("session 1: the PayPal payer's birthdate date is %q, want the fixed 1970-01-01 00:00:00.000000 (D-14)", got)
			}
			for _, table := range []string{"wp_postmeta", "wp_wc_orders_meta"} {
				check(table+" 115 _ppcp_paypal_fraud_result", wooMeta(t, in, table)[extSwitch]["_ppcp_paypal_fraud_result"],
					wooMeta(t, out, table)[extSwitch]["_ppcp_paypal_fraud_result"], map[string]string{"card_last_digits": ruleEmptied})
			}
			check("order item profile fields", wooRowByID(t, in, "wp_woocommerce_order_itemmeta", "28")[3],
				wooRowByID(t, out, "wp_woocommerce_order_itemmeta", "28")[3], map[string]string{}, "phone_note")

			const obj = "notification/data/object/"
			for _, a := range []struct {
				id    string
				ruled map[string]string
			}{
				{"4", map[string]string{
					obj + "payment_method": ruleEmptied, obj + "receipt_email": ruleReplaced, obj + "receipt_url": ruleEmptied,
					obj + "billing_details/name": ruleReplaced, obj + "billing_details/email": ruleReplaced,
					obj + "billing_details/phone": ruleReplaced, obj + "billing_details/address/line1": ruleReplaced,
					obj + "billing_details/address/line2": ruleReplaced, obj + "billing_details/address/city": ruleReplaced,
					obj + "billing_details/address/postal_code": ruleReplaced, obj + "shipping/name": ruleReplaced,
					obj + "shipping/phone": ruleReplaced, obj + "shipping/address/line1": ruleReplaced,
					obj + "shipping/address/city": ruleReplaced, obj + "shipping/address/postal_code": ruleReplaced,
					obj + "payment_method_details/card/last4": ruleEmptied,
				}},
				{"5", map[string]string{obj + "address/city": ruleEmptied, obj + "address/postal_code": ruleEmptied,
					obj + "email": ruleReplaced}},
				{"6", map[string]string{"request/metadata/customer_name": ruleReplaced,
					"request/metadata/customer_email": ruleReplaced}},
			} {
				before, after := extArgs(t, in, a.id), extArgs(t, out, a.id)
				what := "action " + a.id + " args"
				for _, d := range compareJSON(before, after, pathsIn(pathsOf(a.ruled)...)) {
					t.Errorf("%s: %s", what, d)
				}
				checkRuled(t, what, jsonStrings(t, before), jsonStrings(t, after), a.ruled)
			}
			for _, id := range []string{"4", "6"} {
				if wooRowByID(t, out, "wp_actionscheduler_actions", id)[13] == "" {
					t.Errorf("action %s: the args over 191 characters are no longer in extended_args", id)
				}
			}
			if args := wooRowByID(t, out, "wp_actionscheduler_actions", "5")[6]; len(args) > 191 {
				t.Errorf("action 5: args of %d bytes, over the 191 of the column: %q", len(args), args)
			}
			testutil.CheckSerializedValues(t, out)
		})
	}
}
