package main

import (
	"fmt"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/testutil"
)

// settingCheck returns why the new value of a notification setting is
// not what its rule gives, "" when it is.
type settingCheck func(got string) string

// emailIn wants got to be prefix, an email replacement, and suffix: a
// literal address replaced, the merge tags and text around it kept.
func emailIn(prefix, suffix string) settingCheck {
	return func(got string) string {
		mid, ok := strings.CutPrefix(got, prefix)
		if ok {
			mid, ok = strings.CutSuffix(mid, suffix)
		}
		if !ok || !testutil.ReRealisticEmail.MatchString(mid) {
			return fmt.Sprintf("want %q, an email replacement, and %q", prefix, suffix)
		}
		return ""
	}
}

// emailsBy wants each group of re in got to be an email replacement.
func emailsBy(re *regexp.Regexp) settingCheck {
	return func(got string) string {
		m := re.FindStringSubmatch(got)
		if m == nil {
			return "want the form " + re.String()
		}
		for _, e := range m[1:] {
			if !testutil.ReRealisticEmail.MatchString(e) {
				return fmt.Sprintf("%q is not an email replacement", e)
			}
		}
		return ""
	}
}

// aName wants got to be a full name in place of orig.
func aName(orig string) settingCheck {
	return func(got string) string {
		if got == "" || got == orig || strings.Contains(strings.ToLower(got), ruledCanary) ||
			!testutil.DisplayNameOf(testutil.LocaleEN, got, testutil.CharsetUTF8) {
			return fmt.Sprintf("want a name in place of %q", orig)
		}
		return ""
	}
}

// checkSetting checks a serialized (json false) or JSON setting of a
// form definition: the output has the input's structure and bytes but
// at the paths of checks, and each of those holds what its check wants.
func checkSetting(t *testing.T, what, in, out string, json bool, checks map[string]settingCheck) {
	t.Helper()
	paths := pathsIn(sortedKeys(checks)...)
	var leaves map[string]string
	if json {
		for _, d := range compareJSON(in, out, paths) {
			t.Errorf("%s: %s", what, d)
		}
		leaves = jsonStrings(t, out)
	} else {
		for _, d := range comparePHP(mustPHP(t, what+" of the input", in), mustPHP(t, what+" of the output", out), "",
			func(p string) bool { return paths(plainPath(p)) }) {
			t.Errorf("%s: %s", what, d)
		}
		leaves = plainLeaves(t, what+" of the output", out)
	}
	for _, p := range sortedKeys(checks) {
		if why := checks[p](leaves[p]); why != "" {
			t.Errorf("%s: %s is %q: %s", what, p, leaves[p], why)
		}
	}
}

// M-008.AC-03 (Scope; risk: a pack misses a key, P×I 9): run from a
// FILE, the notification, confirmation, routing, and approval settings of
// every plugin keep every byte but their literal addresses, which hold
// an email replacement, and their sender names, which hold a name: every
// address setting holds a literal address in one notification (Gravity
// Forms to, toEmail, from, replyTo, cc, bcc, and routing; WPForms email,
// carboncopy, sender_address, and replyto, in a form and in a form
// template; CF7 recipient, sender, and Cc, Bcc, and Reply-To headers of
// _mail and _mail_2; Fluent Forms sendTo, routing, fromEmail, replyTo,
// cc, bcc, and a confirmation message; Ninja Forms to, reply_to,
// from_address, cc, and bcc), and each merge tag ({admin_email},
// {Email:3}, {Name (First):1.3}, [_site_admin_email], [your-email],
// {wp.admin_email}, {inputs.email}, {field:email_1}, {wp:admin_email},
// {field_id="2"}) and field ID keeps its bytes, alone or inside a comma
// list with a literal address. Ninja Forms' doubled key and meta_key
// pairs hold the same new value; the CF7 form's post_content copy holds
// the same addresses as its _mail and _mail_2; the Ninja Forms chunk and
// the 2.9 upgrade's double-serialized copy follow the same rules. Every
// definition (Gravity Forms display_meta of both sites, Fluent Forms
// form_fields, the Ninja Forms field, form, and action tables, the CF7
// form tags and settings) keeps its bytes.
func TestFormsKeepDefinitionsAndMergeTagsAndReplaceLiteralAddresses(t *testing.T) {
	in := readTestdata(t, formsFixture+".sql")
	r, _ := wooRun(t, in, testutil.Realistic, testutil.FileInput, "forms definitions")
	mustExit(t, r, 0)
	out := r.stdout
	email := emailIn("", "")

	gfIn, gf := wooRowByID(t, in, "wp_gf_form_meta", "1"), wooRowByID(t, out, "wp_gf_form_meta", "1")
	const gfn, gfc = "5a1b2c3d4e5f6/", "5a1b2c3d4e5f7/"
	checkSetting(t, "gf_form_meta 1 notifications", gfIn[4], gf[4], true, map[string]settingCheck{
		gfn + "to": emailIn("", ", {admin_email}"), gfn + "toEmail": emailIn("", ", {admin_email}"),
		gfn + "fromName": aName("Rcnry Forms Desk"), gfn + "from": email, gfn + "replyTo": email,
		gfn + "cc": email, gfn + "bcc": email, gfn + "routing/0/email": email,
	})
	if a, b := jsonStrings(t, gf[4])[gfn+"to"], jsonStrings(t, gf[4])[gfn+"toEmail"]; a != b {
		t.Errorf("gf_form_meta 1 notifications: to %q and its copy toEmail %q differ, want one new list", a, b)
	}
	checkSetting(t, "gf_form_meta 1 confirmations", gfIn[3], gf[3], true, map[string]settingCheck{
		gfc + "message": emailIn("Thanks {Name (First):1.3}! Questions? Write to ", "."),
	})

	const wpn, wpn2 = "settings/notifications/1/", "settings/notifications/2/"
	checkSetting(t, "wpforms form post 100", wooRowByID(t, in, "wp_posts", "100")[postContent],
		wooRowByID(t, out, "wp_posts", "100")[postContent], true, map[string]settingCheck{
			wpn + "email": emailIn("", ", {admin_email}"), wpn + "sender_name": aName("Rcnry Wp Sender"),
			wpn + "sender_address": email, wpn + "carboncopy": email, wpn2 + "replyto": email,
		})
	checkSetting(t, "wpforms form template post 110", wooRowByID(t, in, "wp_posts", "110")[postContent],
		wooRowByID(t, out, "wp_posts", "110")[postContent], true, map[string]settingCheck{
			wpn + "email": emailIn("", ", {admin_email}"), wpn + "sender_name": aName("Rcnry Template Sender"),
			wpn + "sender_address": email, wpn + "carboncopy": email, wpn + "replyto": email,
		})

	pmIn, pm := wooMeta(t, in, "wp_postmeta")["300"], wooMeta(t, out, "wp_postmeta")["300"]
	checkSetting(t, "cf7 _mail", pmIn["_mail"], pm["_mail"], false, map[string]settingCheck{
		"sender": emailIn("[_site_title] <", ">"), "recipient": emailIn("", ", [_site_admin_email]"),
		"additional_headers": emailsBy(regexp.MustCompile(`^Reply-To: \[your-email\]\nCc: (\S+)\nBcc: (\S+)$`)),
	})
	checkSetting(t, "cf7 _mail_2", pmIn["_mail_2"], pm["_mail_2"], false, map[string]settingCheck{
		"sender": emailIn("[_site_title] <", ">"), "recipient": emailIn("[your-email], ", ""),
		"additional_headers": emailIn("Reply-To: ", ""),
	})
	mailIn, mail := plainLeaves(t, "_mail", pmIn["_mail"]), plainLeaves(t, "_mail", pm["_mail"])
	mail2In, mail2 := plainLeaves(t, "_mail_2", pmIn["_mail_2"]), plainLeaves(t, "_mail_2", pm["_mail_2"])
	reHeaders := regexp.MustCompile(`Cc: (\S+)\nBcc: (\S+)$`)
	hIn, h := reHeaders.FindStringSubmatch(mailIn["additional_headers"]), reHeaders.FindStringSubmatch(mail["additional_headers"])
	if hIn != nil && h != nil {
		copyIn := wooRowByID(t, in, "wp_posts", "300")[postContent]
		want := strings.NewReplacer(mailIn["sender"], mail["sender"], mailIn["recipient"], mail["recipient"],
			hIn[1], h[1], hIn[2], h[2], mail2In["sender"], mail2["sender"], mail2In["recipient"], mail2["recipient"],
			mail2In["additional_headers"], mail2["additional_headers"]).Replace(copyIn)
		if got := wooRowByID(t, out, "wp_posts", "300")[postContent]; got != want {
			t.Errorf("cf7 form 300 post_content: %q, want its input with the addresses that _mail and _mail_2 hold now: %q", got, want)
		}
	}
	for _, key := range []string{"_form", "_additional_settings", "_messages", "_locale"} {
		if pm[key] != pmIn[key] {
			t.Errorf("cf7 form 300 %s: %q became %q, want it kept", key, pmIn[key], pm[key])
		}
	}

	ffIn, ff := wooMeta(t, in, "wp_fluentform_form_meta")["1"], wooMeta(t, out, "wp_fluentform_form_meta")["1"]
	checkSetting(t, "fluentform notifications", ffIn["notifications"], ff["notifications"], true, map[string]settingCheck{
		"sendTo/email": emailIn("", ", {wp.admin_email}"), "sendTo/routing/0/email": email,
		"fromName": aName("Rcnry Ff Sender"), "fromEmail": email, "replyTo": email,
		"cc": emailIn("", ", {inputs.email}"), "bcc": email,
	})
	checkSetting(t, "fluentform formSettings", ffIn["formSettings"], ff["formSettings"], true, map[string]settingCheck{
		"confirmation/messageToShow": emailIn("Thanks! Questions? Write to ", "."),
	})
	checkSetting(t, "fluentform admin_approval_settings", ffIn["admin_approval_settings"], ff["admin_approval_settings"], true,
		map[string]settingCheck{"notification_emails": emailIn("", ", {wp.admin_email}")})

	nfChecks := map[string]settingCheck{
		"to": emailIn("", ",{wp:admin_email}"), "reply_to": email, "from_name": aName("Rcnry Nf Sender"),
		"from_address": email, "cc": email, "bcc": emailIn("", ",{field:email_1}"),
	}
	amIn, am := wooRows(t, in, "wp_nf3_action_meta"), wooRows(t, out, "wp_nf3_action_meta")
	if len(am) != len(amIn) {
		t.Fatalf("wp_nf3_action_meta: %d rows became %d", len(amIn), len(am))
	}
	for i, row := range am {
		key := amIn[i][2]
		if row[3] != row[5] {
			t.Errorf("nf3_action_meta %s: value %q and meta_value %q differ, want the one new value in both pairs", key, row[3], row[5])
		}
		if c, ok := nfChecks[key]; ok {
			if why := c(row[3]); why != "" {
				t.Errorf("nf3_action_meta %s: %q: %s", key, row[3], why)
			}
		} else if row[3] != amIn[i][3] || row[5] != amIn[i][5] {
			t.Errorf("nf3_action_meta %s: %q became %q, want it kept", key, amIn[i][3], row[3])
		}
	}
	checkSetting(t, "nf3_chunks 1", wooRowByID(t, in, "wp_nf3_chunks", "1")[2], wooRowByID(t, out, "wp_nf3_chunks", "1")[2], true,
		map[string]settingCheck{"actions/0/to": emailIn("", ",{wp:admin_email}"), "actions/0/reply_to": email,
			"actions/0/from_name": aName("Rcnry Nf Sender"), "actions/0/from_address": email, "actions/0/cc": email,
			"actions/0/bcc": emailIn("", ",{field:email_1}")})
	checkSetting(t, "nf3_upgrades 1 cache", wooRowByID(t, in, "wp_nf3_upgrades", "1")[1],
		wooRowByID(t, out, "wp_nf3_upgrades", "1")[1], false, map[string]settingCheck{
			"actions/0/to": email, "actions/0/reply_to": email, "actions/0/from_name": aName("Rcnry Nf Sender"),
			"actions/0/from_address": email, "actions/0/cc": email, "actions/0/bcc": emailIn("", ",{field:email_1}")})

	for _, c := range []struct{ table, id string }{{"wp_gf_form_meta", "1"}, {"wp_2_gf_form_meta", "1"}} {
		if a, b := wooRowByID(t, in, c.table, c.id)[1], wooRowByID(t, out, c.table, c.id)[1]; a != b {
			t.Errorf("%s %s display_meta: %q became %q, want it kept", c.table, c.id, a, b)
		}
	}
	if a, b := wooRowByID(t, in, "wp_fluentform_forms", "1")[4], wooRowByID(t, out, "wp_fluentform_forms", "1")[4]; a != b {
		t.Errorf("fluentform_forms 1 form_fields: %q became %q, want it kept", a, b)
	}
	for _, table := range []string{"wp_nf3_fields", "wp_nf3_field_meta", "wp_nf3_forms", "wp_nf3_form_meta", "wp_nf3_actions",
		"wp_gf_form", "wp_2_gf_form"} {
		assertSameBytes(t, table, insertOf(t, in, table), insertOf(t, out, table))
	}
}

// M-008.AC-03 (D-08, M-007 D-01; Scope): run from a FILE, entry, form,
// user, and post IDs, statuses, dates, and the gateway customer, intent,
// charge, order, transaction, subscription, and plan IDs keep their
// bytes: the rows of the entries, entry meta (but the key of a file row,
// D-23), notes, drafts, entry fields, protected files and their
// restrictions, payments, submissions, details, transactions,
// subscriptions, order items, analytics, and posts but their personal
// columns, the payment and callback tables of Gravity Forms, the gateway
// keys of Gravity Forms, WPForms, Fluent Forms, and Ninja Forms meta, and
// the gateway IDs inside the PayPal order_data, the Fluent Forms
// response, payment_note (its charges copy too), and the Stripe and
// PayPal vendor_response. The Fluent Forms Stripe payment method ID is
// no such ID: D-08 empties it.
func TestFormsKeepIDsStatusesDatesAndGatewayIDs(t *testing.T) {
	in := readTestdata(t, formsFixture+".sql")
	r, _ := wooRun(t, in, testutil.Realistic, testutil.FileInput, "forms kept")
	mustExit(t, r, 0)
	out := r.stdout
	not := func(cols ...int) func([]cell, int) bool {
		return func(_ []cell, col int) bool { return !slices.Contains(cols, col) }
	}
	assertKeptColumns(t, in, out, "wp_gf_entry", not(gfEntryIP, gfEntrySourceURL, gfEntryUserAgent))
	assertKeptColumns(t, in, out, "wp_2_gf_entry", not(gfEntryIP, gfEntryUserAgent))
	// The key of the file row is the SHA-512 of the file's new URL (D-23),
	// which the AC-02 files test checks.
	assertKeptColumns(t, in, out, "wp_gf_entry_meta", func(row []cell, col int) bool {
		return col != 4 && (col != 3 || len(row[3].val) != 128)
	})
	assertKeptColumns(t, in, out, "wp_2_gf_entry_meta", not(4))
	assertKeptColumns(t, in, out, "wp_gf_entry_notes", not(2, 5))
	assertKeptColumns(t, in, out, "wp_gf_draft_submissions", not(gfDraftUUID, gfDraftEmail, gfDraftIP, gfDraftSubmission))
	assertKeptColumns(t, in, out, "wp_wpforms_protected_files", not(wpProtectedHash, wpProtectedFile))
	assertKeptColumns(t, in, out, "wp_wpforms_file_restrictions", not(wpRestrictionPassword))
	assertKeptColumns(t, in, out, "wp_wpforms_entries", not(wpEntryFieldsJSON, wpEntryIP, wpEntryUA, wpEntryUUID))
	assertKeptColumns(t, in, out, "wp_wpforms_entry_fields", not(4))
	assertKeptColumns(t, in, out, "wp_wpforms_entry_meta", func(row []cell, col int) bool { return col != 6 || row[0].val != "1" })
	assertKeptColumns(t, in, out, "wp_wpforms_payments", not(wpPaymentTitle))
	assertKeptColumns(t, in, out, "wp_fluentform_submissions", not(ffResponse, ffSourceURL, ffIP))
	assertKeptColumns(t, in, out, "wp_fluentform_entry_details", not(5))
	assertKeptColumns(t, in, out, "wp_fluentform_draft_submissions", not(2, ffDraftResponse, ffDraftIP))
	assertKeptColumns(t, in, out, "wp_fluentform_transactions", not(1, ffTxPayerName, ffTxPayerEmail, 4, 5, ffTxCardLast4, ffTxNote))
	assertKeptColumns(t, in, out, "wp_fluentform_subscriptions", not(ffSubResponse))
	assertKeptColumns(t, in, out, "wp_fluentform_form_analytics", not(8))
	assertKeptColumns(t, in, out, "wp_fluentform_submission_meta", func(row []cell, col int) bool {
		return col != 7 && (col != 4 || row[3].val == "stripe_session_id" || row[3].val == "__created_user_id")
	})
	assertKeptColumns(t, in, out, "wp_posts", not(postContent, postTitle, postName))
	assertKeptColumns(t, in, out, "wp_wc_orders", not(orderBillingEmail, orderIP, orderUserAgent))
	for _, table := range []string{"wp_gf_addon_payment_transaction", "wp_gf_addon_payment_callback", "wp_fluentform_order_items"} {
		assertSameBytes(t, table, insertOf(t, in, table), insertOf(t, out, table))
	}
	kept := map[string][2]string{}
	add := func(where string, before, after map[string]string, keys ...string) {
		for _, k := range keys {
			kept[where+" "+k] = [2]string{before[k], after[k]}
		}
	}
	gfIn, gf := gfMeta(t, in, "wp_gf_entry_meta")["1"], gfMeta(t, out, "wp_gf_entry_meta")["1"]
	add("gf_entry_meta 1", gfIn, gf, "processed_feeds", "payment_gateway", "stripe_customer_id", "payment_element_intent_id")
	add("gf order_data", plainLeaves(t, "order_data", gfIn["order_data"]), plainLeaves(t, "order_data", gf["order_data"]),
		"id", "status", "payer/payer_id", "payer/address/country_code", "payment_source/card/brand",
		"purchase_units/0/reference_id", "purchase_units/0/shipping/address/country_code")
	pmIn, pm := wooMeta(t, in, "wp_wpforms_payment_meta"), wooMeta(t, out, "wp_wpforms_payment_meta")
	add("wpforms_payment_meta 1", pmIn["1"], pm["1"], "credit_card_method", "method_type", "user_id", "coupon_id", "log")
	add("wpforms_payment_meta 2", pmIn["2"], pm["2"], "country_code", "paypal_order_id")
	ffIn := jsonStrings(t, wooRowByID(t, in, "wp_fluentform_submissions", "1")[ffResponse])
	ff := jsonStrings(t, wooRowByID(t, out, "wp_fluentform_submissions", "1")[ffResponse])
	add("fluentform response", ffIn, ff, "__fluent_form_embded_post_id", "_wp_http_referer")
	txIn, tx := wooRowByID(t, in, "wp_fluentform_transactions", "1"), wooRowByID(t, out, "wp_fluentform_transactions", "1")
	add("fluentform payment_note", plainLeaves(t, "payment_note", txIn[ffTxNote]), plainLeaves(t, "payment_note", tx[ffTxNote]),
		"id", "payment_method_details/card/brand", "charges/object", "charges/data/0/id")
	subIn, sub := wooRowByID(t, in, "wp_fluentform_subscriptions", "1"), wooRowByID(t, out, "wp_fluentform_subscriptions", "1")
	add("fluentform vendor_response", plainLeaves(t, "vendor_response", subIn[ffSubResponse]),
		plainLeaves(t, "vendor_response", sub[ffSubResponse]), "id", "customer", "status")
	sub2In, sub2 := wooRowByID(t, in, "wp_fluentform_subscriptions", "2"), wooRowByID(t, out, "wp_fluentform_subscriptions", "2")
	add("fluentform subscription 2 vendor_response", plainLeaves(t, "vendor_response", sub2In[ffSubResponse]),
		plainLeaves(t, "vendor_response", sub2[ffSubResponse]), "id", "status", "plan_id", "subscriber/payer_id")
	nfIn, nf := wooMeta(t, in, "wp_postmeta")["400"], wooMeta(t, out, "wp_postmeta")["400"]
	add("ninja forms 400", nfIn, nf, "_form_id", "_seq_num", "paypal_order_id", "paypal_transaction_id", "paypal_status")
	for _, at := range sortedKeys(kept) {
		if v := kept[at]; v[0] == "" || v[0] != v[1] {
			t.Errorf("%s: %q became %q, want it kept", at, v[0], v[1])
		}
	}
}

// M-008.AC-03 (M-005 D-03; Scope): a note that Gravity Forms or an
// add-on wrote keeps its author and text but for the email that the
// sweep replaces in it; a note that staff wrote is filler of its byte
// length, its author a name, on a Gravity Forms entry (note_type user),
// a WPForms entry (entry meta of the type note, beside a log row that
// keeps its text), and a Fluent Forms submission (_notes, its staff name
// in the name column).
func TestFormsPluginNotesKeepTheirTextAndStaffNotesBecomeFiller(t *testing.T) {
	in := readTestdata(t, formsFixture+".sql")
	r, _ := wooRun(t, in, testutil.Realistic, testutil.FileInput, "forms notes")
	mustExit(t, r, 0)
	out := r.stdout
	const user, value = 2, 5
	n1In, n1 := wooRowByID(t, in, "wp_gf_entry_notes", "1"), wooRowByID(t, out, "wp_gf_entry_notes", "1")
	n2In, n2 := wooRowByID(t, in, "wp_gf_entry_notes", "2"), wooRowByID(t, out, "wp_gf_entry_notes", "2")
	n3In, n3 := wooRowByID(t, in, "wp_gf_entry_notes", "3"), wooRowByID(t, out, "wp_gf_entry_notes", "3")
	if !isFillerOf(n1[value], n1In[value]) {
		t.Errorf("gf note 1 by staff: %q, want filler of %d bytes", n1[value], len(n1In[value]))
	}
	if why := aName(n1In[user])(n1[user]); why != "" {
		t.Errorf("gf note 1 by staff: author %q: %s", n1[user], why)
	}
	const prefix = "WordPress successfully passed the notification email to the sending server. Sent to "
	if v, ok := strings.CutPrefix(n2[value], prefix); !ok || !testutil.ReRealisticEmail.MatchString(v) || n2[user] != n2In[user] {
		t.Errorf("gf note 2 by the plugin: author %q, text %q, want %q and %q with its email swept", n2[user], n2[value], n2In[user], prefix)
	}
	if n3[user] != n3In[user] || n3[value] != n3In[value] {
		t.Errorf("gf note 3 by the Stripe add-on: %q %q became %q %q, want them kept", n3In[user], n3In[value], n3[user], n3[value])
	}
	emIn, em := wooRowByID(t, in, "wp_wpforms_entry_meta", "1"), wooRowByID(t, out, "wp_wpforms_entry_meta", "1")
	if !isFillerOf(em[6], emIn[6]) {
		t.Errorf("wpforms entry meta 1 (note): %q, want filler of %d bytes", em[6], len(emIn[6]))
	}
	if a, b := wooRowByID(t, in, "wp_wpforms_entry_meta", "2")[6], wooRowByID(t, out, "wp_wpforms_entry_meta", "2")[6]; a != b {
		t.Errorf("wpforms entry meta 2 (log): %q became %q, want it kept", a, b)
	}
	smIn, sm := wooRowByID(t, in, "wp_fluentform_submission_meta", "1"), wooRowByID(t, out, "wp_fluentform_submission_meta", "1")
	if !isFillerOf(sm[4], smIn[4]) {
		t.Errorf("fluentform _notes: %q, want filler of %d bytes", sm[4], len(smIn[4]))
	}
	if why := aName(smIn[7])(sm[7]); why != "" {
		t.Errorf("fluentform _notes: staff name %q: %s", sm[7], why)
	}
}

// M-008.AC-03 (D-09): the logs and queued tasks that copy a submission
// keep their rows and IDs with their text emptied: wpforms_logs.message,
// wpforms_tasks_meta.data (a base64 payload), ff_scheduled_actions.data
// and note, fluentform_logs.description, the messages of Gravity Forms'
// feed_3_status (its timestamp and status kept), and the Ninja Forms
// _wp_session_kcnry01 option of a halted submission, emptied whole beside
// its kept _wp_session_expires_kcnry01.
func TestFormsLogsAndQueuedTasksKeepTheirRowsWithTheirTextEmpty(t *testing.T) {
	in := readTestdata(t, formsFixture+".sql")
	r, _ := wooRun(t, in, testutil.Realistic, testutil.FileInput, "forms logs")
	mustExit(t, r, 0)
	out := r.stdout
	for _, c := range []struct {
		table string
		text  []int
	}{
		{"wp_wpforms_logs", []int{2}}, {"wp_wpforms_tasks_meta", []int{2}}, {"wp_ff_scheduled_actions", []int{7, 8}},
		{"wp_fluentform_logs", []int{7}},
	} {
		assertKeptColumns(t, in, out, c.table, func(_ []cell, col int) bool { return !slices.Contains(c.text, col) })
		for _, col := range c.text {
			before, after := wooRows(t, in, c.table)[0][col], wooRows(t, out, c.table)[0][col]
			if before == "" || after != "" {
				t.Errorf("%s column %d: %q, want it emptied (D-09)", c.table, col, after)
			}
		}
	}
	status := gfMeta(t, out, "wp_gf_entry_meta")["1"]["feed_3_status"]
	leaves := plainLeaves(t, "feed_3_status", status)
	if v, ok := leaves["0/message"]; !ok || v != "" || leaves["0/status"] != "success" || !strings.Contains(status, "i:1764580000;") {
		t.Errorf("gf feed_3_status: %q, want its row with the message emptied and its timestamp and status kept (D-09)", status)
	}
	opts := wooOptions(t, out)
	if v, ok := opts["_wp_session_kcnry01"]; !ok || !emptiedWhole(v) {
		t.Errorf("option _wp_session_kcnry01: %q (row kept: %v), want the row kept and its value emptied (D-09)", v, ok)
	}
	if v := opts["_wp_session_expires_kcnry01"]; v != "1764600000" {
		t.Errorf("option _wp_session_expires_kcnry01: %q, want it kept", v)
	}
}
