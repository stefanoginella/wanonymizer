package sweep_test

import (
	"fmt"
	"net/netip"
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/pseudo"
	"github.com/stefanoginella/wanonymizer/internal/sweep"
)

// ipPool is the range of every IPv4 replacement (M-010 D-01, D-08).
var ipPool = netip.MustParsePrefix("240.0.0.0/4")

// uniqueEntry is a value of a plugin column whose name holds no hint,
// in a UNIQUE key of its table, of 45 characters.
func uniqueEntry() sweep.Field {
	return sweep.Field{Path: []string{"entry"}, Limit: 45, Unique: true}
}

// publicIPv4 returns the i-th of distinct public IPv4 addresses, in
// 20.0.0.0 to 79.255.255.255, which hold no reserved range.
func publicIPv4(i int) string {
	return fmt.Sprintf("%d.%d.%d.%d", 20+i%60, i/60/256%256, i/60%256, 7)
}

// M-010.AC-05 (D-01; M-004 D-29): 100,000 distinct public IPv4
// addresses in a UNIQUE column get 100,000 distinct replacements, each
// an address of 240.0.0.0/4 of at most the column's 45 characters, and
// each counted as one IP.
func TestSweepGivesEachIPv4OfAUniqueColumnItsOwnAddressOfThePool(t *testing.T) {
	const n = 100000
	s, _ := newSweeper(t, pseudo.Realistic, "m010 unique ips")
	seen := make(map[string]string, n)
	for i := range n {
		orig := publicIPv4(i)
		got, c := s.Sweep(orig, uniqueEntry())
		a, err := netip.ParseAddr(got)
		if err != nil || !a.Is4() || !ipPool.Contains(a) || len(got) > 45 || c != (sweep.Counts{IP: 1}) {
			t.Fatalf("Sweep(%q) in a UNIQUE column = %q, %+v; want an address of 240.0.0.0/4, 1 IP", orig, got, c)
		}
		if prev, ok := seen[got]; ok {
			t.Fatalf("%q and %q both got %q in a UNIQUE column", prev, orig, got)
		}
		seen[got] = orig
	}
}

// M-010.AC-05 (D-01, D-08): an address of 240.0.0.0/4 or of the
// documentation ranges stays as it is, alone or inside text, in any
// column, and counts as no IP, so that a run on an output keeps its
// addresses.
func TestSweepKeepsAddressesOfThePoolAndOfTheDocumentationRanges(t *testing.T) {
	s, _ := newSweeper(t, pseudo.Realistic, "m010 kept pool")
	for _, v := range []string{
		"240.1.2.3", "192.0.2.7", "255.255.255.254", "247.0.113.9",
		"seen from 240.1.2.3 and 192.0.2.7 today",
	} {
		for _, f := range []sweep.Field{{Path: []string{"entry"}}, uniqueEntry()} {
			if got, c := s.Sweep(v, f); got != v || c != (sweep.Counts{}) {
				t.Errorf("Sweep(%q, unique %v) = %q, %+v; want it as it is", v, f.Unique, got, c)
			}
		}
	}
}

// M-010.AC-05 (D-08; M-004 D-29): a UNIQUE column that holds an address
// of the pool counts it as taken, so that no other original gets it
// there. The address is the one that a public original gets first in a
// run of the same key; when the column already holds it, that original
// gets another address of the pool.
func TestSweepNeverIssuesAnAddressThatAUniqueColumnAlreadyHolds(t *testing.T) {
	const seed = "m010 taken pool address"
	for _, orig := range []string{"93.184.216.34", "151.101.1.69", "8.8.4.4"} {
		first, _ := newSweeper(t, pseudo.Realistic, seed)
		taken, c := first.Sweep(orig, uniqueEntry())
		if a, err := netip.ParseAddr(taken); err != nil || !ipPool.Contains(a) || c != (sweep.Counts{IP: 1}) {
			t.Fatalf("setup: Sweep(%q) = %q, %+v; want an address of 240.0.0.0/4", orig, taken, c)
		}

		s, _ := newSweeper(t, pseudo.Realistic, seed)
		if got, c := s.Sweep(taken, uniqueEntry()); got != taken || c != (sweep.Counts{}) {
			t.Fatalf("Sweep(%q) = %q, %+v; want the address of the pool as it is", taken, got, c)
		}
		got, c := s.Sweep(orig, uniqueEntry())
		a, err := netip.ParseAddr(got)
		if err != nil || !ipPool.Contains(a) || c != (sweep.Counts{IP: 1}) {
			t.Errorf("Sweep(%q) after %q = %q, %+v; want an address of 240.0.0.0/4, 1 IP", orig, taken, got, c)
		}
		if got == taken {
			t.Errorf("Sweep(%q) gave %q, which the UNIQUE column already holds", orig, got)
		}
	}
}
