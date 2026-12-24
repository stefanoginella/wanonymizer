package sweep_test

import (
	"fmt"
	"testing"
	"time"

	"github.com/stefanoginella/wanonymizer/internal/pseudo"
	"github.com/stefanoginella/wanonymizer/internal/sweep"
)

// fillerRoomLimit is how long the sweep of a few short values may take: it
// takes less than a millisecond when the search for a free filler ends.
const fillerRoomLimit = 5 * time.Second

// Q-016 F-22: the search for a filler in a char(1) column ends also when
// the last free one of its 32 is a filler that --strict gave, which the
// column cannot take. With all 32 given by --strict, each search ends that
// way; with 20 given, the 13th of 20 originals finds none left, and its
// search ends that way in many runs. An original with no filler of its own
// then shares one, and only of the column's own while there are any.
func TestFillerSearchEndsWhenTheLastFreeOneIsAStrictFiller(t *testing.T) {
	for _, c := range []struct{ strict, values, seeds int }{{32, 1, 1}, {20, 20, 30}} {
		t.Run(fmt.Sprintf("%d strict fillers and %d values", c.strict, c.values), func(t *testing.T) {
			for seed := range c.seeds {
				s, _ := newSweeper(t, pseudo.Realistic, fmt.Sprintf("strict room %d", seed))
				strict := map[string]bool{}
				// One call can miss the last free fillers, as it draws at random.
				for range 1000 {
					if len(strict) == c.strict {
						break
					}
					if v, ok := s.KeyFiller(1); ok {
						strict[v] = true
					}
				}
				if len(strict) != c.strict {
					t.Fatalf("seed %d: %d strict fillers, want %d", seed, len(strict), c.strict)
				}

				done := make(chan []string, 1)
				go func() {
					f := sweep.Field{Path: []string{"api_token"}, Limit: 1, Unique: true, Room: sweep.NewFillerRoom(0, 1)}
					var fillers []string
					for i := range c.values {
						v, _ := s.Sweep(fmt.Sprintf("scnry-%d", i), f)
						fillers = append(fillers, v)
					}
					done <- fillers
				}()
				var fillers []string
				select {
				case fillers = <-done:
				case <-time.After(fillerRoomLimit):
					t.Fatalf("seed %d: the sweep of %d values did not end within %v", seed, c.values, fillerRoomLimit)
				}

				free, seen := 32-c.strict, map[string]bool{}
				for i, v := range fillers {
					if len(v) != 1 {
						t.Errorf("seed %d: value %d = %q, want a filler of 1 character", seed, i, v)
					}
					if free > 0 && strict[v] {
						t.Errorf("seed %d: value %d = %q, a filler of --strict", seed, i, v)
					}
					if i < free && seen[v] {
						t.Errorf("seed %d: value %d = %q, which an earlier value has", seed, i, v)
					}
					seen[v] = true
				}
			}
		})
	}
}
