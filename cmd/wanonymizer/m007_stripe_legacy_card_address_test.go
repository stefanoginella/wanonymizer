package main

import "testing"

// M-007.AC-01, M-007.AC-02 (F-42; risk: a pack misses a key, P×I 9): a
// legacy card object (object card, with its address in flat
// address_* fields) can sit in a Stripe event outside any source or
// payment_method, whose empty-all would empty it anyway: as the card
// that a charge held in older API versions, or in a customer object's
// sources list. Its address_city and address_zip are emptied there by
// their own rules, in extended_args (the whole event, over 191
// characters) and in args (each card alone, under 191 characters), and
// the sweep changes nothing in the args, so each is a rule's work. A
// customer's sources list is emptied whole (F-58), so only the charge's
// card proves the two rules alone.
func TestStripeWebhookArgsEmptyALegacyCardCityAndZip(t *testing.T) {
	const (
		hook = "wc_stripe_deferred_webhook"
		o    = "notification/data/object/"
	)
	cards := func(n string) (charge, customer []stripeProbe) {
		return []stripeProbe{
			{o + "charges/data/0/card/object", "card", probeKept},
			{o + "charges/data/0/card/address_city", "Rcnry-Chargetown" + n, probeEmptied},
			{o + "charges/data/0/card/address_zip", "RCNRY-CZ" + n, probeEmptied},
		}, []stripeProbe{
			{o + "customer/sources/data/0/object", "card", probeEmptied},
			{o + "customer/sources/data/0/address_city", "Rcnry-Sourcetown" + n, probeEmptied},
			{o + "customer/sources/data/0/address_zip", "RCNRY-SZ" + n, probeEmptied},
		}
	}
	event := []stripeProbe{
		{"type", "payment_intent.succeeded", probeKept},
		{"notification/id", "evt_kcnryCard01", probeKept},
		{"notification/type", "payment_intent.succeeded", probeKept},
		{o + "id", "pi_kcnryCard01", probeKept},
		{o + "object", "payment_intent", probeKept},
		{o + "customer/id", "cus_kcnryCard01", probeKept},
	}
	charge, customer := cards("1")
	rows := []stripeProbeRow{{hook, append(append(event, charge...), customer...), true}}
	charge, _ = cards("2")
	_, customer = cards("3")
	rows = append(rows, stripeProbeRow{hook, charge, false}, stripeProbeRow{hook, customer, false})
	raw := runStripeProbeRows(t, "stripe legacy card address", rows)
	for _, c := range decodeReport(t, raw).SweptColumns {
		if c.Table == "wp_actionscheduler_actions" && (c.ValuesChanged != jsonCounts{}) {
			t.Errorf("the sweep changed %+v in column %s: a string has no rule", c.ValuesChanged, c.Column)
		}
	}
}
