package main

import "testing"

// M-007 F-58 (D-01; risk: a pack misses a key, P×I 9): the card_ ID of
// a legacy card outside any source or payment_method, whose empty-all
// would empty it anyway: the card that a charge held in older API
// versions (charges.data[].card.id), a card in a customer object's
// sources list (sources.data[].id), and the customer's default_source.
// Each is emptied, in extended_args (the whole event, over 191
// characters) and in args (each place alone, under 191 characters),
// and the customer's own ID is kept. A charge's card keeps the values
// that no rule names, such as its object; a customer's sources list,
// a list of payment methods, is emptied whole, as record D-16 empties
// an expanded payment method or source.
func TestStripeWebhookArgsEmptyALegacyCardID(t *testing.T) {
	const (
		hook = "wc_stripe_deferred_webhook"
		o    = "notification/data/object/"
	)
	cards := func(n string) (charge, sources, def []stripeProbe) {
		return []stripeProbe{
			{o + "charges/data/0/card/object", "card", probeKept},
			{o + "charges/data/0/card/id", "card_rcnryChargeCard" + n, probeEmptied},
		}, []stripeProbe{
			{o + "customer/sources/data/0/object", "card", probeEmptied},
			{o + "customer/sources/data/0/id", "card_rcnrySourcesCard" + n, probeEmptied},
		}, []stripeProbe{
			{o + "customer/default_source", "card_rcnryDefaultCard" + n, probeEmptied},
		}
	}
	event := []stripeProbe{
		{"type", "payment_intent.succeeded", probeKept},
		{"notification/id", "evt_kcnryCardId01", probeKept},
		{"notification/type", "payment_intent.succeeded", probeKept},
		{o + "id", "pi_kcnryCardId01", probeKept},
		{o + "object", "payment_intent", probeKept},
		{o + "customer/id", "cus_kcnryCardId01", probeKept},
	}
	charge, sources, def := cards("1")
	rows := []stripeProbeRow{{hook, append(append(append(event, charge...), sources...), def...), true}}
	charge, _, _ = cards("2")
	_, sources, _ = cards("3")
	_, _, def = cards("4")
	rows = append(rows, stripeProbeRow{hook, charge, false}, stripeProbeRow{hook, sources, false},
		stripeProbeRow{hook, def, false})
	runStripeProbeRows(t, "stripe legacy card id", rows)
}
