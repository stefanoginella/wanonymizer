package sweep_test

import (
	"fmt"
	"strings"
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/pseudo"
	"github.com/stefanoginella/wanonymizer/internal/sweep"
)

// Q-021.AC-05, M-004.AC-02 (Q-021 F-61): where an address with hyphens and
// one with dots share a number, no number of either address stays at its
// place, and the words before them and the domain after them stay. The
// last two rows are controls: one address with hyphens is private, and
// one row has none.
func TestSweepReplacesAHostNameAddressThatOverlapsAPlainAddress(t *testing.T) {
	s, _ := newSweeper(t, pseudo.Realistic, "host name overlap")
	split := func(v string) []string {
		return strings.FieldsFunc(v, func(r rune) bool { return strings.ContainsRune("-.:", r) })
	}
	for _, c := range []struct{ before, addrs, after string }{
		{"visitor-", "1-2-3-81.2.69.142", ".example.net"},
		{"", "25-12-25-81.2.69.142", ".lan"},
		{"app-", "1-2-3-81.2.69.142", ".nip.io"},
		{"from ", "1-2-3-81.2.69.142", ".example.net today"},
		{"", "2026--81.2.69.142", ".example.net"},
		{"", "81-2-69-142.2.69.81", ".example.net"},
		{"visitor-10-2-3-", "81.2.69.142", ".example.net"},
		{"visitor-", "81.2.69.142", ".example.net"},
	} {
		v := c.before + c.addrs + c.after
		got, n := s.Value(v, "", 0)
		if n != (sweep.Counts{IP: 1}) {
			t.Errorf("Value(%q) counts %+v, want 1 IP", v, n)
		}
		mid, ok := strings.CutPrefix(got, c.before)
		mid, ok2 := strings.CutSuffix(mid, c.after)
		if !ok || !ok2 {
			t.Errorf("Value(%q) = %q, want %q before and %q after the addresses", v, got, c.before, c.after)
			continue
		}
		// Compared from both ends, as the new text can hold more or fewer
		// numbers than the old one.
		was, now := split(c.addrs), split(mid)
		for i := range was {
			fromEnd := len(now) - len(was) + i
			if i < len(now) && now[i] == was[i] || fromEnd >= 0 && now[fromEnd] == was[i] {
				t.Errorf("Value(%q) = %q, keeps the number %s of an address", v, got, was[i])
			}
		}
	}
}

// Q-021.AC-05 (Q-021 F-61): an address with hyphens can also share its first
// number with a plain IPv6 address, or both ends with a plain address.
func TestSweepReplacesEachAddressOfAChainThatSharesNumbers(t *testing.T) {
	s, gen := newSweeper(t, pseudo.Realistic, "host name chain")
	first, last := hostForm(t, gen, "1.2.3.81"), hostForm(t, gen, "142.7.8.9")
	first, last = first[:strings.LastIndexByte(first, '-')+1], last[strings.IndexByte(last, '-'):]
	mid := hostForm(t, gen, "81.2.3.142")
	mid = mid[strings.IndexByte(mid, '-') : strings.LastIndexByte(mid, '-')+1]
	six, four := plainForm(t, gen, "2a00:1450::81"), plainForm(t, gen, "142.7.8.9")
	for v, want := range map[string]string{
		"1-2-3-81.2.69.142-7-8-9.example.net":       first + plainForm(t, gen, "81.2.69.142") + last + ".example.net",
		"[2a00:1450::81-2-3-142.7.8.9.example.net]": "[" + six + mid + four + ".example.net]",
	} {
		if got, n := s.Value(v, "", 0); got != want || n != (sweep.Counts{IP: 1}) {
			t.Errorf("Value(%q) = %q, %+v; want %q, 1 IP", v, got, n, want)
		}
	}
}

// Q-021 F-61 (D-17; M-004 D-29, M-006 D-08): where two addresses share a
// number, the value fits its column, the values of a UNIQUE column stay
// distinct, also when a new address does not fit and when they are swept
// again, and an address of the never list stays.
func TestSweepFitsAndKeepsAddressesThatShareANumber(t *testing.T) {
	s, _ := newSweeper(t, pseudo.Realistic, "host name overlap limits")
	long := "h-1-2-3-81.2.69.142.example.net"
	for limit := len(long); limit < len(long)+20; limit++ {
		got, n := s.Value(long, "", limit)
		if len(got) > limit || n != (sweep.Counts{IP: 1}) || strings.Contains(got, "1-2-3") || strings.Contains(got, "2.69.142") {
			t.Errorf("Value(%q) in %d characters = %q, %+v", long, limit, got, n)
		}
	}
	for _, limit := range []int{0, len(long)} {
		// The three numbers before the shared one have only 2^20 values, so
		// without another draw two of the 5,000 values would be equal.
		seen, again := map[string]bool{}, map[string]bool{}
		f := sweep.Field{Path: []string{"host"}, Limit: limit, Unique: true}
		var outs []string
		for i := range 5000 {
			v := fmt.Sprintf("%d-%d-3-81.2.69.142.example.net", 20+i/200, i%200)
			got, _ := s.Sweep(v, f)
			if seen[got] || limit > 0 && len(got) > limit {
				t.Errorf("in %d characters, Sweep(%q) = %q, a second time or too long", limit, v, got)
			}
			seen[got] = true
			outs = append(outs, got)
		}
		s2, _ := newSweeper(t, pseudo.Realistic, "host name overlap rerun")
		for _, v := range outs {
			got, _ := s2.Sweep(v, f)
			if again[got] || limit == 0 && got != v {
				t.Errorf("Sweep(%q) of an output = %q, want it as it is", v, got)
			}
			again[got] = true
		}
	}
	s.Never([]string{"81.2.69.142", "4-5-6-93"})
	for _, c := range []struct{ value, stays string }{
		{"1-2-3-81.2.69.142.example.net", "-81.2.69.142.example.net"},
		{"4-5-6-93.184.216.34.example.net", "4-5-6-"},
	} {
		got, n := s.Value(c.value, "", 0)
		if got == c.value || !strings.Contains(got, c.stays) || n != (sweep.Counts{IP: 1, Never: 1}) {
			t.Errorf("Value(%q) = %q, %+v; want %q kept and the other address new", c.value, got, n, c.stays)
		}
	}
}
