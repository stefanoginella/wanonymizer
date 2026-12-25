package main

import (
	"regexp"
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/testutil"
)

// Q-022 F-03 (Q-022.AC-01, D-07; docs/packs.md, the json rules of
// display_meta): the json: rules of a project config on display_meta read
// a PHP-serialized definition, and keep a number in a ruled field, also
// when the config's table has a longer suffix, which takes the built-in
// table whole: wp_gf_form_meta as gf_form_meta, and wp_gf_form_revisions
// as gf_form_revisions.
func TestAConfigTableOfALongerSuffixReadsDisplayMetaAsTheBuiltInTable(t *testing.T) {
	const orig = "rcnry.to@rcnry-mail.it"
	php := func(to string) string {
		return phpArr([]phpElem{{"title", phpStr("Kcnry")}, {"notifications", phpArr([]phpElem{
			{"5a1", phpArr([]phpElem{{"to", phpStr(to)}})}})}})
	}
	number := func(to string) string {
		return `{"title":"Kcnry","notifications":{"5a1":{"to":"` + to + `"},"5a2":{"to":3}}}`
	}
	dump := formsDumpOf(t, [][2]string{
		{"wp_gf_form_meta", "(1," + sqlStr(php(orig)) + ",NULL,'{}','{}'),(2," + sqlStr(number(orig)) + ",NULL,'{}','{}')"},
		{"wp_gf_form_revisions", "(1,1," + sqlStr(php(orig)) + ",'2026-12-01 10:00:00'),(2,2," + sqlStr(number(orig)) + ",'2026-12-01 10:00:00')"},
	})
	const match = "    match: [form_id, display_meta]\n"
	const metaRules = "    columns:\n      form_id: keep\n" +
		"      display_meta: {json: {notifications.*.to: email-list}}\n" +
		"    forms:\n      - {role: definitions, reader: gravity-forms, form: form_id, value: display_meta}\n"
	const revisionRules = "    columns:\n      form_id: keep\n" +
		"      display_meta: {json: {notifications.*.to: email-list}}\n"
	address := regexp.MustCompile(`"([^"@]+@[^"@]+)"`)
	for _, c := range []struct {
		suffix, rules, table string
		col                  int
	}{
		{"gf_form_meta", metaRules, "wp_gf_form_meta", 1},
		{"wp_gf_form_meta", match + metaRules, "wp_gf_form_meta", 1},
		{"gf_form_revisions", revisionRules, "wp_gf_form_revisions", 2},
		{"wp_gf_form_revisions", match + revisionRules, "wp_gf_form_revisions", 2},
	} {
		t.Run(c.suffix, func(t *testing.T) {
			cfg := writeFile(t, t.TempDir(), "wanonymizer.yaml", []byte("format: 1\ntables:\n  - suffix: "+c.suffix+"\n"+c.rules))
			r, raw := wooRun(t, dump, testutil.Realistic, testutil.FileInput, "gf display_meta longer suffix", "--config", cfg)
			mustExit(t, r, 0)
			assertNoCopiedValue(t, r, raw)
			for _, f := range []struct {
				id, what string
				form     func(string) string
			}{{"1", "PHP-serialized", php}, {"2", "a number in a ruled field", number}} {
				got := wooRowByID(t, r.stdout, c.table, f.id)[c.col]
				m := address.FindStringSubmatch(got)
				if m == nil {
					t.Errorf("%s display_meta (%s): %q, want the form with a new address", c.table, f.what, got)
					continue
				}
				if want := f.form(m[1]); emailIn("", "")(m[1]) != "" || got != want {
					t.Errorf("%s display_meta (%s): %q, want %q with a new address", c.table, f.what, got, want)
				}
			}
			if lines := reportLines(r.stderr, "unreadable values", "display_meta"); len(lines) != 0 {
				t.Errorf("the text report calls a readable display_meta unreadable: %q", lines)
			}
		})
	}
}
