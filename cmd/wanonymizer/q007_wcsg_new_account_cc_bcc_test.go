package main

import (
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/testutil"
)

// Q-007.AC-01 (D-01, R-013; F-05; risk: a pack misses a key, P×I 9):
// the new account email of Subscriptions' gifting, whose settings sit in
// woocommerce_WCSG_Email_Customer_New_Account_settings (its ID is the
// class name, not a lower-case ID), gets the run's email for each CC and
// BCC address, the commas and spaces kept, as the other Subscriptions
// emails do. The option is no key without a rule, and the sweep changes
// nothing in wp_options.
func TestQ007GiftingNewAccountEmailCCAndBCCGetTheRunsEmail(t *testing.T) {
	const (
		name = "woocommerce_WCSG_Email_Customer_New_Account_settings"
		cc1  = "rcnry.wcsg.cc1@mail.test"
		cc2  = "rcnry.wcsg.cc2@mail.test"
		bcc  = "rcnry.wcsg.bcc@mail.test"
	)
	settings := phpArr([]phpElem{
		{"enabled", phpStr("yes")},
		{"cc", phpStr(cc1 + ", " + cc2)},
		{"bcc", phpStr(bcc)},
	})
	opts := []q007Option{
		{"woocommerce_email_from_address", cc1},
		{"woocommerce_email_reply_to_address", cc2},
		{"woocommerce_pos_store_email", bcc},
		{name, settings},
	}
	r, raw := wooRun(t, q007OptionsDump(t, opts), testutil.Realistic, testutil.FileInput, "q007 wcsg cc bcc")
	mustExit(t, r, 0)
	assertNoCanary(t, "stdout", r.stdout, ruledCanary)
	out := wooOptions(t, r.stdout)
	got := plainLeaves(t, name, out[name])
	if want := out["woocommerce_email_from_address"] + ", " + out["woocommerce_email_reply_to_address"]; got["cc"] != want {
		t.Errorf("%s cc: %q, want %q, the run's email of each address", name, got["cc"], want)
	}
	if want := out["woocommerce_pos_store_email"]; got["bcc"] != want {
		t.Errorf("%s bcc: %q, want %q, the run's email of the address", name, got["bcc"], want)
	}
	k := q007KeyTable(t, raw, "wp_options")
	if len(k.KeysWithoutRule) != 0 || k.OtherKeysWithoutRule.Keys != 0 {
		t.Errorf("the report lists keys of wp_options without a rule: %+v, %d other keys",
			k.KeysWithoutRule, k.OtherKeysWithoutRule.Keys)
	}
	assertKeyTableNotSwept(t, raw, "wp_options")
}
