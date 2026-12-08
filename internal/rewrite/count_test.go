package rewrite_test

import (
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/rewrite"
)

// M-010 D-22: a string that a rule's Count, or a walk's LeafCount,
// counts in another length than its bytes gets that length in its s:,
// and each serialized string around it counts the difference too; the
// strings that no one changed keep theirs.
func TestRewriteWritesTheCountOfAReplacedString(t *testing.T) {
	const (
		value = "a:2:{s:4:\"name\";s:4:\"Jean\";s:4:\"form\";s:28:\"a:1:{s:4:\"name\";s:4:\"Jean\";}\";}"
		want  = "a:2:{s:4:\"name\";s:4:\"Zo\xe9\";s:4:\"form\";s:28:\"a:1:{s:4:\"name\";s:4:\"Zo\xe9\";}\";}"
	)
	name := func([]byte) []byte { return []byte("Zo\xe9") }
	count := func(b []byte) int { return len(b) + 1 } // é takes 2 bytes in UTF-8

	rules := []rewrite.Rule{{Path: "name", Replace: name, Count: count}, {Path: "form.name", Replace: name, Count: count}}
	got, err := rewrite.Rewrite([]byte(value), rules)
	if err != nil || string(got) != want {
		t.Errorf("Rewrite with Count = %q, %v; want %q", got, err, want)
	}

	leaf := func(_ []string, old []byte) ([]byte, int) {
		b := name(old)
		return b, count(b)
	}
	got, err = rewrite.WalkWith([]byte(value), rewrite.Visitor{LeafCount: leaf})
	if err != nil || string(got) != want {
		t.Errorf("WalkWith with LeafCount = %q, %v; want %q", got, err, want)
	}
}
