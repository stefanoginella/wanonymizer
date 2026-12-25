package sweep_test

import (
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/pseudo"
	"github.com/stefanoginella/wanonymizer/internal/sweep"
)

// Q-021 F-63 (M-004.AC-02): a phone number before a domain is replaced
// also when a space, a dot, a slash, or a bracket stands before its last
// four groups, and those read as a private IPv4 address.
func TestSweepReplacesAPhoneNumberWithMixedSeparatorsBeforeADomain(t *testing.T) {
	s, _ := newSweeper(t, pseudo.Realistic, "phone separators before a domain")
	for _, v := range []string{
		"+33 6 10-20-30-40.example.fr",
		"0033 6 10-20-30-40.example.fr",
		"06 10-20-30-40.Merci.Ada",
		"06.10-20-30-40.example.fr",
		"06/10-20-30-40.example.fr",
		"(06)10-20-30-40.example.fr",
		"+33 6--10-20-30-40.example.fr",
	} {
		got, n := s.Value(v, "", 0)
		if got == v || n != (sweep.Counts{Phone: 1}) {
			t.Errorf("Value(%q) = %q, %+v; want a new phone number", v, got, n)
		}
	}
}
