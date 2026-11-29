package pseudo

import (
	"cmp"
	"fmt"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"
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
// and golang.org/x/text would be a new module: the letters outside these
// blocks fold through foldCompat, which scripts/gen-fold-table.py makes
// from these runs and Python's NFKD.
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
		// turned delta (which the unicode collations read as "zw"), Ǝ,
		// schwa, Ɛ, Ƒ ƒ, Ɠ, gamma, ƕ, iota, Ɨ, Ƙ ƙ, ƚ, lambda with stroke,
		// Ɯ, Ɲ ƞ, Ɵ Ơ ơ, Ƣ ƣ, Ƥ ƥ, yr, tone two, esh, reversed esh loop,
		// ƫ Ƭ ƭ Ʈ, Ư ư, upsilon, Ʋ, Ƴ ƴ, Ƶ ƶ.
		{4, "b"}, {2, ""}, {1, "o"}, {2, "c"}, {4, "d"}, {1, "zw"}, {1, "e"}, {1, ""}, {1, "e"}, {2, "f"},
		{1, "g"}, {1, ""}, {1, "hv"}, {1, ""}, {1, "i"}, {2, "k"}, {1, "l"}, {1, ""}, {1, "m"}, {2, "n"},
		{3, "o"}, {2, "oi"}, {2, "p"}, {5, ""}, {4, "t"}, {2, "u"}, {1, ""},
		{1, "v"}, {2, "y"}, {2, "z"},
		// U+01B7: ezh and its forms, two with stroke, tone five, inverted
		// glottal stop with stroke (read as "ts"), wynn, the four clicks;
		// Ǆ ǅ ǆ, Ǉ ǈ ǉ, Ǌ ǋ ǌ, Ǎ ǎ, Ǐ ǐ, Ǒ ǒ, Ǔ to ǜ, ǝ, Ǟ to ǡ, Ǣ ǣ, Ǥ to ǧ,
		// Ǩ ǩ, Ǫ to ǭ, ezh with caron, ǰ, Ǳ ǲ ǳ, Ǵ ǵ, Ƕ, wynn, Ǹ ǹ, Ǻ ǻ,
		// Ǽ ǽ, Ǿ ǿ.
		{7, ""}, {1, "ts"}, {5, ""}, {3, "dz"}, {3, "lj"}, {3, "nj"}, {2, "a"}, {2, "i"}, {2, "o"}, {10, "u"},
		{1, "e"}, {4, "a"}, {2, "ae"}, {4, "g"}, {2, "k"}, {4, "o"}, {2, ""}, {1, "j"}, {3, "dz"}, {2, "g"}, {1, "hv"}, {1, ""},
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

// inBlocks reports whether r is a code point of foldBlocks.
func inBlocks(r rune) bool {
	for _, block := range foldBlocks {
		if r >= block.first && r <= block.last {
			return true
		}
	}
	return false
}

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

// compatFold is a code point of foldCompat and its ASCII fold.
type compatFold struct {
	r rune
	s string
}

// singleByteCharset is a charset of singleByteCharsets: its MySQL name
// and the code point of each byte 0x80 to 0xFF.
type singleByteCharset struct {
	name string
	high [128]rune
}

// The generated tables of fold_table.go must be in code point order,
// hold only ASCII folds, and leave ASCII and foldBlocks to the hand
// runs; a byte above 0x7F must not read as ASCII.
func init() {
	for i, c := range foldCompat {
		if i > 0 && foldCompat[i-1].r >= c.r || c.r < utf8.RuneSelf || inBlocks(c.r) ||
			c.s == "" || strings.Trim(c.s, "abcdefghijklmnopqrstuvwxyz0123456789 ") != "" {
			panic(fmt.Sprintf("pseudo: foldCompat is out of order or not ASCII at U+%04X", c.r))
		}
	}
	for i, r := range foldIgnored {
		if i > 0 && foldIgnored[i-1] >= r || r < utf8.RuneSelf || inBlocks(r) {
			panic(fmt.Sprintf("pseudo: foldIgnored is out of order at U+%04X", r))
		}
		if _, ok := foldCompatOf(r); ok {
			panic(fmt.Sprintf("pseudo: U+%04X is in foldIgnored and foldCompat", r))
		}
	}
	for _, c := range singleByteCharsets {
		for b, r := range c.high {
			if r < utf8.RuneSelf && r != '?' {
				panic(fmt.Sprintf("pseudo: %s reads byte 0x%02X as ASCII", c.name, b+0x80))
			}
		}
	}
}

// foldCompatOf returns the fold of r in foldCompat.
func foldCompatOf(r rune) (string, bool) {
	i, ok := slices.BinarySearchFunc(foldCompat[:], r, func(c compatFold, r rune) int { return cmp.Compare(c.r, r) })
	if !ok {
		return "", false
	}
	return foldCompat[i].s, true
}

// foldRune returns the fold of r, of its lower case, or of its upper
// case, in foldBlocks or foldCompat, so that a letter whose case partner
// is in them, such as ɓ of Ɓ, folds too.
func foldRune(r rune) (string, bool) {
	for _, c := range [...]rune{r, unicode.ToLower(r), unicode.ToUpper(r)} {
		if base, ok := foldBase(c); ok {
			return base, true
		}
		if s, ok := foldCompatOf(c); ok {
			return s, true
		}
	}
	return "", false
}

// letterReading is how a family of collations reads the letters that it
// reads as other ASCII than foldBlocks and foldCompat give: each such
// letter, in lower case, and that ASCII.
type letterReading map[rune]string

// letterReadings are the readings of letters of the latin1 and utf8mb4
// collations, as WEIGHT_STRING gives them on MariaDB 11.8 and as MySQL
// shares them. The first, with no letter, is that of the unicode
// collations (utf8mb4_unicode_ci, utf8mb4_unicode_520_ci,
// utf8mb4_0900_ai_ci, utf8mb4_uca1400_ai_ci) and of each other
// collation that reads no letter otherwise. A letter that a collation
// reads as no ASCII at all, such as the Swedish å, is folded as the
// unicode collations read it: a fold too many costs a redraw.
var letterReadings = [...]letterReading{
	nil,
	// utf8mb4_general_ci reads ß as "s"; latin1_german1_ci reads ß as
	// "s" and æ as "a", latin1_spanish_ci æ as "a".
	{'ß': "s", 'æ': "a"},
	// The Swedish collations (utf8mb4_swedish_ci, utf8mb4_sv_0900_ai_ci,
	// utf8mb4_uca1400_swedish_ai_ci), latin1_swedish_ci, and
	// latin1_danish_ci read ü as y.
	{'ü': "y"},
	// The Danish collations (utf8mb4_danish_ci, utf8mb4_da_0900_ai_ci,
	// utf8mb4_uca1400_danish_ai_ci) read ü and ű as y and å as "aa".
	{'ü': "y", 'ű': "y", 'å': "aa"},
	// The German phone-book collations (utf8mb4_german2_ci,
	// utf8mb4_de_pb_0900_ai_ci, utf8mb4_uca1400_german2_ai_ci,
	// latin1_german2_ci) read ä, ö, and ü as "ae", "oe", and "ue".
	{'ä': "ae", 'ö': "oe", 'ü': "ue"},
}

// asciiReading is the reading of the collations that read two ASCII
// spellings as one: the Lithuanian ones read y as i and "ch" as "c", and
// the Latin ones (utf8mb4_roman_ci, utf8mb4_la_0900_ai_ci) j as i and v
// as u. It applies to a fold of the unicode reading, which they share for
// every other letter.
var asciiReading = strings.NewReplacer("ch", "c", "y", "i", "j", "i", "v", "u")

// asciiRead is the number of asciiReading, after those of letterReadings.
const asciiRead = len(letterReadings)

// composed writes each letter of letterReadings that is written as its
// base letter and a combining mark as one letter, for a collation that
// reads the two as that letter.
var composed = strings.NewReplacer(
	"ä", "ä", "Ä", "Ä", "ö", "ö", "Ö", "Ö", "ü", "ü", "Ü", "Ü",
	"ű", "ű", "Ű", "Ű", "å", "å", "Å", "Å",
)

// reads reports whether l reads a letter of s.
func (l letterReading) reads(s string) bool {
	for _, r := range s {
		if _, ok := l[unicode.ToLower(r)]; ok {
			return true
		}
	}
	return false
}

// byteReadings returns the readings of a display name's bytes, which are
// characters of the dump's charset: as UTF-8 when they are valid UTF-8,
// and as each charset of singleByteCharsets, since the run does not
// follow which charset the dump declares. An ASCII name reads the same
// in each.
func byteReadings(s string) []string {
	if isASCII(s) {
		return []string{s}
	}
	r := make([]string, 0, 1+len(singleByteCharsets))
	if utf8.ValidString(s) {
		r = append(r, s)
	}
	for i := range singleByteCharsets {
		r = append(r, singleByteCharsets[i].decode(s))
	}
	return r
}

// decode returns the characters of s's bytes in c, as UTF-8.
func (c *singleByteCharset) decode(s string) string {
	var b strings.Builder
	b.Grow(2 * len(s))
	for i := 0; i < len(s); i++ {
		if s[i] < utf8.RuneSelf {
			b.WriteByte(s[i])
		} else {
			b.WriteRune(c.high[s[i]-0x80])
		}
	}
	return b.String()
}

// nameFold is a fold of a display name under one reading: an index into
// letterReadings, or asciiRead.
type nameFold struct {
	reading int
	fold    string
}

// nameFolds holds a display name as the collations can read it: its
// folds under each reading of its bytes and each reading of letters,
// without repeats. Only a non-empty ASCII fold is kept: a replacement is
// ASCII, so it can fold as no other, and a name with no fold left is
// never a replacement.
type nameFolds []nameFold

// foldNames returns the folds of a display name's bytes.
func foldNames(s string) nameFolds {
	var f nameFolds
	for _, d := range byteReadings(s) {
		f.add(0, foldName(d))
		f.add(asciiRead, foldNameAs(d, asciiRead))
		c := composed.Replace(d)
		for k := 1; k < len(letterReadings); k++ {
			if letterReadings[k].reads(d) {
				f.add(k, foldNameAs(d, k))
			}
			if c != d && letterReadings[k].reads(c) {
				f.add(k, foldNameAs(c, k))
			}
		}
	}
	return f
}

// add keeps the fold of a reading, unless it is empty, not ASCII, or
// kept already.
func (f *nameFolds) add(reading int, fold string) {
	if fold == "" || !isASCII(fold) || slices.Contains(*f, nameFold{reading, fold}) {
		return
	}
	*f = append(*f, nameFold{reading, fold})
}

// same reports whether the replacement v, which is ASCII, folds as f's
// display name under one of f's readings, so that a collation can read
// v and that name as one name.
func (f nameFolds) same(v string) bool {
	var folds [asciiRead + 1]string
	var done [asciiRead + 1]bool
	for _, e := range f {
		if !done[e.reading] {
			folds[e.reading], done[e.reading] = foldNameAs(v, e.reading), true
		}
		if folds[e.reading] == e.fold {
			return true
		}
	}
	return false
}

// foldName returns a display name as the unicode collations compare it
// (D-40, D-46).
func foldName(s string) string {
	return foldNameAs(s, 0)
}

// foldAs returns a display name as the collations of a reading compare it
// (D-40, D-46): the spaces around it trimmed, each Unicode space in it an
// ASCII space, the zero-width, format, and control characters and the
// others that the collations ignore dropped, the letters with diacritics,
// variant, or compatibility forms folded to ASCII, the combining and
// enclosing marks dropped, and the rest in lower case.
func foldNameAs(s string, reading int) string {
	if reading == asciiRead {
		return asciiReading.Replace(foldNameAs(s, 0))
	}
	over := letterReadings[reading]
	var b strings.Builder
	b.Grow(len(s))
	for _, r := range s {
		if r < utf8.RuneSelf {
			switch {
			case unicode.IsSpace(r):
				b.WriteByte(' ')
			case !unicode.IsControl(r):
				b.WriteRune(unicode.ToLower(r))
			}
			continue
		}
		switch {
		case unicode.IsSpace(r):
			// Such as U+00A0, U+2000 to U+200A, U+202F, U+205F, U+3000.
			b.WriteByte(' ')
			continue
		case unicode.Is(unicode.Cf, r) || unicode.IsControl(r):
			// Such as U+200B, U+00AD, U+2060, U+FEFF, or U+0085.
			continue
		}
		if _, ok := slices.BinarySearch(foldIgnored[:], r); ok {
			// Such as the Arabic tatweel U+0640.
			continue
		}
		if o, ok := over[unicode.ToLower(r)]; ok {
			b.WriteString(o)
			continue
		}
		if base, ok := foldRune(r); ok {
			b.WriteString(base)
			continue
		}
		if unicode.In(r, unicode.Mn, unicode.Me) {
			// A combining mark, such as the accent of "a" + U+0301, or an
			// enclosing one, such as U+20DD.
			continue
		}
		b.WriteRune(unicode.ToLower(r))
	}
	// Trimmed last, so that a space next to a dropped character at an
	// end goes too.
	return strings.TrimSpace(b.String())
}

// isASCII reports whether s is ASCII.
func isASCII(s string) bool {
	for i := 0; i < len(s); i++ {
		if s[i] >= utf8.RuneSelf {
			return false
		}
	}
	return true
}
