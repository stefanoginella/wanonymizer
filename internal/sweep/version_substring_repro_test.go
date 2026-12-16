package sweep_test

import (
	"strings"
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/pseudo"
)

// A public IPv4 under a name that only contains "version" as part of
// another word is an address, not a version number (AC-02).
func TestSweepReplacesIPUnderNameWithVersionSubstring(t *testing.T) {
	for _, name := range []string{"note", "conversion_log", "conversions", "inversion"} {
		s, _ := newSweeper(t, pseudo.Realistic, "repro")
		got, c := s.Value("visitor 8.8.4.4 here", name, 0)
		if strings.Contains(got, "8.8.4.4") || c.IP != 1 {
			t.Errorf("under %s: %q, %+v; want 8.8.4.4 replaced", name, got, c)
		}
	}
}
