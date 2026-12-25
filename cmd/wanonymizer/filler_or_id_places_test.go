package main

import (
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/testutil"
)

// Q-022.AC-03 (D-11; risk: a pack misses a column or a key, P×I 9): in a
// project config, filler-or-id rules a column, a field of a JSON value,
// and a form field's type as it rules a key: digits stay, and any other
// text becomes filler of its byte length. In a JSON field, a number in
// digits only stays, and any other number empties the value. An entry
// value that is no choice of its field becomes filler whole, also when it
// reads as JSON, whose numbers and property names a visitor can type.
func TestFillerOrIDRulesAColumnAJSONFieldAndAFieldType(t *testing.T) {
	const cfg = `format: 1
tables:
  - suffix: gf_form
    columns:
      title: filler-or-id
  - suffix: options
    keys:
      rules:
        kcnry_item_*:
          json:
            item.id: filler-or-id
  - suffix: gf_entry_meta
    forms:
      - role: entries
        reader: gravity-forms
        form: form_id
        entry: entry_id
        keys: ["*"]
        types:
          radio: {"other": filler-or-id, "*": keep}
`
	const form = `{"title":"Kcnry","id":1,"fields":[{"type":"radio","id":3,"choices":[{"text":"Kcnry","value":"kcnry"}]}]}`
	const number, digits, text = `{"item":{"id":2015550142}}`, `{"item":{"id":"2015550142"}}`, `{"item":{"id":"Rcnry-7"}}`
	const typed = `{"Rcnry Smith":2015550142}`
	dump := formsDumpOf(t, [][2]string{
		{"wp_gf_form", "(1,'2015550142','2026-12-01 10:00:00',NULL,1,0),(2,'Rcnry form 2','2026-12-01 10:00:00',NULL,1,0)"},
		{"wp_gf_form_meta", q008GFFormRow(form)},
		{"wp_gf_entry_meta", "(1,1,1,'3','2015550142',''),(2,1,2,'3'," + sqlStr(typed) + ",'')"},
		{"wp_options", "(1,'kcnry_item_number'," + sqlStr(number) + ",'on'),(2,'kcnry_item_digits'," + sqlStr(digits) + ",'on')," +
			"(3,'kcnry_item_text'," + sqlStr(text) + `,'on'),(4,'kcnry_item_signed','{\"item\":{\"id\":-7}}','on')`},
	})
	path := writeFile(t, t.TempDir(), "wanonymizer.yaml", []byte(cfg))
	r, raw := wooRun(t, dump, testutil.Realistic, testutil.FileInput, "filler or id places", "--config", path)
	mustExit(t, r, 0)

	checkQ008Value(t, "the column, digits", wooRowByID(t, r.stdout, "wp_gf_form", "1")[1], "2015550142", true)
	checkQ008Value(t, "the column, a text", wooRowByID(t, r.stdout, "wp_gf_form", "2")[1], "Rcnry form 2", false)
	meta := gfMeta(t, r.stdout, "wp_gf_entry_meta")
	checkQ008Value(t, "the field type, digits", meta["1"]["3"], "2015550142", true)
	checkQ008Value(t, "the field type, a JSON text", meta["2"]["3"], typed, false)
	opts := wooOptions(t, r.stdout)
	checkQ008Value(t, "the JSON field, a number", opts["kcnry_item_number"], number, true)
	checkQ008Value(t, "the JSON field, digits", opts["kcnry_item_digits"], digits, true)
	checkQ008Value(t, "the JSON field, a text", jsonStrings(t, opts["kcnry_item_text"])["item/id"], "Rcnry-7", false)
	if got, ok := opts["kcnry_item_signed"]; !ok || got != "" {
		t.Errorf("the JSON field, a number with a sign: %q, want the value emptied", got)
	}
	want := []jsonUnreadable{{Table: "wp_options", Key: "kcnry_item_signed", Values: 1}}
	if got := decodeReport(t, raw).UnreadableValues; !sameUnreadable(got, want) {
		t.Errorf("unreadable_values = %+v, want %+v", got, want)
	}
	assertNoCopiedValue(t, r, raw)
}
