package main

import (
	"strconv"
	"strings"
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/testutil"
)

// stripeQRExpiry is the expires_at of a Cash App QR code: a Unix time,
// a JSON number, which the pack keeps byte for byte.
const stripeQRExpiry = `"expires_at":1765843200`

// stripeNextActionWalletProbes are the strings of the next_action of a
// payment intent that waits for the payer (an event of type
// payment_intent.requires_action) for each of the four actions whose
// values D-22 empties: a card's 3-D Secure page that Stripe.js opens
// (with the source's client secret), Alipay's redirect, Cash App's
// mobile authorization URL and the images of its QR code, and WeChat
// Pay's QR code as its payment link, its images, and its data URL. Each
// comes with the strings beside it that the pack keeps: the action's
// type, the kind of Stripe.js action, and the shop's return URL.
func stripeNextActionWalletProbes(n string) map[string][]stripeProbe {
	const na = "notification/data/object/next_action/"
	const cash = na + "cashapp_handle_redirect_or_display_qr_code/"
	const wechat = na + "wechat_pay_display_qr_code/"
	return map[string][]stripeProbe{
		"use_stripe_sdk": {
			{na + "type", "use_stripe_sdk", probeKept},
			{na + "use_stripe_sdk/type", "three_d_secure_redirect", probeKept},
			{na + "use_stripe_sdk/stripe_js", "https://hooks.stripe.com/redirect/authenticate/src_x" + n +
				"?client_secret=" + stripeClientSecret("src_client", "rcnryJ"+n), probeEmptied},
		},
		"alipay_handle_redirect": {
			{na + "type", "alipay_handle_redirect", probeKept},
			{na + "alipay_handle_redirect/return_url", "https://shop.test/r/" + n, probeKept},
			{na + "alipay_handle_redirect/url", "https://hooks.stripe.com/redirect/authenticate/src_y" + n +
				"?client_secret=" + stripeClientSecret("src_client", "rcnryA"+n), probeEmptied},
		},
		"cashapp_handle_redirect_or_display_qr_code": {
			{na + "type", "cashapp_handle_redirect_or_display_qr_code", probeKept},
			{cash + "mobile_auth_url", "https://pm-redirects.stripe.com/authorize/acct_x/pa_nonce_rcnryM" + n,
				probeEmptied},
			{cash + "qr_code/image_url_png", "https://qr.stripe.com/rcnryCP" + n + ".png", probeEmptied},
			{cash + "qr_code/image_url_svg", "https://qr.stripe.com/rcnryCS" + n + ".svg", probeEmptied},
		},
		"wechat_pay_display_qr_code": {
			{na + "type", "wechat_pay_display_qr_code", probeKept},
			{wechat + "data", "weixin://wxpay/bizpayurl?pr=rcnryWD" + n, probeEmptied},
			{wechat + "image_url_png", "https://qr.stripe.com/rcnryWP" + n + ".png", probeEmptied},
			{wechat + "image_url_svg", "https://qr.stripe.com/rcnryWS" + n + ".svg", probeEmptied},
			{wechat + "image_data_url", "data:image/png;base64,iVBORw0KGgoAAAANSUhEUgRcnryWI" + n, probeEmptied},
		},
	}
}

// M-007.AC-01, M-007.AC-02 (D-22, which extends D-19; risk: a pack
// misses a key, P×I 9): in the args of wc_stripe_deferred_webhook, a
// payment_intent.requires_action event's next_action keeps no value
// that opens or pays the pending payment without the shop's account:
// use_stripe_sdk.stripe_js, alipay_handle_redirect.url,
// cashapp_handle_redirect_or_display_qr_code.mobile_auth_url and its
// qr_code.image_url_png and image_url_svg, and
// wechat_pay_display_qr_code's data, image_url_png, image_url_svg, and
// image_data_url each hold the empty string, in extended_args (each in
// a whole event, over 191 characters) and in args (each alone, under
// 191 characters), and no original is in the output, on stderr, or in
// the --report JSON. The strings beside them, and the QR code's
// expires_at, keep their bytes, and the sweep changes nothing in the
// args, so the values are emptied by a rule and nothing else is. The
// request of wc_stripe_process_payment_intent_metadata holds no
// next_action (R-010), so it is left out.
func TestStripeWebhookArgsEmptyTheNextActionWalletValues(t *testing.T) {
	const hook = "wc_stripe_deferred_webhook"
	const o = "notification/data/object/"
	const cashQR = o + "next_action/cashapp_handle_redirect_or_display_qr_code/qr_code/"
	event := []stripeProbe{
		{"type", "payment_intent.requires_action", probeKept},
		{"notification/id", "evt_kcnryWallet01", probeKept},
		{"notification/type", "payment_intent.requires_action", probeKept},
		{o + "id", "pi_kcnryWallet01", probeKept},
		{o + "object", "payment_intent", probeKept},
		{o + "status", "requires_action", probeKept},
	}
	type row struct {
		probes []stripeProbe
		whole  bool // a whole event in extended_args, else one value alone in args
		expiry bool // the Cash App QR code's expires_at is in the args
	}
	// Per action: the whole event, over 191 characters (extended_args),
	// then each emptied value alone, under 191 (args).
	var rows []row
	for i, typ := range []string{"use_stripe_sdk", "alipay_handle_redirect",
		"cashapp_handle_redirect_or_display_qr_code", "wechat_pay_display_qr_code"} {
		n := strconv.Itoa(i + 1)
		rows = append(rows, row{append(append([]stripeProbe(nil), event...), stripeNextActionWalletProbes(n)[typ]...),
			true, typ == "cashapp_handle_redirect_or_display_qr_code"})
		for j, p := range stripeNextActionWalletProbes(n)[typ] {
			if p.kind == probeEmptied {
				alone := stripeNextActionWalletProbes(n + "a" + strconv.Itoa(j))[typ][j]
				rows = append(rows, row{[]stripeProbe{alone}, false, false})
			}
		}
	}

	ext := readTestdata(t, extFixture+".sql")
	var actions []extAction
	var sql strings.Builder
	sql.WriteString("SET NAMES utf8mb4;\n" + createTableOf(t, ext, "wp_actionscheduler_actions") +
		"INSERT INTO `wp_actionscheduler_actions` VALUES ")
	for i, r := range rows {
		probes := r.probes
		if r.expiry {
			probes = append(append([]stripeProbe(nil), probes...), stripeProbe{cashQR + "expires_at", "@expiry@", probeKept})
		}
		args := probesJSON(t, probes)
		if r.expiry {
			args = strings.Replace(args, `"expires_at":"@expiry@"`, stripeQRExpiry, 1)
			if !strings.Contains(args, stripeQRExpiry) {
				t.Fatalf("row %d: no %s in the args %s", i+1, stripeQRExpiry, args)
			}
		}
		a := extAction{i + 1, hook, args}
		if r.whole != (len(a.args) > 191) {
			t.Fatalf("row %d: args of %d characters, want each whole event over 191 and each value alone under",
				i+1, len(a.args))
		}
		if i > 0 {
			sql.WriteString(",")
		}
		sql.WriteString(a.row())
		actions = append(actions, a)
	}
	sql.WriteString(";\n")

	r, raw := wooRun(t, []byte(sql.String()), testutil.Realistic, testutil.FileInput, "stripe next action wallets")
	mustExit(t, r, 0)
	assertNoCanary(t, "stdout", r.stdout, ruledCanary)
	assertNoCanary(t, "stderr", r.stderr, ruledCanary)
	assertNoCanary(t, "the JSON report", raw, ruledCanary)
	for i, a := range actions {
		args := extArgs(t, r.stdout, strconv.Itoa(a.id))
		got := jsonStrings(t, args)
		for _, p := range rows[i].probes {
			if _, ok := got[p.path]; !ok {
				t.Errorf("action %d: no string at %s", a.id, p.path)
				continue
			}
			if why := probeError(got[p.path], p); why != "" {
				t.Errorf("action %d, %s: %q %s", a.id, p.path, got[p.path], why)
			}
		}
		if rows[i].expiry && !strings.Contains(args, stripeQRExpiry) {
			t.Errorf("action %d: the args %q do not keep %s", a.id, args, stripeQRExpiry)
		}
	}
	for _, c := range decodeReport(t, raw).SweptColumns {
		if c.Table == "wp_actionscheduler_actions" && (c.ValuesChanged != jsonCounts{}) {
			t.Errorf("the sweep changed %+v in column %s: a string has no rule", c.ValuesChanged, c.Column)
		}
	}
}
