package main

import "testing"

// M-007 F-59 (D-01; risk: a pack misses a key, P×I 9): a payment intent
// that waits for a card's 3-D Secure 2 fingerprint (an event of type
// payment_intent.requires_action whose next_action is use_stripe_sdk of
// type stripe_3ds2_fingerprint) holds the 3-D Secure source's ID (src_)
// in use_stripe_sdk.three_d_secure_2_source. It is emptied, in
// extended_args (the whole event, over 191 characters) and in args (the
// value alone, under 191 characters), and the types beside it are kept.
func TestStripeWebhookArgsEmptyThe3DS2SourceID(t *testing.T) {
	const (
		hook = "wc_stripe_deferred_webhook"
		o    = "notification/data/object/"
		sdk  = o + "next_action/use_stripe_sdk/"
	)
	rows := []stripeProbeRow{
		{hook, []stripeProbe{
			{"type", "payment_intent.requires_action", probeKept},
			{"notification/id", "evt_kcnry3ds2Src01", probeKept},
			{"notification/type", "payment_intent.requires_action", probeKept},
			{o + "id", "pi_kcnry3ds2Src01", probeKept},
			{o + "object", "payment_intent", probeKept},
			{o + "next_action/type", "use_stripe_sdk", probeKept},
			{sdk + "type", "stripe_3ds2_fingerprint", probeKept},
			{sdk + "three_d_secure_2_source", "src_rcnry3ds2Src01", probeEmptied},
		}, true},
		{hook, []stripeProbe{
			{sdk + "three_d_secure_2_source", "src_rcnry3ds2Src02", probeEmptied},
		}, false},
	}
	runStripeProbeRows(t, "stripe 3ds2 source", rows)
}
