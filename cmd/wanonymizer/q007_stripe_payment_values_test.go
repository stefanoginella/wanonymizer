package main

import (
	"strconv"
	"strings"
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/testutil"
)

// Q-007.AC-02 (R-013, which corrects R-010; risk: a pack misses a key,
// P×I 9): the order meta _stripe_multibanco of Stripe 11.3.0, a
// serialized {amount, entity, reference} copied from the intent's
// next_action, loses its reference, with which anyone pays the order at
// an ATM: the reference is emptied, and the amount (an HTML price
// string) and the entity stay byte for byte, in wp_postmeta and in
// wp_wc_orders_meta. The sweep changes nothing in either table.
func TestQ007StripeMultibancoReferenceIsEmptied(t *testing.T) {
	const (
		amount    = `<span class="woocommerce-Price-amount amount"><bdi>29,00&nbsp;<span class="woocommerce-Price-currencySymbol">&euro;</span></bdi></span>`
		entity    = "11249"
		reference = "987 654 321"
	)
	woo := readTestdata(t, wooFixture+".sql")
	v := phpArr([]phpElem{{"amount", phpStr(amount)}, {"entity", phpStr(entity)}, {"reference", phpStr(reference)}})
	in := []byte("SET NAMES utf8mb4;\n" +
		createTableOf(t, woo, "wp_postmeta") + "INSERT INTO `wp_postmeta` VALUES (1,101,'_stripe_multibanco'," + sqlStr(v) + ");\n" +
		createTableOf(t, woo, "wp_wc_orders_meta") + "INSERT INTO `wp_wc_orders_meta` VALUES (1,101,'_stripe_multibanco'," + sqlStr(v) + ");\n")
	r, raw := wooRun(t, in, testutil.Realistic, testutil.FileInput, "q007 multibanco")
	mustExit(t, r, 0)
	for _, table := range []string{"wp_postmeta", "wp_wc_orders_meta"} {
		got := plainLeaves(t, table+" _stripe_multibanco", wooMeta(t, r.stdout, table)["101"]["_stripe_multibanco"])
		for key, want := range map[string]string{"amount": amount, "entity": entity, "reference": ""} {
			if s, ok := got[key]; !ok || s != want {
				t.Errorf("%s _stripe_multibanco %s: %q (present %v), want %q", table, key, s, ok, want)
			}
		}
		assertKeyTableNotSwept(t, raw, table)
	}
	assertNoWords(t, "stdout", r.stdout, []string{reference, strings.ReplaceAll(reference, " ", "")})
}

// Q-007.AC-02 (R-013; risk: a pack misses a key, P×I 9): the session
// value wc_stripe_checkout_session of Stripe 11.3.0, a serialized array
// inside the serialized session, loses its client_secret, with which a
// client finishes the Checkout Session: it is emptied, and session_id
// and the other fields stay byte for byte. The sweep changes nothing in
// wp_woocommerce_sessions, so the secret is emptied by a rule.
func TestQ007StripeCheckoutSessionClientSecretIsEmptied(t *testing.T) {
	sessionID := "cs_" + "test_" + "kcnrySession01"
	secret := stripeClientSecret(sessionID, "rcnryCsSecret01")
	inner := phpArr([]phpElem{
		{"session_id", phpStr(sessionID)},
		{"client_secret", phpStr(secret)},
		{"revision", "i:2;"},
		{"status", phpStr("open")},
		{"message", phpStr("")},
		{"save_payment_method_enabled", "b:0;"},
		{"expires_at", "i:1765065600;"},
		{"exclusions", "a:0:{}"},
	})
	value := phpArr([]phpElem{{"wc_stripe_checkout_session", phpStr(inner)}})
	woo := readTestdata(t, wooFixture+".sql")
	in := []byte("SET NAMES utf8mb4;\n" + createTableOf(t, woo, "wp_woocommerce_sessions") +
		"INSERT INTO `wp_woocommerce_sessions` VALUES (1,'t_guest07'," + sqlStr(value) + ",1767225600);\n")
	r, raw := wooRun(t, in, testutil.Realistic, testutil.FileInput, "q007 checkout session")
	mustExit(t, r, 0)
	assertNoCanary(t, "stdout", r.stdout, ruledCanary)
	out := wooRowByID(t, r.stdout, "wp_woocommerce_sessions", "1")[2]
	got := plainLeaves(t, "the session value", out)
	if v, ok := got["wc_stripe_checkout_session/client_secret"]; !ok || v != "" {
		t.Errorf("wc_stripe_checkout_session client_secret: %q (present %v), want it emptied", v, ok)
	}
	if v := got["wc_stripe_checkout_session/session_id"]; v != sessionID {
		t.Errorf("wc_stripe_checkout_session session_id: %q, want %q kept", v, sessionID)
	}
	if diffs := comparePHP(mustPHP(t, "the input session", value), mustPHP(t, "the output session", out), "",
		pathsIn("wc_stripe_checkout_session/client_secret")); len(diffs) > 0 {
		t.Errorf("the session value changed beyond the client secret: %v", diffs)
	}
	assertColumnsNotSwept(t, raw, "wp_woocommerce_sessions")
}

// q007NextActionProbes are the strings of the next_action of a payment
// intent that waits for the payer, for each action whose values pay the
// payment without the shop's account (Q-007 D-02, R-013): Alipay's
// native_url and native_data; the QR data and image URLs of Swish,
// PayNow, PromptPay, and Pix; UPI's QR images; WeChat Pay's iOS and
// Android app values; and the Konbini (every store), Multibanco, and
// OXXO voucher numbers. Each comes with the strings beside it that the
// pack keeps: the action's type and Alipay's return URL. A bank
// transfer's instructions lose the bank account that receives the
// transfer, which Stripe gives to one customer (Q-011.AC-01, whose D-02
// replaces that part of Q-007 D-02).
func q007NextActionProbes(n string) map[string][]stripeProbe {
	const na = "notification/data/object/next_action/"
	qr := func(typ, at, tag string, withData bool) []stripeProbe {
		ps := []stripeProbe{{na + "type", typ, probeKept}}
		if withData {
			ps = append(ps, stripeProbe{na + typ + "/" + at + "data", "00020101rcnry" + tag + "D" + n, probeEmptied})
		}
		return append(ps,
			stripeProbe{na + typ + "/" + at + "image_url_png", "https://qr.stripe.com/rcnry" + tag + "P" + n + ".png", probeEmptied},
			stripeProbe{na + typ + "/" + at + "image_url_svg", "https://qr.stripe.com/rcnry" + tag + "S" + n + ".svg", probeEmptied})
	}
	const android = na + "wechat_pay_redirect_to_android_app/"
	const bank = na + "display_bank_transfer_instructions/financial_addresses/0/"
	return map[string][]stripeProbe{
		"alipay_handle_redirect": {
			{na + "type", "alipay_handle_redirect", probeKept},
			{na + "alipay_handle_redirect/return_url", "https://shop.test/q007/r/" + n, probeKept},
			{na + "alipay_handle_redirect/native_url", "alipays://platformapi/startapp?appId=20000067&rcnryAN" + n, probeEmptied},
			{na + "alipay_handle_redirect/native_data", "rcnryAlipaySdkData" + n, probeEmptied},
		},
		"swish_handle_redirect_or_display_qr_code": qr("swish_handle_redirect_or_display_qr_code", "qr_code/", "SW", true),
		"paynow_display_qr_code":                   qr("paynow_display_qr_code", "", "PN", true),
		"promptpay_display_qr_code":                qr("promptpay_display_qr_code", "", "PP", true),
		"pix_display_qr_code":                      qr("pix_display_qr_code", "", "PX", true),
		"upi_handle_redirect_or_display_qr_code":   qr("upi_handle_redirect_or_display_qr_code", "qr_code/", "UP", false),
		"wechat_pay_redirect_to_ios_app": {
			{na + "type", "wechat_pay_redirect_to_ios_app", probeKept},
			{na + "wechat_pay_redirect_to_ios_app/native_url", "weixin://app/rcnryWxIos" + n + "/pay/", probeEmptied},
		},
		"wechat_pay_redirect_to_android_app": {
			{na + "type", "wechat_pay_redirect_to_android_app", probeKept},
			{android + "app_id", "wxrcnryApp" + n, probeEmptied},
			{android + "nonce_str", "rcnryNonce" + n, probeEmptied},
			{android + "package", "Sign=WXPay&rcnry" + n, probeEmptied},
			{android + "partner_id", "rcnryPartner" + n, probeEmptied},
			{android + "prepay_id", "wxrcnryPrepay" + n, probeEmptied},
			{android + "sign", "rcnrySign" + n, probeEmptied},
			{android + "timestamp", "rcnryTime" + n, probeEmptied},
		},
		"konbini_display_details": {
			{na + "type", "konbini_display_details", probeKept},
			{na + "konbini_display_details/stores/familymart/confirmation_number", "rcnryKonbiniF" + n, probeEmptied},
			{na + "konbini_display_details/stores/lawson/confirmation_number", "rcnryKonbiniL" + n, probeEmptied},
		},
		"multibanco_display_details": {
			{na + "type", "multibanco_display_details", probeKept},
			{na + "multibanco_display_details/reference", "rcnryMultibanco" + n, probeEmptied},
		},
		"oxxo_display_details": {
			{na + "type", "oxxo_display_details", probeKept},
			{na + "oxxo_display_details/number", "rcnryOxxo" + n, probeEmptied},
		},
		"display_bank_transfer_instructions": {
			{na + "type", "display_bank_transfer_instructions", probeKept},
			{bank + "type", "iban", probeEmptied},
			{bank + "iban/iban", "DE89370400440532013000", probeEmptied},
			{bank + "iban/bic", "COBADEFFXXX", probeEmptied},
		},
	}
}

// Q-007.AC-02 (D-02, R-013; risk: a pack misses a key, P×I 9): in the
// args of wc_stripe_deferred_webhook, a payment_intent.requires_action
// event's next_action keeps no value that pays the payment without the
// shop's account: each value of q007NextActionProbes holds the empty
// string, in extended_args (each action in a whole event, over 191
// characters) and in args (each value alone, under 191 characters). The
// bank account of a bank transfer is emptied too (Q-011.AC-01). The
// action's type and Alipay's return URL keep their bytes, no original is
// in the output, and the sweep changes nothing in the args, so each
// value is emptied by a rule.
func TestQ007StripeNextActionPaymentValuesAreEmptied(t *testing.T) {
	const hook = "wc_stripe_deferred_webhook"
	const o = "notification/data/object/"
	event := []stripeProbe{
		{"type", "payment_intent.requires_action", probeKept},
		{"notification/id", "evt_kcnryQ007Pay01", probeKept},
		{"notification/type", "payment_intent.requires_action", probeKept},
		{o + "id", "pi_kcnryQ007Pay01", probeKept},
		{o + "object", "payment_intent", probeKept},
		{o + "status", "requires_action", probeKept},
	}
	var rows []stripeProbeRow
	for i, typ := range sortedKeys(q007NextActionProbes("")) {
		n := strconv.Itoa(i + 1)
		probes := q007NextActionProbes(n)[typ]
		rows = append(rows, stripeProbeRow{hook, append(append([]stripeProbe(nil), event...), probes...), true})
		for j, p := range probes {
			if p.kind == probeEmptied {
				alone := q007NextActionProbes(n + "a" + strconv.Itoa(j))[typ][j]
				rows = append(rows, stripeProbeRow{hook, []stripeProbe{alone}, false})
			}
		}
	}
	raw := runStripeProbeRows(t, "q007 stripe next action values", rows)
	assertColumnsNotSwept(t, raw, "wp_actionscheduler_actions")
}

// Q-007.AC-02 (R-013; risk: a pack misses a key, P×I 9): a Stripe
// customer of an API version from 2013-07-05 to 2015-02-18 holds its
// cards in cards, a list object of card objects, and its default card's
// ID in default_card; a charge of that time holds its card, an object,
// in card. In the args of wc_stripe_deferred_webhook, cards is emptied
// whole (every string in it) and default_card is emptied at any depth:
// at the event's object (a customer event), in an expanded customer of a
// payment intent, and in the event's previous_attributes; a charge
// event's card loses its ID and keeps its other values, such as its
// object. The customer's and the charge's own IDs are kept. Each holds
// in extended_args (the whole event, over 191 characters) and in args
// (each place alone, under 191 characters), and the sweep changes
// nothing in the args.
func TestQ007StripeLegacyCustomerCardsAndChargeCardAreEmptied(t *testing.T) {
	const (
		hook = "wc_stripe_deferred_webhook"
		o    = "notification/data/object/"
	)
	event := func(typ, id, object string) []stripeProbe {
		return []stripeProbe{
			{"type", typ, probeKept},
			{"notification/id", "evt_kcnryQ007" + object, probeKept},
			{"notification/type", typ, probeKept},
			{o + "id", id, probeKept},
			{o + "object", object, probeKept},
		}
	}
	cards := func(at, n string) []stripeProbe {
		return []stripeProbe{
			{at + "cards/object", "list", probeEmptied},
			{at + "cards/url", "/v1/customers/cus_kcnryQ007Legacy/cards", probeEmptied},
			{at + "cards/data/0/id", "card_rcnryCards" + n, probeEmptied},
			{at + "cards/data/0/object", "card", probeEmptied},
			{at + "cards/data/0/brand", "Visa", probeEmptied},
		}
	}
	defaultCard := func(at, n string) []stripeProbe {
		return []stripeProbe{{at + "default_card", "card_rcnryDefault" + n, probeEmptied}}
	}
	chargeCard := func(n string) []stripeProbe {
		return []stripeProbe{
			{o + "card/object", "card", probeKept},
			{o + "card/id", "card_rcnryChargeCard" + n, probeEmptied},
		}
	}
	join := func(parts ...[]stripeProbe) []stripeProbe {
		var out []stripeProbe
		for _, p := range parts {
			out = append(out, p...)
		}
		return out
	}
	rows := []stripeProbeRow{
		{hook, join(event("customer.updated", "cus_kcnryQ007Legacy", "customer"), cards(o, "1"), defaultCard(o, "1"),
			defaultCard("notification/data/previous_attributes/", "2")), true},
		{hook, join(event("payment_intent.succeeded", "pi_kcnryQ007Legacy", "payment_intent"),
			[]stripeProbe{{o + "customer/id", "cus_kcnryQ007Legacy", probeKept}}, cards(o+"customer/", "3"),
			defaultCard(o+"customer/", "3")), true},
		{hook, join(event("charge.succeeded", "ch_kcnryQ007Legacy", "charge"), chargeCard("4")), true},
		{hook, cards(o, "5")[2:3], false},
		{hook, defaultCard(o, "6"), false},
		{hook, defaultCard("notification/data/previous_attributes/", "7"), false},
		{hook, cards(o+"customer/", "8")[2:3], false},
		{hook, defaultCard(o+"customer/", "9"), false},
		{hook, chargeCard("10"), false},
	}
	raw := runStripeProbeRows(t, "q007 stripe legacy cards", rows)
	assertColumnsNotSwept(t, raw, "wp_actionscheduler_actions")
}

// Q-007.AC-02 (R-013; risk: a pack misses a key, P×I 9): the options of
// Stripe 11.3.0 that hold no person and no secret stay byte for byte
// with --strict, and the report lists none of them as a key without a
// rule: the webhook state wc_stripe_wh_* (times, a fixed error code,
// pending counts, live and test), the OAuth state wc_stripe_oauth_* and
// wc_stripe_test_oauth_* (times, counts, the list of modes whose
// deauthorization failed, the required flag), and the settings of a
// payment method woocommerce_stripe_<method>_settings (enabled, title,
// description, Boleto's expiration).
func TestQ007StripeStateOptionsStayUnderStrict(t *testing.T) {
	method := func(title string, extra ...phpElem) string {
		return phpArr(append([]phpElem{
			{"enabled", phpStr("no")}, {"title", phpStr(title)}, {"description", phpStr("Pay with " + title + ".")},
		}, extra...))
	}
	assertOptionsKeptUnderStrict(t, "q007 stripe options", []q007Option{
		{"wc_stripe_wh_monitor_began_at", "1765065600"},
		{"wc_stripe_wh_last_success_at", "1765069200"},
		{"wc_stripe_wh_last_failure_at", "1765062000"},
		{"wc_stripe_wh_last_error", "signature_invalid"},
		{"wc_stripe_wh_live_pending_webhooks", "0"},
		{"wc_stripe_wh_test_monitor_began_at", "1765065600"},
		{"wc_stripe_wh_test_last_error", "secret_mismatch"},
		{"wc_stripe_oauth_updated_at", "1765065600"},
		{"wc_stripe_oauth_failed_attempts", "0"},
		{"wc_stripe_oauth_last_failed_at", ""},
		{"wc_stripe_oauth_deauthorization_failed_modes", `a:2:{i:0;s:4:"live";i:1;s:4:"test";}`},
		{"wc_stripe_oauth_required", "no"},
		{"wc_stripe_test_oauth_updated_at", "1765069200"},
		{"wc_stripe_test_oauth_failed_attempts", "2"},
		{"woocommerce_stripe_sepa_settings", method("SEPA Direct Debit")},
		{"woocommerce_stripe_boleto_settings", method("Boleto", phpElem{"expiration", phpStr("3")})},
	})
}
