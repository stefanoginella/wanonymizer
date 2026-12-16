package sweep_test

import (
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/pseudo"
)

func TestReproNeverKeptPerDetection(t *testing.T) {
	s, _ := newSweeper(t, pseudo.Realistic, "never2")
	s.Never([]string{"help@acme-shop.it", "+1 202-555-0100"})
	v := "HELP@acme-shop.it or call +1 202-555-0100"
	got, c := s.Value(v, "note", 0)
	t.Logf("out=%q counts=%+v", got, c)
	if got != v {
		t.Fatalf("value changed: %q", got)
	}
	if c.Never != 2 {
		t.Errorf("Never = %d, want 2 (two kept values)", c.Never)
	}
}
