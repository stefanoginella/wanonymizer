package sweep_test

import (
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/pseudo"
	"github.com/stefanoginella/wanonymizer/internal/sweep"
)

// M-004 F-74: in a UNIQUE column, two distinct originals must not get one
// replacement (D-29), else the import fails on a duplicate key.
func TestUniqueColumnTokenOnlyValuesStayDistinct(t *testing.T) {
	s, _ := newSweeper(t, pseudo.Realistic, "f74 token")
	a := "sk_" + "test_" + "FakeScnryEq9K1lT2VNjfYGvf0ho82ReC"
	b := "ghp_" + "FakeScnrymvK9Q6A7QEWqayCOv4cxGjEXw1n"
	f := sweep.Field{Path: []string{"ref"}, Limit: 64, Unique: true}
	ra, ca := s.Sweep(a, f)
	rb, cb := s.Sweep(b, f)
	t.Logf("a -> %q %+v; b -> %q %+v", ra, ca, rb, cb)
	if ra == rb {
		t.Fatalf("two distinct originals in a UNIQUE column got one replacement %q", ra)
	}
}

// M-004 F-74, the same for two emails whose replacements do not fit the
// column.
func TestUniqueColumnEmailThatDoesNotFitStaysDistinct(t *testing.T) {
	s, _ := newSweeper(t, pseudo.Realistic, "f74 fit")
	a := "a@scnry1.io"
	b := "b@scnry2.io"
	f := sweep.Field{Path: []string{"ref"}, Limit: 11, Unique: true}
	ra, ca := s.Sweep(a, f)
	rb, cb := s.Sweep(b, f)
	t.Logf("a -> %q %+v; b -> %q %+v", ra, ca, rb, cb)
	if ra == rb {
		t.Fatalf("two distinct originals in a UNIQUE column got one replacement %q", ra)
	}
}
