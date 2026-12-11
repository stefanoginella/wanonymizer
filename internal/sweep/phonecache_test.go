package sweep_test

import (
	"strings"
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/pseudo"
	"github.com/stefanoginella/wanonymizer/internal/sweep"
)

// Risk: the cache finds other numbers than the matcher (M-009 D-02,
// P×I 6). A phone window holds the same text in each pair below, but
// the bytes of the value next to it differ, and they decide whether the
// number is joined to a longer run: a digit before ".+39", or an IP
// address after "6789-". On one sweeper, so that the second value of a
// pair meets the window that the first one left in the cache, in either
// order, each value gets the result that it gets alone.
func TestSweepGivesAPhoneWindowSeenNextToOtherBytesItsOwnResult(t *testing.T) {
	type result struct {
		value  string
		counts sweep.Counts
		keep   string // the bytes that stay as they are
	}
	pairs := [][2]result{
		{
			{"a.+39 312 345 6789", sweep.Counts{Phone: 1}, "a.+39 "},
			{"5.+39 312 345 6789", sweep.Counts{}, "5.+39 312 345 6789"},
		},
		{
			{"+39 312 345 6789-", sweep.Counts{Phone: 1}, "+39 "},
			{"+39 312 345 6789-8.8.8.8", sweep.Counts{IP: 1}, "+39 312 345 6789-"},
		},
	}
	for _, pair := range pairs {
		for _, order := range [][2]int{{0, 1}, {1, 0}} {
			s, _ := newSweeper(t, pseudo.Realistic, "phone windows in context")
			before := "nothing"
			for _, i := range order {
				r := pair[i]
				got, c := s.Value(r.value, "", 0)
				if c != r.counts || !strings.HasPrefix(got, r.keep) || r.counts.Phone == 1 && got == r.value {
					t.Errorf("after %q: Value(%q) = %q, %+v; want %+v, starting with %q",
						before, r.value, got, c, r.counts, r.keep)
				}
				before = r.value
			}
		}
	}
}
