package sweep_test

import (
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/pseudo"
	"github.com/stefanoginella/wanonymizer/internal/sweep"
)

// F-24: the phone rule must not return a phone in non-ASCII digits unchanged.
// (A value with no digit at all is the accepted limit of M-004 F-81, in docs/sweep.md.)
func TestPhoneRuleReplacesNonASCIIDigitPhone(t *testing.T) {
	s, _ := newSweeper(t, pseudo.Realistic, "phone rule repro")
	for _, orig := range []string{"٠٧٩١١ ١٢٣٤٥٦", "+٤٤ ٧٩١١ ١٢٣٤٥٦", "۰۹۱۲۳۴۵۶۷۸۹"} {
		if got := s.Phone(orig, sweep.Field{Path: []string{"billing_phone"}, Limit: 100}); got == orig {
			t.Errorf("Phone(%q) = %q, unchanged", orig, got)
		}
	}
}
