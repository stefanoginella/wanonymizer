package main

import "testing"

// Q-007.AC-02 (R-013; F-16; risk: a pack misses a key, P×I 9): a
// customer.updated event of a Stripe API version from 2013-07-05 to
// 2015-02-18 holds the customer's former cards list in
// notification.data.previous_attributes. That cards list is emptied
// whole, every string in it, in extended_args (the whole event, over 191
// characters) and in args (a card ID alone, under 191 characters); the
// event's own IDs stay, and the sweep changes nothing in the args.
func TestQ007StripeLegacyCardsInPreviousAttributesAreEmptied(t *testing.T) {
	const (
		hook = "wc_stripe_deferred_webhook"
		o    = "notification/data/object/"
		prev = "notification/data/previous_attributes/"
	)
	rows := []stripeProbeRow{
		{hook, []stripeProbe{
			{"type", "customer.updated", probeKept},
			{"notification/id", "evt_kcnryQ007PrevCards", probeKept},
			{"notification/type", "customer.updated", probeKept},
			{o + "id", "cus_kcnryQ007PrevCards", probeKept},
			{o + "object", "customer", probeKept},
			{prev + "cards/object", "list", probeEmptied},
			{prev + "cards/url", "/v1/customers/cus_kcnryQ007PrevCards/cards", probeEmptied},
			{prev + "cards/data/0/id", "card_rcnryPrevCards1", probeEmptied},
			{prev + "cards/data/0/object", "card", probeEmptied},
			{prev + "cards/data/0/brand", "Visa", probeEmptied},
		}, true},
		{hook, []stripeProbe{{prev + "cards/data/0/id", "card_rcnryPrevCards2", probeEmptied}}, false},
	}
	raw := runStripeProbeRows(t, "q007 stripe previous cards", rows)
	assertColumnsNotSwept(t, raw, "wp_actionscheduler_actions")
}
