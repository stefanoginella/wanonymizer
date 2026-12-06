package sweep_test

import (
	"strings"
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/pseudo"
	"github.com/stefanoginella/wanonymizer/internal/sweep"
)

// F-60, M-004.AC-02 (D-10): the name of a high-density image, such as
// logo@2x.png, is no address, but an address at a domain that only
// looks like one, such as 10x.vc, is replaced.
func TestSweepTellsAnImageNameFromAnAddressAtANumberedDomain(t *testing.T) {
	s, _ := newSweeper(t, pseudo.Realistic, "retina")
	for _, v := range []string{"logo@2x.png", "hero@1.5x.webp", "icon@3x.JPG"} {
		if got, c := s.Value(v, "", 0); got != v || c != (sweep.Counts{}) {
			t.Errorf("Value(%q) = %q, %+v; want it as it is", v, got, c)
		}
	}
	for _, v := range []string{"scnry@10x.vc", "scnry@2x.io"} {
		if got, c := s.Value(v, "", 0); strings.Contains(got, "scnry") || c != (sweep.Counts{Email: 1}) {
			t.Errorf("Value(%q) = %q, %+v; want an email replacement", v, got, c)
		}
	}
}
