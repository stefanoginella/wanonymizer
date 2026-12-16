package pseudo_test

import (
	"fmt"
	"net/netip"
	"strings"
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/pseudo"
)

// Whether an IP column is too short does not depend on the draw: a
// column that holds the shortest address of the D-07 ranges (9
// characters, 192.0.2.N) gets an address that fits for every original
// in every run, and a shorter one stops for every original, with the
// error of the other kinds.
func TestIPStopDependsOnTheColumnNotTheDraw(t *testing.T) {
	for _, seed := range []string{"ip limit a", "ip limit b"} {
		g := newGenerator(t, seed, pseudo.Realistic)
		for limit := 9; limit <= 30; limit++ {
			for i := range 500 {
				for _, orig := range []string{fmt.Sprintf("10.1.%d.%d", i/256, i%256), fmt.Sprintf("2a02::%x", i)} {
					v, err := g.IP(orig, limit)
					if err != nil {
						t.Fatalf("IP(%q, %d): %v", orig, limit, err)
					}
					if a, perr := netip.ParseAddr(v); perr != nil || len(v) > limit {
						t.Fatalf("IP(%q, %d) = %q (%v), want an address of at most %d characters", orig, limit, v, perr, limit)
					} else if a.Is6() != strings.Contains(orig, ":") && limit >= 29 {
						t.Fatalf("IP(%q, %d) = %q, want the original's family", orig, limit, v)
					}
				}
			}
		}
		for limit := 1; limit < 9; limit++ {
			for i := range 50 {
				_, err := g.IP(fmt.Sprintf("10.0.0.%d", i), limit)
				if err == nil || !strings.Contains(err.Error(), fmt.Sprintf("declares %d characters", limit)) {
					t.Fatalf("IP(_, %d): err %v, want the too-short error", limit, err)
				}
			}
		}
	}
}
