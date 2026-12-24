package sweep_test

import (
	"strings"
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/pseudo"
	"github.com/stefanoginella/wanonymizer/internal/sweep"
)

// Q-018.AC-02 (Q-018 F-01): an image file name that holds a density mark
// stays as it is, also when other text of the name follows the mark: the
// name that an image optimizer or a person gave the file.
func TestSweepKeepsAnImageNameWithTextAfterItsDensityMark(t *testing.T) {
	s, _ := newSweeper(t, pseudo.Realistic, "text after a density mark")
	for _, v := range []string{
		"made-up@2x-min.png", "2026/01/made-up@2x-min.png", "made-up@2x-min-150x150.png",
		"made-up@2x-white.png", "made-up@2x-white-150x150.png",
		"made-up@2x-copy.png", "made-up@2x-2018.jpg",
		"https://kcnry-site.test/uploads/made-up@2x-min.png",
	} {
		t.Run(v, func(t *testing.T) {
			if got, c := s.Value(v, "", 0); got != v || c != (sweep.Counts{}) {
				t.Errorf("Value(%q) = %q, %+v; want it as it is", v, got, c)
			}
		})
	}
}

// Q-018.AC-02 (Q-018 F-01): an address whose domain only starts like a
// density mark is replaced, also when it ends in an image type.
func TestSweepReplacesAnAddressThatStartsLikeADensityMark(t *testing.T) {
	s, _ := newSweeper(t, pseudo.Realistic, "addresses like density marks")
	for _, v := range []string{"scnry@2x-studio.it", "scnry@2x-studio.it.jpg", "scnry@2x-studio.it-150x150.jpg"} {
		if got, c := s.Value(v, "", 0); strings.Contains(got, "scnry") || c != (sweep.Counts{Email: 1}) {
			t.Errorf("Value(%q) = %q, %+v; want an email replacement", v, got, c)
		}
	}
}
