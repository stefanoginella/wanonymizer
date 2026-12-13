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
	"fmt"
	"slices"
	"strings"
	"unicode/utf8"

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
	m       *matcher
	fillers [][]byte // by entry
}

// New returns the Replacer of entries, or nil for none. Entries equal in
// ASCII lower case are one entry. draw returns the n-th draw of an
// entry's filler (pseudo.Generator.Always); New takes for each entry the
// first draw that holds no entry as a whole word, so that no entry is
// left in a value, and that is not the entry in another case.
func New(entries []string, draw func(entry string, n int) string) *Replacer {
	var (
		forms []string
		pats  []pattern
		kept  []string
		seen  = map[string]bool{}
	)
	var hints []string
	for _, e := range entries {
		low := pseudo.LowerASCII(e)
		if e == "" || seen[low] {
			continue
		}
		seen[low] = true
		i := len(kept)
		kept = append(kept, e)
		forms = append(forms, low)
		pats = append(pats, pattern{n: len(low), entry: i, plain: true})
		for _, f := range jsonForms(low) {
			if f != low {
				forms = append(forms, f)
				pats = append(pats, pattern{n: len(f), entry: i})
				hints = append(hints, hintOf(f))
			}
		}
	}
	if len(kept) == 0 {
		return nil
	}
	// The hints come last, so that a hint equal to a form of an entry
	// leaves the form its occurrences (newMatcher keeps the first).
	for _, h := range hints {
		if h != "" {
			forms = append(forms, h)
			pats = append(pats, pattern{n: len(h), hint: true})
		}
	}
	r := &Replacer{m: newMatcher(forms, pats), fillers: make([][]byte, len(kept))}
	for i, e := range kept {
		var f string
		for n := range maxDraws {
			if f = draw(e, n); r.m.find([]byte(f), false, false) == nil {
				break
			}
		}
		r.fillers[i] = []byte(f)
	}
	return r
}

// Replace returns v with each whole-word or whole-phrase occurrence of an
// entry replaced by the entry's filler, and how many it replaced. With
// none, it returns v itself. It does not change v. It reads v as the
// server reads a value in UTF-8.
func (r *Replacer) Replace(v []byte) ([]byte, int) {
	return r.replace(v, 0, false)
}

// ReplaceIn returns what Replace returns, but with latin1 it reads v as
// the server reads a value in latin1, which MySQL reads as cp1252 (M-006
// D-16): a byte of v that is no UTF-8 character is its cp1252
// character, whose letters join a word, as a UTF-8 letter does.
func (r *Replacer) ReplaceIn(v []byte, latin1 bool) ([]byte, int) {
	return r.replace(v, 0, latin1)
}

func (r *Replacer) replace(v []byte, depth int, latin1 bool) ([]byte, int) {
	if !r.m.any(v) {
		return v, 0
	}
	if depth < maxNest {
		n := 0
		visit := func(old []byte) []byte {
			b, c := r.replace(old, depth+1, latin1)
			n += c
			return b
		}
		vis := rewrite.Visitor{Leaf: func(_ []string, old []byte) []byte { return visit(old) }, Key: visit}
		if rewrite.LooksSerialized(v) {
			out, err := rewrite.WalkWith(v, vis)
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
			if out, err := rewrite.WalkJSONWith(v, vis); err == nil {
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
// they are and, but with plainOnly, as a JSON string writes them, which
// are longer than the filler; latin1 as Replace's.
func (r *Replacer) splice(v []byte, plainOnly, latin1 bool) ([]byte, int) {
	found := r.m.find(v, plainOnly, latin1)
	if len(found) == 0 {
		return v, 0
	}
	out := make([]byte, 0, len(v))
	at := 0
	for _, f := range found {
		out = append(out, v[at:f.start]...)
		out = append(out, r.fillers[r.m.pats[f.pat].entry]...)
		at = f.end
	}
	return append(out, v[at:]...), len(found)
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

// jsonForms returns the ways that a JSON string writes s, as PHP's
// json_encode() does with and without JSON_UNESCAPED_SLASHES and
// JSON_UNESCAPED_UNICODE: " and \ and control characters always escaped,
// / as \/ or not, and each character from U+0080 as \u (a surrogate
// pair past U+FFFF) or not; each once, in ASCII lower case.
func jsonForms(s string) []string {
	var forms []string
	for _, slash := range []bool{false, true} {
		for _, uni := range []bool{false, true} {
			f := jsonString(s, slash, uni)
			if !slices.Contains(forms, f) {
				forms = append(forms, f)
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
