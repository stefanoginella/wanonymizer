package sweep_test

import (
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/pseudo"
	"github.com/stefanoginella/wanonymizer/internal/sweep"
)

// M-010.AC-05: the sweep keeps an address already in 240.0.0.0/4 or in
// the documentation ranges, also under an IP hint (ip, ipaddress,
// remote_addr), in a UNIQUE column or not.
func TestSweepKeepsPoolAddressesUnderAnIPHint(t *testing.T) {
	s, _ := newSweeper(t, pseudo.Realistic, "m010 hinted kept")
	for _, v := range []string{"240.1.2.3", "192.0.2.7", "247.0.113.9"} {
		for _, name := range []string{"ip", "ipaddress", "remote_addr"} {
			for _, u := range []bool{false, true} {
				f := sweep.Field{Path: []string{name}, Limit: 45, Unique: u}
				if got, c := s.Sweep(v, f); got != v {
					t.Errorf("Sweep(%q at %s, unique %v) = %q, %+v; want it as it is", v, name, u, got, c)
				}
			}
		}
	}
}
