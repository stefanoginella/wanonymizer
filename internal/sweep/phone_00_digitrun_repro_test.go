package sweep_test

import (
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/pseudo"
	"github.com/stefanoginella/wanonymizer/internal/sweep"
)

// F-06: a number with 00 and a country code written as one digit run
// (D-05: "numbers written with + or 00 anywhere") is found, as the same
// number with + is.
func TestSweepFindsA00NumberWrittenAsOneDigitRun(t *testing.T) {
	s, _ := newSweeper(t, pseudo.Realistic, "f06")
	for _, orig := range []string{"+393471234567", "00393471234567", "call 00393471234567", "call +393471234567"} {
		got, c := s.Value(orig, "", 0)
		if c != (sweep.Counts{Phone: 1}) || got == orig {
			t.Errorf("Value(%q) = %q, %+v; want a replaced number, 1 phone", orig, got, c)
		}
	}
}
