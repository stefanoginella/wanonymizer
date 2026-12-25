package forms_test

import (
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/forms"
	"github.com/stefanoginella/wanonymizer/packs"
)

// Q-022.AC-05 (D-04; risk: personal data stays in the output, P×I 9), the
// edge cases of a name's prefix that the golden test does not reach: the
// spaces at its ends, its HTML entities, and the second reading of a
// latin1 value; an inputs list and a choices list stored as JSON objects;
// and the values that are never checked: the other inputs and a simple
// name, also where they are no choice.
func TestLookupComparesAGravityFormsPrefixWithTheListOfItsField(t *testing.T) {
	table := forms.NewTable(packs.GravityForms)
	table.Add("1", mustRead(t, packs.GravityForms, forms.Definition{Value: []byte(`{"fields":[` +
		`{"type":"Name","id":1,"inputs":[{"id":"1.2","choices":[{"text":"Se\u00f1or","value":""},{"text":"Mr. &amp; Mrs.","value":"kcnry-pair"}]},` +
		`{"id":"1.8","choices":[{"text":"Jr.","value":"Jr."}]}]},` +
		`{"type":"name","id":2,"inputs":{"0":{"id":2.2,"choices":{"1":{"text":"Dr.","value":"Dr."}}},"2":{"id":"2.3"}}}]}`)}))
	for _, tc := range []struct {
		name, key, value, alt, typ, input string
		other                             bool
	}{
		{"spaces at its ends", "1.2", " kcnry-pair\r\n", "", "Name", "2", false},
		{"an entity of the text", "1.2", "Mr. &amp; Mrs.", "", "Name", "2", false},
		{"the entity decoded", "1.2", "Mr. & Mrs.", "", "Name", "2", false},
		{"the second reading", "1.2", "Se\u00c3\u00b1or", "Se\u00f1or", "Name", "2", false},
		{"a typed prefix in both readings", "1.2", "M\u00c3\u00bcller", "M\u00fcller", "Name", "2", true},
		{"two prefixes joined by a comma", "1.2", "Se\u00f1or,kcnry-pair", "", "Name", "2", true},
		{"a suffix whose input has choices", "1.8", "Jr.", "", "Name", "8", true},
		{"lists stored as objects", "2.2", "Dr.", "", "name", "2", false},
		{"a first name", "1.3", "Rcnry", "", "Name", "3", false},
		{"a last name", "1.6", "Rcnry", "", "Name", "6", false},
		{"a simple name", "1", "Rcnry", "", "Name", "", false},
		{"an empty prefix", "1.2", "", "", "Name", "2", false},
		{"an empty suffix", "1.8", "", "", "Name", "8", false},
	} {
		want := forms.Field{Key: tc.key[:1], Type: tc.typ, Input: tc.input}
		if tc.other {
			want.Input, want.Own = forms.OtherInput, tc.input
		}
		runLookups(t, table, []lookupCase{{tc.name, "1", forms.Where{Key: tc.key, Value: tc.value, Alt: tc.alt}, want, forms.Found}})
	}
}
