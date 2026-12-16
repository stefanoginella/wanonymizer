package main

import (
	"strings"
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/testutil"
)

// ruleAnyValue marks a path that a rule may rewrite with a value that no
// AC pins, emptied or not: a gateway's public key or account ID beside
// its secrets.
const ruleAnyValue = "any value"

// wpEscapedLabel is the label of field 5 of the fixture's WPForms entry
// as its JSON holds it, its é written as a \u escape of six bytes.
const wpEscapedLabel = `"name":"Caf` + `\` + `u00e9 message"`

// ruledAt returns a map of paths, each with the rule's effect.
func ruledAt(effect string, paths ...string) map[string]string {
	m := map[string]string{}
	for _, p := range paths {
		m[p] = effect
	}
	return m
}

// joinRuled returns the union of maps of ruledAt.
func joinRuled(ms ...map[string]string) map[string]string {
	out := map[string]string{}
	for _, m := range ms {
		for k, v := range m {
			out[k] = v
		}
	}
	return out
}

// formStructured is one serialized or JSON value of the forms fixture
// that a rule rewrites inside, and the paths that its rules change.
type formStructured struct {
	what    string
	in, out string
	json    bool
	ruled   map[string]string
}

// formStructuredValues returns the values of the fixture that a rule
// rewrites inside, from its input in and a run's output out.
func formStructuredValues(t *testing.T, in, out []byte) []formStructured {
	t.Helper()
	var vs []formStructured
	add := func(what, before, after string, json bool, ruled map[string]string) {
		vs = append(vs, formStructured{what, before, after, json, ruled})
	}
	gfIn, gf := gfMeta(t, in, "wp_gf_entry_meta")["1"], gfMeta(t, out, "wp_gf_entry_meta")["1"]
	fileRow := func(m map[string]string) string {
		for k, v := range m {
			if len(k) == 128 {
				return v
			}
		}
		t.Fatal("the Gravity Forms entry 1 has no file row under a 128-hex key")
		return ""
	}
	add("gf list field 7", gfIn["7"], gf["7"], false, ruledAt(ruleReplaced, "0/Child", "0/Note"))
	add("gf file row", fileRow(gfIn), fileRow(gf), false, ruledAt(ruleReplaced, "path", "url", "file_name"))
	add("gf submission_data", gfIn["submission_data"], gf["submission_data"], false, joinRuled(
		ruledAt(ruleReplaced, "email", "address", "address2", "city", "zip"),
		ruledAt(ruleEmptied, "card_number", "card_expiration_date/0", "card_expiration_date/1", "card_security_code",
			"card_name")))
	const pa, ship = "payer/address/", "purchase_units/0/shipping/"
	add("gf order_data", gfIn["order_data"], gf["order_data"], false, joinRuled(
		ruledAt(ruleReplaced, "payer/name/given_name", "payer/name/surname", "payer/email_address",
			"payer/phone/phone_number/national_number", pa+"address_line_1", pa+"address_line_2", pa+"admin_area_2",
			pa+"postal_code", ship+"name/full_name", ship+"address/address_line_1", ship+"address/address_line_2",
			ship+"address/admin_area_2", ship+"address/postal_code"),
		ruledAt(ruleEmptied, "payment_source/card/name", "payment_source/card/last_digits", "payment_source/card/expiry")))
	add("gf feed_3_status", gfIn["feed_3_status"], gf["feed_3_status"], false, ruledAt(ruleEmptied, "0/message"))
	add("gf multiple files 14", gfIn["14"], gf["14"], true, ruledAt(ruleReplaced, "0", "1"))
	add("gf draft submission", wooRows(t, in, "wp_gf_draft_submissions")[0][gfDraftSubmission],
		wooRows(t, out, "wp_gf_draft_submissions")[0][gfDraftSubmission], true, joinRuled(
			ruledAt(ruleReplaced, "submitted_values/1.3", "submitted_values/1.6", "submitted_values/3", "submitted_values/4",
				"submitted_values/2.1", "submitted_values/2.3", "submitted_values/5", "submitted_values/11", "partial_entry/ip",
				"partial_entry/1.3", "partial_entry/1.6", "partial_entry/3"),
			ruledAt(ruleEmptied, "submitted_values/12.1", "partial_entry/user_agent")))
	add("gf Bea's draft submission", wooRows(t, in, "wp_gf_draft_submissions")[1][gfDraftSubmission],
		wooRows(t, out, "wp_gf_draft_submissions")[1][gfDraftSubmission], true, joinRuled(
			ruledAt(ruleReplaced, "submitted_values/3", "partial_entry/ip", "partial_entry/3"),
			ruledAt(ruleEmptied, "partial_entry/user_agent")))

	wpFile := func(p string) []string {
		return []string{p + "value", p + "file", p + "file_original", p + "file_user_name"}
	}
	add("wpforms entry 1 fields", wooRowByID(t, in, "wp_wpforms_entries", "1")[wpEntryFieldsJSON],
		wooRowByID(t, out, "wp_wpforms_entries", "1")[wpEntryFieldsJSON], true, joinRuled(
			ruledAt(ruleReplaced, "1/value", "1/first", "1/last", "2/value", "3/value", "4/value", "4/address1", "4/address2",
				"4/city", "4/postal", "5/value", "7/value", "12/value", "13/value", "16/value", "16/first", "16/last",
				"17/value", "18/value"),
			ruledAt(ruleReplaced, wpFile("6/")...), ruledAt(ruleReplaced, wpFile("7/value_raw/0/")...),
			ruledAt(ruleReplaced, wpFile("7/value_raw/1/")...),
			ruledAt(ruleEmptied, "8/value", "11/value", "19/value", "6/protection_hash", "7/value_raw/0/protection_hash",
				"7/value_raw/1/protection_hash")))
	pmIn, pm := wooMeta(t, in, "wp_wpforms_payment_meta")["1"], wooMeta(t, out, "wp_wpforms_payment_meta")["1"]
	add("wpforms payment 1 fields", pmIn["fields"], pm["fields"], true, joinRuled(
		ruledAt(ruleReplaced, "1/value", "1/first", "1/last", "2/value", "3/value", "17/value"),
		ruledAt(ruleEmptied, "8/value")))

	postIn, post := wooMeta(t, in, "wp_postmeta"), wooMeta(t, out, "wp_postmeta")
	add("flamingo 310 _meta", postIn["310"]["_meta"], post["310"]["_meta"], false, joinRuled(
		ruledAt(ruleReplaced, "remote_ip", "post_author", "post_author_email", "site_admin_email", "user_login", "user_email",
			"user_display_name"), ruledAt(ruleEmptied, "user_agent")))
	add("flamingo 320 _props", postIn["320"]["_props"], post["320"]["_props"], false,
		ruledAt(ruleReplaced, "first_name", "last_name", "name"))
	add("cf7 300 _mail", postIn["300"]["_mail"], post["300"]["_mail"], false,
		ruledAt(ruleReplaced, "sender", "recipient", "additional_headers"))
	add("cf7 300 _mail_2", postIn["300"]["_mail_2"], post["300"]["_mail_2"], false,
		ruledAt(ruleReplaced, "sender", "recipient", "additional_headers"))
	add("ninja forms 400 _field_15 (repeater)", postIn["400"]["_field_15"], post["400"]["_field_15"], false,
		ruledAt(ruleReplaced, "15.1_0/value", "15.2_0/value"))
	add("nf3_upgrades 1 cache (double-serialized)", wooRowByID(t, in, "wp_nf3_upgrades", "1")[1],
		wooRowByID(t, out, "wp_nf3_upgrades", "1")[1], false,
		ruledAt(ruleReplaced, "actions/0/to", "actions/0/reply_to", "actions/0/from_name", "actions/0/from_address",
			"actions/0/cc", "actions/0/bcc"))

	const bill = "__checkout_billing_address_details/"
	add("fluentform submission 1 response", wooRowByID(t, in, "wp_fluentform_submissions", "1")[ffResponse],
		wooRowByID(t, out, "wp_fluentform_submissions", "1")[ffResponse], true, joinRuled(
			ruledAt(ruleReplaced, "names/first_name", "names/last_name", "email", "phone", "address_1/address_line_1",
				"address_1/address_line_2", "address_1/city", "address_1/zip", "description", "file-upload/0",
				"repeater_field/0/0", "hidden", "input_text", bill+"line1", bill+"line2", bill+"city", bill+"postal_code",
				"__stripe_phone", "__stripe_name", "__stripe_email"),
			ruledAt(ruleEmptied, "password", "g-recaptcha-response", "h-captcha-response", "cf-turnstile-response",
				"__stripe_payment_method_id")))
	add("fluentform draft 1 response", wooRowByID(t, in, "wp_fluentform_draft_submissions", "1")[ffDraftResponse],
		wooRowByID(t, out, "wp_fluentform_draft_submissions", "1")[ffDraftResponse], true, joinRuled(
			ruledAt(ruleReplaced, "names/first_name", "names/last_name", "email", "phone", "address_1/address_line_1",
				"address_1/city", "description", "hidden", "input_text"),
			ruledAt(ruleEmptied, "password")))
	var repIn, rep string
	for i, row := range wooRows(t, in, "wp_fluentform_entry_details") {
		if row[3] == "repeater_field" {
			repIn, rep = row[5], wooRows(t, out, "wp_fluentform_entry_details")[i][5]
		}
	}
	add("fluentform entry details repeater_field", repIn, rep, false, ruledAt(ruleReplaced, "0"))
	charge := func(p string) map[string]string {
		const bd, cd = "billing_details/", "payment_method_details/card/"
		return joinRuled(
			ruledAt(ruleReplaced, p+bd+"name", p+bd+"email", p+bd+"phone", p+bd+"address/line1", p+bd+"address/line2",
				p+bd+"address/city", p+bd+"address/postal_code", p+"receipt_email"),
			ruledAt(ruleEmptied, p+cd+"last4", p+cd+"fingerprint", p+cd+"exp_month", p+cd+"exp_year"))
	}
	add("fluentform transaction 1 payment_note (stdClass objects)", wooRowByID(t, in, "wp_fluentform_transactions", "1")[ffTxNote],
		wooRowByID(t, out, "wp_fluentform_transactions", "1")[ffTxNote], false, joinRuled(charge(""), charge("charges/data/0/")))
	addr := func(p string) []string {
		return []string{p + "line1", p + "line2", p + "city", p + "postal_code"}
	}
	add("fluentform subscription 1 vendor_response", wooRowByID(t, in, "wp_fluentform_subscriptions", "1")[ffSubResponse],
		wooRowByID(t, out, "wp_fluentform_subscriptions", "1")[ffSubResponse], false, joinRuled(
			ruledAt(ruleReplaced, "customer_email", "customer_name", "customer_phone", "customer_shipping/name",
				"customer_shipping/phone"),
			ruledAt(ruleReplaced, addr("customer_address/")...), ruledAt(ruleReplaced, addr("customer_shipping/address/")...)))
	const ppShip = "subscriber/shipping_address/"
	add("fluentform subscription 2 vendor_response (PayPal)", wooRowByID(t, in, "wp_fluentform_subscriptions", "2")[ffSubResponse],
		wooRowByID(t, out, "wp_fluentform_subscriptions", "2")[ffSubResponse], false, ruledAt(ruleReplaced,
			"subscriber/email_address", "subscriber/name/given_name", "subscriber/name/surname", ppShip+"name/full_name",
			ppShip+"address/address_line_1", ppShip+"address/address_line_2", ppShip+"address/admin_area_2",
			ppShip+"address/postal_code"))
	fmIn, fm := wooMeta(t, in, "wp_fluentform_form_meta")["1"], wooMeta(t, out, "wp_fluentform_form_meta")["1"]
	add("fluentform _payment_settings", fmIn["_payment_settings"], fm["_payment_settings"], true,
		joinRuled(ruledAt(ruleEmptied, "stripe_custom_config/secret_key"),
			ruledAt(ruleAnyValue, "stripe_custom_config/publishable_key")))
	add("fluentform slack", fmIn["slack"], fm["slack"], true, ruledAt(ruleEmptied, "webhook"))
	add("fluentform formSettings", fmIn["formSettings"], fm["formSettings"], true,
		ruledAt(ruleReplaced, "confirmation/messageToShow"))
	add("fluentform fluentform_webhook_feed", fmIn["fluentform_webhook_feed"], fm["fluentform_webhook_feed"], true,
		ruledAt(ruleEmptied, "request_url", "request_headers/0/key", "request_headers/0/value"))
	add("fluentform zapier_feed", fmIn["zapier_feed"], fm["zapier_feed"], true, ruledAt(ruleEmptied, "url"))

	optIn, opt := wooOptions(t, in), wooOptions(t, out)
	for name, ruled := range map[string]map[string]string{
		"gravityformsaddon_gravityformsrecaptcha_settings": ruledAt(ruleEmptied, "secret_key_v2", "secret_key_v3"),
		"gravityformsaddon_gravityformswebapi_settings":    ruledAt(ruleEmptied, "private_key"),
		"gravityformsaddon_gravityformsstripe_settings": joinRuled(ruledAt(ruleEmptied, "live_secret_key", "test_secret_key",
			"live_signing_secret", "test_signing_secret", "live_auth_token/refresh_token", "test_auth_token/refresh_token"),
			ruledAt(ruleAnyValue, "live_publishable_key", "test_publishable_key", "live_auth_token/stripe_user_id",
				"test_auth_token/stripe_user_id")),
		"gravityformsaddon_gravityformsmailchimp_settings": ruledAt(ruleEmptied, "access_token", "apiKey"),
		"gf_mailchimp_settings":                            ruledAt(ruleEmptied, "apiKey"),
		"wpforms_license":                                  ruledAt(ruleEmptied, "key"),
		"wpforms_settings": joinRuled(ruledAt(ruleEmptied, "recaptcha-secret-key", "hcaptcha-secret-key",
			"turnstile-secret-key", "stripe-live-secret-key", "stripe-test-secret-key", "stripe-webhooks-secret-live", "stripe-webhooks-secret-test",
			"square-webhooks-secret-live", "square-webhooks-secret-sandbox", "geolocation-google-places-api-key", "geolocation-mapbox-search-access-token"),
			ruledAt(ruleReplaced, "email-summaries-recipients", "email-summaries-from-email"),
			ruledAt(ruleAnyValue, "stripe-live-publishable-key")),
		"wpforms_stripe_connections": ruledAt(ruleEmptied, "live/access_token", "live/refresh_token"),
		"wpforms_square_connections": ruledAt(ruleEmptied, "production/access_token", "production/refresh_token"),
		"wpforms_paypal_commerce_connections": ruledAt(ruleEmptied, "live/access_token", "live/client_token",
			"live/sdk_client_token", "live/secret", "live/refresh_token"),
		"wpforms_providers": joinRuled(ruledAt(ruleEmptied, "drip/kcnrydrip01/api_token", "mailchimpv3/kcnrymc01/api_key",
			"constant-contact-v3/kcnrycc01/access_token", "constant-contact-v3/kcnrycc01/refresh_token"),
			ruledAt(ruleReplaced, "constant-contact-v3/kcnrycc01/email")),
		"wpforms_lite_connect":         ruledAt(ruleEmptied, "site/key", "site/nonce", "access_token"),
		"wpforms_lite_connect_staging": ruledAt(ruleEmptied, "site/key", "site/nonce", "access_token"),
		"wpcf7": joinRuled(ruledAt(ruleEmptied, "recaptcha/kcnry-recaptcha-site", "turnstile/kcnry-turnstile-site",
			"sendinblue/api_key", "stripe/api_keys/secret", "constant_contact/client_id", "constant_contact/client_secret",
			"constant_contact/access_token", "constant_contact/refresh_token"), ruledAt(ruleAnyValue, "stripe/api_keys/publishable")),
		"_fluentform_reCaptcha_details":    ruledAt(ruleEmptied, "secretKey"),
		"_fluentform_hCaptcha_details":     ruledAt(ruleEmptied, "secretKey"),
		"_fluentform_turnstile_details":    ruledAt(ruleEmptied, "secretKey"),
		"_fluentform_mailchimp_details":    ruledAt(ruleEmptied, "apiKey"),
		"_fluentform_global_form_settings": ruledAt(ruleEmptied, "misc/geo_provider_token"),
		"fluentform_payment_settings_stripe": joinRuled(ruledAt(ruleEmptied, "live_secret_key", "test_secret_key"),
			ruledAt(ruleAnyValue, "live_publishable_key", "test_publishable_key")),
		"fluentform_payment_settings_paypal":         joinRuled(ruledAt(ruleEmptied, "client_secret"), ruledAt(ruleReplaced, "paypal_email")),
		"_fluentform_activecampaign_settings":        ruledAt(ruleEmptied, "apiKey"),
		"_fluentform_cleantalk_details":              ruledAt(ruleEmptied, "accessKey"),
		"_fluentform_email_report_summary":           ruledAt(ruleReplaced, "custom_recipients"),
		"_fluentform_telegram_settings":              ruledAt(ruleEmptied, "bot_token"),
		"fluentform_payment_settings_mollie":         ruledAt(ruleEmptied, "live_api_key", "test_api_key"),
		"_ff_fluentform_pro_license_status_checking": ruledAt(ruleReplaced, "customer_name", "customer_email"),
		"ninja_forms_settings": ruledAt(ruleEmptied, "recaptcha_secret_key", "recaptcha_secret_key_3", "hcaptcha_secret_key",
			"turnstile_secret_key", "ninja-forms-mail-chimp_license"),
		"nf_paypal_connect": ruledAt(ruleEmptied, "credential"),
	} {
		add("option "+name, optIn[name], opt[name], false, ruled)
	}
	return vs
}

// M-008.AC-05 (risk: a rewritten value breaks the dump, P×I 6): run from
// a FILE in each style, every serialized and JSON value that a rule
// rewrites inside (the Gravity Forms list field, file row, add-on keys,
// feed status, JSON list of files, and both drafts; the WPForms entry
// JSON and the payment's copy of it; Flamingo's _meta and the contact's
// _props; CF7's _mail and _mail_2; the Ninja Forms repeater and the 2.9
// upgrade's double-serialized cache; the Fluent Forms response, draft,
// repeater detail, payment_note, both vendor_responses, and form meta;
// every secret option of the five plugins) unserializes or decodes whole,
// each s: length its new byte count, to its input's structure: the same
// kinds, keys, order, and class names (the payment_note is a stdClass
// object, its billing, card, and charges blocks too), and the same
// strings and scalars but at the paths that a rule rewrites, which hold
// the rule's value (emptied, or a replacement that is not empty). Edges: the multibyte name of the Ninja
// Forms repeater (Rcnry-Zoë) gives way to a name whose s: length is its
// own byte count; the \u escape of a WPForms field label and the \/ of a
// kept URL in the Gravity Forms draft keep their bytes; SQL escapes (a
// newline, quotes) inside serialized and JSON values read back.
func TestFormsRewrittenSerializedAndJSONValuesKeepTheirStructure(t *testing.T) {
	in := readTestdata(t, formsFixture+".sql")
	if !strings.Contains(wooRowByID(t, in, "wp_wpforms_entries", "1")[wpEntryFieldsJSON], wpEscapedLabel) ||
		!strings.Contains(wooRows(t, in, "wp_gf_draft_submissions")[0][gfDraftSubmission], `"source_url":"https:\/\/kcnry-forms.test\/contact\/"`) ||
		!strings.Contains(wooMeta(t, in, "wp_postmeta")["400"]["_field_15"], "Zoë") {
		t.Fatal("the fixture holds no \\u escape, no \\/ in a kept URL, or no multibyte name in the Ninja Forms repeater")
	}
	for _, style := range wooStyles {
		t.Run(style, func(t *testing.T) {
			r, _ := wooRun(t, in, style, testutil.FileInput, "forms structure "+style)
			mustExit(t, r, 0)
			out := r.stdout
			for _, v := range formStructuredValues(t, in, out) {
				if v.json {
					for _, d := range compareJSON(v.in, v.out, pathsIn(pathsOf(v.ruled)...)) {
						t.Errorf("%s: %s", v.what, d)
					}
					checkRuled(t, v.what, jsonStrings(t, v.in), jsonStrings(t, v.out), v.ruled)
					continue
				}
				changed := func(p string) bool { _, ok := v.ruled[plainPath(p)]; return ok }
				for _, d := range comparePHP(mustPHP(t, v.what+" of the input", v.in), mustPHP(t, v.what+" of the output", v.out), "", changed) {
					t.Errorf("%s: %s", v.what, d)
				}
				checkRuled(t, v.what, plainLeaves(t, v.what+" of the input", v.in), plainLeaves(t, v.what+" of the output", v.out), v.ruled)
			}
			if !strings.Contains(wooRowByID(t, out, "wp_wpforms_entries", "1")[wpEntryFieldsJSON], wpEscapedLabel) {
				t.Errorf("wpforms entry 1 fields: the label \"Caf\\u00e9 message\" lost its \\u escape")
			}
			if !strings.Contains(wooRows(t, out, "wp_gf_draft_submissions")[0][gfDraftSubmission], `"source_url":"https:\/\/kcnry-forms.test\/contact\/"`) {
				t.Errorf("gf draft submission: the kept source_url lost its \\/ escapes")
			}
			name := plainLeaves(t, "_field_15", wooMeta(t, out, "wp_postmeta")["400"]["_field_15"])["15.1_0/value"]
			if name == "" || strings.Contains(name, "Zoë") {
				t.Errorf("ninja forms 400 _field_15: the repeater's name is %q, want a name in place of Rcnry-Zoë", name)
			}
			testutil.CheckSerializedValues(t, out)
		})
	}
}
