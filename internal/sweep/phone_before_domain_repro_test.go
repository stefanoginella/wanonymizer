package sweep_test

import (
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/pseudo"
	"github.com/stefanoginella/wanonymizer/internal/sweep"
)

// Q-021 F-02 (M-004.AC-02): a phone number with hyphens before a domain is replaced, also
// when its last four groups read as a private or kept IPv4 address.
func TestSweepReplacesAPhoneNumberBeforeADomain(t *testing.T) {
	s, _ := newSweeper(t, pseudo.Realistic, "phone before a domain")
	for _, v := range []string{
		"06-10-20-30-40",
		"06-10-20-30-40.example.fr",
		"https://06-10-20-30-40.example.fr/contact",
		"Tel 06-10-20-30-40.Merci.Ada",
		"+33-6-10-20-30-40.example.fr",
		"+1-250-251-12-34.example.ca",
	} {
		got, n := s.Value(v, "", 0)
		if got == v || n != (sweep.Counts{Phone: 1}) {
			t.Errorf("Value(%q) = %q, %+v; want a new phone number", v, got, n)
		}
	}
	// The digit at the end of a word is no number before the address.
	const host = "ec2-10-62-92-49.example.net"
	if got, n := s.Value(host, "", 0); got != host || n != (sweep.Counts{}) {
		t.Errorf("Value(%q) = %q, %+v; want it as it is", host, got, n)
	}
}
