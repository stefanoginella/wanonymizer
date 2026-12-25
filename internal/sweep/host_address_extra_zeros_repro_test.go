package sweep_test

import (
	"strings"
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/pseudo"
	"github.com/stefanoginella/wanonymizer/internal/sweep"
)

// Q-021.AC-05 (Q-021 F-01, D-06): some providers write each number of the address
// with three digits. Such a host name holds the replacement that the
// plain address gets in the same run. The numbers are compared without
// their extra zeros, and the new address has none.
func TestSweepReplacesAnAddressWithExtraZerosInAHostName(t *testing.T) {
	s, gen := newSweeper(t, pseudo.Realistic, "host name extra zeros")
	for _, c := range []struct{ before, addr, after, plain string }{
		{"", "81-2-69-142", ".example.net", "81.2.69.142"}, // no extra zeros: the control
		{"", "081-002-069-142", ".example.net", "81.2.69.142"},
		{"dslb-", "088-065-123-045", ".pools.example.net", "88.65.123.45"},
		{"ip-", "095-222-101-112", ".um10.pools.example.de", "95.222.101.112"},
		{"", "100-000-02-01", ".example.net", "100.0.2.1"},
	} {
		v := c.before + c.addr + c.after
		got, n := s.Value(v, "host", 0)
		mid := strings.TrimSuffix(strings.TrimPrefix(got, c.before), c.after)
		if want := hostForm(t, gen, c.plain); mid != want || n != (sweep.Counts{IP: 1}) {
			t.Errorf("Value(%q) = %q, %+v; want %q, 1 IP", v, got, n, c.before+want+c.after)
		}
	}
}

// Q-021.AC-05 (D-06): with extra zeros too, a private address, a number
// over 255, and a file name stay.
func TestSweepKeepsNumbersWithExtraZerosThatAreNoPublicAddress(t *testing.T) {
	s, _ := newSweeper(t, pseudo.Realistic, "host name extra zeros kept")
	for _, v := range []string{
		"host-010-012-020-024.example.net",
		"host-081-002-069-342.example.net",
		"photo-081-002-069-142.jpg",
	} {
		if got, n := s.Value(v, "host", 0); got != v || n != (sweep.Counts{}) {
			t.Errorf("Value(%q) = %q, %+v; want it as it is", v, got, n)
		}
	}
}
