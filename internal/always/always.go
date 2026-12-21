// Package always replaces the entries of the always-anonymize list of a
// project's local config file (M-006 D-06, D-07): each whole-word or
// whole-phrase occurrence of an entry, in any ASCII case, becomes the
// entry's filler, which has the entry's length in bytes. The run applies
// it last, to every string value that leaves it.
//
// A value is read the way that the sweep reads it: one that WordPress
// reads as serialized has each of its strings and keys replaced, and its
// s: lengths written again; one that reads as a JSON object or array, each
// of its strings and property names, decoded, so that an entry written
// with JSON escapes is found too; any other value as text. All entries
// are found in one pass over a value (matcher), so the cost does not grow
// with the list.
//
// A Replacer holds the fillers, never an original value, and does not
// change after New: the same value gives the same output in any order of
// the run.
package always

import (
	"bytes"
	"fmt"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/stefanoginella/wanonymizer/internal/cp1252"
	"github.com/stefanoginella/wanonymizer/internal/pseudo"
	"github.com/stefanoginella/wanonymizer/internal/rewrite"
)

// maxNest bounds how deep a Replacer reads JSON and serialized values
// inside the strings of each other, as the sweep does; a string deeper
// than that is read as text.
const maxNest = 16

// maxDraws bounds the draws of an entry's filler: past it, the last draw
// is taken.
const maxDraws = 256

// Replacer replaces the entries of an always-anonymize list in values.
type Replacer struct {
	// m finds the entries in a value in UTF-8, in their UTF-8 bytes. m1
	// finds them in a value in latin1, which MySQL reads as cp1252 (M-006
	// D-25): each entry in its UTF-8 bytes, as old sites store UTF-8 text
	// in latin1 tables, and each entry that cp1252 holds in other bytes,
	// in those too; it is nil when no entry has such cp1252 bytes, and m
	// then serves latin1 too. Each pattern of both holds its replacement,
	// the filler in its form and its charset.
	m, m1   *matcher
	fillers [][]byte // by entry, in UTF-8
	// names masks the always list's entries in a name (Name).
	names *Names
}

// New returns the Replacer of entries, or nil for none. Entries equal in
// ASCII lower case are one entry. draw returns the n-th draw of an
// entry's filler (pseudo.Generator.Always); New takes for each entry the
// first draw that holds no entry as a whole word, so that no entry is
// left in a value, and that is not the entry in another case: in UTF-8
// and, where cp1252 holds the entry, in cp1252 bytes. When no draw of
// maxDraws does, it takes the entry's mask (mask), which holds no entry
// at all (M-006 D-24). An entry with neither a letter nor a digit, which
// the config rejects, has no filler but itself: its occurrences stay,
// and are not counted.
func New(entries []string, draw func(entry string, n int) string) *Replacer {
	var kept []string
	seen := map[string]bool{}
	for _, e := range entries {
		low := pseudo.LowerASCII(e)
		if e == "" || seen[low] {
			continue
		}
		seen[low] = true
		kept = append(kept, e)
	}
	if len(kept) == 0 {
		return nil
	}
	r := &Replacer{m: formMatcher(kept, false), fillers: make([][]byte, len(kept))}
	if slices.ContainsFunc(kept, ownCP1252) {
		r.m1 = formMatcher(kept, true)
	}
	for i, e := range kept {
		f, ok := "", false
		for n := range maxDraws {
			if f = draw(e, n); r.takes(e, f) {
				ok = true
				break
			}
		}
		if !ok {
			f = mask(e)
		}
		r.fillers[i] = []byte(f)
	}
	r.m.fill(r.fillers)
	if r.m1 != nil {
		r.m1.fill(r.fillers)
	}
	r.names = NewNames(kept)
	return r
}

// takes reports whether f can be the filler of entry: it holds no entry
// as a whole word, in its UTF-8 bytes read as UTF-8 and as latin1, and,
// where cp1252 holds entry in other bytes, f is cp1252 text whose cp1252
// bytes hold none either.
func (r *Replacer) takes(entry, f string) bool {
	if r.m.find([]byte(f), false, false) != nil {
		return false
	}
	if r.m1 == nil {
		return true
	}
	if r.m1.find([]byte(f), false, true) != nil {
		return false
	}
	if !ownCP1252(entry) {
		return true
	}
	c, ok := cp1252.Encode(f)
	return ok && r.m1.find([]byte(c), false, true) == nil
}

// ownCP1252 reports whether cp1252 holds entry in bytes other than its
// UTF-8 bytes: it holds the entry, which has a character past ASCII.
func ownCP1252(entry string) bool {
	low := pseudo.LowerASCII(entry)
	c, ok := cp1252.Encode(low)
	return ok && c != low
}

// mask returns the mask of entry, its filler when no draw holds no entry
// (M-006 D-24): each letter and ASCII digit of the entry becomes a
// character that is neither, of its length in UTF-8 (* for one byte, ·
// for two, which cp1252 holds, • for three, and U+10100 for four), and
// every other character stays. So it has the entry's length in bytes,
// in UTF-8 and in cp1252, and in characters, and as every entry has a
// letter or a digit, it holds no entry.
func mask(entry string) string {
	b := make([]byte, 0, len(entry))
	for _, c := range entry {
		if '0' <= c && c <= '9' || unicode.IsLetter(c) {
			c = maskRunes[utf8.RuneLen(c)]
		}
		b = utf8.AppendRune(b, c)
	}
	return string(b)
}

// maskRunes are the characters of a mask, by their length in UTF-8:
// none is a letter or a digit.
var maskRunes = [5]rune{1: '*', 2: '·', 3: '•', 4: '\U00010100'}

// formMatcher returns the matcher of the forms of entries, entries equal
// in ASCII lower case already left out: each entry as it is and as a JSON
// string writes it, in UTF-8 and, with latin1, in cp1252 bytes too where
// cp1252 holds the entry in other bytes (M-006 D-25), then the hints of
// those.
func formMatcher(entries []string, latin1 bool) *matcher {
	var (
		forms, hints []string
		pats         []pattern
	)
	add := func(i int, low string, cp bool) {
		plain := low
		if cp {
			plain, _ = cp1252.Encode(low)
		}
		forms = append(forms, plain)
		pats = append(pats, pattern{n: len(plain), entry: i, plain: true, latin1: cp})
		for _, jf := range jsonForms(low) {
			if jf.text == low {
				continue
			}
			f := jf.text
			if cp {
				// A JSON form only adds ASCII escapes to the entry.
				f, _ = cp1252.Encode(f)
			}
			forms = append(forms, f)
			pats = append(pats, pattern{n: len(f), entry: i, slash: jf.slash, uni: jf.uni, latin1: cp})
			hints = append(hints, hintOf(f))
		}
	}
	for i, e := range entries {
		add(i, pseudo.LowerASCII(e), false)
	}
	if latin1 {
		// The cp1252 forms come after the UTF-8 forms: a cp1252 form equal
		// to a UTF-8 form of another entry leaves that form its
		// occurrences (newMatcher keeps the first).
		for i, e := range entries {
			if ownCP1252(e) {
				add(i, pseudo.LowerASCII(e), true)
			}
		}
	}
	// The hints come last, so that a hint equal to a form of an entry
	// leaves the form its occurrences (newMatcher keeps the first).
	for _, h := range hints {
		if h != "" {
			forms = append(forms, h)
			pats = append(pats, pattern{n: len(h), hint: true})
		}
	}
	return newMatcher(forms, pats)
}

// fill sets the replacement of each pattern of m but the hints: the
// filler of its entry, of fillers, in UTF-8, written in the pattern's
// form and charset, UTF-8 or cp1252. Each has the length in bytes of its
// pattern, as a filler has the entry's shape (pseudo.Generator.Always,
// mask): cp1252 holds the filler of each entry that it holds, as the
// filler draws a Latin-1 letter for each letter of two bytes, and
// cp1252 holds no letter of more.
func (m *matcher) fill(fillers [][]byte) {
	for i := range m.pats {
		p := &m.pats[i]
		if p.hint {
			continue
		}
		f := string(fillers[p.entry])
		if !p.plain {
			f = jsonString(f, p.slash, p.uni)
		}
		if p.latin1 {
			if c, ok := cp1252.Encode(f); ok {
				f = c
			}
		}
		p.repl = []byte(f)
	}
}

// maskBytes are the bytes that Names.Name prefers for its mask, in
// order.
const maskBytes = "*#~+=%^|"

// Names masks the entries of a list in the names of the dump and of the
// config that a report or an error prints, such as a table, a key, a
// column, or a rule (M-006 AC-07, Q-006 AC-02, AC-03).
type Names struct {
	// m finds the entries in a name: each as it is and in cp1252 bytes;
	// mask is a byte in no entry, in any ASCII case, or 0 for none.
	m    *matcher
	mask byte
}

// NewNames returns the Names of entries, or nil for none. Entries equal
// in ASCII lower case are one entry.
func NewNames(entries []string) *Names {
	var forms []string
	var pats []pattern
	seen := map[string]bool{}
	for _, e := range entries {
		low := pseudo.LowerASCII(e)
		if e == "" || seen[low] {
			continue
		}
		seen[low] = true
		forms = append(forms, low)
		pats = append(pats, pattern{n: len(low), entry: len(pats), plain: true})
	}
	if len(forms) == 0 {
		return nil
	}
	// The cp1252 forms come last, so that one equal to an entry as it is
	// leaves the entry its occurrences (newMatcher keeps the first).
	for i, low := range forms[:len(forms):len(forms)] {
		if c, ok := cp1252.Encode(low); ok && c != low {
			forms = append(forms, c)
			pats = append(pats, pattern{n: len(c), entry: i, latin1: true})
		}
	}
	m := newMatcher(forms, pats)
	return &Names{m: m, mask: m.freeByte()}
}

// Name returns name with each occurrence of an entry in it, whole word
// or not, in any ASCII case, as a mask of its length: each of its bytes
// becomes a mask byte that no entry holds, never the entry's filler,
// which the output's values hold. The entries are read in the charset of
// the name's bytes: as they are in UTF-8 and, in a name that is not
// UTF-8, in cp1252 bytes too. So the name keeps its length in its own
// bytes, also where two occurrences overlap; with no mask byte, Name
// returns "". The output itself keeps an entry that is not a whole word
// (D-07): only the report and the errors mask it.
func (n *Names) Name(name string) string {
	found := n.m.within([]byte(name))
	if len(found) == 0 {
		return name
	}
	if n.mask == 0 {
		return ""
	}
	out := []byte(name)
	for _, f := range found {
		for i := f.start; i < f.end; i++ {
			out[i] = n.mask
		}
	}
	return string(out)
}

// Name returns name with each occurrence of an entry of r, the always
// list only, as a mask of its length (Names.Name). The report and the
// stop errors of a run do not use it: they mask names with a Names of
// both the always and the never list.
func (r *Replacer) Name(name string) string {
	return r.names.Name(name)
}

// Replace returns v with each whole-word or whole-phrase occurrence of an
// entry replaced by the entry's filler, of its length in bytes, and how
// many it replaced. With none, it returns v itself. It does not change
// v. It reads v as the server reads a value in UTF-8.
func (r *Replacer) Replace(v []byte) ([]byte, int) {
	return r.replace(v, 0, false)
}

// ReplaceIn returns what Replace returns, but with latin1 it reads v as
// the server reads a value in latin1, which MySQL reads as cp1252 (M-006
// D-16, D-25): it finds each entry in its UTF-8 bytes, as old sites
// store UTF-8 text in latin1 tables, and each entry that cp1252 holds in
// its cp1252 bytes too, and writes the filler in the form of each
// occurrence, of its length: in UTF-8 bytes for one in UTF-8, in cp1252
// bytes for one in cp1252. A byte of v that is no UTF-8 character is
// its cp1252 character, whose letters join a word, as a UTF-8 letter
// does. The strings of a JSON value in it are read in UTF-8, as PHP's
// json_decode() reads them and as a JSON value holds only UTF-8
// (rewrite.WalkJSON); those of a serialized value, in latin1, so their
// s: lengths count its bytes.
func (r *Replacer) ReplaceIn(v []byte, latin1 bool) ([]byte, int) {
	return r.replace(v, 0, latin1)
}

// matcher returns the matcher of a value in UTF-8, or with latin1 of one
// in latin1.
func (r *Replacer) matcher(latin1 bool) *matcher {
	if latin1 && r.m1 != nil {
		return r.m1
	}
	return r.m
}

func (r *Replacer) replace(v []byte, depth int, latin1 bool) ([]byte, int) {
	// The latin1 matcher holds the UTF-8 forms too, so it finds what the
	// strings of a JSON value in a latin1 value may hold: one scan tells.
	if !r.matcher(latin1).any(v) {
		return v, 0
	}
	if depth < maxNest {
		n := 0
		visitor := func(latin1 bool) rewrite.Visitor {
			visit := func(old []byte) []byte {
				b, c := r.replace(old, depth+1, latin1)
				n += c
				return b
			}
			return rewrite.Visitor{Leaf: func(_ []string, old []byte) []byte { return visit(old) }, Key: visit}
		}
		if rewrite.LooksSerialized(v) {
			out, err := rewrite.WalkWith(v, visitor(latin1))
			if err != nil {
				// A value that cannot be read whole keeps its s: lengths:
				// only the entries as they are, of their own length.
				return r.splice(v, true, latin1)
			}
			if n == 0 {
				return v, 0
			}
			return out, n
		}
		if looksJSON(v) {
			// Text that is not JSON is read as text below.
			if out, err := rewrite.WalkJSONWith(v, visitor(false)); err == nil {
				if n == 0 {
					return v, 0
				}
				return out, n
			}
		}
	}
	return r.splice(v, false, latin1)
}

// splice replaces the occurrences in v, read as text: the entries as
// they are and, but with plainOnly, as a JSON string writes them, each
// by the filler in its form; latin1 as ReplaceIn's. It counts only the
// occurrences that changed (M-006 D-24): an entry that is its own
// filler stays, and is not counted.
func (r *Replacer) splice(v []byte, plainOnly, latin1 bool) ([]byte, int) {
	m := r.matcher(latin1)
	found := m.find(v, plainOnly, latin1)
	n := 0
	for _, f := range found {
		if !bytes.Equal(v[f.start:f.end], m.pats[f.pat].repl) {
			n++
		}
	}
	if n == 0 {
		return v, 0
	}
	out := make([]byte, 0, len(v))
	at := 0
	for _, f := range found {
		out = append(out, v[at:f.start]...)
		out = append(out, m.pats[f.pat].repl...)
		at = f.end
	}
	return append(out, v[at:]...), n
}

// looksJSON reports whether v starts, after JSON white space, as a JSON
// object or array.
func looksJSON(v []byte) bool {
	for _, b := range v {
		switch b {
		case ' ', '\t', '\n', '\r':
			continue
		case '{', '[':
			return true
		}
		return false
	}
	return false
}

// jsonForm is a way that a JSON string writes a text: the text, and
// whether it writes / as \/ (slash) and each character from U+0080 as
// \u (uni), as jsonString does.
type jsonForm struct {
	text       string
	slash, uni bool
}

// jsonForms returns the ways that a JSON string writes s, as PHP's
// json_encode() does with and without JSON_UNESCAPED_SLASHES and
// JSON_UNESCAPED_UNICODE: " and \ and control characters always escaped,
// / as \/ or not, and each character from U+0080 as \u (a surrogate
// pair past U+FFFF) or not; each text once, with the first flags that
// write it, in ASCII lower case.
func jsonForms(s string) []jsonForm {
	var forms []jsonForm
	for _, slash := range []bool{false, true} {
		for _, uni := range []bool{false, true} {
			f := jsonString(s, slash, uni)
			if !slices.ContainsFunc(forms, func(g jsonForm) bool { return g.text == f }) {
				forms = append(forms, jsonForm{text: f, slash: slash, uni: uni})
			}
		}
	}
	return forms
}

// jsonString returns s as the body of a JSON string, with lower-case hex
// digits.
func jsonString(s string, slash, uni bool) string {
	var b strings.Builder
	for i := 0; i < len(s); {
		c, n := utf8.DecodeRuneInString(s[i:])
		switch {
		case c == '"', c == '\\':
			b.WriteByte('\\')
			b.WriteRune(c)
		case c == '/' && slash:
			b.WriteString(`\/`)
		case c == '\b':
			b.WriteString(`\b`)
		case c == '\f':
			b.WriteString(`\f`)
		case c == '\n':
			b.WriteString(`\n`)
		case c == '\r':
			b.WriteString(`\r`)
		case c == '\t':
			b.WriteString(`\t`)
		case c < 0x20:
			fmt.Fprintf(&b, `\u%04x`, c)
		case c >= utf8.RuneSelf && uni && (c != utf8.RuneError || n > 1):
			if c > 0xffff {
				c -= 0x10000
				fmt.Fprintf(&b, `\u%04x\u%04x`, 0xd800+(c>>10), 0xdc00+(c&0x3ff))
			} else {
				fmt.Fprintf(&b, `\u%04x`, c)
			}
		default:
			b.WriteString(s[i : i+n])
		}
		i += n
	}
	return b.String()
}

// hintOf returns the longest run of a JSON form of an entry without a
// backslash, or "" for none: a JSON string that holds the form, as text
// of a JSON value inside it, writes another backslash before each of
// its backslashes, so the run is in it at any depth.
func hintOf(form string) string {
	longest := ""
	for run := range strings.SplitSeq(form, `\`) {
		if len(run) > len(longest) {
			longest = run
		}
	}
	return longest
}
