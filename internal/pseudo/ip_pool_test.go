package pseudo_test

import (
	"fmt"
	"net/netip"
	"strings"
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/pseudo"
)

// ipPool is the range of every IPv4 replacement (M-010 D-01, D-08).
var ipPool = netip.MustParsePrefix("240.0.0.0/4")

// M-010.AC-05 (D-01; risk: a busy shop's customers share an address):
// 100,000 distinct IPv4 originals, through IP with no limit and in a
// column of 45 characters, get addresses of 240.0.0.0/4, at least
// 99,900 distinct ones.
func TestIPGivesDistinctOriginalsDistinctAddressesOfThePool(t *testing.T) {
	const n, minDistinct = 100000, 99900
	for _, limit := range []int{0, 45} {
		t.Run(fmt.Sprintf("limit %d", limit), func(t *testing.T) {
			g := newGenerator(t, "m010 ip pool", pseudo.Realistic)
			seen := make(map[string]bool, n)
			for i := range n {
				orig := fmt.Sprintf("%d.%d.%d.%d", 11+i%200, i/65536%256, i/256%256, i%256)
				v, err := g.IP(orig, limit)
				if err != nil {
					t.Fatalf("IP(%q, %d): %v", orig, limit, err)
				}
				a, err := netip.ParseAddr(v)
				if err != nil || !a.Is4() || !ipPool.Contains(a) {
					t.Fatalf("IP(%q, %d) = %q, want an address of 240.0.0.0/4", orig, limit, v)
				}
				seen[v] = true
			}
			if len(seen) < minDistinct {
				t.Errorf("%d distinct originals got %d distinct addresses, want at least %d", n, len(seen), minDistinct)
			}
		})
	}
}

// M-010.AC-05 (D-01), edges of the column length: in a column of 15,
// 12, or 9 characters every IPv4 and IPv6 original gets an address of
// 240.0.0.0/4 of at most that many characters (the shortest, 240.0.0.0,
// has 9); in a column of 8 every original stops with the error that
// names the declared length. The same holds with IPAgain, the draws of
// a UNIQUE column.
func TestIPFitsItsColumnInsideThePool(t *testing.T) {
	g := newGenerator(t, "m010 ip fit", pseudo.Realistic)
	origs := func(i int) []string {
		return []string{fmt.Sprintf("93.%d.%d.%d", i/65536%256, i/256%256, i%256), fmt.Sprintf("2a02:%x::%x", i/65536, i%65536)}
	}
	for _, limit := range []int{15, 12, 9} {
		for i := range 3000 {
			for _, orig := range origs(i) {
				for n := range 3 {
					v, err := g.IPAgain(orig, limit, n)
					if err != nil {
						t.Fatalf("IPAgain(%q, %d, %d): %v", orig, limit, n, err)
					}
					a, err := netip.ParseAddr(v)
					if err != nil || !a.Is4() || !ipPool.Contains(a) || len(v) > limit {
						t.Fatalf("IPAgain(%q, %d, %d) = %q, want an address of 240.0.0.0/4 of at most %d characters",
							orig, limit, n, v, limit)
					}
				}
			}
		}
	}
	for i := range 200 {
		for _, orig := range origs(i) {
			_, err := g.IP(orig, 8)
			if err == nil || !strings.Contains(err.Error(), "declares 8 characters") {
				t.Fatalf("IP(%q, 8): err %v, want the error that the column declares 8 characters, too few", orig, err)
			}
		}
	}
}
