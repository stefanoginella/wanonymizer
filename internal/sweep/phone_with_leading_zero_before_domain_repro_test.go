package sweep_test

import (
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/pseudo"
	"github.com/stefanoginella/wanonymizer/internal/sweep"
)

// Q-021 F-62 (M-004.AC-02): a phone number of the area code 010 (Genoa),
// with hyphens before a domain, is replaced, also when its four groups
// read without their extra zeros as a private IPv4 address.
func TestSweepReplacesAPhoneNumberWithALeadingZeroBeforeADomain(t *testing.T) {
	s, _ := newSweeper(t, pseudo.Realistic, "phone with a leading zero before a domain")
	for _, v := range []string{
		"010-20-30-40", // no domain: the control
		"Tel 010-20-30-40.Grazie.Ada",
		"https://010-20-30-40.example.it/contatti",
		"010-24-12-34.example.it",
	} {
		got, n := s.Value(v, "", 0)
		if got == v || n != (sweep.Counts{Phone: 1}) {
			t.Errorf("Value(%q) = %q, %+v; want a new phone number", v, got, n)
		}
	}
}
