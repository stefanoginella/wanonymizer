package main

import (
	"strings"
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/testutil"
)

// q007PP is the namespace of the PayPal Payments 4.2.3 entities, as a
// serialized object names its class.
const q007PP = `WooCommerce\PayPalCommerce\ApiClient\Entity\`

// q007Address is an Address entity of PayPal Payments 4.2.3 (Entity/Address.php).
func q007Address(country, line1, line2, area1, area2, postcode string) string {
	return phpObj(q007PP+"Address", []phpElem{
		{"country_code", phpStr(country)}, {"address_line_1", phpStr(line1)}, {"address_line_2", phpStr(line2)},
		{"admin_area_1", phpStr(area1)}, {"admin_area_2", phpStr(area2)}, {"postal_code", phpStr(postcode)},
	})
}

// q007Phone is a Phone entity (Entity/Phone.php).
func q007Phone(number string) string {
	return phpObj(q007PP+"Phone", []phpElem{{"national_number", phpStr(number)}})
}

// q007PurchaseUnit is a PurchaseUnit entity (Entity/PurchaseUnit.php),
// every property in its order, with a Shipping entity (Entity/Shipping.php)
// of a name, an address, an email, and a phone.
func q007PurchaseUnit(ref, name, email, phone, address string) string {
	shipping := phpObj(q007PP+"Shipping", []phpElem{
		{"name", phpStr(name)}, {"address", address}, {"email_address", phpStr(email)},
		{"phone_number", q007Phone(phone)}, {"options", "a:0:{}"},
	})
	return phpObj(q007PP+"PurchaseUnit", []phpElem{
		{"amount", "N;"}, {"items", "a:0:{}"}, {"shipping", shipping}, {"reference_id", phpStr(ref)},
		{"description", phpStr("")}, {"custom_id", phpStr("115")}, {"invoice_id", phpStr("")},
		{"soft_descriptor", phpStr("")}, {"payments", "N;"}, {"supplementary_data", "N;"},
		{"contains_physical_goods", "b:1;"}, {"sanitizer", "N;"},
	})
}

// Q-007.AC-03 (D-03, R-013; risk: a pack misses a key, P×I 9; risk: a
// rewritten value breaks the dump, P×I 6): in the session value ppcp of
// PayPal Payments 4.2.3, a serialized array inside the session:
//
//   - each purchase unit's shipping gets the rules of the payer's: its
//     name a display name, its email the run's email of the address (the
//     payer's own replacement where it is the payer's address, the
//     billing email's where it is that one), its phone the phone rule
//     (the payer's replacement of the same number), its street lines the
//     fixed street, its city the address rules (the fixed city), its
//     postcode drawn again in its shape for its country, and its country
//     and state kept;
//   - the checkout form's account_username gets the new login of the
//     user whose login it is, the same as that user's users row;
//     account_password and the nonces woocommerce-process-checkout-nonce
//     and woocommerce-pay-nonce are emptied; order_comments becomes
//     filler of its byte length; the card name
//     ppcp-credit-card-gateway-card-name gets a display name;
//   - every string of the payment source's properties (the raw PayPal
//     JSON, a stdClass) is emptied, its keys and objects kept.
//
// PHP still reads the session: the output has the same structure, class
// names, private-property prefixes, keys, and scalars, and only the
// strings at these places change. The sweep changes nothing in the
// session, so each value is a rule's work (before Q-007, the sweep's name
// hint emptied account_password and its known-user check replaced the
// login).
func TestPayPalSessionPurchaseUnitsAndCheckoutFormGetTheirRules(t *testing.T) {
	const (
		payerEmail   = "rcnry.payer@mail.test"
		billingEmail = "rcnry.billing@mail.test"
		payerPhone   = "2025550110"
		login        = "rcnry_ada"
		comments     = "Rcnry: leave the parcel at the back door"
	)
	shipName := map[string]string{"0": "Rcnry-Sam Rcnry-Shipto", "1": "Rcnry-Tia Rcnry-Second"}
	shipPostcode := map[string][2]string{"0": {"GB", "OX1 2JD"}, "1": {"US", "60601"}}
	payer := phpObj(q007PP+"Payer", []phpElem{
		{"name", phpObj(q007PP+"PayerName", []phpElem{{"given_name", phpStr("Rcnry-Pia")}, {"surname", phpStr("Rcnry-Payer")}})},
		{"email_address", phpStr(payerEmail)},
		{"payer_id", phpStr("KCNRYPAYERQ7")},
		{"address", q007Address("GB", "12 Rcnry Road", "Flat Rcnry 3", "", "Rcnry-Cambridge", "CB1 2AB")},
		{"phone", phpObj(q007PP+"PhoneWithType", []phpElem{{"type", phpStr("HOME")}, {"phone", q007Phone(payerPhone)}})},
	})
	units := "a:2:{i:0;" +
		q007PurchaseUnit("default", shipName["0"], payerEmail, payerPhone,
			q007Address("GB", "4 Rcnry Close", "Rcnry Unit 2", "", "Rcnry-Oxford", shipPostcode["0"][1])) +
		"i:1;" +
		q007PurchaseUnit("second", shipName["1"], billingEmail, "3125550190",
			q007Address("US", "9 Rcnry Avenue", "Rcnry Suite 5", "IL", "Rcnry-Chicago", shipPostcode["1"][1])) + "}"
	source := phpObj(q007PP+"PaymentSource", []phpElem{
		{"name", phpStr("paypal")},
		{"properties", phpStdClass([]phpElem{
			{"email_address", phpStr(payerEmail)},
			{"account_id", phpStr("RCNRYACCOUNT7")},
			{"account_status", phpStr("VERIFIED")},
			{"name", phpStdClass([]phpElem{{"given_name", phpStr("Rcnry-Pia")}, {"surname", phpStr("Rcnry-Payer")}})},
			{"phone_number", phpStdClass([]phpElem{{"national_number", phpStr(payerPhone)}})},
			{"address", phpStdClass([]phpElem{{"country_code", phpStr("GB")}})},
		})},
	})
	order := phpObj(q007PP+"Order", []phpElem{
		{"id", phpStr("KCNRYPPORDERQ7")}, {"create_time", "N;"}, {"purchase_units", units}, {"payer", payer},
		{"order_status", phpObj(q007PP+"OrderStatus", []phpElem{{"status", phpStr("APPROVED")}})},
		{"intent", phpStr("CAPTURE")}, {"update_time", "N;"}, {"payment_source", source}, {"links", "N;"},
	})
	form := phpArr([]phpElem{
		{"billing_email", phpStr(billingEmail)},
		{"account_username", phpStr(login)},
		{"account_password", phpStr("Rcnry-Pass-0001!")},
		{"order_comments", phpStr(comments)},
		{"ppcp-credit-card-gateway-card-name", phpStr("Rcnry-Cara Rcnry-Holder")},
		{"woocommerce-process-checkout-nonce", phpStr("rcnry0a1b2")},
		{"woocommerce-pay-nonce", phpStr("rcnry3c4d5")},
		{"payment_method", phpStr("ppcp-gateway")},
	})
	ppcp := phpArr([]phpElem{{"order", order}, {"funding_source", phpStr("paypal")}, {"checkout_form", form}})
	value := phpArr([]phpElem{{"ppcp", phpStr(ppcp)}})

	woo := readTestdata(t, wooFixture+".sql")
	in := []byte("SET NAMES utf8mb4;\n" + createTableOf(t, woo, "wp_users") +
		"INSERT INTO `wp_users` VALUES (23,'" + login + "','$P$Brcnrypasshash000000000000000','rcnry-ada'," +
		"'rcnry.ada@mail.test','','2026-01-01 00:00:00','',0,'Rcnry-Ada Rcnry-Lovelace');\n" +
		createTableOf(t, woo, "wp_woocommerce_sessions") +
		"INSERT INTO `wp_woocommerce_sessions` VALUES (1,'23'," + sqlStrNUL(value) + ",1767225600);\n")
	r, raw := wooRun(t, in, testutil.Realistic, testutil.FileInput, "q007 ppcp session")
	mustExit(t, r, 0)
	assertNoCanary(t, "stdout", r.stdout, ruledCanary)
	out := wooRowByID(t, r.stdout, "wp_woocommerce_sessions", "1")[2]
	got := sessionPPCP(t, out)

	const pu = "order/purchase_units/"
	for _, u := range []string{"0", "1"} {
		at := pu + u + "/shipping/"
		if v := got[at+"name"]; v == shipName[u] || !testutil.DisplayNameOf(testutil.LocaleEN, v, testutil.CharsetUTF8) {
			t.Errorf("%sname: %q, want a display name in place of %q", at, v, shipName[u])
		}
		for _, line := range []string{"address/address_line_1", "address/address_line_2"} {
			if v := got[at+line]; v != exampleStreet {
				t.Errorf("%s%s: %q, want %q", at, line, v, exampleStreet)
			}
		}
		if v := got[at+"address/admin_area_2"]; v != exampleCity {
			t.Errorf("%saddress/admin_area_2: %q, want %q", at, v, exampleCity)
		}
		cc, pc := shipPostcode[u][0], shipPostcode[u][1]
		if why := testutil.PostcodeRedrawError(cc, pc, got[at+"address/postal_code"]); why != "" {
			t.Errorf("%saddress/postal_code: %q is not %s redrawn: %s", at, got[at+"address/postal_code"], pc, why)
		}
		if v := got[at+"address/country_code"]; v != cc {
			t.Errorf("%saddress/country_code: %q, want %q kept", at, v, cc)
		}
	}
	for path, want := range map[string]string{
		pu + "0/shipping/email_address":                got["order/payer/email_address"],
		pu + "1/shipping/email_address":                got["checkout_form/billing_email"],
		pu + "0/shipping/phone_number/national_number": got["order/payer/phone/phone/national_number"],
		pu + "1/shipping/address/admin_area_1":         "IL",
	} {
		if got[path] != want {
			t.Errorf("%s: %q, want %q", path, got[path], want)
		}
	}
	if v := got["order/payer/email_address"]; v == payerEmail || !strings.Contains(v, "@") {
		t.Errorf("order/payer/email_address: %q, want the run's email of %q", v, payerEmail)
	}
	if v := got[pu+"1/shipping/phone_number/national_number"]; v == "" || v == "3125550190" {
		t.Errorf("%s1/shipping/phone_number/national_number: %q, want a phone number in place of the original", pu, v)
	}

	newLogin := wooRowByID(t, r.stdout, "wp_users", "23")[1]
	if v := got["checkout_form/account_username"]; v != newLogin || v == login {
		t.Errorf("checkout_form/account_username: %q, want %q, the new login of user 23 in wp_users", v, newLogin)
	}
	for _, key := range []string{"account_password", "woocommerce-process-checkout-nonce", "woocommerce-pay-nonce"} {
		if v, ok := got["checkout_form/"+key]; !ok || v != "" {
			t.Errorf("checkout_form/%s: %q (present %v), want it emptied", key, v, ok)
		}
	}
	if v := got["checkout_form/order_comments"]; !isFillerOf(v, comments) {
		t.Errorf("checkout_form/order_comments: %q, want filler of the %d bytes of the original", v, len(comments))
	}
	if v := got["checkout_form/ppcp-credit-card-gateway-card-name"]; v == "Rcnry-Cara Rcnry-Holder" ||
		!testutil.DisplayNameOf(testutil.LocaleEN, v, testutil.CharsetUTF8) {
		t.Errorf("checkout_form/ppcp-credit-card-gateway-card-name: %q, want a display name in place of the original", v)
	}
	const props = "order/payment_source/properties/"
	for _, p := range []string{"email_address", "account_id", "account_status", "name/given_name", "name/surname",
		"phone_number/national_number", "address/country_code"} {
		if v, ok := got[props+p]; !ok || v != "" {
			t.Errorf("%s%s: %q (present %v), want it emptied", props, p, v, ok)
		}
	}

	// The places that the rules change; every other byte of the session
	// stays, and the output reads as PHP reads it.
	changed := map[string]bool{
		"ppcp/order/payer/name/given_name": true, "ppcp/order/payer/name/surname": true,
		"ppcp/order/payer/email_address": true, "ppcp/order/payer/phone/phone/national_number": true,
		"ppcp/order/payer/address/address_line_1": true, "ppcp/order/payer/address/address_line_2": true,
		"ppcp/order/payer/address/admin_area_2": true, "ppcp/order/payer/address/postal_code": true,
		"ppcp/checkout_form/billing_email": true, "ppcp/checkout_form/account_username": true,
		"ppcp/checkout_form/account_password": true, "ppcp/checkout_form/order_comments": true,
		"ppcp/checkout_form/ppcp-credit-card-gateway-card-name": true,
		"ppcp/checkout_form/woocommerce-process-checkout-nonce": true, "ppcp/checkout_form/woocommerce-pay-nonce": true,
	}
	for _, u := range []string{"0", "1"} {
		for _, p := range []string{"name", "email_address", "phone_number/national_number", "address/address_line_1",
			"address/address_line_2", "address/admin_area_2", "address/postal_code"} {
			changed["ppcp/"+pu+u+"/shipping/"+p] = true
		}
	}
	if diffs := comparePHP(mustPHP(t, "the input session", value), mustPHP(t, "the output session", out), "",
		func(p string) bool {
			p = plainPath(p)
			return changed[p] || strings.HasPrefix(p, "ppcp/"+props)
		}); len(diffs) > 0 {
		t.Errorf("the session does not keep its structure and its other values: %v", diffs)
	}
	assertColumnsNotSwept(t, raw, "wp_woocommerce_sessions")
}

// Q-007.AC-03 (D-03, R-013; risk: a pack misses a key, P×I 9): the 2.x
// option woocommerce-ppcp-settings keeps _production and _sandbox copies
// of the connection, which 4.2.3 does not read: their client IDs and
// secrets are emptied, and their merchant emails get the run's email of
// the address, the same as the unsuffixed merchant_email's replacement
// of that address, or woocommerce_email_from_address's. The sweep
// changes nothing in wp_options.
func TestPayPal2xSettingsCopiesAreEmptiedAndEmailed(t *testing.T) {
	const (
		production = "rcnry.merchant@mail.test"
		sandbox    = "rcnry.sandbox@mail.test"
	)
	settings := phpArr([]phpElem{
		{"client_id", phpStr("rcnry-ppcp-client-id")},
		{"client_secret", phpStr("rcnry-ppcp-client-secret")},
		{"merchant_email", phpStr(production)},
		{"client_id_production", phpStr("rcnry-ppcp-client-id-production")},
		{"client_secret_production", phpStr("rcnry-ppcp-client-secret-production")},
		{"merchant_email_production", phpStr(production)},
		{"client_id_sandbox", phpStr("rcnry-ppcp-client-id-sandbox")},
		{"client_secret_sandbox", phpStr("rcnry-ppcp-client-secret-sandbox")},
		{"merchant_email_sandbox", phpStr(sandbox)},
	})
	in := q007OptionsDump(t, []q007Option{{"woocommerce-ppcp-settings", settings}, {"woocommerce_email_from_address", sandbox}})
	r, raw := wooRun(t, in, testutil.Realistic, testutil.FileInput, "q007 ppcp 2.x settings")
	mustExit(t, r, 0)
	assertNoCanary(t, "stdout", r.stdout, ruledCanary)
	opts := wooOptions(t, r.stdout)
	got := plainLeaves(t, "woocommerce-ppcp-settings", opts["woocommerce-ppcp-settings"])
	for _, key := range []string{"client_id_production", "client_secret_production", "client_id_sandbox", "client_secret_sandbox"} {
		if v, ok := got[key]; !ok || v != "" {
			t.Errorf("woocommerce-ppcp-settings %s: %q (present %v), want it emptied", key, v, ok)
		}
	}
	for key, want := range map[string]string{
		"merchant_email_production": got["merchant_email"],
		"merchant_email_sandbox":    opts["woocommerce_email_from_address"],
	} {
		if v := got[key]; v != want || !strings.Contains(v, "@") {
			t.Errorf("woocommerce-ppcp-settings %s: %q, want %q, the run's email of the address", key, v, want)
		}
	}
	assertKeyTableNotSwept(t, raw, "wp_options")
}
