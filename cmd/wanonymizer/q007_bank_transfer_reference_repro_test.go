package main

import "testing"

// Repro of Q-007 F-03 (AC-02, D-02): a bank transfer's next_action,
// display_bank_transfer_instructions, holds the reference that matches
// the transfer to the payment beside the account that receives it.
// The reference pays the payment without the shop's account, so it
// holds the empty string, in extended_args (the whole event) and in args
// (the value alone). The receiving account (financial_addresses), which
// Stripe gives to one customer, is emptied too (Q-011.AC-01, whose D-02
// replaces that part of Q-007 D-02), and the sweep changes nothing.
func TestQ007BankTransferReferenceIsEmptied(t *testing.T) {
	const hook = "wc_stripe_deferred_webhook"
	const o = "notification/data/object/"
	const b = o + "next_action/display_bank_transfer_instructions/"
	rows := []stripeProbeRow{
		{hook, []stripeProbe{
			{"type", "payment_intent.requires_action", probeKept},
			{"notification/id", "evt_kcnryBankRef01", probeKept},
			{"notification/type", "payment_intent.requires_action", probeKept},
			{o + "id", "pi_kcnryBankRef01", probeKept},
			{o + "object", "payment_intent", probeKept},
			{o + "next_action/type", "display_bank_transfer_instructions", probeKept},
			{b + "type", "eu_bank_transfer", probeKept},
			{b + "currency", "eur", probeKept},
			{b + "financial_addresses/0/type", "iban", probeEmptied},
			{b + "financial_addresses/0/iban/iban", "DE89370400440532013000", probeEmptied},
			{b + "financial_addresses/0/iban/bic", "COBADEFFXXX", probeEmptied},
			{b + "reference", "RCNRYBANKREF01", probeEmptied},
		}, true},
		{hook, []stripeProbe{{b + "reference", "RCNRYBANKREF02", probeEmptied}}, false},
	}
	raw := runStripeProbeRows(t, "q007 bank transfer reference", rows)
	assertColumnsNotSwept(t, raw, "wp_actionscheduler_actions")
}
