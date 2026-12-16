package rewrite_test

import (
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/rewrite"
)

// The PHP whitespace around a serialized value, outer or inside a
// double-serialized string, is copied through unchanged (AC-06).
func TestRewriteKeepsWhitespaceAroundSerializedValue(t *testing.T) {
	cases := map[string]struct{ value, want string }{
		"outer leading and trailing": {" a:1:{i:0;s:5:\"admin\";}\n", " a:1:{i:0;s:1:\"x\";}\n"},
		"inner trailing newline":     {"s:23:\"a:1:{i:0;s:5:\"admin\";}\n\";", "s:19:\"a:1:{i:0;s:1:\"x\";}\n\";"},
	}
	for name, c := range cases {
		rules := []rewrite.Rule{{Path: "*", Replace: func([]byte) []byte { return []byte("x") }}}
		got, err := rewrite.Rewrite([]byte(c.value), rules)
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		if string(got) != c.want {
			t.Errorf("%s: got %q, want %q", name, got, c.want)
		}
	}
}
