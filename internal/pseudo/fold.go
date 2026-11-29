package pseudo

import (
	"strings"
	"unicode"
)

// foldRuns are the base letters of U+00C0 to U+017F, the accented
// letters of Latin-1 Supplement and Latin Extended-A, in runs of equal
// bases; "" keeps the character (× and ÷). The standard library has no
// Unicode normalization, and golang.org/x/text would be a new module.
var foldRuns = []struct {
	n    int
	base string
}{
	// U+00C0 to U+00DF, then U+00E0 to U+00FF.
	{6, "a"}, {1, "ae"}, {1, "c"}, {4, "e"}, {4, "i"}, {1, "d"}, {1, "n"}, {5, "o"}, {1, ""}, {1, "o"},
	{4, "u"}, {1, "y"}, {1, "th"}, {1, "ss"},
	{6, "a"}, {1, "ae"}, {1, "c"}, {4, "e"}, {4, "i"}, {1, "d"}, {1, "n"}, {5, "o"}, {1, ""}, {1, "o"},
	{4, "u"}, {1, "y"}, {1, "th"}, {1, "y"},
	// U+0100 to U+017F.
	{6, "a"}, {8, "c"}, {4, "d"}, {10, "e"}, {8, "g"}, {4, "h"}, {10, "i"}, {2, "ij"}, {2, "j"}, {3, "k"},
	{10, "l"}, {7, "n"}, {2, "n"}, {6, "o"}, {2, "oe"}, {6, "r"}, {8, "s"}, {6, "t"}, {12, "u"}, {2, "w"},
	{3, "y"}, {6, "z"}, {1, "s"},
}

const foldFirst, foldLast = 0xC0, 0x17F

// foldTable maps U+00C0 to U+017F, by code point minus foldFirst, to
// their base letters in lower case.
var foldTable = func() [foldLast - foldFirst + 1]string {
	var t [foldLast - foldFirst + 1]string
	i := 0
	for _, r := range foldRuns {
		for range r.n {
			t[i] = r.base
			i++
		}
	}
	if i != len(t) {
		panic("pseudo: foldRuns do not cover U+00C0 to U+017F")
	}
	return t
}()

// foldName returns a display name as the WordPress collations compare
// it (D-40): the spaces around it trimmed, the accented Latin letters
// folded to their base letters, the combining accents dropped, and the
// rest in lower case.
func foldName(s string) string {
	s = strings.TrimSpace(s)
	var b strings.Builder
	b.Grow(len(s))
	for _, r := range s {
		switch {
		case r >= foldFirst && r <= foldLast && foldTable[r-foldFirst] != "":
			b.WriteString(foldTable[r-foldFirst])
		case unicode.Is(unicode.Mn, r):
			// A combining mark, such as the accent of "a" + U+0301.
		default:
			b.WriteRune(unicode.ToLower(r))
		}
	}
	return b.String()
}
