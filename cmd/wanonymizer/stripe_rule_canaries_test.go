package main

import (
	"encoding/json"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/testutil"
)

// The kinds of value that a Stripe args rule leaves (stripeProbe.kind).
const (
	probeName     = "name"     // a name in place of the original
	probePhone    = "phone"    // a phone number in place of the original
	probeEmail    = "email"    // an email address in place of the original
	probeStreet   = "street"   // the fixed street value
	probeEmptied  = "emptied"  // the empty string
	probeCity     = "city"     // a city by the address rules, here a fixed one
	probePostcode = "postcode" // a postcode drawn again in its shape
	probeKept     = "kept"     // the original
)

// stripeProbe is a string at a path of a Stripe hook's args (parts
// joined by /, 0 an array's first element), its original, and the kind
// of value that the pack's rule leaves there.
type stripeProbe struct {
	path, orig, kind string
}

// putJSON returns node with v set at the path parts, maps and one-element
// arrays (a part 0) made on the way.
func putJSON(node any, parts []string, v string) any {
	if len(parts) == 0 {
		return v
	}
	if parts[0] == "0" {
		arr, _ := node.([]any)
		if arr == nil {
			arr = []any{nil}
		}
		arr[0] = putJSON(arr[0], parts[1:], v)
		return arr
	}
	m, _ := node.(map[string]any)
	if m == nil {
		m = map[string]any{}
	}
	m[parts[0]] = putJSON(m[parts[0]], parts[1:], v)
	return m
}

// probesJSON returns the JSON text that holds each probe's original at
// its path.
func probesJSON(t *testing.T, probes []stripeProbe) string {
	t.Helper()
	var root any
	for _, p := range probes {
		root = putJSON(root, strings.Split(p.path, "/"), p.orig)
	}
	b, err := json.Marshal(root)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

// stripeWebhookProbes are the strings of a Stripe event that the rules
// of wc_stripe_deferred_webhook replace or empty, beyond those of the
// extensions fixture (F-42, F-43), with the countries that the address
// rules read beside a city and a postcode.
var stripeWebhookProbes = func() []stripeProbe {
	const o = "notification/data/object/"
	ps := []stripeProbe{
		{o + "billing_details/name", "Rcnry-Bill Rcnry-Name", probeName},
		{o + "metadata/customer_name", "Rcnry-Cus Rcnry-Meta", probeName},
		{o + "billing_details/email", "rcnry.bill@mail.test", probeEmail},
		{o + "receipt_email", "rcnry.receipt@mail.test", probeEmail},
		{o + "customer_email", "rcnry.customer@mail.test", probeEmail},
		{o + "billing_details/phone", "+1 202-555-0110", probePhone},
		{o + "billing_details/address/line1", "1 Rcnry Lane", probeStreet},
		{o + "billing_details/address/line2", "Rcnry Floor 2", probeStreet},
		{o + "payment_method", "pm_rcnryProbe01", probeEmptied},
		{o + "source", "src_rcnryProbe01", probeEmptied},
		{o + "payment_method_details/card/last4", "4242", probeEmptied},
		{o + "payment_method_details/card/fingerprint", "rcnryFingerA", probeEmptied},
		{o + "payment_method_details/ideal/generated_sepa_debit", "pm_rcnryProbe03", probeEmptied},
		{o + "payment_method_details/card_present/generated_card", "pm_rcnryProbe04", probeEmptied},
		{o + "payment_method_details/ideal/verified_name", "Rcnry-Ida Rcnry-Verified", probeName},
		{o + "payment_method_details/paypal/payer_name", "Rcnry-Pia Rcnry-Payer", probeName},
		// A legacy card, the source object of an older charge.
		{o + "charges/data/0/source/address_line1", "2 Rcnry Card Road", probeStreet},
		{o + "charges/data/0/source/address_line2", "Rcnry Card Suite", probeStreet},
		{o + "charges/data/0/source/address_city", "Rcnry-Cardtown", probeEmptied},
		{o + "charges/data/0/source/address_zip", "RCNRY-ZIP", probeEmptied},
		{o + "charges/data/0/source/fingerprint", "rcnryFingerB", probeEmptied},
		// The addresses of an older payment intent's charges, with their
		// country beside them.
		{o + "charges/data/0/billing_details/address/country", "GB", probeKept},
		{o + "charges/data/0/billing_details/address/city", "Rcnry-Cambridge", probeCity},
		{o + "charges/data/0/billing_details/address/postal_code", "CB2 1TN", probePostcode},
		{o + "charges/data/0/shipping/address/country", "NL", probeKept},
		{o + "charges/data/0/shipping/address/city", "Rcnry-Utrecht", probeCity},
		{o + "charges/data/0/shipping/address/postal_code", "1012 AB", probePostcode},
		// D-12: a receipt or voucher URL opens the payer's document
		// without the shop's account, and a Cash App cashtag, a Boleto
		// tax ID, and the last 4 digits of an IBAN are personal data
		// that the sweep does not find: emptied.
		{o + "receipt_url", "https://pay.stripe.com/receipts/rcnryRcptA", probeEmptied},
		{o + "charges/data/0/receipt_url", "https://pay.stripe.com/receipts/rcnryRcptB", probeEmptied},
		{o + "next_action/boleto_display_details/hosted_voucher_url", "https://payments.stripe.com/rcnryBoleto", probeEmptied},
		{o + "next_action/oxxo_display_details/hosted_voucher_url", "https://payments.stripe.com/rcnryOxxo", probeEmptied},
		{o + "next_action/display_bank_transfer_instructions/hosted_instructions_url", "https://payments.stripe.com/rcnryXfer",
			probeEmptied},
		{o + "payment_method_details/cashapp/cashtag", "$rcnryCashtag", probeEmptied},
		{o + "payment_method_details/boleto/tax_id", "rcnry-cpf-0001", probeEmptied},
		{o + "payment_method_details/ideal/iban_last4", "rcnry-iban-1", probeEmptied},
		{o + "payment_method_details/bancontact/iban_last4", "rcnry-iban-2", probeEmptied},
		{o + "payment_method_details/sepa_debit/iban_last4", "rcnry-iban-3", probeEmptied},
	}
	// The address places of an event's object with no country beside
	// them, whose city and postcode are emptied (record D-09).
	for _, place := range []string{"address", "customer_details/address", "shipping_details/address",
		"collected_information/shipping_details/address", "owner/address", "owner/verified_address"} {
		ps = append(ps,
			stripeProbe{o + place + "/city", "Rcnry-City-" + strconv.Itoa(len(ps)), probeEmptied},
			stripeProbe{o + place + "/postal_code", "K1A 0B" + strconv.Itoa(len(ps)%10), probeEmptied})
	}
	return ps
}()

// stripeMetadataProbes are the strings of the request of
// wc_stripe_process_payment_intent_metadata that its rules replace or
// empty (F-43).
var stripeMetadataProbes = []stripeProbe{
	{"request/metadata/customer_name", "Rcnry-Meta Rcnry-Name", probeName},
	{"request/metadata/customer_email", "rcnry.meta@mail.test", probeEmail},
	{"request/receipt_email", "rcnry.metareceipt@mail.test", probeEmail},
	{"request/shipping/email", "rcnry.metaship@mail.test", probeEmail},
	{"request/shipping/name", "Rcnry-Ship Rcnry-Name", probeName},
	{"request/shipping/phone", "+1 312-555-0190", probePhone},
	{"request/shipping/address/line1", "3 Rcnry Meta Way", probeStreet},
	{"request/shipping/address/line2", "Rcnry Meta Unit", probeStreet},
	{"request/payment_method", "pm_rcnryProbe02", probeEmptied},
	{"request/source", "src_rcnryProbe02", probeEmptied},
	{"request/card/last4", "4343", probeEmptied},
	{"request/card/fingerprint", "rcnryFingerC", probeEmptied},
	{"request/ideal/generated_sepa_debit", "pm_rcnryProbe05", probeEmptied},
	{"request/card_present/generated_card", "pm_rcnryProbe06", probeEmptied},
	{"request/ideal/verified_name", "Rcnry-Vida Rcnry-Meta", probeName},
	{"request/paypal/payer_name", "Rcnry-Pam Rcnry-Meta", probeName},
	// D-12: a Boleto tax ID in the payment method data of the request.
	{"request/payment_method_data/boleto/tax_id", "rcnry-cpf-0002", probeEmptied},
}

// M-007.AC-01, AC-02 (F-42, F-43; risk: a pack misses a key, P×I 9):
// every rule of the two Stripe hooks leaves its kind of value, in
// extended_args (args over 191 characters, all the strings of a hook
// in one) and in args (one string each, under 191 characters): names,
// emails, and phones replaced, street lines the fixed street, payment method
// IDs and card fragments emptied, receipt and hosted voucher and
// instructions URLs, a Cash App cashtag, a Boleto tax ID, and the last 4
// digits of an IBAN emptied (D-12), a city and postcode with their
// country beside them by the address rules, and the city and postcode
// of every other address place of an event emptied. No original is
// left, and the sweep changes nothing in the args: each string is a
// rule's, not the second net's.
func TestStripeArgsRulesLeaveTheirKindInArgsAndExtendedArgs(t *testing.T) {
	ext := readTestdata(t, extFixture+".sql")
	type row struct {
		hook   string
		probes []stripeProbe
	}
	var rows []row
	for _, h := range []struct {
		hook   string
		probes []stripeProbe
	}{{"wc_stripe_deferred_webhook", stripeWebhookProbes}, {"wc_stripe_process_payment_intent_metadata", stripeMetadataProbes}} {
		rows = append(rows, row{h.hook, h.probes})
		for _, p := range h.probes {
			if p.kind != probeKept && !strings.Contains(p.path, "/address/country") {
				rows = append(rows, row{h.hook, withCountry(p, h.probes)})
			}
		}
	}
	var actions []extAction
	var sql strings.Builder
	sql.WriteString("SET NAMES utf8mb4;\n" + createTableOf(t, ext, "wp_actionscheduler_actions") +
		"INSERT INTO `wp_actionscheduler_actions` VALUES ")
	for i, r := range rows {
		a := extAction{i + 1, r.hook, probesJSON(t, r.probes)}
		if (i == 0 || r.hook != rows[i-1].hook) != (len(a.args) > 191) {
			t.Fatalf("row %d: args of %d characters, want each hook's first row over 191 and the others under", i+1, len(a.args))
		}
		if i > 0 {
			sql.WriteString(",")
		}
		sql.WriteString(a.row())
		actions = append(actions, a)
	}
	sql.WriteString(";\n")
	r, raw := wooRun(t, []byte(sql.String()), testutil.Realistic, testutil.FileInput, "stripe args rules")
	mustExit(t, r, 0)
	assertNoCanary(t, "stdout", r.stdout, ruledCanary)
	for i, a := range actions {
		got := jsonStrings(t, extArgs(t, r.stdout, strconv.Itoa(a.id)))
		for _, p := range rows[i].probes {
			if why := probeError(got[p.path], p); why != "" {
				t.Errorf("%s action %d, %s: %q %s", a.hook, a.id, p.path, got[p.path], why)
			}
		}
	}
	for _, c := range decodeReport(t, raw).SweptColumns {
		if c.Table == "wp_actionscheduler_actions" && (c.ValuesChanged != jsonCounts{}) {
			t.Errorf("the sweep changed %+v in column %s: a string has no rule", c.ValuesChanged, c.Column)
		}
	}
}

// withCountry returns the probe p alone, with the country beside it
// when it is a city or a postcode that the address rules read.
func withCountry(p stripeProbe, all []stripeProbe) []stripeProbe {
	out := []stripeProbe{p}
	if p.kind == probeCity || p.kind == probePostcode {
		dir := p.path[:strings.LastIndexByte(p.path, '/')]
		i := slices.IndexFunc(all, func(q stripeProbe) bool { return q.path == dir+"/country" })
		out = append(out, all[i])
	}
	return out
}

// probeError returns why got is not the value of p's kind, "" when it
// is.
func probeError(got string, p stripeProbe) string {
	switch {
	case p.kind == probeKept && got != p.orig:
		return "is not the original " + strconv.Quote(p.orig) + " kept"
	case p.kind == probeEmptied && got != "":
		return "is not emptied"
	case p.kind == probeStreet && got != exampleStreet:
		return "is not " + exampleStreet
	case p.kind == probeEmail && (!strings.Contains(got, "@") || got == p.orig):
		return "is not an email address in place of " + strconv.Quote(p.orig)
	case (p.kind == probeName || p.kind == probePhone || p.kind == probeCity || p.kind == probePostcode) &&
		(got == "" || got == p.orig):
		return "is not a " + p.kind + " in place of " + strconv.Quote(p.orig)
	}
	return ""
}
