package always_test

import (
	"fmt"
	"strconv"
	"strings"
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/always"
	"github.com/stefanoginella/wanonymizer/internal/pseudo"
	"github.com/stefanoginella/wanonymizer/internal/testutil"
)

// M-006.AC-05, D-07 (risk: a rewritten value breaks the dump): the
// edges of the always list's matching that the golden fixture does not
// hold. Inside a JSON value the entries are matched in its decoded
// strings: a JSON escape next to an entry is the character that it
// writes (a curly quote or a line end parts words, an é joins them), and
// an entry written with \u escapes inside JSON inside a serialized value
// becomes its filler, written with \u escapes as the string was (M-006
// D-20: its non-ASCII letter is one too), with the s: length kept. Where
// two entries start at one byte, the longer one is replaced.
func TestAlwaysEntriesInJSONSerializedAndOverlappingForms(t *testing.T) {
	g, err := pseudo.New(testutil.SeededReader("always edges"), pseudo.Realistic, pseudo.LocaleEN)
	if err != nil {
		t.Fatalf("pseudo.New: %v", err)
	}
	r := always.New([]string{"Zorblex", "Maison Éclat", "zorblex shop"}, g.Always)
	zorblex, maison, shop := g.Always("zorblex", 0), g.Always("Maison Éclat", 0), g.Always("Zorblex Shop", 0)
	// maisonU is maison as a JSON string with \u escapes writes it.
	maisonU := strings.Trim(strconv.QuoteToASCII(maison), `"`)
	inner := `{"by":"Maison \u00c9clat"}`
	newInner := `{"by":"` + maisonU + `"}`
	cases := []struct {
		name, in, want string
		n              int
	}{
		{
			name: "JSON escapes beside an entry",
			in:   `{"a":"\u201cZorblex\u201d","b":"Zorblex\u00e9","c":"line\nZORBLEX"}`,
			want: `{"a":"\u201c` + zorblex + `\u201d","b":"Zorblex\u00e9","c":"line\n` + zorblex + `"}`,
			n:    2,
		},
		{
			name: "JSON with an escaped entry inside a serialized value",
			in:   fmt.Sprintf(`a:1:{s:4:"json";s:%d:"%s";}`, len(inner), inner),
			want: fmt.Sprintf(`a:1:{s:4:"json";s:%d:"%s";}`, len(newInner), newInner),
			n:    1,
		},
		{
			name: "JSON inside a JSON string",
			in:   `{"inner":"{\"by\":\"maison \\u00c9clat\"}"}`,
			want: `{"inner":"{\"by\":\"` + strings.ReplaceAll(maisonU, `\`, `\\`) + `\"}"}`,
			n:    1,
		},
		{
			name: "two entries that start at one byte",
			in:   "Zorblex Shop, then zorblex",
			want: shop + ", then " + zorblex,
			n:    2,
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got, n := r.Replace([]byte(c.in))
			if string(got) != c.want || n != c.n {
				t.Errorf("Replace(%q) = %q, %d\nwant %q, %d", c.in, got, n, c.want, c.n)
			}
		})
	}
}
