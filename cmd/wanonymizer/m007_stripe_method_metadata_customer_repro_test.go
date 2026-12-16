package main

import "testing"

// M-007 F-61 (record D-16, D-21; risk: a pack misses a key, P×I 9):
// record D-16 empties every string of an expanded payment method or
// source but the strings that another rule names, and D-21 names none
// under it: a recursive keep of **.customer names any customer property
// at any depth, so a shop's metadata.customer (a person's name) inside
// the object would be kept. Each string inside is emptied, the
// customer ID (cus_) and the metadata's customer included, and the
// customer ID at its own place, the payment intent's customer, is kept.
func TestStripeMethodMetadataCustomerIsEmptied(t *testing.T) {
	const (
		webhook  = "wc_stripe_deferred_webhook"
		metadata = "wc_stripe_process_payment_intent_metadata"
		o        = "notification/data/object/"
	)
	pm, src := o+"last_payment_error/payment_method/", o+"charges/data/0/source/"
	rows := []stripeProbeRow{
		{webhook, []stripeProbe{
			{"type", "payment_intent.payment_failed", probeKept},
			{o + "id", "pi_kcnryMetaCus01", probeKept},
			{o + "customer", "cus_kcnryMetaCus04", probeKept},
			{pm + "id", "pm_rcnryMetaCus01", probeEmptied},
			{pm + "customer", "cus_rcnryMetaCus01", probeEmptied},
			{pm + "metadata/customer", "Rcnry-Pmmeta Rcnry-Person", probeEmptied},
			{src + "id", "src_rcnryMetaCus01", probeEmptied},
			{src + "customer", "cus_rcnryMetaCus02", probeEmptied},
			{src + "metadata/customer", "Rcnry-Srcmeta Rcnry-Person", probeEmptied},
		}, true},
		{metadata, []stripeProbe{
			{"payment_intent_id", "pi_kcnryMetaCus02", probeKept},
			{"request/payment_method/id", "pm_rcnryMetaCus02", probeEmptied},
			{"request/payment_method/customer", "cus_rcnryMetaCus03", probeEmptied},
			{"request/payment_method/metadata/customer", "Rcnry-Reqmeta Rcnry-Person", probeEmptied},
			{"request/source/metadata/customer", "Rcnry-Reqsrc Rcnry-Person", probeEmptied},
		}, true},
	}
	runStripeProbeRows(t, "stripe method metadata customer", rows)
}
