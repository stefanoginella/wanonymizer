package main

import (
	"fmt"
	"strings"
	"testing"
)

// M-008 T-07 security follow-up (risk: a pack misses a column or a key,
// P×I 9): the Fluent Forms pack empties the plain credentials of the Pro
// gateways' global settings, under the keys that the Pro 6.2.4 settings
// classes save (live and test variants), and the webhook URLs of the
// form feeds other than the webhook and Slack feeds: the Zapier feed's
// url and the Discord feed's webhook. A gateway's mode and active flag
// stay, and the PayPal email gets the run's email replacement.
func TestFluentFormsEmptiesTheGatewayCredentialsAndTheFeedWebhooks(t *testing.T) {
	ser := func(s string) string { return fmt.Sprintf("s:%d:\"%s\";", len(s), s) }
	arr := func(kv ...string) string {
		var b strings.Builder
		fmt.Fprintf(&b, "a:%d:{", len(kv)/2)
		for _, s := range kv {
			b.WriteString(ser(s))
		}
		return b.String() + "}"
	}
	esc := strings.NewReplacer(`\`, `\\`, `'`, `\'`, `"`, `\"`).Replace
	// Each canary is built from parts, so that no whole credential sits
	// in the repository.
	canary := func(what string) string { return ruledCanary + "-ff-" + what + "-probe" }
	paypalEmail := ruledCanary + ".ffpaypal@mail.test"

	type secret struct{ where, value string }
	var secrets []secret
	cred := func(where, key string) []string {
		v := canary(where + "-" + strings.ReplaceAll(key, "_", "-"))
		secrets = append(secrets, secret{where + " " + key, v})
		return []string{key, v}
	}
	gateway := func(name string, keys ...string) string {
		kv := []string{"is_active", "yes", "payment_mode", "live"}
		for _, k := range keys {
			kv = append(kv, cred(name, k)...)
		}
		return arr(kv...)
	}
	opts := []struct{ name, value string }{
		{"fluentform_payment_settings_paypal", arr(append(append(append([]string{
			"is_active", "yes", "payment_mode", "live", "paypal_email", paypalEmail},
			cred("paypal", "test_secret_key")...), cred("paypal", "live_secret_key")...),
			"webhook_id", "kcnry-ff-paypal-webhook-id")...)},
		{"fluentform_payment_settings_razorpay", gateway("razorpay", "test_api_secret", "live_api_secret")},
		{"fluentform_payment_settings_mollie", gateway("mollie", "test_api_key", "live_api_key")},
		{"fluentform_payment_settings_paystack", gateway("paystack", "test_api_secret", "live_api_secret")},
		{"fluentform_payment_settings_square", gateway("square", "test_access_key", "live_access_key")},
		{"fluentform_payment_settings_paddle", gateway("paddle", "test_api_key", "live_api_key", "client_token")},
		{"fluentform_payment_settings_authorizenet", gateway("authorizenet", "test_api_key", "test_api_secret",
			"live_api_key", "live_api_secret", "webhook_signature_key")},
	}
	zapier, discord := canary("zapier-url"), canary("discord-webhook")
	secrets = append(secrets, secret{"zapier feed url", zapier}, secret{"discord feed webhook", discord})
	feeds := []struct{ key, value string }{
		{"fluentform_zapier_feed", `{"name":"Kcnry Zap","url":"https://hooks.zapier.test/hooks/catch/` + zapier + `/","enabled":true}`},
		{"discord_feed", `{"name":"Kcnry Discord","webhook":"https://discord.test/api/webhooks/` + discord + `","enabled":true}`},
	}

	var b strings.Builder
	b.WriteString(stopHeader + stopUsersTable + stopUsersRow + optionsTable)
	var rows []string
	for i, o := range opts {
		rows = append(rows, fmt.Sprintf("(%d,'%s','%s','yes')", i+1, o.name, esc(o.value)))
	}
	b.WriteString("INSERT INTO `wp_options` VALUES " + strings.Join(rows, ",") + ";\n")
	b.WriteString("CREATE TABLE `wp_fluentform_form_meta` (\n" +
		"  `id` int unsigned NOT NULL AUTO_INCREMENT,\n" +
		"  `form_id` int unsigned DEFAULT NULL,\n" +
		"  `meta_key` varchar(255) NOT NULL,\n" +
		"  `value` longtext,\n" +
		"  PRIMARY KEY (`id`)\n" +
		") ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;\n")
	rows = rows[:0]
	for i, f := range feeds {
		rows = append(rows, fmt.Sprintf("(%d,1,'%s','%s')", i+1, f.key, esc(f.value)))
	}
	b.WriteString("INSERT INTO `wp_fluentform_form_meta` VALUES " + strings.Join(rows, ",") + ";\n")

	r, _, raw := anonymizeDump(t, b.String())
	for _, s := range append(secrets, secret{"paypal_email", paypalEmail}) {
		for _, out := range []struct {
			what string
			b    []byte
		}{{"the output", r.stdout}, {"stderr", r.stderr}, {"the --report JSON", raw}} {
			if strings.Contains(string(out.b), s.value) {
				t.Errorf("the %s keeps its value %q in %s", s.where, s.value, out.what)
			}
		}
	}
	got := wooOptions(t, r.stdout)
	for _, o := range opts {
		for _, kept := range []string{ser("is_active") + ser("yes"), ser("payment_mode") + ser("live")} {
			if !strings.Contains(got[o.name], kept) {
				t.Errorf("%s loses %s: %s", o.name, kept, got[o.name])
			}
		}
	}
	if paypal := got[opts[0].name]; !strings.Contains(paypal, ser("webhook_id")+ser("kcnry-ff-paypal-webhook-id")) {
		t.Errorf("the PayPal webhook_id, an ID, does not stay: %s", paypal)
	}
	meta := wooMeta(t, r.stdout, "wp_fluentform_form_meta")["1"]
	for _, c := range []struct{ key, want string }{
		{feeds[0].key, `{"name":"Kcnry Zap","url":"","enabled":true}`},
		{feeds[1].key, `{"name":"Kcnry Discord","webhook":"","enabled":true}`},
	} {
		if meta[c.key] != c.want {
			t.Errorf("%s: got %s, want %s", c.key, meta[c.key], c.want)
		}
	}
}
