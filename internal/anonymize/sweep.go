package anonymize

import (
	"bytes"
	"strings"
	"unicode/utf8"

	"github.com/stefanoginella/wanonymizer/internal/dump"
	"github.com/stefanoginella/wanonymizer/internal/pseudo"
	"github.com/stefanoginella/wanonymizer/internal/report"
	"github.com/stefanoginella/wanonymizer/internal/rewrite"
	"github.com/stefanoginella/wanonymizer/internal/sweep"
)

// maxNest bounds how deep the sweep reads JSON and serialized values
// inside the strings of each other; a string deeper than that is swept
// as text.
const maxNest = 16

// place is where a swept value sits.
type place struct {
	// name is the value's column or key name: "" for none, and for a
	// value that a rule keeps (D-15).
	name string
	// limit is its column's declared length in characters, 0 for none.
	limit int
	// kept: a rule keeps the value, so no known user's value is matched
	// in it (D-27).
	kept bool
	// unique: a UNIQUE or PRIMARY KEY holds its column (D-29).
	unique bool
	// cs is the charset that the server reads the value in, which the
	// names that the sweep gives are written in (M-010 D-03): its
	// introducer's, else its statement's connection charset.
	cs dump.Charset
}

// sweepToken writes a row value that leaves the run without a rule, or
// whose rule keeps it, after the sweep (M-004 D-01) at p: a string as
// the sweep leaves it, every other literal and NULL as it is. A string
// that starts like a serialized value and cannot be read whole is
// written empty, and unreadable is called (D-09), as it is for each
// such string inside a JSON value, which is emptied alone. It returns
// what the sweep changed in the value: 0 or 1 per detector.
func (r *run) sweepToken(tok dump.Token, p place, unreadable func()) (report.Counts, error) {
	if tok.Type != dump.TokString || tok.Empty() {
		return report.Counts{}, r.out.WriteToken(tok)
	}
	orig := tok.Decode()
	// The swept value keeps the token's introducer (WriteValueLike), so
	// that its names are written in the introducer's charset.
	p.cs = tok.Charset(r.stmt.Charset())
	v, did, ok := sweepValue(r.sw, orig, p)
	if !ok {
		unreadable()
		return report.Counts{}, r.out.WriteValue(nil)
	}
	for range did.unreadable {
		unreadable()
	}
	if bytes.Equal(v, orig) {
		// Nothing changed: the value keeps its bytes as written.
		return report.Counts{}, r.out.WriteToken(tok)
	}
	// The kept bytes stay in the token's form, so that they keep its
	// character set.
	return countsOf(did.counts), r.out.WriteValueLike(tok, v)
}

// sweepValue sweeps a decoded string value at p. A value that
// WordPress reads as serialized is read whole and each of its strings
// swept with the value's name and the array keys or properties that hold
// it, so that a secret hint on any of them and else the innermost hint
// covers the string (D-31, F-76), and each
// string key of its arrays and property name of its objects swept by
// the value detectors; one that reads
// as a JSON object or array, the same with each of its strings and
// property names; any other value is swept as text. When the value has
// a limit and its sweep does not fit it, it is swept again with each
// string of it cut to its own length, so that it is no longer than
// before (M-002 D-31).
//
// It returns the new value, every byte that no detector changed as it
// is, and what the sweep did in it: per detector, 0 or 1, and the
// strings inside it that look serialized and cannot be read whole, each
// emptied alone (D-09); ok is false for a value that looks serialized
// and cannot be read whole, which is emptied whole.
func sweepValue(sw *sweep.Sweeper, v []byte, p place) (out []byte, did swept, ok bool) {
	path := []string{p.name}
	s := valueSweep{sw: sw, kept: p.kept, unique: p.unique, cs: p.cs}
	out, nested := s.value(v, path, p.limit, 0, false)
	if s.unreadable {
		return nil, swept{}, false
	}
	if nested && p.limit > 0 && utf8.RuneCount(out) > p.limit {
		s = valueSweep{sw: sw, kept: p.kept, unique: p.unique, cs: p.cs, fit: true}
		out, _ = s.value(v, path, p.limit, 0, false)
		if s.unreadable {
			return nil, swept{}, false
		}
	}
	return out, swept{counts: s.counts, unreadable: s.leaves}, true
}

// swept is what the sweep did in one value.
type swept struct {
	counts sweep.Counts
	// unreadable is how many strings inside the value it emptied, as
	// they look serialized and cannot be read whole (D-09).
	unreadable int
}

// valueSweep is the sweep of one value and of the strings inside it.
type valueSweep struct {
	sw *sweep.Sweeper
	// fit: each string inside a serialized or JSON value gets its own
	// length as its limit.
	fit bool
	// kept: the value is one that a rule keeps (D-27); unique: its
	// column is in a UNIQUE or PRIMARY KEY (D-29).
	kept   bool
	unique bool
	// cs is the charset that the names of the sweep are written in
	// (M-010 D-03).
	cs dump.Charset
	// named: a name was written in UTF-8 inside a JSON string under
	// latin1, or under uni, since the JSON string's leaf began
	// (jsonVisitor); jsonName is the writer that records it, made once.
	// uni: the old string of the JSON leaf being swept writes \u
	// escapes, so that its new one does too.
	named    bool
	uni      bool
	jsonName func(name string, limit int) string
	// cp1252: a name was written in cp1252 bytes under latin1 outside
	// a JSON string since the serialized string's leaf began (visitor);
	// textName is the writer that records it, made once.
	cp1252   bool
	textName func(name string, limit int) string
	// countMax, with fit, is the most that the s: of the serialized
	// leaf being swept may count with as many digits as its old one,
	// so that the value is no longer than before; 0 for none.
	countMax int
	counts   sweep.Counts
	// unreadable: the value looks serialized and cannot be read whole;
	// leaves: the strings inside it that do, each emptied alone.
	unreadable bool
	leaves     int
}

// value sweeps v, a value or a string inside one at the depth whose
// column, key, and fields are path, and reports whether it read v as a
// serialized or JSON value. inJSON: v sits inside a JSON string, at any
// depth.
func (s *valueSweep) value(v []byte, path []string, limit, depth int, inJSON bool) ([]byte, bool) {
	if depth < maxNest {
		if rewrite.LooksSerialized(v) {
			out, err := rewrite.WalkWith(v, s.visitor(path, depth, inJSON))
			switch {
			case err == nil:
				return out, true
			case depth == 0:
				s.unreadable = true
				return v, true
			}
			// A string inside a JSON value: only it is emptied, and
			// the value keeps its structure (F-11).
			s.leaves++
			return []byte{}, false
		}
		if looksJSON(v) {
			// Text that is not JSON is swept as text below.
			if out, err := rewrite.WalkJSONWith(v, s.jsonVisitor(path, depth)); err == nil {
				return out, true
			}
		}
	}
	nv, c := s.sw.Sweep(string(v), sweep.Field{Path: path, Limit: limit, Kept: s.kept, Unique: s.unique, Name: s.nameWriter(inJSON)})
	s.counts = either(s.counts, c)
	if nv == string(v) {
		return v, false
	}
	return []byte(nv), false
}

// nameWriter returns the writer of the names of the sweep in s.cs (see
// nameIn). Inside a JSON string under latin1, or whose old string
// writes \u escapes, it is the one that keeps a name in UTF-8 and
// records it, so that its JSON string is written with \u for each
// character from U+0080 (jsonVisitor), as PHP's json_encode() writes it
// by default: the JSON text stays ASCII, which latin1 holds, and
// decodes to the accented name (M-010 AC-03). Outside a JSON string
// under latin1, it is the one that writes a name in cp1252 bytes and
// records it, so that its s: counts its UTF-8 bytes (visitor; M-010
// D-22). Each cuts the name to what is written (fitJSON, fitText).
func (s *valueSweep) nameWriter(inJSON bool) func(string, int) string {
	latin1 := s.cs == dump.CharsetLatin1
	switch {
	case inJSON && (latin1 || s.uni):
		if s.jsonName == nil {
			s.jsonName = func(name string, limit int) string {
				s.named = true
				return fitJSON(name, limit, s.countMax)
			}
		}
		return s.jsonName
	case !inJSON && (latin1 || s.cs == dump.CharsetUTF8 && s.countMax > 0):
		if s.textName == nil {
			s.textName = func(name string, limit int) string {
				if s.cs != dump.CharsetLatin1 {
					return fitText(name, s.countMax, false)
				}
				s.cp1252 = true
				return fitText(nameIn(name, dump.CharsetLatin1, limit), s.countMax, true)
			}
		}
		return s.textName
	}
	return nameWriter(s.cs)
}

// fitJSON returns name, which internal/pseudo gives in UTF-8 in limit
// characters (0 for none), for a JSON string that writes \u for each
// character from U+0080: as it is when it is written in limit
// characters, each \u escape counted, else in its ASCII form cut to
// limit; then cut so that its UTF-8 bytes are at most countMax (0 for
// none), never with a space at the end of a cut (M-010 AC-03).
func fitJSON(name string, limit, countMax int) string {
	if limit > 0 && jsonWidth(name) > limit {
		name = pseudo.ASCIIForm(name)
		if len(name) > limit {
			name = strings.TrimRight(name[:limit], " ")
		}
	}
	return fitText(name, countMax, false)
}

// jsonWidth returns the characters of v as a JSON string written with
// \u for each character from U+0080: 6 for each of those (12 for one
// that takes a UTF-16 pair), 2 for " \ and /, which an escape may
// take, 6 for a control character, and 1 for each other one.
func jsonWidth(v string) int {
	n := 0
	for _, r := range v {
		switch {
		case r > 0xFFFF:
			n += 12
		case r >= utf8.RuneSelf || r < 0x20:
			n += 6
		case r == '"' || r == '\\' || r == '/':
			n += 2
		default:
			n++
		}
	}
	return n
}

// fitText returns v, a name in UTF-8 or, with cp1252, in cp1252 bytes,
// cut a character at a time from its end until its UTF-8 bytes are at
// most countMax (0 for none), never with a space at the end of a cut.
func fitText(v string, countMax int, cp1252 bool) string {
	count := func(v string) int {
		if cp1252 {
			return cp1252Len(v)
		}
		return len(v)
	}
	if countMax == 0 || count(v) <= countMax {
		return v
	}
	for v != "" && count(v) > countMax {
		n := 1 // a cp1252 character
		if !cp1252 {
			_, n = utf8.DecodeLastRuneInString(v)
		}
		v = v[:len(v)-n]
	}
	return strings.TrimRight(v, " ")
}

// visitor returns the visitor of a walk of a serialized value at path
// and depth, inside a JSON string when inJSON is true: each leaf swept
// as a value of its own one level deeper, with the path and the names
// that hold it, and each key by the value detectors. A leaf in which a
// name was written in cp1252 bytes (nameWriter) counts its UTF-8 bytes
// in its s: (M-010 D-22); every other leaf counts its bytes. With fit,
// a name in a leaf keeps the digits of the leaf's old s: (countMax).
func (s *valueSweep) visitor(path []string, depth int, inJSON bool) rewrite.Visitor {
	leaf := func(fields []string, old []byte) ([]byte, int) {
		outer, outerMax := s.cp1252, s.countMax
		s.cp1252, s.countMax = false, 0
		if s.fit {
			s.countMax = sameDigitsMax(len(old))
		}
		nv, _ := s.value(old, append(path[:len(path):len(path)], fields...), s.leafLimit(old), depth+1, inJSON)
		n := len(nv)
		if s.cp1252 {
			n = cp1252Len(nv)
		}
		s.cp1252, s.countMax = outer, outerMax
		return nv, n
	}
	return rewrite.Visitor{LeafCount: leaf, Key: s.key}
}

// sameDigitsMax returns the largest number with as many decimal digits
// as n: 9 for 0 to 9, 99 for 10 to 99, and so on.
func sameDigitsMax(n int) int {
	m := 9
	for n > m {
		m = m*10 + 9
	}
	return m
}

// jsonVisitor returns the visitor of a walk of a JSON value at path and
// depth, as visitor does, whose leaves sit inside a JSON string: a leaf
// in which a name was written in UTF-8 under latin1, or under the \u
// escapes of its old string (nameWriter), is written with \u for each
// character from U+0080.
func (s *valueSweep) jsonVisitor(path []string, depth int) rewrite.Visitor {
	leaf := func(fields []string, old []byte, uni bool) ([]byte, bool) {
		outer, outerUni, outerMax := s.named, s.uni, s.countMax
		s.named, s.uni, s.countMax = false, uni, 0
		nv, _ := s.value(old, append(path[:len(path):len(path)], fields...), s.leafLimit(old), depth+1, true)
		ascii := s.named
		s.named, s.uni, s.countMax = outer, outerUni, outerMax
		return nv, ascii
	}
	return rewrite.Visitor{LeafASCII: leaf, Key: s.key}
}

// leafLimit returns the limit of a string old inside a value: its own
// length with fit, else none.
func (s *valueSweep) leafLimit(old []byte) int {
	if s.fit {
		return utf8.RuneCount(old)
	}
	return 0
}

// key sweeps a key of a serialized or JSON value.
func (s *valueSweep) key(old []byte) []byte {
	// A key is a name and data alike: the value detectors run on it,
	// with no name hint and no known user (F-05).
	nk, c := s.sw.Sweep(string(old), sweep.Field{Limit: s.leafLimit(old), Kept: true})
	s.counts = either(s.counts, c)
	return []byte(nk)
}

// looksJSON reports whether v starts as a JSON object or array: its
// first byte that is no JSON space is { or [.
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

// either returns per detector 1 when a or b holds one there, so that a
// value counts once per detector, however many of its strings the
// detector changed.
func either(a, b sweep.Counts) sweep.Counts {
	one := func(x, y int) int {
		if x > 0 || y > 0 {
			return 1
		}
		return 0
	}
	return sweep.Counts{
		Email:     one(a.Email, b.Email),
		Phone:     one(a.Phone, b.Phone),
		IP:        one(a.IP, b.IP),
		Token:     one(a.Token, b.Token),
		KnownUser: one(a.KnownUser, b.KnownUser),
		NameHint:  one(a.NameHint, b.NameHint),
	}
}

// countsOf returns the sweep's counts of one value as the report's.
func countsOf(c sweep.Counts) report.Counts {
	return report.Counts{
		Email: c.Email, Phone: c.Phone, IP: c.IP, Token: c.Token,
		KnownUser: c.KnownUser, NameHint: c.NameHint,
	}
}
