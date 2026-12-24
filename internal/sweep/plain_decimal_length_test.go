package sweep_test

import (
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/pseudo"
	"github.com/stefanoginella/wanonymizer/internal/sweep"
)

// Q-018 F-15 (Q-018.AC-01, D-01): a decimal as long as the phone form
// (11 characters) with its point in another place stays.
func TestSweepKeepsADecimalAsLongAsThePhoneFormWithAnotherPoint(t *testing.T) {
	s, _ := newSweeper(t, pseudo.Realistic, "decimal point place")
	for _, v := range []string{
		"4336.256590", "98765.43210", "43.12345678", "4336.256590,43.3625659",
	} {
		if got, c := s.Value(v, "", 0); got != v || c != (sweep.Counts{}) {
			t.Errorf("Value(%q) = %q, %+v; want it as it is", v, got, c)
		}
	}
}
