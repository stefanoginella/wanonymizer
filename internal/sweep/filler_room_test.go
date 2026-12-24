package sweep_test

import (
	"fmt"
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/pseudo"
	"github.com/stefanoginella/wanonymizer/internal/sweep"
)

// Q-016.AC-01, Q-016.AC-03: a column needs a record of its fillers where
// its length or a key's prefix holds less than a whole filler of 16
// characters, and only there.
func TestFillerRoomIsForPrefixesAndColumnsShorterThanAFiller(t *testing.T) {
	for _, c := range []struct {
		prefix, limit int
		room          bool
	}{
		{0, 0, false}, {1, 0, true}, {15, 0, true}, {16, 0, false}, {191, 0, false},
		{0, 1, true}, {0, 15, true}, {0, 16, false}, {15, 16, true}, {16, 15, true}, {16, 64, false},
	} {
		if got := sweep.NewFillerRoom(c.prefix, c.limit) != nil; got != c.room {
			t.Errorf("a key on %d characters of a column of %d (0 for all, no limit): room %v, want %v", c.prefix, c.limit, got, c.room)
		}
	}
}

// Q-016.AC-01, Q-016.AC-03 (Q-016 F-02, F-14): in a char(2) column with a
// key on its first character, the first 32 of 1,024 originals get fillers
// that differ in that character, and all 1,024 get fillers that differ as
// whole values, as the column has room for that many. An original keeps its
// filler when it comes again, also after the room is full.
func TestFillersFillAShortColumnUnderAPrefixKey(t *testing.T) {
	s, _ := newSweeper(t, pseudo.Realistic, "short column")
	f := sweep.Field{Path: []string{"api_token"}, Limit: 2, Unique: true, Room: sweep.NewFillerRoom(1, 2)}
	sweepAll := func() (fillers []string) {
		for i := range 1024 {
			v, _ := s.Sweep(fmt.Sprintf("scnry-%d", i), f)
			fillers = append(fillers, v)
		}
		return fillers
	}
	fillers := sweepAll()
	prefixes, whole := map[string]bool{}, map[string]bool{}
	for i, v := range fillers {
		if i < 32 {
			prefixes[v[:1]] = true
		}
		whole[v] = true
	}
	if len(prefixes) != 32 || len(whole) != 1024 {
		t.Errorf("%d first characters in the first 32 fillers and %d fillers in 1,024, want 32 and 1,024", len(prefixes), len(whole))
	}
	for i, v := range sweepAll() {
		if v != fillers[i] {
			t.Fatalf("original %d = %q, then %q, want one filler", i, fillers[i], v)
		}
	}
}

// Q-003.AC-01 (Q-016 F-04): a filler that --strict draws equals no other
// filler of the run, also in columns of one character, whose fillers come
// from a room of each swept column: 10 of --strict and the 40 of two swept
// columns, then 5 more in a column that has no room left. Then no filler is
// left for --strict.
func TestStrictFillersEqualNoFillerOfAShortSweptColumn(t *testing.T) {
	s, _ := newSweeper(t, pseudo.Realistic, "strict filler")
	strict := map[string]bool{}
	for range 10 {
		v, ok := s.KeyFiller(1)
		if !ok || strict[v] {
			t.Fatalf("--strict filler %q, %v: want a free one, as 32 fit", v, ok)
		}
		strict[v] = true
	}
	for column, n := range []int{20, 22 + 5} {
		f := sweep.Field{Path: []string{"api_token"}, Limit: 1, Unique: true, Room: sweep.NewFillerRoom(0, 1)}
		seen := map[string]bool{}
		for i := range n {
			v, _ := s.Sweep(fmt.Sprintf("scnry-%d-%d", column, i), f)
			if strict[v] || seen[v] && i < 22 {
				t.Errorf("column %d, value %d = %q, which --strict or an earlier value of the column has", column, i, v)
			}
			seen[v] = true
		}
	}
	if v, ok := s.KeyFiller(1); ok {
		t.Errorf("--strict filler %q, want none, as every one is taken", v)
	}
}
