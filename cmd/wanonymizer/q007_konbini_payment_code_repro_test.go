package main

import "testing"

// Repro of Q-007 F-01 (AC-02, D-02): a Konbini next_action
// holds, for each store, a payment_code beside its confirmation_number
// (Stripe PaymentIntent next_action.konbini_display_details.stores.
// <store>.payment_code). AC-02 empties the Konbini voucher numbers, so
// each payment_code must hold the empty string, in extended_args (the
// whole event) and in args (the value alone), with no sweep change.
func TestQ007ReproKonbiniPaymentCodeIsEmptied(t *testing.T) {
	const hook = "wc_stripe_deferred_webhook"
	const o = "notification/data/object/"
	const k = o + "next_action/konbini_display_details/stores/"
	event := []stripeProbe{
		{"type", "payment_intent.requires_action", probeKept},
		{"notification/id", "evt_kcnryKonbiniPay01", probeKept},
		{"notification/type", "payment_intent.requires_action", probeKept},
		{o + "id", "pi_kcnryKonbiniPay01", probeKept},
		{o + "object", "payment_intent", probeKept},
		{o + "status", "requires_action", probeKept},
		{o + "next_action/type", "konbini_display_details", probeKept},
	}
	var stores []stripeProbe
	for _, s := range []string{"familymart", "lawson", "ministop", "seicomart"} {
		stores = append(stores,
			stripeProbe{k + s + "/confirmation_number", "rcnryKonbiniConf" + s, probeEmptied},
			stripeProbe{k + s + "/payment_code", "rcnryKonbiniPay" + s, probeEmptied})
	}
	rows := []stripeProbeRow{
		{hook, append(append([]stripeProbe(nil), event...), stores...), true},
		{hook, []stripeProbe{{k + "lawson/payment_code", "rcnryKonbiniPayAlone", probeEmptied}}, false},
	}
	raw := runStripeProbeRows(t, "q007 repro konbini payment code", rows)
	assertColumnsNotSwept(t, raw, "wp_actionscheduler_actions")
}

// The same with a numeric payment code, the form a store reads.
func TestQ007ReproKonbiniNumericPaymentCodeIsEmptied(t *testing.T) {
	const k = "notification/data/object/next_action/konbini_display_details/stores/"
	rows := []stripeProbeRow{
		{"wc_stripe_deferred_webhook", []stripeProbe{{k + "familymart/payment_code", "758203914627", probeEmptied}}, false},
	}
	raw := runStripeProbeRows(t, "q007 repro konbini numeric payment code", rows)
	assertColumnsNotSwept(t, raw, "wp_actionscheduler_actions")
}
