package main

import (
	"strings"
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/testutil"
)

// gfCopyTextsJSON and gfCopyTextsPHP are a display_meta whose copies
// hold an address in each text that is no recipient, no sender, and no
// message: the places that gfCopiesJSON leaves without one.
const gfCopyTextsJSON = `{"title":"Kcnry kcnry.title@kcnry-mail.it","notifications":{"5a1":{"name":"For rcnry.name@rcnry-mail.it, +1 201-555-0142",` +
	`"routing":[{"fieldId":"3","operator":"is","value":"rcnry.value@rcnry-mail.it","email":""}],` +
	`"conditionalLogic":{"actionType":"show","rules":[{"fieldId":"3","operator":"is","value":"rcnry.rule@rcnry-mail.it"}]}}},` +
	`"confirmations":{"5a2":{"name":"rcnry.cname@rcnry-mail.it","url":"https:\/\/kcnry-forms.test\/?to=rcnry.url@rcnry-mail.it","pageId":7,` +
	`"conditionalLogic":{"rules":[{"fieldId":"3","operator":"is","value":"rcnry.crule@rcnry-mail.it"}]}}},` +
	`"notification":{"subject":"rcnry.osubject@rcnry-mail.it","routing":[{"value":"rcnry.ovalue@rcnry-mail.it"}]},` +
	`"autoResponder":{"subject":"rcnry.asubject@rcnry-mail.it"},` +
	`"confirmation":{"url":"https:\/\/kcnry-forms.test\/?to=rcnry.ourl@rcnry-mail.it","queryString":"to=rcnry.oquery@rcnry-mail.it"}}`

func gfCopyTextsPHP() string {
	one := func(k, v string) string { return phpArr([]phpElem{{k, phpStr(v)}}) }
	rules := func(v string) phpElem {
		return phpElem{"conditionalLogic", phpArr([]phpElem{{"rules", gfPHPList(one("value", v))}})}
	}
	return phpArr([]phpElem{
		{"title", phpStr("Kcnry kcnry.title@kcnry-mail.it")},
		{"notifications", phpArr([]phpElem{{"5a1", phpArr([]phpElem{{"name", phpStr("For rcnry.name@rcnry-mail.it, +1 201-555-0142")},
			{"routing", gfPHPList(one("value", "rcnry.value@rcnry-mail.it"))}, rules("rcnry.rule@rcnry-mail.it")})}})},
		{"confirmations", phpArr([]phpElem{{"5a2", phpArr([]phpElem{{"name", phpStr("rcnry.cname@rcnry-mail.it")},
			{"url", phpStr("https://kcnry-forms.test/?to=rcnry.url@rcnry-mail.it")}, {"pageId", "i:7;"}, rules("rcnry.crule@rcnry-mail.it")})}})},
		{"notification", one("subject", "rcnry.osubject@rcnry-mail.it")},
		{"confirmation", one("url", "https://kcnry-forms.test/?to=rcnry.ourl@rcnry-mail.it")},
	})
}

// Q-022.AC-01 (risk: personal data stays in the output, P×I 9): an
// address in any other text of a copy in display_meta is replaced too: a
// name, the value of a routing or conditional logic rule, a
// confirmation's URL, and the older keys' subject, URL, and query
// string. In gf_form_meta the rest stays, a phone number in the same text
// and an address outside the copies too. A PHP-serialized value in the
// confirmations column, whose json: rules read JSON only, is emptied and
// counted.
func TestEachTextOfADisplayMetaCopyHasItsAddressesReplaced(t *testing.T) {
	php := gfCopyTextsPHP()
	dump := formsDumpOf(t, [][2]string{
		{"wp_gf_form_meta", "(1," + sqlStr(gfCopyTextsJSON) + ",NULL,'{}','{}'),(2," + sqlStr(php) + ",NULL," +
			sqlStr(phpArr([]phpElem{{"message", phpStr("rcnry.other@rcnry-mail.it")}})) + ",'{}')"},
		{"wp_gf_form_revisions", "(1,1," + sqlStr(gfCopyTextsJSON) + ",'2026-12-01 10:00:00'),(2,2," + sqlStr(php) + ",'2026-12-01 10:00:00')"},
	})
	for _, mode := range q008Modes {
		t.Run(mode.name, func(t *testing.T) {
			r, raw := wooRun(t, dump, testutil.Realistic, testutil.FileInput, "gf display_meta texts "+mode.name, mode.extra...)
			mustExit(t, r, 0)
			assertNoCopiedValue(t, r, raw)
			for _, id := range []string{"1", "2"} {
				got := wooRowByID(t, r.stdout, "wp_gf_form_meta", id)[1]
				for _, kept := range []string{"Kcnry kcnry.title@kcnry-mail.it", ", +1 201-555-0142", "kcnry-forms.test"} {
					if !strings.Contains(got, kept) {
						t.Errorf("gf_form_meta %s display_meta lost %q: %q", id, kept, got)
					}
				}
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
