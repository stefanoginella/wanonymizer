package phonenumbers_test

import (
	"math"
	"slices"
	"testing"

	published "github.com/nyaruka/phonenumbers/v2"

	"github.com/stefanoginella/wanonymizer/internal/phonenumbers"
)

// numbersWithExtensionLabels are US numbers with an extension behind
// each label of the extension regex, in lower and upper case: each
// byte that the copy's check before that regex looks for (; , # ~ x X
// t T, and the bytes of a rune of U+0080 and above) is the only one of
// them in at least one number.
var numbersWithExtensionLabels = []struct {
	number string
	// found is whether the matcher finds the number with its extension
	// in a text; it ends a match before a comma or a lone semicolon,
	// which only Parse reads.
	found bool
}{
	{"201-555-0123;ext=45", true}, // ';': the RFC 3966 prefix
	{"201-555-0123;45", false},    // ';' alone: an auto-dialling label
	{"201-555-0123,,45", false},   // ',': auto-dialling commas
	{"201-555-0123,45", false},
	{"(201) 555-0123 # 45", true}, // '#' and '~': ambiguous labels
	{"(201) 555-0123 ~ 45", true},
	{"(201) 555-0123 x 45", true}, // 'x' and 'X'
	{"(201) 555-0123 X 45", true},
	{"(201) 555-0123 ext. 45", true},
	{"(201) 555-0123 EXT. 45", true},
	{"(201) 555-0123 EXT 45", true},
	{"(201) 555-0123 int 45", true}, // 't' and 'T': the int label
	{"(201) 555-0123 INT 45", true},
	{"(201) 555-0123 iNT 45", true},
	{"(201) 555-0123 доб 45", true}, // runes of U+0080 and above
	{"(201) 555-0123 ДОБ 45", true},
	{"(201) 555-0123 ｅｘｔ 45", true},
	{"(201) 555-0123 ＥＸＴ 45", true},
	{"(201) 555-0123 ｉｎｔ 45", true},
	{"(201) 555-0123 ＩＮＴ 45", true},
}

// M-010.AC-06 (supersedes M-009.AC-01) (risk: the patched phone library finds other numbers than
// the published matcher): the copy reads the extension behind each
// extension label, in lower and upper case, as the published v2.1.0
// does: the matcher in a text, and Parse on the number alone.
func TestCopyReadsEachExtensionLabelLikeThePublishedMatcher(t *testing.T) {
	for _, c := range numbersWithExtensionLabels {
		text := "Call " + c.number + " today"
		var want, got []match
		for m := range published.FindNumbersWithLeniency(text, "US", published.VALID, math.MaxInt) {
			want = append(want, ofPublished("US", m))
		}
		for m := range phonenumbers.FindNumbersWithLeniency(text, "US", phonenumbers.VALID, math.MaxInt) {
			got = append(got, ofCopy("US", m))
		}
		if c.found && !slices.ContainsFunc(want, func(m match) bool { return m.Extension == "45" }) {
			t.Errorf("in %q: the published matcher reads no extension 45: %v", text, want)
		}
		if !slices.Equal(want, got) {
			t.Errorf("in %q: the copy finds %v, the published matcher %v", text, got, want)
		}

		pn, err := published.Parse(c.number, "US")
		if err != nil {
			t.Fatalf("the published Parse of %q: %v", c.number, err)
		}
		cn, err := phonenumbers.Parse(c.number, "US")
		if err != nil {
			t.Errorf("the copy's Parse of %q: %v", c.number, err)
			continue
		}
		if pn.GetExtension() != "45" {
			t.Errorf("the published Parse of %q reads extension %q, want 45", c.number, pn.GetExtension())
		}
		if cn.GetCountryCode() != pn.GetCountryCode() || cn.GetNationalNumber() != pn.GetNationalNumber() || cn.GetExtension() != pn.GetExtension() {
			t.Errorf("Parse of %q: the copy reads +%d %d ext %q, the published +%d %d ext %q", c.number,
				cn.GetCountryCode(), cn.GetNationalNumber(), cn.GetExtension(),
				pn.GetCountryCode(), pn.GetNationalNumber(), pn.GetExtension())
		}
	}
}
