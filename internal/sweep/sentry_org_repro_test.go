package sweep_test

import (
	"strings"
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/pseudo"
	"github.com/stefanoginella/wanonymizer/internal/sweep"
)

// F-34: a synthetic sentry-org-token, built from parts, cut out of text
// keeps the byte after it (M-004.AC-01, AC-02).
func TestSweepKeepsTheByteAfterASentryOrgToken(t *testing.T) {
	s, _ := newSweeper(t, pseudo.Realistic, "tokens")
	tok := "sntrys" + "_" + "eyJpYXQiO" + "abcdefghij" + "LCJyZWdpb25fdXJs" + "klmnopqrst" + "_" + strings.Repeat("A", 43)
	for _, after := range []string{" and more", "\nand more", ",x"} {
		in := "the key is " + tok + after
		want := "the key is " + after
		if got, c := s.Value(in, "", 0); got != want || c != (sweep.Counts{Token: 1}) {
			t.Errorf("after %q: got %q, %+v; want %q, 1 token", after, got, c, want)
		}
	}
}
