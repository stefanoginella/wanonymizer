package main

import (
	"strings"
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/testutil"
)

// gfCopyTextsForm is a display_meta whose copies hold an address in each
// text that is no recipient, no sender, and no message: the places that
// gfCopiesJSON leaves without one.
const gfCopyTextsForm = `{"title":"Kcnry kcnry.title@kcnry-mail.it","notifications":{"5a1":{"name":"For rcnry.name@rcnry-mail.it, +1 201-555-0142",` +
	`"routing":[{"fieldId":"3","operator":"is","value":"rcnry.value@rcnry-mail.it","email":""}],` +
	`"conditionalLogic":{"actionType":"show","rules":[{"fieldId":"3","operator":"is","value":"rcnry.rule@rcnry-mail.it"}]}}},` +
	`"confirmations":{"5a2":{"name":"rcnry.cname@rcnry-mail.it","url":"https:\/\/kcnry-forms.test\/?to=rcnry.url@rcnry-mail.it","pageId":7,` +
	`"conditionalLogic":{"rules":[{"fieldId":"3","operator":"is","value":"rcnry.crule@rcnry-mail.it"}]}}},` +
	`"notification":{"subject":"rcnry.osubject@rcnry-mail.it","routing":[{"value":"rcnry.ovalue@rcnry-mail.it"}]},` +
	`"autoResponder":{"subject":"rcnry.asubject@rcnry-mail.it"},` +
	`"confirmation":{"url":"https:\/\/kcnry-forms.test\/?to=rcnry.ourl@rcnry-mail.it","queryString":"to=rcnry.oquery@rcnry-mail.it"}}`

// gfCopyTextsJSON is gfCopyTextsForm with each text as re writes it.
func gfCopyTextsJSON(re *strings.Replacer) string { return re.Replace(gfCopyTextsForm) }

// gfCopyTextsPHP is gfCopyTextsJSON as an old Gravity Forms version
// serialized a form, each string with its byte length.
func gfCopyTextsPHP(re *strings.Replacer) string {
	s := func(k, v string) phpElem { return phpElem{k, phpStr(re.Replace(v))} }
	one := func(k, v string) string { return phpArr([]phpElem{s(k, v)}) }
	rules := func(v string) phpElem {
		return phpElem{"conditionalLogic", phpArr([]phpElem{{"rules", gfPHPList(one("value", v))}})}
	}
	return phpArr([]phpElem{
		s("title", "Kcnry kcnry.title@kcnry-mail.it"),
		{"notifications", phpArr([]phpElem{{"5a1", phpArr([]phpElem{s("name", "For rcnry.name@rcnry-mail.it, +1 201-555-0142"),
			{"routing", gfPHPList(one("value", "rcnry.value@rcnry-mail.it"))}, rules("rcnry.rule@rcnry-mail.it")})}})},
		{"confirmations", phpArr([]phpElem{{"5a2", phpArr([]phpElem{s("name", "rcnry.cname@rcnry-mail.it"),
			s("url", "https://kcnry-forms.test/?to=rcnry.url@rcnry-mail.it"), {"pageId", "i:7;"}, rules("rcnry.crule@rcnry-mail.it")})}})},
		{"notification", phpArr([]phpElem{s("subject", "rcnry.osubject@rcnry-mail.it"),
			{"routing", gfPHPList(one("value", "rcnry.ovalue@rcnry-mail.it"))}})},
		{"autoResponder", one("subject", "rcnry.asubject@rcnry-mail.it")},
		{"confirmation", phpArr([]phpElem{s("url", "https://kcnry-forms.test/?to=rcnry.ourl@rcnry-mail.it"),
			s("queryString", "to=rcnry.oquery@rcnry-mail.it")})},
	})
}

// Q-022.AC-01 (Q-022 F-14; risk: personal data stays in the output, P×I 9):
// an address in any other text of a copy in display_meta gets the
// replacement that it gets in the notifications column: a name, the value
// of a routing or conditional logic rule, a confirmation's URL, and the
// older keys' subject, URL, and query string, in JSON and in
// PHP-serialized data. In gf_form_meta every other byte stays, a phone
// number in the same text and an address outside the copies too, and in
// gf_form_revisions every other value, where the sweep finds nothing. A
// PHP-serialized value in the confirmations column, whose json: rules read
// JSON only, is emptied and counted.
func TestEachTextOfADisplayMetaCopyHasItsAddressesReplaced(t *testing.T) {
	addresses := map[string]string{}
	for _, at := range []string{"name", "value", "rule", "cname", "url", "crule", "osubject", "ovalue", "asubject", "ourl", "oquery"} {
		addresses[at] = "rcnry." + at + "@rcnry-mail.it"
	}
	// texts writes each address as column, the notifications column of the
	// output, holds it, or, with nil, as it is; swept leaves out what the
	// sweep would change beside them.
	texts := func(column map[string]string, swept bool) *strings.Replacer {
		var pairs []string
		if swept {
			pairs = append(pairs, "kcnry.title@kcnry-mail.it", "title", "+1 201-555-0142", "phone")
		}
		for _, at := range sortedKeys(addresses) {
			if column != nil {
				pairs = append(pairs, addresses[at], column[at+"/to"])
			}
		}
		return strings.NewReplacer(pairs...)
	}
	forms := []struct {
		id, name string
		form     func(*strings.Replacer) string
	}{{"1", "JSON", gfCopyTextsJSON}, {"2", "PHP", gfCopyTextsPHP}}
	var meta, revisions []string
	for _, f := range forms {
		confirmations := "{}"
		if f.id == "2" {
			confirmations = phpArr([]phpElem{{"message", phpStr("rcnry.other@rcnry-mail.it")}})
		}
		meta = append(meta, "("+f.id+","+sqlStr(f.form(texts(nil, false)))+",NULL,"+sqlStr(confirmations)+","+sqlStr(gfNotificationsOf(t, addresses))+")")
		revisions = append(revisions, "("+f.id+","+f.id+","+sqlStr(f.form(texts(nil, true)))+",'2026-12-01 10:00:00')")
	}
	dump := formsDumpOf(t, [][2]string{
		{"wp_gf_form_meta", strings.Join(meta, ",")}, {"wp_gf_form_revisions", strings.Join(revisions, ",")},
	})
	for _, mode := range q008Modes {
		t.Run(mode.name, func(t *testing.T) {
			r, raw := wooRun(t, dump, testutil.Realistic, testutil.FileInput, "gf display_meta texts "+mode.name, mode.extra...)
			mustExit(t, r, 0)
			assertNoCopiedValue(t, r, raw)
			column := jsonStrings(t, wooRowByID(t, r.stdout, "wp_gf_form_meta", "1")[4])
			for _, at := range sortedKeys(addresses) {
				if why := emailIn("", "")(column[at+"/to"]); why != "" {
					t.Fatalf("the notifications column holds %q for %q: %s", column[at+"/to"], addresses[at], why)
				}
			}
			for _, f := range forms {
				checkDisplayMeta(t, "gf_form_meta display_meta ("+f.name+")", f.form(texts(column, false)),
					wooRowByID(t, r.stdout, "wp_gf_form_meta", f.id)[1], true)
				checkDisplayMeta(t, "gf_form_revisions display_meta ("+f.name+")", f.form(texts(column, true)),
					wooRowByID(t, r.stdout, "wp_gf_form_revisions", f.id)[2], true)
			}
			if v := wooRowByID(t, r.stdout, "wp_gf_form_meta", "2")[3]; v != "" {
				t.Errorf("a serialized confirmations column: %q, want it emptied", v)
			}
			if lines := reportLines(r.stderr, "unreadable values", "wp_gf_form_meta,", "confirmations: 1 "); len(lines) != 1 {
				t.Errorf("the text report has %d lines on the unreadable confirmations, want 1", len(lines))
			}
			if lines := reportLines(r.stderr, "unreadable values", "display_meta"); len(lines) != 0 {
				t.Errorf("the text report calls a readable display_meta unreadable: %q", lines)
			}
		})
	}
}

// Q-022.AC-01 (D-05): a project config changes the rules of display_meta
// as other field rules: keep for the column keeps every byte, as before
// the pack ruled it, and a rule of a field replaces the pack's rule of
// that field only. A field that the config keeps is not swept, as no
// byte of a definition is.
func TestAProjectConfigChangesTheRulesOfDisplayMeta(t *testing.T) {
	const form = `{"title":"Rcnry Title","notifications":{"5a1":{"to":"kcnry.to@kcnry-mail.it","cc":"rcnry.cc@rcnry-mail.it"}}}`
	dump := formsDumpOf(t, [][2]string{{"wp_gf_form_meta", "(1," + sqlStr(form) + ",NULL,'{}','{}')"}})
	displayMeta := func(rule string) (string, result) {
		cfg := writeFile(t, t.TempDir(), "wanonymizer.yaml",
			[]byte("format: 1\ntables:\n  - suffix: gf_form_meta\n    columns:\n      display_meta: "+rule+"\n"))
		r, _ := wooRun(t, dump, testutil.Realistic, testutil.FileInput, "gf display_meta config", "--config", cfg)
		mustExit(t, r, 0)
		return wooRowByID(t, r.stdout, "wp_gf_form_meta", "1")[1], r
	}
	if got, _ := displayMeta("keep"); got != form {
		t.Errorf("display_meta: keep gives %q, want %q", got, form)
	}
	got, r := displayMeta("{json: {title: filler, notifications.*.to: keep}}")
	v := jsonStrings(t, got)
	if !isFillerOf(v["title"], "Rcnry Title") {
		t.Errorf("title: %q, want filler", v["title"])
	}
	if to := v["notifications/5a1/to"]; to != "kcnry.to@kcnry-mail.it" {
		t.Errorf("to: %q, want it kept", to)
	}
	if why := emailIn("", "")(v["notifications/5a1/cc"]); why != "" {
		t.Errorf("cc: %q: %s", v["notifications/5a1/cc"], why)
	}
	if lines := reportLines(r.stderr, "field display_meta.notifications.*.to"); len(lines) != 1 {
		t.Errorf("the text report has %d lines on the replaced field rule, want 1", len(lines))
	}
}
