package testutil

import (
	"bytes"
	"regexp"
	"slices"
	"strings"
	"sync"
	"unicode"
	"unicode/utf8"

	"github.com/stefanoginella/wanonymizer/internal/pseudo"
)

// The locales of --locale (M-010 D-02, D-09).
const (
	LocaleEN = "en"
	LocaleFR = "fr"
	LocaleES = "es"
)

// Locales are the locales that --locale takes.
var Locales = []string{LocaleEN, LocaleFR, LocaleES}

// The classes of a connection charset, as M-010 D-03 writes a display,
// first, or last name in them.
const (
	CharsetUTF8   = "utf8"   // utf8mb4, utf8mb3, utf8: the name's UTF-8 bytes
	CharsetLatin1 = "latin1" // latin1, MySQL's cp1252: the name's cp1252 bytes
	CharsetASCII  = "ascii"  // any other charset, or none declared: the ASCII form
)

// CharsetClass returns the class of a connection charset, as SET NAMES
// names it; "" is no charset declared.
func CharsetClass(name string) string {
	switch strings.ToLower(name) {
	case "utf8mb4", "utf8mb3", "utf8":
		return CharsetUTF8
	case "latin1":
		return CharsetLatin1
	}
	return CharsetASCII
}

var (
	// ReRealisticLogin is a realistic login, nickname, or the local part
	// of a realistic email, whole or cut (M-002 D-31): the login form of
	// a name, given.surnames in lower-case ASCII with a hyphen for each
	// space and no apostrophe (M-010 D-06), and a tag.
	ReRealisticLogin = regexp.MustCompile(`^([a-z][a-z-]*(?:\.[a-z-]+)?)\.([a-z2-7]{4,})$`)
	// ReRealisticEmail is a realistic email: a realistic login at
	// example.com.
	ReRealisticEmail = regexp.MustCompile(`^[a-z][a-z-]*(?:\.[a-z-]+)?\.[a-z2-7]{4,}@example\.com$`)
)

// localeNames holds the name lists of one locale, as pseudo gives them,
// and their forms in each charset class.
type localeNames struct {
	locale               string
	given, surnames      []string
	twoSurnames          bool
	givenForm, surForm   map[string]map[string]bool // class -> the forms of the names in that class
	givenLogin, surLogin map[string]bool            // the login forms of the names
}

var (
	namesMu    sync.Mutex
	namesCache = map[string]*localeNames{}
)

// namesOf returns the lists of a locale of Locales, or nil for another
// value or a locale whose lists are empty.
func namesOf(locale string) *localeNames {
	if !slices.Contains(Locales, locale) {
		return nil
	}
	namesMu.Lock()
	defer namesMu.Unlock()
	if n, ok := namesCache[locale]; ok {
		return n
	}
	l := pseudo.Locale(locale)
	n := &localeNames{
		locale:      locale,
		given:       pseudo.GivenNames(l),
		surnames:    pseudo.Surnames(l),
		twoSurnames: locale == LocaleES,
		givenForm:   map[string]map[string]bool{},
		surForm:     map[string]map[string]bool{},
		givenLogin:  map[string]bool{},
		surLogin:    map[string]bool{},
	}
	if len(n.given) == 0 || len(n.surnames) == 0 {
		return nil
	}
	for _, cs := range []string{CharsetUTF8, CharsetLatin1, CharsetASCII} {
		n.givenForm[cs] = map[string]bool{}
		n.surForm[cs] = map[string]bool{}
		for _, g := range n.given {
			n.givenForm[cs][formKey(g, cs)] = true
		}
		for _, s := range n.surnames {
			n.surForm[cs][formKey(s, cs)] = true
		}
	}
	for _, g := range n.given {
		n.givenLogin[LoginForm(g)] = true
	}
	for _, s := range n.surnames {
		n.surLogin[LoginForm(s)] = true
	}
	namesCache[locale] = n
	return n
}

// formKey returns the form of a name (UTF-8) that a decoded value of the
// class is compared with: the name itself for UTF-8; for latin1 the
// name with each letter that cp1252 does not hold in its ASCII form; for
// the ASCII class the ASCII form in lower case, without apostrophes.
func formKey(name, cs string) string {
	switch cs {
	case CharsetUTF8:
		return name
	case CharsetLatin1:
		return latin1Form(name)
	}
	return asciiKey(name)
}

// asciiKey is the key of a name of the ASCII class: its ASCII form in
// lower case, apostrophes dropped, so that the case of a folded letter
// (Œ as OE or Oe) and the form of an apostrophe do not count.
func asciiKey(s string) string {
	return strings.NewReplacer("'", "", "’", "").Replace(strings.ToLower(ASCIIForm(s)))
}

// DecodeName returns a value of the output as UTF-8: the bytes of a
// UTF-8 value, which must be valid UTF-8; the cp1252 characters of a
// latin1 value; the bytes of an ASCII-class value, which must be
// printable ASCII. It reports false when the bytes are not of the class.
func DecodeName(raw, cs string) (string, bool) {
	switch cs {
	case CharsetUTF8:
		return raw, utf8.ValidString(raw)
	case CharsetLatin1:
		var b strings.Builder
		for i := 0; i < len(raw); i++ {
			b.WriteRune(cp1252Rune(raw[i]))
		}
		return b.String(), true
	}
	return raw, printableASCII(raw)
}

// EncodeName returns a name of the lists (UTF-8) as the output writes it
// in a charset class (M-010 D-03): its UTF-8 bytes, its cp1252 bytes, or
// its ASCII form.
func EncodeName(name, cs string) string {
	switch cs {
	case CharsetUTF8:
		return name
	case CharsetLatin1:
		var b []byte
		for _, r := range latin1Form(name) {
			c, _ := cp1252Byte(r)
			b = append(b, c)
		}
		return string(b)
	}
	return ASCIIForm(name)
}

// SameASCIIName reports whether raw is the ASCII form of name (UTF-8),
// as a run writes it in a charset of the ASCII class (M-010 D-03):
// printable ASCII, equal to ASCIIForm(name) without case, each
// apostrophe aside.
func SameASCIIName(raw, name string) bool {
	return printableASCII(raw) && asciiKey(raw) == asciiKey(name)
}

// CharCount returns the characters of a value of the class: its runes
// in UTF-8, its bytes in a single-byte charset.
func CharCount(raw, cs string) int {
	if cs == CharsetUTF8 {
		return utf8.RuneCountInString(raw)
	}
	return len(raw)
}

// GivenNameOf reports whether raw, a value of the class, is a given name
// of the locale's list as that class writes it.
func GivenNameOf(locale, raw, cs string) bool {
	n := namesOf(locale)
	v, ok := DecodeName(raw, cs)
	return n != nil && ok && n.isGiven(v, cs)
}

// LastNameOf reports whether raw, a value of the class, is a last name
// of the locale: one surname of its list, or two for es (D-09).
func LastNameOf(locale, raw, cs string) bool {
	n := namesOf(locale)
	v, ok := DecodeName(raw, cs)
	return n != nil && ok && n.isLast(v, cs)
}

// DisplayNameOf reports whether raw, a value of the class, is a display
// name of the locale: a given name, a space, and a last name.
func DisplayNameOf(locale, raw, cs string) bool {
	_, _, ok := SplitDisplayName(locale, raw, cs)
	return ok
}

// SplitDisplayName returns the given name and the surnames (one, or two
// for es) of raw, a display name of the locale written in the class,
// decoded to UTF-8; ok is false when raw is no such name.
func SplitDisplayName(locale, raw, cs string) (given string, surnames []string, ok bool) {
	n := namesOf(locale)
	v, valid := DecodeName(raw, cs)
	if n == nil || !valid {
		return "", nil, false
	}
	given, rest, found := strings.Cut(v, " ")
	if !found || !n.isGiven(given, cs) {
		return "", nil, false
	}
	surnames, ok = n.splitLast(rest, cs)
	return given, surnames, ok
}

// LoginNameOf reports whether name, the part of a realistic login before
// its tag, is the login form of a name of the locale: given.last, each
// in LoginForm, the last of es two surnames joined by a hyphen.
func LoginNameOf(locale, name string) bool {
	n := namesOf(locale)
	if n == nil {
		return false
	}
	given, last, found := strings.Cut(name, ".")
	if !found || !n.givenLogin[given] {
		return false
	}
	if !n.twoSurnames {
		return n.surLogin[last]
	}
	for i := 0; i < len(last); i++ {
		if last[i] == '-' && n.surLogin[last[:i]] && n.surLogin[last[i+1:]] {
			return true
		}
	}
	return false
}

// LoginForm returns the login form of a name or a part of one (M-010
// D-06): its ASCII form in lower case, a hyphen for each space, and no
// apostrophe (Jean-Pierre Le Gall: jean-pierre and le-gall).
func LoginForm(name string) string {
	s := strings.ToLower(ASCIIForm(name))
	s = strings.NewReplacer("'", "", "’", "", " ", "-").Replace(s)
	return s
}

func (n *localeNames) isGiven(v, cs string) bool {
	return !strings.Contains(v, " ") && n.givenForm[cs][key(v, cs)]
}

func (n *localeNames) isLast(v, cs string) bool {
	_, ok := n.splitLast(v, cs)
	return ok
}

// splitLast returns the surnames of a last name: one of the list, or for
// es two of the list with a space between them, tried at each space.
func (n *localeNames) splitLast(v, cs string) ([]string, bool) {
	if !n.twoSurnames {
		return []string{v}, n.surForm[cs][key(v, cs)]
	}
	for i := 0; i < len(v); i++ {
		if v[i] == ' ' && n.surForm[cs][key(v[:i], cs)] && n.surForm[cs][key(v[i+1:], cs)] {
			return []string{v[:i], v[i+1:]}, true
		}
	}
	return nil, false
}

// key returns the compare key of a decoded value of the class: as it is,
// or for the ASCII class without case and apostrophes.
func key(v, cs string) string {
	if cs == CharsetASCII {
		return asciiKey(v)
	}
	return v
}

// nameSpan returns the longest bytes at the start of rest, the bytes of
// a SQL string literal, that are a name of kind (KindFirst a given name,
// KindLast a last name, KindAuthor a display name) of the locale in the
// class, followed by no letter.
func (n *localeNames) nameSpan(kind string, rest []byte, cs string) (string, bool) {
	var ends []int
	switch kind {
	case KindFirst:
		ends = n.prefixes(n.given, rest, cs)
	case KindLast:
		ends = n.lastPrefixes(rest, cs)
	case KindAuthor:
		for _, g := range n.prefixes(n.given, rest, cs) {
			if g < len(rest) && rest[g] == ' ' {
				for _, l := range n.lastPrefixes(rest[g+1:], cs) {
					ends = append(ends, g+1+l)
				}
			}
		}
	}
	best := -1
	for _, e := range ends {
		if e > best && !letterAt(rest, e) {
			best = e
		}
	}
	if best <= 0 {
		return "", false
	}
	return string(rest[:best]), true
}

// lastPrefixes returns the lengths of the last names of the locale that
// rest starts with: a surname, or for es two with a space between them.
func (n *localeNames) lastPrefixes(rest []byte, cs string) []int {
	ones := n.prefixes(n.surnames, rest, cs)
	if !n.twoSurnames {
		return ones
	}
	var out []int
	for _, a := range ones {
		if a < len(rest) && rest[a] == ' ' {
			for _, b := range n.prefixes(n.surnames, rest[a+1:], cs) {
				out = append(out, a+1+b)
			}
		}
	}
	return out
}

// prefixes returns the lengths of the names of list, written in the
// class and with the escapes of a SQL string literal, that rest starts
// with (without case in the ASCII class).
func (n *localeNames) prefixes(list []string, rest []byte, cs string) []int {
	var out []int
	for _, name := range list {
		enc := []byte(escapeSQL.Replace(EncodeName(name, cs)))
		if len(enc) > len(rest) {
			continue
		}
		if cs == CharsetASCII && bytes.EqualFold(rest[:len(enc)], enc) || bytes.Equal(rest[:len(enc)], enc) {
			out = append(out, len(enc))
		}
	}
	return out
}

// letterAt reports whether b holds a letter at i: an ASCII letter, or a
// byte of 0x80 or more, which may be one.
func letterAt(b []byte, i int) bool {
	if i >= len(b) {
		return false
	}
	c := b[i]
	return 'a' <= c && c <= 'z' || 'A' <= c && c <= 'Z' || c >= 0x80
}

// latin1Form returns name with each letter that cp1252 does not hold in
// its ASCII form.
func latin1Form(name string) string {
	var b strings.Builder
	for _, r := range name {
		if _, ok := cp1252Byte(r); ok {
			b.WriteRune(r)
		} else {
			b.WriteString(ASCIIForm(string(r)))
		}
	}
	return b.String()
}

// cp1252High are the characters of the bytes 0x80 to 0x9F in MySQL's
// latin1, which is cp1252; the five bytes that cp1252 leaves undefined
// read as the C1 control of their value, as MySQL reads them.
var cp1252High = [32]rune{
	0x20AC, 0x0081, 0x201A, 0x0192, 0x201E, 0x2026, 0x2020, 0x2021,
	0x02C6, 0x2030, 0x0160, 0x2039, 0x0152, 0x008D, 0x017D, 0x008F,
	0x0090, 0x2018, 0x2019, 0x201C, 0x201D, 0x2022, 0x2013, 0x2014,
	0x02DC, 0x2122, 0x0161, 0x203A, 0x0153, 0x009D, 0x017E, 0x0178,
}

// cp1252Rune returns the character of a byte of latin1.
func cp1252Rune(c byte) rune {
	if c >= 0x80 && c < 0xA0 {
		return cp1252High[c-0x80]
	}
	return rune(c)
}

// cp1252Byte returns the latin1 byte of r, and false when latin1 holds
// no such character.
func cp1252Byte(r rune) (byte, bool) {
	if r < 0x80 || r >= 0xA0 && r <= 0xFF {
		return byte(r), true //nolint:gosec // G115: r is below 0x100 here
	}
	for i, h := range cp1252High {
		if h == r {
			return byte(0x80 + i), true
		}
	}
	return 0, false
}

// ASCIIForm returns s with each Latin letter with a diacritic or in a
// variant form replaced by its base letters (é e, ñ n, œ oe, ß ss), the
// first one in upper case for an upper-case letter, and the typographic
// apostrophe as '; every other character is kept. The letters are those
// that internal/pseudo's fold reads the same way (U+00C0 to U+024F and
// U+1E00 to U+1EFF).
func ASCIIForm(s string) string {
	var b strings.Builder
	for _, r := range s {
		if r == '’' {
			b.WriteByte('\'')
			continue
		}
		base, ok := asciiBase(r)
		if !ok {
			b.WriteRune(r)
			continue
		}
		if unicode.IsUpper(r) {
			base = strings.ToUpper(base[:1]) + base[1:]
		}
		b.WriteString(base)
	}
	return b.String()
}

// asciiBase returns the base letters of r in asciiBlocks, of r's lower
// case or of its upper case, and false when it has none.
func asciiBase(r rune) (string, bool) {
	for _, c := range [...]rune{r, unicode.ToLower(r), unicode.ToUpper(r)} {
		for b, block := range asciiBlocks {
			if c >= block.first && c <= block.last {
				if base := asciiTables[b][c-block.first]; base != "" {
					return base, true
				}
			}
		}
	}
	return "", false
}

type asciiRun struct {
	n    int
	base string
}

// asciiBlocks are the runs of base letters of the Latin letters with
// diacritics or variant forms, lower case, as internal/pseudo's fold
// gives them; "" keeps the character.
var asciiBlocks = []struct {
	first, last rune
	runs        []asciiRun
}{
	{0x00C0, 0x017F, []asciiRun{
		{6, "a"}, {1, "ae"}, {1, "c"}, {4, "e"}, {4, "i"}, {1, "d"}, {1, "n"}, {5, "o"}, {1, ""}, {1, "o"},
		{4, "u"}, {1, "y"}, {1, "th"}, {1, "ss"},
		{6, "a"}, {1, "ae"}, {1, "c"}, {4, "e"}, {4, "i"}, {1, "d"}, {1, "n"}, {5, "o"}, {1, ""}, {1, "o"},
		{4, "u"}, {1, "y"}, {1, "th"}, {1, "y"},
		{6, "a"}, {8, "c"}, {4, "d"}, {10, "e"}, {8, "g"}, {4, "h"}, {10, "i"}, {2, "ij"}, {2, "j"}, {3, "k"},
		{10, "l"}, {7, "n"}, {2, "n"}, {6, "o"}, {2, "oe"}, {6, "r"}, {8, "s"}, {6, "t"}, {12, "u"}, {2, "w"},
		{3, "y"}, {6, "z"}, {1, "s"},
	}},
	{0x0180, 0x024F, []asciiRun{
		{4, "b"}, {2, ""}, {1, "o"}, {2, "c"}, {4, "d"}, {1, "zw"}, {1, "e"}, {1, ""}, {1, "e"}, {2, "f"},
		{1, "g"}, {1, ""}, {1, "hv"}, {1, ""}, {1, "i"}, {2, "k"}, {1, "l"}, {1, ""}, {1, "m"}, {2, "n"},
		{3, "o"}, {2, "oi"}, {2, "p"}, {5, ""}, {4, "t"}, {2, "u"}, {1, ""},
		{1, "v"}, {2, "y"}, {2, "z"},
		{7, ""}, {1, "ts"}, {5, ""}, {3, "dz"}, {3, "lj"}, {3, "nj"}, {2, "a"}, {2, "i"}, {2, "o"}, {10, "u"},
		{1, "e"}, {4, "a"}, {2, "ae"}, {4, "g"}, {2, "k"}, {4, "o"}, {2, ""}, {1, "j"}, {3, "dz"}, {2, "g"}, {1, "hv"}, {1, ""},
		{2, "n"}, {2, "a"}, {2, "ae"}, {2, "o"},
		{4, "a"}, {4, "e"}, {4, "i"}, {4, "o"}, {4, "r"}, {4, "u"}, {2, "s"}, {2, "t"}, {2, ""}, {2, "h"},
		{1, "n"}, {1, "d"}, {2, "ou"}, {2, "z"}, {2, "a"}, {2, "e"}, {8, "o"}, {2, "y"}, {1, "l"}, {1, "n"},
		{1, "t"}, {1, "j"}, {1, "db"}, {1, "qp"}, {1, "a"}, {2, "c"}, {1, "l"}, {1, "t"}, {1, "s"}, {1, "z"},
		{2, ""}, {1, "b"}, {1, "u"}, {1, "v"}, {2, "e"}, {2, "j"}, {2, "q"}, {2, "r"}, {2, "y"},
	}},
	{0x1E00, 0x1EFF, []asciiRun{
		{2, "a"}, {6, "b"}, {2, "c"}, {10, "d"}, {10, "e"}, {2, "f"}, {2, "g"}, {10, "h"}, {4, "i"}, {6, "k"},
		{8, "l"}, {6, "m"}, {8, "n"}, {8, "o"}, {4, "p"}, {8, "r"}, {10, "s"}, {8, "t"}, {10, "u"}, {4, "v"},
		{10, "w"}, {4, "x"}, {2, "y"}, {6, "z"},
		{1, "h"}, {1, "t"}, {1, "w"}, {1, "y"}, {1, "a"}, {3, "s"}, {1, "ss"}, {1, ""},
		{24, "a"}, {16, "e"}, {4, "i"}, {24, "o"}, {14, "u"}, {8, "y"}, {2, "ll"}, {2, "v"}, {2, "y"},
	}},
}

// asciiTables holds the base letters of asciiBlocks by block and code
// point minus the block's first.
var asciiTables = func() [][]string {
	tables := make([][]string, len(asciiBlocks))
	for b, block := range asciiBlocks {
		var t []string
		for _, r := range block.runs {
			for range r.n {
				t = append(t, r.base)
			}
		}
		if len(t) != int(block.last-block.first+1) {
			panic("testutil: the ASCII runs do not cover their block")
		}
		tables[b] = t
	}
	return tables
}()
