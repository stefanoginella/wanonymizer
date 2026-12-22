package main

import (
	"strconv"
	"strings"
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/testutil"
)

// stripeClientSecret returns a payment intent's client secret of
// Stripe's shape, the intent ID, "_secret_", and a random part, built
// at run time so that no whole secret-shaped string is in the repo
// (review F-30).
func stripeClientSecret(intent, part string) string {
	return intent + "_" + "sec" + "ret" + "_" + part
}

// stripeNextActionProbes are the strings of the next_action of a
// payment intent that waits for the payer (an event of type
// payment_intent.requires_action) for each of the three actions whose
// URL D-19 empties: a Boleto's voucher PDF, the page that verifies a
// bank account by microdeposits, and the redirect URL that carries the
// intent's client secret. The Boleto number, which pays the voucher, is
// emptied too (Q-011.AC-01). Each comes with the strings beside it that
// the pack keeps: the action's type, the kind of microdeposit, and the
// shop's return URL.
func stripeNextActionProbes(n string) map[string][]stripeProbe {
	const na = "notification/data/object/next_action/"
	return map[string][]stripeProbe{
		"boleto_display_details": {
			{na + "type", "boleto_display_details", probeKept},
			{na + "boleto_display_details/pdf", "https://payments.stripe.com/b/rcnryP" + n + "/pdf", probeEmptied},
			{na + "boleto_display_details/number", "01234012" + n, probeEmptied},
		},
		"verify_with_microdeposits": {
			{na + "type", "verify_with_microdeposits", probeKept},
			{na + "verify_with_microdeposits/hosted_verification_url", "https://payments.stripe.com/m/rcnryV" + n,
				probeEmptied},
			{na + "verify_with_microdeposits/microdeposit_type", "amounts", probeKept},
		},
		"redirect_to_url": {
			{na + "type", "redirect_to_url", probeKept},
			{na + "redirect_to_url/url", "https://hooks.stripe.com/3ds?s=" +
				stripeClientSecret("pi_rcnryR"+n, "rcnryS"+n), probeEmptied},
			{na + "redirect_to_url/return_url", "https://shop.test/r/" + n, probeKept},
		},
	}
}

// M-007.AC-01, M-007.AC-02 (D-19, which extends D-12; risk: a pack
// misses a key, P×I 9): in the args of wc_stripe_deferred_webhook, a
// payment_intent.requires_action event's next_action keeps no voucher
// PDF, microdeposit verification page, or redirect URL with its client
// secret: each of the three holds the empty string, in extended_args
// (each in a whole event, over 191 characters) and in args (each
// next_action alone, under 191 characters), and no original is in the output,
// on stderr, or in the --report JSON. The Boleto number beside the PDF
// is emptied too (Q-011.AC-01). The other strings beside them keep their
// bytes, and the sweep changes nothing in the args, so these values are
// emptied by a rule and nothing else is. The request of
// wc_stripe_process_payment_intent_metadata holds no next_action: it is
// the description and metadata that the plugin sends to Stripe
// (R-010), and next_action is a field of Stripe's answer.
func TestStripeWebhookArgsEmptyTheNextActionURLs(t *testing.T) {
	const hook = "wc_stripe_deferred_webhook"
	const o = "notification/data/object/"
	event := []stripeProbe{
		{"type", "payment_intent.requires_action", probeKept},
		{"notification/id", "evt_kcnryNext01", probeKept},
		{"notification/type", "payment_intent.requires_action", probeKept},
		{o + "id", "pi_kcnryNext01", probeKept},
		{o + "object", "payment_intent", probeKept},
		{o + "status", "requires_action", probeKept},
	}
	// Per action: the whole event, over 191 characters (extended_args),
	// then its action's strings alone without the type, under 191 (args).
	var rows [][]stripeProbe
	for _, typ := range []string{"boleto_display_details", "verify_with_microdeposits", "redirect_to_url"} {
		n := strconv.Itoa(len(rows) + 1)
		rows = append(rows,
			append(append([]stripeProbe(nil), event...), stripeNextActionProbes(n)[typ]...),
			stripeNextActionProbes(n + "a")[typ][1:])
	}

	ext := readTestdata(t, extFixture+".sql")
	var actions []extAction
	var sql strings.Builder
	sql.WriteString("SET NAMES utf8mb4;\n" + createTableOf(t, ext, "wp_actionscheduler_actions") +
		"INSERT INTO `wp_actionscheduler_actions` VALUES ")
	for i, probes := range rows {
		a := extAction{i + 1, hook, probesJSON(t, probes)}
		if (i%2 == 0) != (len(a.args) > 191) {
			t.Fatalf("row %d: args of %d characters, want each whole event over 191 and each next_action alone under",
				i+1, len(a.args))
		}
		if i > 0 {
			sql.WriteString(",")
		}
		sql.WriteString(a.row())
		actions = append(actions, a)
	}
	sql.WriteString(";\n")

	r, raw := wooRun(t, []byte(sql.String()), testutil.Realistic, testutil.FileInput, "stripe next action urls")
	mustExit(t, r, 0)
	assertNoCanary(t, "stdout", r.stdout, ruledCanary)
	assertNoCanary(t, "stderr", r.stderr, ruledCanary)
	assertNoCanary(t, "the JSON report", raw, ruledCanary)
	for i, a := range actions {
		got := jsonStrings(t, extArgs(t, r.stdout, strconv.Itoa(a.id)))
		for _, p := range rows[i] {
			if _, ok := got[p.path]; !ok {
				t.Errorf("action %d: no string at %s", a.id, p.path)
				continue
			}
			if why := probeError(got[p.path], p); why != "" {
				t.Errorf("action %d, %s: %q %s", a.id, p.path, got[p.path], why)
			}
		}
	}
	for _, c := range decodeReport(t, raw).SweptColumns {
		if c.Table == "wp_actionscheduler_actions" && (c.ValuesChanged != jsonCounts{}) {
			t.Errorf("the sweep changed %+v in column %s: a string has no rule", c.ValuesChanged, c.Column)
		}
	}
}
