package pseudo

import (
	"fmt"
	"strings"
	"unicode"
)

// foldRun is a run of n code points with one base letter; "" keeps the
// characters, which have no ASCII base letter (× and ÷, a schwa, an
// ezh, a click letter).
type foldRun struct {
	n    int
	base string
}

// foldBlocks are the Latin letters with diacritics or variant forms
// that the WordPress collations (utf8mb4_unicode_ci,
// utf8mb4_unicode_520_ci, utf8mb4_0900_ai_ci, utf8mb4_general_ci) can
// compare equal to ASCII letters, in runs of equal base letters, lower
// case. A letter that a collation may or may not equate with its base
// is folded: a fold too many costs a redraw, a fold too few can give
// back an original. The standard library has no Unicode normalization,
// and golang.org/x/text would be a new module. The fullwidth letters
// U+FF21 to U+FF5A fold in foldRune.
var foldBlocks = []struct {
	first, last rune
	runs        []foldRun
}{
	{0x00C0, 0x017F, []foldRun{
		// Latin-1 Supplement, U+00C0 to U+00DF, then U+00E0 to U+00FF.
		{6, "a"}, {1, "ae"}, {1, "c"}, {4, "e"}, {4, "i"}, {1, "d"}, {1, "n"}, {5, "o"}, {1, ""}, {1, "o"},
		{4, "u"}, {1, "y"}, {1, "th"}, {1, "ss"},
		{6, "a"}, {1, "ae"}, {1, "c"}, {4, "e"}, {4, "i"}, {1, "d"}, {1, "n"}, {5, "o"}, {1, ""}, {1, "o"},
		{4, "u"}, {1, "y"}, {1, "th"}, {1, "y"},
		// Latin Extended-A, U+0100 to U+017F.
		{6, "a"}, {8, "c"}, {4, "d"}, {10, "e"}, {8, "g"}, {4, "h"}, {10, "i"}, {2, "ij"}, {2, "j"}, {3, "k"},
		{10, "l"}, {7, "n"}, {2, "n"}, {6, "o"}, {2, "oe"}, {6, "r"}, {8, "s"}, {6, "t"}, {12, "u"}, {2, "w"},
		{3, "y"}, {6, "z"}, {1, "s"},
	}},
	{0x0180, 0x024F, []foldRun{
		// Latin Extended-B. U+0180: ƀ Ɓ Ƃ ƃ, tone six, Ɔ, Ƈ ƈ, Ɖ Ɗ Ƌ ƌ,
		// turned delta, Ǝ, schwa, Ɛ, Ƒ ƒ, Ɠ, gamma, ƕ, iota, Ɨ, Ƙ ƙ, ƚ,
		// lambda with stroke, Ɯ, Ɲ ƞ, Ɵ Ơ ơ, Ƣ ƣ, Ƥ ƥ, yr, tone two,
		// esh, reversed esh loop, ƫ Ƭ ƭ Ʈ, Ư ư, upsilon, Ʋ, Ƴ ƴ, Ƶ ƶ.
		{4, "b"}, {2, ""}, {1, "o"}, {2, "c"}, {4, "d"}, {1, ""}, {1, "e"}, {1, ""}, {1, "e"}, {2, "f"},
		{1, "g"}, {1, ""}, {1, "hv"}, {1, ""}, {1, "i"}, {2, "k"}, {1, "l"}, {1, ""}, {1, "m"}, {2, "n"},
		{3, "o"}, {2, "oi"}, {2, "p"}, {5, ""}, {4, "t"}, {2, "u"}, {1, ""},
		{1, "v"}, {2, "y"}, {2, "z"},
		// U+01B7: ezh and its forms, two with stroke, tone five,
		// glottal stop, wynn, the four clicks; Ǆ ǅ ǆ, Ǉ ǈ ǉ, Ǌ ǋ ǌ,
		// Ǎ ǎ, Ǐ ǐ, Ǒ ǒ, Ǔ to ǜ, ǝ, Ǟ to ǡ, Ǣ ǣ, Ǥ to ǧ, Ǩ ǩ, Ǫ to ǭ,
		// ezh with caron, ǰ, Ǳ ǲ ǳ, Ǵ ǵ, Ƕ, wynn, Ǹ ǹ, Ǻ ǻ, Ǽ ǽ, Ǿ ǿ.
		{13, ""}, {3, "dz"}, {3, "lj"}, {3, "nj"}, {2, "a"}, {2, "i"}, {2, "o"}, {10, "u"}, {1, "e"}, {4, "a"},
		{2, "ae"}, {4, "g"}, {2, "k"}, {4, "o"}, {2, ""}, {1, "j"}, {3, "dz"}, {2, "g"}, {1, "hv"}, {1, ""},
		{2, "n"}, {2, "a"}, {2, "ae"}, {2, "o"},
		// U+0200: the double graves and inverted breves of a e i o r u,
		// Ș ș, Ț ț, yogh, Ȟ ȟ, Ƞ, ȡ, Ȣ ȣ, Ȥ ȥ, Ȧ ȧ, Ȩ ȩ, Ȫ to ȱ, Ȳ ȳ,
		// ȴ, ȵ, ȶ, ȷ, ȸ, ȹ, Ⱥ, Ȼ ȼ, Ƚ, Ⱦ, ȿ, ɀ, glottal stop, Ƀ, Ʉ, Ʌ,
		// Ɇ ɇ, Ɉ ɉ, Ɋ ɋ, Ɍ ɍ, Ɏ ɏ.
		{4, "a"}, {4, "e"}, {4, "i"}, {4, "o"}, {4, "r"}, {4, "u"}, {2, "s"}, {2, "t"}, {2, ""}, {2, "h"},
		{1, "n"}, {1, "d"}, {2, "ou"}, {2, "z"}, {2, "a"}, {2, "e"}, {8, "o"}, {2, "y"}, {1, "l"}, {1, "n"},
		{1, "t"}, {1, "j"}, {1, "db"}, {1, "qp"}, {1, "a"}, {2, "c"}, {1, "l"}, {1, "t"}, {1, "s"}, {1, "z"},
		{2, ""}, {1, "b"}, {1, "u"}, {1, "v"}, {2, "e"}, {2, "j"}, {2, "q"}, {2, "r"}, {2, "y"},
	}},
	{0x1E00, 0x1EFF, []foldRun{
		// Latin Extended Additional, U+1E00 to U+1E95: the letters with
		// dots, lines, rings, circumflexes, tildes, and breves below or
		// above, a to z.
		{2, "a"}, {6, "b"}, {2, "c"}, {10, "d"}, {10, "e"}, {2, "f"}, {2, "g"}, {10, "h"}, {4, "i"}, {6, "k"},
		{8, "l"}, {6, "m"}, {8, "n"}, {8, "o"}, {4, "p"}, {8, "r"}, {10, "s"}, {8, "t"}, {10, "u"}, {4, "v"},
		{10, "w"}, {4, "x"}, {2, "y"}, {6, "z"},
		// U+1E96: ẖ, ẗ, ẘ, ẙ, ẚ, the long s forms, ẞ, delta.
		{1, "h"}, {1, "t"}, {1, "w"}, {1, "y"}, {1, "a"}, {3, "s"}, {1, "ss"}, {1, ""},
		// U+1EA0: Vietnamese Ạ to ặ, Ẹ to ệ, Ỉ to ị, Ọ to ợ, Ụ to ự,
		// Ỳ to ỹ; then the Middle Welsh ll and v, and Ỿ ỿ.
		{24, "a"}, {16, "e"}, {4, "i"}, {24, "o"}, {14, "u"}, {8, "y"}, {2, "ll"}, {2, "v"}, {2, "y"},
	}},
}

// foldTables holds the base letter of each code point of foldBlocks,
// by block and by code point minus the block's first.
var foldTables = func() [][]string {
	tables := make([][]string, len(foldBlocks))
	for b, block := range foldBlocks {
		var t []string
		for _, r := range block.runs {
			for range r.n {
				t = append(t, r.base)
			}
		}
		if len(t) != int(block.last-block.first+1) {
			panic(fmt.Sprintf("pseudo: fold runs do not cover U+%04X to U+%04X", block.first, block.last))
		}
		tables[b] = t
	}
	return tables
}()

// foldBase returns the base letter of r in foldBlocks, and false when r
// has none.
func foldBase(r rune) (string, bool) {
	for b, block := range foldBlocks {
		if r >= block.first && r <= block.last {
			base := foldTables[b][r-block.first]
			return base, base != ""
		}
	}
	return "", false
}

// foldRune returns the base letter of r, of its lower case, or of its
// upper case, so that a letter outside foldBlocks whose case partner is
// in them, such as ɓ of Ɓ or the Ångström sign of å, folds too; and the
// fullwidth letters fold to ASCII.
func foldRune(r rune) (string, bool) {
	for _, c := range [...]rune{r, unicode.ToLower(r), unicode.ToUpper(r)} {
		switch {
		case c >= 'Ａ' && c <= 'Ｚ':
			return string('a' + c - 'Ａ'), true
		case c >= 'ａ' && c <= 'ｚ':
			return string('a' + c - 'ａ'), true
		}
		if base, ok := foldBase(c); ok {
			return base, true
		}
	}
	return "", false
}

// sharpS holds the readings of ß, one per WordPress collation family:
// "ss" under utf8mb4_unicode_ci, utf8mb4_unicode_520_ci, and
// utf8mb4_0900_ai_ci, and "s" under utf8mb4_general_ci. A collation reads
// each ß of both names alike, so two names are one name when they fold
// alike under one reading. No other letter of foldBlocks has a
// general_ci weight that is an ASCII letter other than its base.
var sharpS = [...]string{"ss", "s"}

// nameFolds holds a display name as foldName folds it under each reading
// of sharpS.
type nameFolds [len(sharpS)]string

// foldNames returns the folds of a display name under each reading.
func foldNames(s string) nameFolds {
	var f nameFolds
	for i, sharp := range sharpS {
		f[i] = foldNameAs(s, sharp)
	}
	return f
}

// same reports whether the display name v folds as f under one reading,
// so that a WordPress collation can read v and f's name as one name.
func (f nameFolds) same(v string) bool {
	for i, sharp := range sharpS {
		if foldNameAs(v, sharp) == f[i] {
			return true
		}
	}
	return false
}

// foldName returns a display name as the unicode collations of
// WordPress compare it (D-40), ß read as "ss".
func foldName(s string) string {
	return foldNameAs(s, sharpS[0])
}

// foldNameAs returns a display name as the WordPress collations compare
// it (D-40), ß read as sharp: the spaces around it trimmed, each Unicode
// space in it an ASCII space, the zero-width, format, and control
// characters that the collations ignore dropped, the Latin letters with
// diacritics or variant forms folded to their base letters, the
// combining accents dropped, and the rest in lower case.
func foldNameAs(s, sharp string) string {
	var b strings.Builder
	b.Grow(len(s))
	for _, r := range s {
		switch {
		case unicode.IsSpace(r):
			// Such as U+00A0, U+2000 to U+200A, U+202F, U+205F, U+3000.
			b.WriteByte(' ')
			continue
		case r == 'ß':
			b.WriteString(sharp)
			continue
		case unicode.Is(unicode.Cf, r) || unicode.IsControl(r):
			// Such as U+200B, U+00AD, U+2060, U+FEFF, or U+0001.
			continue
		}
		if base, ok := foldRune(r); ok {
			b.WriteString(base)
			continue
		}
		if unicode.Is(unicode.Mn, r) {
			// A combining mark, such as the accent of "a" + U+0301.
			continue
		}
		b.WriteRune(unicode.ToLower(r))
	}
	// Trimmed last, so that a space next to a dropped character at an
	// end goes too.
	return strings.TrimSpace(b.String())
}
