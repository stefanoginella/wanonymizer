package pseudo

import (
	"cmp"
	"fmt"
	"iter"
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

// compose returns the letter of letterReadings that base and mark write
// as a base letter and a combining mark, for a collation that reads the
// two as that letter.
func compose(base, mark rune) (rune, bool) {
	switch mark {
	case 0x0308: // combining diaeresis
		switch base {
		case 'a':
			return 'ä', true
		case 'A':
			return 'Ä', true
		case 'o':
			return 'ö', true
		case 'O':
			return 'Ö', true
		case 'u':
			return 'ü', true
		case 'U':
			return 'Ü', true
		}
	case 0x030B: // combining double acute
		switch base {
		case 'u':
			return 'ű', true
		case 'U':
			return 'Ű', true
		}
	case 0x030A: // combining ring above
		switch base {
		case 'a':
			return 'å', true
		case 'A':
			return 'Å', true
		}
	}
	return 0, false
}

// composed returns the code points of rs with each pair of compose as
// its one letter.
func composed(rs iter.Seq[rune]) iter.Seq[rune] {
	return func(yield func(rune) bool) {
		var prev rune
		held := false
		for r := range rs {
			if held {
				if c, ok := compose(prev, r); ok {
					held = false
					if !yield(c) {
						return
					}
					continue
				}
				if !yield(prev) {
					return
				}
			}
			prev, held = r, true
		}
		if held {
			yield(prev)
		}
	}
}

// byteReadings returns the readings of a display name's bytes, which are
// characters of the dump's charset: as UTF-8 when they are valid UTF-8,
// and as each charset of singleByteCharsets, since the run does not
// follow which charset the dump declares. An ASCII name reads the same
// in each. Each reading gives its code points from s on each pass, so
// that no reading is a copy of s (D-24).
func byteReadings(s string) []iter.Seq[rune] {
	if isASCII(s) {
		return []iter.Seq[rune]{utf8Runes(s)}
	}
	r := make([]iter.Seq[rune], 0, 1+len(singleByteCharsets))
	if utf8.ValidString(s) {
		r = append(r, utf8Runes(s))
	}
	for i := range singleByteCharsets {
		r = append(r, singleByteCharsets[i].runes(s))
	}
	return r
}

// utf8Runes returns the code points of s as UTF-8.
func utf8Runes(s string) iter.Seq[rune] {
	return func(yield func(rune) bool) {
		for _, r := range s {
			if !yield(r) {
				return
			}
		}
	}
}

// runes returns the characters of s's bytes in c.
func (c *singleByteCharset) runes(s string) iter.Seq[rune] {
	return func(yield func(rune) bool) {
		for i := 0; i < len(s); i++ {
			r := rune(s[i])
			if r >= utf8.RuneSelf {
				r = c.high[r-0x80]
			}
			if !yield(r) {
				return
			}
		}
	}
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

// foldNames returns the folds of a display name's bytes that a draw
// whose folds are at most longest bytes can fold as. A draw's fold is
// ASCII, so a fold that grows past longest, or past ASCII, stops there
// and is not kept: the folds take O(longest) memory, and no reading is
// held whole (D-24, D-46).
func foldNames(s string, longest int) nameFolds {
	var f nameFolds
	for _, d := range byteReadings(s) {
		// asciiReading reads "ch" as "c" and no spelling shorter than
		// half, so a unicode fold up to twice longest can still give an
		// ASCII-reading fold that a draw can fold as.
		if u, _, ok := foldRunes(d, 0, 2*longest); ok {
			if len(u) <= longest {
				f.add(0, u)
			}
			if a := asciiReading.Replace(u); len(a) <= longest {
				f.add(asciiRead, a)
			}
		}
		// A reading of letters folds a name only when it reads one of its
		// letters, written as one letter or as its base letter and a
		// combining mark.
		c := composed(d)
		for k := 1; k < len(letterReadings); k++ {
			if v, read, ok := foldRunes(d, k, longest); ok && read {
				f.add(k, v)
			}
			if v, read, ok := foldRunes(c, k, longest); ok && read {
				f.add(k, v)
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

// same reports whether the replacement v, in UTF-8, folds as f's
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

// foldNameAs returns a display name as the collations of a reading
// compare it (D-40, D-46), whole.
func foldNameAs(s string, reading int) string {
	if reading == asciiRead {
		return asciiReading.Replace(foldNameAs(s, 0))
	}
	fold, _, _ := foldRunes(utf8Runes(s), reading, -1)
	return fold
}

// foldRunes returns the code points of rs as the collations of a reading
// of letterReadings compare them (D-40, D-46): the spaces around them
// trimmed, each Unicode space an ASCII space, the zero-width, format, and
// control characters and the others that the collations ignore dropped,
// the letters with diacritics, variant, or compatibility forms folded to
// ASCII, the combining and enclosing marks dropped, and the rest in lower
// case. read reports whether the reading read a letter of its own. With
// a longest of 0 or more, the fold stops, and ok is false, once it is
// longer than longest or not ASCII.
func foldRunes(rs iter.Seq[rune], reading, longest int) (fold string, read, ok bool) {
	over := letterReadings[reading]
	w := foldWriter{longest: longest}
	for r := range rs {
		if w.over {
			return "", false, false
		}
		if r < utf8.RuneSelf {
			switch {
			case unicode.IsSpace(r):
				w.space()
			case !unicode.IsControl(r):
				w.rune(unicode.ToLower(r))
			}
			continue
		}
		switch {
		case unicode.IsSpace(r):
			// Such as U+00A0, U+2000 to U+200A, U+202F, U+205F, U+3000.
			w.space()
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
			read = true
			w.string(o)
			continue
		}
		if base, ok := foldRune(r); ok {
			w.string(base)
			continue
		}
		if unicode.In(r, unicode.Mn, unicode.Me) {
			// A combining mark, such as the accent of "a" + U+0301, or an
			// enclosing one, such as U+20DD.
			continue
		}
		w.rune(unicode.ToLower(r))
	}
	if w.over {
		return "", false, false
	}
	return w.b.String(), read, true
}

// foldWriter writes a fold with the spaces around it trimmed: a space is
// written only when a character follows it.
type foldWriter struct {
	b       strings.Builder
	spaces  int  // the spaces after the last character written
	longest int  // the longest fold, or below 0 for no limit
	over    bool // the fold is longer than longest or not ASCII
}

// space writes a space, unless no character is written yet.
func (w *foldWriter) space() {
	if w.b.Len() > 0 {
		w.spaces++
	}
}

// rune writes r, which is no space, after the spaces before it.
func (w *foldWriter) rune(r rune) {
	if w.longest >= 0 && (r >= utf8.RuneSelf || w.b.Len()+w.spaces+1 > w.longest) {
		w.over = true
		return
	}
	for ; w.spaces > 0; w.spaces-- {
		w.b.WriteByte(' ')
	}
	w.b.WriteRune(r)
}

// string writes s, the ASCII fold of a letter.
func (w *foldWriter) string(s string) {
	for i := 0; i < len(s); i++ {
		if s[i] == ' ' {
			w.space()
		} else {
			w.rune(rune(s[i]))
		}
	}
}

// ASCIIForm returns a name of the lists, in UTF-8, in its ASCII form
// (M-010 D-03): each letter with a mark or in a variant form as its fold
// (é e, ñ n, œ oe), its first letter in upper case for an upper-case
// letter (Œ Oe), the typographic apostrophe as ', and any other
// character outside ASCII dropped.
func ASCIIForm(name string) string {
	if isASCII(name) {
		return name
	}
	var b strings.Builder
	b.Grow(len(name))
	for _, r := range name {
		switch {
		case r < utf8.RuneSelf:
			b.WriteRune(r)
		case r == '’':
			b.WriteByte('\'')
		default:
			f, ok := foldRune(r)
			if !ok || !isASCII(f) {
				continue
			}
			if f != "" && unicode.IsUpper(r) {
				b.WriteString(strings.ToUpper(f[:1]))
				f = f[1:]
			}
			b.WriteString(f)
		}
	}
	return b.String()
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
