package main

import "testing"

// Repro of Q-007 F-08 (AC-02, D-02): Swish's next_action
// mobile_auth_url, the app redirect that opens the Swish payment, is
// emptied as Cash App's field of the same name is (M-007 D-22), in
// extended_args (the whole event) and in args (the value alone), with
// no sweep change.
func TestQ007SwishMobileAuthURLIsEmptied(t *testing.T) {
	const hook = "wc_stripe_deferred_webhook"
	const na = "notification/data/object/next_action/"
	const typ = "swish_handle_redirect_or_display_qr_code"
	rows := []stripeProbeRow{
		{hook, []stripeProbe{
			{"type", "payment_intent.requires_action", probeKept},
			{"notification/id", "evt_kcnrySwishMa01", probeKept},
			{"notification/type", "payment_intent.requires_action", probeKept},
			{"notification/data/object/id", "pi_kcnrySwishMa01", probeKept},
			{na + "type", typ, probeKept},
			{na + typ + "/mobile_auth_url", "https://pm-redirects.stripe.com/authorize/acct_x/pa_nonce_rcnrySwishMa01", probeEmptied},
		}, true},
		{hook, []stripeProbe{{na + typ + "/mobile_auth_url", "https://pm-redirects.stripe.com/a/rcnrySwishMa02", probeEmptied}}, false},
	}
	raw := runStripeProbeRows(t, "q007 swish mobile auth url", rows)
	assertColumnsNotSwept(t, raw, "wp_actionscheduler_actions")
}
