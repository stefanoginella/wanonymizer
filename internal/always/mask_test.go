package always_test

import (
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/always"
)

// M-006.AC-05, D-24 (review finding F-64): when every draw of an entry's
// filler holds an entry, the entry becomes its mask rather than stay:
// each letter and digit a character that is neither, of its length in
// bytes, in UTF-8 and in cp1252, and every other character kept.
func TestAnEntryThatEveryDrawKeepsIsMasked(t *testing.T) {
	r := always.New([]string{"Zorblex", "Café 42"}, func(e string, _ int) string { return e })
	for _, c := range []struct {
		name, in, want string
		latin1         bool
	}{
		{"UTF-8", "Zorblex and café 42.", "******* and ***· **.", false},
		{"cp1252", "Zorblex and caf\xe9 42.", "******* and ***\xb7 **.", true},
	} {
		got, n := r.ReplaceIn([]byte(c.in), c.latin1)
		if string(got) != c.want || n != 2 {
			t.Errorf("%s: ReplaceIn(%q) = %q, %d; want %q, 2", c.name, c.in, got, n, c.want)
		}
	}
}
