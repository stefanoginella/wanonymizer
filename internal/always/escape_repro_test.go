package always_test

import (
	"strings"
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/always"
)

// The escapes in v are literal backslash text, as Gutenberg writes block
// attributes into post_content.
func TestReproEscapedNeighbour(t *testing.T) {
	r := always.New([]string{"Zorblex"}, func(e string, n int) string { return "Qwertyu" })
	v := `<!-- wp:acme/hero {"title":"\u003cstrong\u003eZorblex\u003c/strong\u003e","sub":"Hi\nZorblex team"} /--> Zorblex`
	out, n := r.Replace([]byte(v))
	t.Logf("out=%q n=%d", out, n)
	if n != 3 || strings.Contains(string(out), "Zorblex") {
		t.Fatalf("want 3 replaced and no Zorblex left, got n=%d out=%s", n, out)
	}
}
