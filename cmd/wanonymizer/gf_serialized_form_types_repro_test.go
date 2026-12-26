package main

import (
	"fmt"
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/testutil"
)

// gfTypedFormJSON and gfTypedFormPHP are one definition with a price that
// the visitor enters, a name field with a list of prefixes, a radio field,
// and an email field: as JSON, and as an old Gravity Forms version
// serialized it.
const gfTypedFormJSON = `{"title":"Kcnry","id":1,"fields":[` +
	`{"type":"product","id":1,"label":"Gift","inputType":"price"},` +
	`{"type":"name","id":2,"label":"Name","inputs":[` +
	`{"id":"2.2","label":"Prefix","choices":[{"text":"Dr.","value":"Dr."}]},{"id":"2.3","label":"First"}]},` +
	`{"type":"radio","id":3,"label":"Plan","choices":[{"text":"Gold","value":"kcnry-gold"}]},` +
	`{"type":"email","id":4,"label":"Email"}]}`

func gfTypedFormPHP() string {
	list := func(items ...string) string {
		s := fmt.Sprintf("a:%d:{", len(items))
		for i, item := range items {
			s += fmt.Sprintf("i:%d;%s", i, item)
		}
		return s + "}"
	}
	s := func(k, v string) phpElem { return phpElem{k, phpStr(v)} }
	return phpArr([]phpElem{s("title", "Kcnry"), {"id", "i:2;"}, {"fields", list(
		phpArr([]phpElem{s("type", "product"), {"id", "i:1;"}, s("label", "Gift"), s("inputType", "price")}),
		phpArr([]phpElem{s("type", "name"), {"id", "i:2;"}, s("label", "Name"), {"inputs", list(
			phpArr([]phpElem{s("id", "2.2"), s("label", "Prefix"), {"choices", list(phpArr([]phpElem{s("text", "Dr."), s("value", "Dr.")}))}}),
			phpArr([]phpElem{s("id", "2.3"), s("label", "First")}))}}),
		phpArr([]phpElem{s("type", "radio"), {"id", "i:3;"}, s("label", "Plan"),
			{"choices", list(phpArr([]phpElem{s("text", "Gold"), s("value", "kcnry-gold")}))}}),
		phpArr([]phpElem{s("type", "email"), {"id", "i:4;"}, s("label", "Email")}),
	)}})
}

// Q-022.AC-04, Q-022.AC-05 (Q-022 F-06): the entries and drafts of a form
// whose display_meta is PHP-serialized, as a Gravity Forms version before
// 1.8 wrote it, take the rules of their field types, as those of the same
// form in JSON do: a plain amount, a prefix of the field's own list, and a
// choice stay, an email gets an email, a typed text becomes filler, and no
// report counts a value with no known field type.
func TestTheEntriesOfASerializedGravityFormsDefinitionTakeTheirFieldTypes(t *testing.T) {
	values := map[string]string{"1": "$25.00", "2.2": "Dr.", "3": "kcnry-gold", "4": "rcnry.entry@rcnry-mail.it"}
	typed := map[string]string{"1": "Rcnry-price 5", "2.2": "Rcnry-title"}
	for _, form := range []struct{ name, meta string }{{"JSON", gfTypedFormJSON}, {"PHP", gfTypedFormPHP()}} {
		meta, n := "", 0
		for i, entry := range []map[string]string{values, typed} {
			for _, k := range sortedKeys(entry) {
				if n++; n > 1 {
					meta += ","
				}
				meta += fmt.Sprintf("(%d,1,%d,'%s',%s,'')", n, i+1, k, sqlStr(entry[k]))
			}
		}
		draft := q008GFSubmission(t, map[string]any{"1": values["1"]}, values)
		dump := formsDumpOf(t, [][2]string{
			{"wp_gf_draft_submissions", fmt.Sprintf("('rcnrydraft%022d','rcnry.ada@mail.test',1,'2026-11-30 09:00:00','192.0.2.10',"+
				"'https://kcnry-forms.test/contact/',%s)", 1, sqlStr(draft))},
			{"wp_gf_entry_meta", meta},
			{"wp_gf_form_meta", q008GFFormRow(form.meta)},
		})
		for _, mode := range q008Modes {
			t.Run(form.name+" "+mode.name, func(t *testing.T) {
				r, raw := wooRun(t, dump, testutil.Realistic, testutil.FileInput, "gf serialized form types "+mode.name, mode.extra...)
				mustExit(t, r, 0)
				entries := gfMeta(t, r.stdout, "wp_gf_entry_meta")
				partial := jsonStrings(t, wooRows(t, r.stdout, "wp_gf_draft_submissions")[0][gfDraftSubmission])
				for _, k := range []string{"1", "2.2", "3"} {
					checkQ008Value(t, "entry "+k, entries["1"][k], values[k], true)
					checkQ008Value(t, "draft "+k, partial["partial_entry/"+k], values[k], true)
				}
				if v := entries["1"]["4"]; emailIn("", "")(v) != "" {
					t.Errorf("entry 4: %q, want an email replacement", v)
				}
				for _, k := range sortedKeys(typed) {
					checkQ008Value(t, "typed entry "+k, entries["2"][k], typed[k], false)
				}
				if n := decodeReport(t, raw).FormValuesWithoutType; n == nil || *n != 0 {
					t.Errorf("the --report JSON counts values with no known field type, want 0; text report: %q",
						reportLines(r.stderr, "no known field type"))
				}
				assertNoQ008Canary(t, dump, r, raw)
			})
		}
	}
}
