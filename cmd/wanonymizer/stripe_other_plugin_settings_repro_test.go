package main

import (
	"bytes"
	"slices"
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/testutil"
)

// Repro of Q-007 F-04 (AC-02, R-013): the Stripe pack keeps only the
// options that Stripe 11.3.0 writes. An option of another Stripe plugin
// whose name has the shape woocommerce_stripe_<x>_settings (Payment
// Plugins' woocommerce_stripe_api_settings holds API secrets), and an
// OAuth option that R-013 does not name (wc_stripe_live_oauth_x), have
// no rule: with --strict each row is removed, and the report names each
// as a key without a rule.
func TestOtherStripePluginSettingsAreRemovedUnderStrict(t *testing.T) {
	opts := []q007Option{
		{"woocommerce_stripe_api_settings", phpArr([]phpElem{
			{"publishable_key_live", phpStr("canary-publishable-live")},
			{"secret_key_live", phpStr("canary-secret-live")},
			{"webhook_secret_live", phpStr("canary-webhook-live")},
			{"refresh_token", phpStr("canary-refresh")},
		})},
		{"woocommerce_stripe_cc_settings", phpArr([]phpElem{{"enabled", phpStr("yes")}})},
		{"wc_stripe_live_oauth_x", "canary-oauth-x"},
	}
	r, raw := wooRun(t, q007OptionsDump(t, opts), testutil.Realistic, testutil.FileInput, "repro stripe other", "--strict")
	mustExit(t, r, 0)
	for i, o := range opts {
		if bytes.Contains(r.stdout, []byte(sqlStr(o.name))) {
			t.Errorf("--strict kept the row of %s, a key the official gateway never writes (row %d)", o.name, i)
		}
	}
	k := q007KeyTable(t, raw, "wp_options")
	for _, o := range opts {
		if !slices.ContainsFunc(k.KeysWithoutRule, func(c jsonKeyCount) bool { return c.Name == o.name }) {
			t.Errorf("the report does not name %s as a key without a rule: %+v", o.name, k.KeysWithoutRule)
		}
	}
}
