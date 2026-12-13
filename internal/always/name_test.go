package always_test

import (
	"strings"
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/always"
)

// M-006.AC-07 (risk: an original in a log or error): a name that the
// report prints holds no entry, in any ASCII case, whole word or not:
// inside a longer word it gets the entry's filler; where two entries
// overlap, or an entry is in a latin1 (cp1252) name, its bytes are
// masked, so the name keeps its length.
func TestANameThatTheReportPrintsHoldsNoEntry(t *testing.T) {
	fill := func(e string, _ int) string { return strings.Repeat("Q", len(e)) }
	r := always.New([]string{"Zorblex", "blexcorp", "Café"}, fill)
	for _, c := range []struct{ name, want string }{
		{"zorblex_banner", "QQQQQQQ_banner"},
		{"key ZORBLEX-* for x", "key QQQQQQQ-* for x"},
		{"zorblexcorp_id", "***********_id"},
		{"caf\xe9_menu", "****_menu"},
		{"acme_banner", "acme_banner"},
	} {
		if got := r.Name(c.name); got != c.want {
			t.Errorf("Name(%q) = %q, want %q", c.name, got, c.want)
		}
	}
}
