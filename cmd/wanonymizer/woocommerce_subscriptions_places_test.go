package main

import (
	"crypto/sha256"
	"encoding/hex"
	"strconv"
	"strings"
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/testutil"
)

// q007SubscriptionsEmails are the IDs of every email of WooCommerce
// Subscriptions 9.5.0 (R-013), whose settings sit in the option
// woocommerce_<id>_settings: the 13 that inherit cc and bcc from
// WC_Email, the four admin emails and the five customer notifications
// that do not (Q-007 D-01: every Subscriptions email gets the rule).
var q007SubscriptionsEmails = []string{
	"new_renewal_order", "new_switch_order", "payment_retry",
	"customer_processing_renewal_order", "customer_completed_renewal_order", "customer_completed_switch_order",
	"customer_on_hold_renewal_order", "customer_renewal_invoice", "customer_payment_retry",
	"customer_cancelled_subscription",
	"recipient_completed_renewal_order", "gift_recipient_processing_renewal_order", "recipient_completed_order",
	"cancelled_subscription", "expired_subscription", "suspended_subscription", "reactivated_subscription",
	"customer_notification_auto_renewal", "customer_notification_auto_trial_expiry",
	"customer_notification_manual_renewal", "customer_notification_manual_trial_expiry",
	"customer_notification_subscription_expiry",
}

// q007Hash returns a SHA-256 in hex of a synthetic seed: a value of the
// shape of the hashes of the reset proof.
func q007Hash(seed string) string {
	sum := sha256.Sum256([]byte("q007 " + seed))
	return hex.EncodeToString(sum[:])
}

// Q-007.AC-01 (R-013; risk: a pack misses a key, P×I 9): the user meta
// _wc_email_verification_reset_proof_<pfx> of WooCommerce 11.3.1, a
// serialized {key_hash, email_hash} under the blog's table prefix
// without its trailing _ (wp, and wp_2 on a network), is emptied: every
// string of it is empty, no hash of it is in the output, and the sweep
// changes nothing in wp_usermeta (before Q-007, the key had no rule, and
// the sweep's email hint turned email_hash into an email address).
func TestEmailVerificationResetProofIsEmptied(t *testing.T) {
	woo := readTestdata(t, wooFixture+".sql")
	keys := map[string]string{"23": "_wc_email_verification_reset_proof_wp", "24": "_wc_email_verification_reset_proof_wp_2"}
	var rows, hashes []string
	for _, user := range []string{"23", "24"} {
		kh, eh := q007Hash("key "+user), q007Hash("email "+user)
		hashes = append(hashes, kh, eh)
		v := phpArr([]phpElem{{"key_hash", phpStr(kh)}, {"email_hash", phpStr(eh)}})
		rows = append(rows, "("+strconv.Itoa(len(rows)+1)+","+user+","+sqlStr(keys[user])+","+sqlStr(v)+")")
	}
	in := []byte("SET NAMES utf8mb4;\n" + createTableOf(t, woo, "wp_usermeta") +
		"INSERT INTO `wp_usermeta` VALUES " + strings.Join(rows, ",") + ";\n")
	r, raw := wooRun(t, in, testutil.Realistic, testutil.FileInput, "q007 reset proof")
	mustExit(t, r, 0)
	meta := wooMeta(t, r.stdout, "wp_usermeta")
	for user, key := range keys {
		v, ok := meta[user][key]
		if !ok {
			t.Errorf("user %s: no %s in the output", user, key)
			continue
		}
		if !emptiedWhole(v) {
			t.Errorf("user %s: %s is %q, want it emptied", user, key, v)
		}
	}
	assertNoWords(t, "stdout", r.stdout, hashes)
	assertKeyTableNotSwept(t, raw, "wp_usermeta")
}

// Q-007.AC-01 (R-013; risk: a pack misses a key, P×I 9): in the option
// woocommerce_helper_data, last_disconnected_user_data, the copy of
// auth_user_data {name, email} that WooCommerce keeps after a
// disconnect, gets a name for its name (a display name of the run's
// locale, not the original) and the run's email for its email: the
// same replacement as the same address gets in woocommerce_email_from_address.
// The sweep changes nothing in wp_options, so both are the rule's work.
func TestHelperDataLastDisconnectedUserGetsANameAndTheRunsEmail(t *testing.T) {
	const (
		name  = "Rcnry-Marta Rcnry-Former"
		email = "rcnry.former@mail.test"
	)
	helper := phpArr([]phpElem{
		{"auth", phpArr([]phpElem{
			{"access_token", phpStr("rcnry-helper-token-0001")},
			{"access_token_secret", phpStr("rcnry-helper-secret-0001")},
			{"site_id", "i:4021;"},
		})},
		{"auth_user_data", phpArr([]phpElem{{"name", phpStr("Rcnry-Lena Rcnry-Current")}, {"email", phpStr("rcnry.current@mail.test")}})},
		{"last_disconnected_user_data", phpArr([]phpElem{{"name", phpStr(name)}, {"email", phpStr(email)}})},
	})
	in := q007OptionsDump(t, []q007Option{{"woocommerce_helper_data", helper}, {"woocommerce_email_from_address", email}})
	r, raw := wooRun(t, in, testutil.Realistic, testutil.FileInput, "q007 helper data")
	mustExit(t, r, 0)
	assertNoCanary(t, "stdout", r.stdout, ruledCanary)
	opts := wooOptions(t, r.stdout)
	got := plainLeaves(t, "woocommerce_helper_data", opts["woocommerce_helper_data"])
	if v := got["last_disconnected_user_data/name"]; v == name ||
		!testutil.DisplayNameOf(testutil.LocaleEN, v, testutil.CharsetUTF8) {
		t.Errorf("last_disconnected_user_data name: %q, want a display name in place of %q", v, name)
	}
	want := opts["woocommerce_email_from_address"]
	if v := got["last_disconnected_user_data/email"]; v != want || !strings.Contains(v, "@") || v == email {
		t.Errorf("last_disconnected_user_data email: %q, want %q, the run's email of the address", v, want)
	}
	assertKeyTableNotSwept(t, raw, "wp_options")
}

// Q-007.AC-01 (D-01, R-013; risk: a pack misses a key, P×I 9): the CC
// and BCC of every Subscriptions email, lists of addresses separated by
// commas in woocommerce_<id>_settings, get the run's email for each
// address, the commas and spaces kept: the same replacement as the same
// address gets in the options that an email rule names. The sweep
// changes nothing in wp_options, and no settings option is a key
// without a rule. Before Q-007, six of them had a rule for the recipient
// only, and the others had no rule, so the sweep alone replaced their
// addresses.
func TestSubscriptionsEmailsCCAndBCCGetTheRunsEmail(t *testing.T) {
	const (
		cc1 = "rcnry.cc1@mail.test"
		cc2 = "rcnry.cc2@mail.test"
		bcc = "rcnry.bcc@mail.test"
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
	}
	for _, id := range q007SubscriptionsEmails {
		opts = append(opts, q007Option{"woocommerce_" + id + "_settings", settings})
	}
	r, raw := wooRun(t, q007OptionsDump(t, opts), testutil.Realistic, testutil.FileInput, "q007 subscriptions cc bcc")
	mustExit(t, r, 0)
	assertNoCanary(t, "stdout", r.stdout, ruledCanary)
	out := wooOptions(t, r.stdout)
	wantCC := out["woocommerce_email_from_address"] + ", " + out["woocommerce_email_reply_to_address"]
	wantBCC := out["woocommerce_pos_store_email"]
	for _, id := range q007SubscriptionsEmails {
		name := "woocommerce_" + id + "_settings"
		got := plainLeaves(t, name, out[name])
		if got["cc"] != wantCC {
			t.Errorf("%s cc: %q, want %q, the run's email of each address", name, got["cc"], wantCC)
		}
		if got["bcc"] != wantBCC {
			t.Errorf("%s bcc: %q, want %q, the run's email of the address", name, got["bcc"], wantBCC)
		}
		if got["enabled"] != "yes" {
			t.Errorf("%s enabled: %q, want yes kept", name, got["enabled"])
		}
	}
	k := q007KeyTable(t, raw, "wp_options")
	if len(k.KeysWithoutRule) != 0 || k.OtherKeysWithoutRule.Keys != 0 {
		t.Errorf("the report lists keys of wp_options without a rule: %+v, %d other keys",
			k.KeysWithoutRule, k.OtherKeysWithoutRule.Keys)
	}
	assertKeyTableNotSwept(t, raw, "wp_options")
}

// Q-007.AC-01 (R-013; risk: a pack misses a key, P×I 9): the options of
// Subscriptions that hold no person and no secret, the failed scheduled
// actions (an array keyed by action ID of {args, type}, the args a
// subscription or order ID) and an early renewal lock (<unix
// expiry>:<uuid4>), stay byte for byte with --strict, and the report
// lists neither as a key without a rule.
func TestSubscriptionsSchedulerOptionsStayUnderStrict(t *testing.T) {
	failed := "a:2:{i:4021;" + phpArr([]phpElem{
		{"args", phpArr([]phpElem{{"subscription_id", "i:110;"}})},
		{"type", phpStr("process renewal payment")},
	}) + "i:4022;" + phpArr([]phpElem{
		{"args", phpArr([]phpElem{{"order_id", "i:111;"}})},
		{"type", phpStr("payment retry")},
	}) + "}"
	assertOptionsKeptUnderStrict(t, "q007 subscriptions options", []q007Option{
		{"woocommerce_subscriptions_failed_scheduled_actions", failed},
		{"woocommerce_subscriptions_early_renewal_lock_110", "1765065600:6f1c2a7e-3b4d-4e5f-8a9b-0c1d2e3f4a5b"},
	})
}
