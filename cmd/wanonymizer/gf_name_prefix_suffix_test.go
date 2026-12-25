package main

import (
	"slices"
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/testutil"
)

// gfPrefixForm is a form 1 with name fields: fields 1 and 2 with a list
// of prefixes of their own in the input N.2 (R-021), field 4 with a
// prefix input that has no list, field 5 with an empty list, and field 6
// of the old format extended, with no inputs in the form.
const gfPrefixForm = `{"title":"Kcnry","id":1,"fields":[` +
	`{"type":"name","id":1,"label":"Name","nameFormat":"advanced","inputs":[` +
	`{"id":"1.2","label":"Prefix","inputType":"radio","enableChoiceValue":true,"choices":[` +
	`{"text":"Dr.","value":"Dr."},{"text":"Kcnry Lady","value":"kcnry-lady"},{"text":"Mr. &amp; Mrs.","value":"Mr. &amp; Mrs."}]},` +
	`{"id":"1.3","label":"First"},{"id":"1.4","label":"Middle"},{"id":"1.6","label":"Last"},{"id":"1.8","label":"Suffix"}]},` +
	`{"type":"name","id":2,"label":"Partner","nameFormat":"advanced","inputs":[` +
	`{"id":"2.2","label":"Prefix","inputType":"radio","choices":[{"text":"Kcnry Captain","value":"Kcnry Captain"}]},` +
	`{"id":"2.3","label":"First"},{"id":"2.6","label":"Last"},{"id":"2.8","label":"Suffix"}]},` +
	`{"type":"name","id":4,"label":"Guest","nameFormat":"advanced","inputs":[` +
	`{"id":"4.2","label":"Prefix"},{"id":"4.3","label":"First"},{"id":"4.6","label":"Last"},{"id":"4.8","label":"Suffix"}]},` +
	`{"type":"name","id":5,"label":"Guest","nameFormat":"advanced","inputs":[` +
	`{"id":"5.2","label":"Prefix","inputType":"radio","choices":[]},{"id":"5.3","label":"First"}]},` +
	`{"type":"name","id":6,"label":"Guest","nameFormat":"extended"}]}`

var gfPrefixCases = []q008GFCase{
	// A choice of the field's own list, by its text and by its value.
	{"1", "1.2", "Dr.", true},
	{"1", "1.2", "Kcnry Lady", true},
	{"1", "1.2", "kcnry-lady", true},
	{"1", "1.2", "Mr. & Mrs.", true}, // stored raw, not in the kses form
	{"2", "2.2", "Kcnry Captain", true},
	// No choice of the field's own list.
	{"1", "1.2", "Rcnry-title of the north", false},
	{"1", "1.2", "Kcnry Captain", false}, // a choice of field 2 only
	{"2", "2.2", "Dr.", false},           // a choice of field 1 only
	{"4", "4.2", "Mrs.", false},
	{"5", "5.2", "Mrs.", false},
	{"6", "6.2", "Rcnry-old Mrs.", false},
	// A suffix is typed text (D-04), also one that is a prefix choice.
	{"1", "1.8", "Jr.", false},
	{"1", "1.8", "Dr.", false},
	{"2", "2.8", "Rcnry-suffix III", false},
	{"4", "4.8", "PhD", false},
	{"6", "6.8", "Rcnry-oldsuffix", false},
}

// Q-022.AC-05 (D-04; B-088; risk: personal data stays in the output, P×I
// 9): in a default and a --strict run, the suffix of a Gravity Forms name
// field, and a prefix that is no choice of the field's own list of
// prefixes, become filler of their byte length in gf_entry_meta and in
// both copies of a draft; a prefix that is a choice stays. The first and
// the middle name of the same field get a first name, and the last name
// a last name. No typed text reaches the output, stderr, or the --report
// JSON.
func TestAGravityFormsPrefixStaysOnlyAsAChoiceAndASuffixNever(t *testing.T) {
	names := []q008GFCase{{"1", "1.3", "Rcnry-first", false}, {"1", "1.4", "Rcnry-middle", false}, {"1", "1.6", "Rcnry-last", false}}
	all := slices.Concat(gfPrefixCases, names)
	dump := gfCasesDump(t, gfPrefixForm, all)
	for _, mode := range q008Modes {
		t.Run(mode.name, func(t *testing.T) {
			r, raw := wooRun(t, dump, testutil.Realistic, testutil.FileInput, "gf prefix suffix "+mode.name, mode.extra...)
			mustExit(t, r, 0)
			got := gfCaseValues(t, r.stdout, all)
			checkGFCases(t, gfPrefixCases, got[:len(gfPrefixCases)])
			for i, c := range names {
				isName := testutil.GivenNameOf
				if c.key == "1.6" {
					isName = testutil.LastNameOf
				}
				values := got[len(gfPrefixCases)+i]
				for _, where := range sortedKeys(values) {
					if v := values[where]; !isName(testutil.LocaleEN, v, testutil.CharsetUTF8) {
						t.Errorf("%s: %q, want a name in place of %q", where, v, c.value)
					}
				}
			}
			assertNoQ008Canary(t, dump, r, raw)
		})
	}
}
