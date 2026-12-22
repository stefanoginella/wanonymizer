package main

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/testutil"
)

// q008GFForm is the display_meta of a Gravity Forms 3.2.3.1 form 1 with
// each kind of choice field of R-014. The values of the choices differ
// from their texts; display_meta holds the kses form of a choice (&amp;)
// and a price as money. Fields 14, 16, and 17 have no choices of their
// own, and field 15 is a select whose list a plugin fills at page load.
const q008GFForm = `{"title":"Kcnry","id":1,"fields":[` +
	`{"type":"select","id":3,"label":"Time","choices":[` +
	`{"text":"Morning","value":"kcnry-morning"},{"text":"Evening","value":"kcnry-evening"},` +
	`{"text":"Fish &amp; Chips","value":"Fish &amp; Chips"}]},` +
	`{"type":"checkbox","id":4,"label":"Contact","inputs":[{"id":"4.1"},{"id":"4.2"},{"id":"4.3"}],"choices":[` +
	`{"text":"By mail","value":"kcnry-mail"},{"text":"By phone","value":"kcnry-phone"},` +
	`{"text":"Tea &amp; Cake","value":"Tea &amp; Cake"}]},` +
	`{"type":"multiselect","id":5,"label":"Colors","storageType":"","choices":[` +
	`{"text":"Red","value":"kcnry-red"},{"text":"Dark blue","value":"kcnry-blue, dark"},{"text":"Green","value":"kcnry-green"}]},` +
	`{"type":"multiselect","id":6,"label":"Colors","storageType":"json","choices":[` +
	`{"text":"Red","value":"kcnry-red"},{"text":"Dark blue","value":"kcnry-blue, dark"},{"text":"Green","value":"kcnry-green"}]},` +
	`{"type":"option","inputType":"select","id":7,"label":"Wrap","enablePrice":true,"productField":14,"choices":[` +
	`{"text":"Wrap","value":"kcnry-wrap","price":"$10.00"},{"text":"Ribbon","value":"kcnry-ribbon|gold","price":"$2.50"},` +
	`{"text":"None","value":"kcnry-none","price":""}]},` +
	`{"type":"option","inputType":"radio","id":8,"label":"Card","enablePrice":true,"productField":14,"choices":[` +
	`{"text":"Gift card","value":"kcnry-gift","price":"$5.00"}]},` +
	`{"type":"option","inputType":"checkbox","id":9,"label":"Extras","enablePrice":true,"productField":14,` +
	`"inputs":[{"id":"9.1"},{"id":"9.2"}],"choices":[` +
	`{"text":"Extra","value":"kcnry-extra","price":"$1.50"},{"text":"More","value":"kcnry-more","price":"$3.00"}]},` +
	`{"type":"shipping","inputType":"select","id":10,"label":"Delivery","enablePrice":true,"choices":[` +
	`{"text":"Courier","value":"kcnry-courier","price":"$12.00"}]},` +
	`{"type":"shipping","inputType":"radio","id":11,"label":"Delivery","enablePrice":true,"choices":[` +
	`{"text":"Post","value":"kcnry-post","price":"$4.25"}]},` +
	`{"type":"product","inputType":"select","id":12,"label":"Ticket","enablePrice":true,"choices":[` +
	`{"text":"Ticket","value":"kcnry-ticket","price":"$1,000.00"}]},` +
	`{"type":"quantity","inputType":"select","id":13,"label":"How many","productField":12,"choices":[` +
	`{"text":"One","value":"1"},{"text":"Two","value":"2"}]},` +
	`{"type":"product","inputType":"singleproduct","id":14,"label":"Kcnry mug","basePrice":"$10.00",` +
	`"inputs":[{"id":"14.1"},{"id":"14.2"},{"id":"14.3"}],"choices":null},` +
	`{"type":"select","id":15,"label":"Person","choices":[]},` +
	`{"type":"quantity","inputType":"number","id":16,"label":"How many","productField":14,"choices":null},` +
	`{"type":"shipping","inputType":"singleshipping","id":17,"label":"Delivery","basePrice":"$5.00","choices":null},` +
	`{"type":"multiselect","id":18,"label":"Letters","storageType":"","choices":[` +
	`{"text":"A","value":"kcnry-a"},{"text":"A and B","value":"kcnry-a,kcnry-b"},` +
	`{"text":"B and C","value":"kcnry-b,kcnry-c"},{"text":"D","value":"kcnry-d"}]}]}`

// q008GFFormRow is the wp_gf_form_meta row of a form 1 whose
// display_meta is form.
func q008GFFormRow(form string) string { return "(1," + sqlStr(form) + ",NULL,'{}','{}')" }

// q008GFDump returns a dump in mysqldump order, the drafts and the
// entries before the definition q008GFForm: the entry i+1 holds
// entries[i], its values by meta key, and the draft i+1 submissions[i],
// its submission JSON.
func q008GFDump(t *testing.T, entries []map[string]string, submissions []string) []byte {
	t.Helper()
	var meta, drafts []string
	for i, e := range entries {
		for _, key := range sortedKeys(e) {
			meta = append(meta, fmt.Sprintf("(%d,1,%d,'%s',%s,'')", len(meta)+1, i+1, key, sqlStr(e[key])))
		}
	}
	for i, s := range submissions {
		drafts = append(drafts, fmt.Sprintf("('rcnrydraft%022d','rcnry.ada@mail.test',1,'2026-11-30 09:00:00','192.0.2.10',"+
			"'https://kcnry-forms.test/contact/',%s)", i+1, sqlStr(s)))
	}
	return formsDumpOf(t, [][2]string{
		{"wp_gf_draft_submissions", strings.Join(drafts, ",")},
		{"wp_gf_entry_meta", strings.Join(meta, ",")},
		{"wp_gf_form_meta", q008GFFormRow(q008GFForm)},
	})
}

// q008GFSubmission is the submission JSON of a draft with the values
// given in its submitted_values and its partial_entry (R-014).
func q008GFSubmission(t *testing.T, submitted map[string]any, partial map[string]string) string {
	t.Helper()
	entry := map[string]any{"id": nil, "form_id": 1}
	for k, v := range partial {
		entry[k] = v
	}
	return q008JSON(t, map[string]any{"submitted_values": submitted, "partial_entry": entry,
		"field_values": "", "page_number": 1, "files": []string{}, "gform_unique_id": "kcnry5f2a"})
}

// q008GFCase is the value of one field in one entry and one draft: field
// its ID, key the input ID that holds the value (the field's own ID for
// a field with one value); kept, whether the value stays.
type q008GFCase struct {
	field, key, value string
	kept              bool
}

var q008GFCases = []q008GFCase{
	{"3", "3", "kcnry-morning", true},
	{"3", "3", "Fish & Chips", true}, // stored raw, not in the kses form
	{"3", "3", "Rcnry-select old answer", false},
	{"3", "3", "kcnry-mail", false}, // a choice of field 4 only
	{"4", "4.2", "kcnry-phone", true},
	{"4", "4.3", "Tea &amp; Cake", true}, // stored in the kses form
	{"4", "4.1", "Rcnry-checkbox old answer", false},
	// Fields with prices: value|price, split at the last pipe.
	{"7", "7", "kcnry-wrap|10", true},
	{"7", "7", "kcnry-ribbon|gold|2.5", true},
	{"7", "7", "kcnry-none|0", true},
	{"7", "7", "Rcnry-option old answer|10", false},
	{"7", "7", "kcnry-wrap|Rcnry-price posted text", false},
	{"8", "8", "kcnry-gift|5", true},
	{"8", "8", "Rcnry-optionradio old answer|5", false},
	{"9", "9.1", "kcnry-extra|1.5", true},
	{"9", "9.2", "Rcnry-optioncheckbox old answer|3", false},
	{"10", "10", "kcnry-courier|12", true},
	{"10", "10", "Rcnry-shipping old answer|12", false},
	{"11", "11", "kcnry-post|4.25", true},
	{"11", "11", "Rcnry-shippingradio old answer|4.25", false},
	{"12", "12", "kcnry-ticket|1000", true},
	{"12", "12", "Rcnry-product old answer|1000", false},
	{"13", "13", "2", true},
	{"13", "13", "Rcnry-quantity old answer", false},
	// Fields without choices of their own keep their values.
	{"14", "14.1", "Kcnry mug", true},
	{"14", "14.2", "$10.00", true},
	{"14", "14.3", "3", true},
	{"16", "16", "4", true},
	{"17", "17", "$5.00", true},
	// A list that a plugin fills at page load: no choice in the form (D-01).
	{"15", "15", "Rcnry-person filled at page load", false},
}

// Q-008.AC-02 (D-01; B-068; risk: personal data stays in the output, P×I
// 9): in a default and a --strict run, a value of a Gravity Forms
// select, checkbox, option, shipping, product, or quantity field with
// choices that is no choice of its field becomes filler of its byte
// length, in gf_entry_meta and in both copies of a draft's submission
// JSON; so does each value of a select with an empty list of choices. A
// choice is kept byte for byte, also as value|price, and so is each
// value of a product, quantity, or shipping field without choices. No
// value that is no choice reaches the output, stderr, or the --report
// JSON.
func TestAGravityFormsValueThatIsNoChoiceOfItsFieldBecomesFiller(t *testing.T) {
	var entries []map[string]string
	var submissions []string
	for _, c := range q008GFCases {
		entry := map[string]string{c.key: c.value}
		var submitted any = c.value
		if c.key != c.field {
			// A field with inputs: an object of them, the others empty.
			submitted = map[string]string{c.key: c.value, c.field + ".9": ""}
		}
		entries = append(entries, entry)
		submissions = append(submissions, q008GFSubmission(t, map[string]any{c.field: submitted}, entry))
	}
	dump := q008GFDump(t, entries, submissions)
	for _, mode := range q008Modes {
		t.Run(mode.name, func(t *testing.T) {
			r, raw := wooRun(t, dump, testutil.Realistic, testutil.FileInput, "q008 gf "+mode.name, mode.extra...)
			mustExit(t, r, 0)
			meta := gfMeta(t, r.stdout, "wp_gf_entry_meta")
			drafts := wooRows(t, r.stdout, "wp_gf_draft_submissions")
			if len(drafts) != len(q008GFCases) {
				t.Fatalf("the output holds %d drafts, want %d", len(drafts), len(q008GFCases))
			}
			for i, c := range q008GFCases {
				where := fmt.Sprintf("field %s of %q", c.key, c.value)
				checkQ008Value(t, "gf_entry_meta "+where, meta[fmt.Sprint(i+1)][c.key], c.value, c.kept)
				draft := jsonStrings(t, drafts[i][gfDraftSubmission])
				submitted := "submitted_values/" + c.key
				if c.key != c.field {
					submitted = "submitted_values/" + c.field + "/" + c.key
				}
				checkQ008Value(t, "submitted_values "+where, draft[submitted], c.value, c.kept)
				checkQ008Value(t, "partial_entry "+where, draft["partial_entry/"+c.key], c.value, c.kept)
			}
			assertNoQ008Canary(t, dump, r, raw)
		})
	}
}

// q008MultiCase is the value of one multiselect field in one entry and
// one draft: kept tells which of its values are choices, and joined,
// for a field that stores its values joined by commas, whether the whole
// value stays (D-02).
type q008MultiCase struct {
	field, storage string
	values         []string
	kept           []bool
	joined         bool
}

var q008MultiCases = []q008MultiCase{
	{"5", "comma", []string{"kcnry-red", "kcnry-green"}, []bool{true, true}, true},
	{"5", "comma", []string{"kcnry-blue, dark"}, []bool{true}, true},
	{"5", "comma", []string{"kcnry-red", "kcnry-blue, dark", "kcnry-green"}, []bool{true, true, true}, true},
	{"5", "comma", []string{"kcnry-red", "Rcnry-comma old answer"}, []bool{true, false}, false},
	{"5", "comma", []string{"kcnry-red", "kcnry-blue"}, []bool{true, false}, false}, // a part of a choice
	// Choices that overlap: only one way to cut each value gives choices.
	{"18", "comma", []string{"kcnry-a", "kcnry-b,kcnry-c"}, []bool{true, true}, true},
	{"18", "comma", []string{"kcnry-a,kcnry-b", "kcnry-d"}, []bool{true, true}, true},
	{"6", "json", []string{"kcnry-red", "kcnry-blue, dark"}, []bool{true, true}, false},
	{"6", "json", []string{"kcnry-green", "Rcnry-json old answer"}, []bool{true, false}, false},
}

// stored returns the value as an entry row holds it.
func (c q008MultiCase) stored(t *testing.T) string {
	t.Helper()
	if c.storage == "json" {
		return q008JSON(t, c.values)
	}
	return strings.Join(c.values, ",")
}

// checkStored checks the value got of an entry row, or of a draft's
// partial_entry, which has the same format.
func (c q008MultiCase) checkStored(t *testing.T, where, got string) {
	t.Helper()
	if c.storage != "json" {
		checkQ008Value(t, where, got, strings.Join(c.values, ","), c.joined)
		return
	}
	c.checkList(t, where, []byte(got))
}

// checkList checks each element of a JSON list of the field's values.
func (c q008MultiCase) checkList(t *testing.T, where string, got []byte) {
	t.Helper()
	var list []string
	if err := json.Unmarshal(got, &list); err != nil || len(list) != len(c.values) {
		t.Errorf("%s: %q is no JSON list of %d strings (%v)", where, got, len(c.values), err)
		return
	}
	for i, v := range c.values {
		checkQ008Value(t, fmt.Sprintf("%s, element %d", where, i), list[i], v, c.kept[i])
	}
}

// Q-008.AC-02 (D-01, D-02; B-068; risk: personal data stays in the
// output, P×I 9): in a default and a --strict run, a Gravity Forms
// multiselect value that is joined by commas is kept byte for byte when
// all of it is made of choices, also of a choice that holds a comma, and
// becomes filler of its byte length whole when a part is no choice; in a
// JSON list (the storage type json, and a draft's submitted_values) only
// the element that is no choice becomes filler. This holds in
// gf_entry_meta and in both copies of a draft's submission JSON, and no
// value that is no choice reaches the output, stderr, or the --report
// JSON.
func TestAGravityFormsMultiselectKeepsOnlyChoices(t *testing.T) {
	var entries []map[string]string
	var submissions []string
	for _, c := range q008MultiCases {
		entry := map[string]string{c.field: c.stored(t)}
		entries = append(entries, entry)
		submissions = append(submissions, q008GFSubmission(t, map[string]any{c.field: c.values}, entry))
	}
	dump := q008GFDump(t, entries, submissions)
	for _, mode := range q008Modes {
		t.Run(mode.name, func(t *testing.T) {
			r, raw := wooRun(t, dump, testutil.Realistic, testutil.FileInput, "q008 gf multiselect "+mode.name, mode.extra...)
			mustExit(t, r, 0)
			meta := gfMeta(t, r.stdout, "wp_gf_entry_meta")
			drafts := wooRows(t, r.stdout, "wp_gf_draft_submissions")
			if len(drafts) != len(q008MultiCases) {
				t.Fatalf("the output holds %d drafts, want %d", len(drafts), len(q008MultiCases))
			}
			for i, c := range q008MultiCases {
				where := fmt.Sprintf("field %s (%s) of %q", c.field, c.storage, c.values)
				c.checkStored(t, "gf_entry_meta "+where, meta[fmt.Sprint(i+1)][c.field])
				var draft struct {
					Submitted map[string]json.RawMessage `json:"submitted_values"`
					Partial   map[string]any             `json:"partial_entry"`
				}
				if err := json.Unmarshal([]byte(drafts[i][gfDraftSubmission]), &draft); err != nil {
					t.Errorf("draft %d of %s is no JSON (%v): %q", i+1, where, err, drafts[i][gfDraftSubmission])
					continue
				}
				c.checkList(t, "submitted_values "+where, draft.Submitted[c.field])
				partial, _ := draft.Partial[c.field].(string)
				c.checkStored(t, "partial_entry "+where, partial)
			}
			assertNoQ008Canary(t, dump, r, raw)
		})
	}
}
