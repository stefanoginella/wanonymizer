package sweep_test

import (
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/pseudo"
	"github.com/stefanoginella/wanonymizer/internal/sweep"
)

// Q-019.AC-01 (supersedes M-004.AC-04) (M-004 D-04, D-06): a
// phone-hinted field that holds a number with + or 00 gets a number of
// D-06 that keeps its country code, the one that the same number gets
// in text; the phone detector finds it, so it counts as a phone
// (M-004.AC-07).
func TestSweepKeepsTheCountryCodeOfAPhoneHintedNumber(t *testing.T) {
	s, _ := newSweeper(t, pseudo.Realistic, "hinted phones")
	for _, orig := range []string{"+39 312 345 6789", "0044 20 7946 0123", "+1 201-555-0123"} {
		got, c := s.Value(orig, "billing_phone", 0)
		if why := samePhoneShape(got, orig); why != "" || c != (sweep.Counts{Phone: 1}) {
			t.Errorf("billing_phone = %q: %q (%s), %+v; want a number of the same shape, 1 phone", orig, got, why, c)
		}
		if inText, _ := s.Value(orig, "", 0); inText != got {
			t.Errorf("%q: hinted %q, in text %q; want the same number", orig, got, inText)
		}
	}
}

// M-005.AC-02 (Scope: phone): the phone rule gives a number the
// replacement that the sweep's phone detector gives it in any other
// value, also in text, and a number written as digits only, which the
// detector leaves in text, a number of D-06 too.
func TestPhoneRuleGivesTheReplacementOfThePhoneDetector(t *testing.T) {
	s, _ := newSweeper(t, pseudo.Realistic, "phone rule")
	for _, orig := range []string{"+1 201-555-0142", "(310) 555-0164", "+44 20 7946 0123", "0039 312 345 6789"} {
		got := s.Phone(orig, sweep.Field{Path: []string{"billing_phone"}, Limit: 100})
		if why := samePhoneShape(got, orig); why != "" {
			t.Errorf("Phone(%q) = %q: %s", orig, got, why)
		}
		if inText, _ := s.Value("Call "+orig+" now.", "note", 0); inText != "Call "+got+" now." {
			t.Errorf("%q: the rule gives %q, the detector in text %q", orig, got, inText)
		}
	}
	const digits = "2015550142"
	if got := s.Phone(digits, sweep.Field{}); samePhoneShape(got, digits) != "" {
		t.Errorf("Phone(%q) = %q, want a number of the same shape", digits, got)
	}
	if got := s.Phone("", sweep.Field{}); got != "" {
		t.Errorf("Phone(\"\") = %q, want it empty", got)
	}
}
