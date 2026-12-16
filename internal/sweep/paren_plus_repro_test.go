package sweep_test

import (
	"strings"
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/pseudo"
)

// F-26: a number written (+44) keeps its country code and gets the
// replacement that the same number written +44 gets.
func TestParenPlusKeepsCountryCode(t *testing.T) {
	s, _ := newSweeper(t, pseudo.Realistic, "f26 seed")
	plain, _ := s.Value("call +44 20 7946 0018 now", "note", 0)
	paren, _ := s.Value("call (+44) 20 7946 0018 now", "note", 0)
	t.Logf("plain: %q", plain)
	t.Logf("paren: %q", paren)
	if paren == "call (+44) 20 7946 0018 now" {
		t.Fatalf("(+44) number not found by the sweep")
	}
	if !strings.HasPrefix(paren, "call (+44) ") {
		t.Errorf("country code lost: %q", paren)
	}
	pd := strings.NewReplacer("(", "", ")", "").Replace(paren)
	if pd != plain {
		t.Errorf("equal numbers differ: %q vs %q", plain, paren)
	}
}
