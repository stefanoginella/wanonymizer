package pseudo_test

import (
	"fmt"
	"slices"
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/pseudo"
)

// Risk "a replacement value can be reversed or confirmed by a guess"
// (testing.md): the phone numbers of the same originals (M-004 D-06)
// differ between two run keys, so they come from the key, not from the
// originals alone.
func TestPhoneChangesWithTheRunKey(t *testing.T) {
	draw := func(seed string) []string {
		g := newGenerator(t, seed, pseudo.Realistic)
		var out []string
		for i := range 20 {
			out = append(out, g.Phone(fmt.Sprintf("+39 312 345 67%02d", i), 39))
		}
		return out
	}
	if a, b := draw("pseudo run key a"), draw("pseudo run key b"); slices.Equal(a, b) {
		t.Errorf("two run keys give the same phone numbers %q", a)
	}
}
