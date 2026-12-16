package pseudo

import (
	"bytes"
	"strconv"
	"strings"
	"testing"
)

// F-58, D-40: a row's own display name that a WordPress collation reads
// as the draw gets another name: ß, which utf8mb4_general_ci compares
// equal to "s" and the unicode collations to "ss"; a Unicode space,
// which the unicode collations weigh as U+0020; and a zero-width or
// control character, which they ignore.
func TestRedrawFoldsEachCollationReadingOfTheName(t *testing.T) {
	var email, last string
	for i := range 100000 {
		email = "lisa" + strconv.Itoa(i) + "@mail.test"
		first, l, _ := strings.Cut(firstDraw(t, email), " ")
		if first == "Lisa" {
			last = l
			break
		}
	}
	if last == "" {
		t.Fatal("no draw with the first name Lisa")
	}
	draw := "Lisa " + last
	fullwidth := func(s string) string {
		return strings.Map(func(r rune) rune {
			switch {
			case r >= 'a' && r <= 'z':
				return r - 'a' + 'ａ'
			case r >= 'A' && r <= 'Z':
				return r - 'A' + 'Ａ'
			}
			return r
		}, s)
	}
	for name, own := range map[string]string{
		"sharp s as s":           "Lißa " + last,
		"ideographic space":      fullwidth("Lisa") + "\u3000" + fullwidth(last),
		"no-break space":         "Lisa\u00a0" + last,
		"figure space":           "Lisa\u2007" + last,
		"narrow no-break space":  "Lisa\u202f" + last,
		"medium math space":      "Lisa\u205f" + last,
		"zero-width space":       "Li\u200bsa " + last,
		"soft hyphen and joiner": "Lisa \u00ad\u2060" + last,
		"control character":      "Lisa\x01 " + last,
		"space before an end":    "Lisa " + last + " \u200b",
	} {
		t.Run(name, func(t *testing.T) {
			g, err := New(bytes.NewReader(make([]byte, 32)), Realistic, LocaleEN)
			if err != nil {
				t.Fatal(err)
			}
			u, err := g.User(Original{Login: "lisa", Email: email, DisplayName: own}, redrawLengths)
			if err != nil {
				t.Fatal(err)
			}
			if u.DisplayName == draw {
				t.Errorf("own display name %q got the equal draw %q back", own, u.DisplayName)
			}
		})
	}
}
