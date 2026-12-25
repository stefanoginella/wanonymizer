package anonymize

import (
	"bytes"
	"errors"
	"slices"
	"strconv"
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
	// uniqueIn names its column when a UNIQUE or PRIMARY KEY holds it
	// (D-29; run.uniqueIn), "" for another column.
	uniqueIn string
	// cs is the charset that the server reads the value in, which the
	// names that the sweep gives are written in (M-010 D-03): its
	// introducer's, else its statement's connection charset.
	cs dump.Charset
	// unswept: the strings of a serialized or JSON value that no field's
	// rule names keep their bytes, not swept (ruledValue; M-008 D-30).
	unswept bool
}

// uniqueIn returns the name of column c of the current statement's table
// for place.uniqueIn: "" when no UNIQUE or PRIMARY KEY holds the column.
func (r *run) uniqueIn(c column) string {
	if !c.unique {
		return ""
	}
	return strings.ToLower(r.stmt.Table + "\x00" + c.name)
}

// sweepToken writes a row value that leaves the run without a rule, or
// whose rule keeps it, after the sweep (M-004 D-01) at p: a string as
// the sweep leaves it, every other literal and NULL as it is. A string
// that starts like a serialized value and cannot be read whole is
// written empty, or, in a UNIQUE column, as a distinct filler (Q-021
// D-17), and unreadable is called (D-09), as it is for each
// such string inside a serialized or JSON value, which is emptied alone
// (Q-021 D-10). It returns what the sweep changed in the value: 0 or 1
// per detector.
func (r *run) sweepToken(tok dump.Token, p place, unreadable func()) (report.Counts, error) {
	if tok.Type != dump.TokString || tok.Empty() {
		return report.Counts{}, r.writeToken(tok)
	}
	orig := tok.Decode()
	// The swept value keeps the token's introducer (WriteValueLike), so
	// that its names are written in the introducer's charset.
	p.cs = tok.Charset(r.stmt.Charset())
	v, did, ok := sweepValue(r.sw, orig, p)
	if !ok {
		unreadable()
		return report.Counts{}, r.writeValue(emptied(r.sw, orig, p))
	}
	for range did.unreadable {
		unreadable()
	}
	r.neverN += did.counts.Never
	if bytes.Equal(v, orig) {
		// Nothing changed: the value keeps its bytes as written.
		return report.Counts{}, r.writeToken(tok)
	}
	// The kept bytes stay in the token's form, so that they keep its
	// character set.
	return countsOf(did.counts), r.writeValueLike(tok, v)
}

// emptied returns what takes the place of orig, a value at p or a string
// inside one, that cannot be read whole: nothing, or, in a UNIQUE column, a
// filler, so that two values that differ only there stay distinct (Q-021
// D-17).
func emptied(sw *sweep.Sweeper, orig []byte, p place) []byte {
	if p.uniqueIn == "" {
		return []byte{}
	}
	return []byte(sw.Filler(string(orig), p.limit))
}

// sweepValue sweeps a decoded string value at p. A value that
// WordPress reads as serialized is read whole and each of its strings
// swept with the value's name and the array keys or properties that hold
// it, so that a secret hint on any of them and else the innermost hint
// covers the string (D-31, F-76), and each
// string key of its arrays and property name of its objects swept as a
// key under the names around it (sweep.Key); one that reads
// as a JSON object or array, the same with each of its strings and
// property names; any other value is swept as text. When the value has
// a limit and its sweep does not fit it, it is swept again with each
// string of it cut to its own length, so that it is no longer than
// before (M-002 D-31), and each name in it cut so that what is written
// keeps the value in its column, counted as written in p.cs, at every
// level of its nesting (M-010 AC-03).
//
// It returns the new value, every byte that no detector changed as it
// is, and what the sweep did in it: per detector, 0 or 1, and the
// strings inside it that look or start serialized and cannot be read
// whole, each emptied alone (D-09, Q-021 D-10); ok is false for a value
// that does so itself, which is emptied whole.
func sweepValue(sw *sweep.Sweeper, v []byte, p place) (out []byte, did swept, ok bool) {
	path := []string{p.name}
	s := newValueSweep(sw, p, false)
	out, nested := s.value(v, path, p.limit, 0, false)
	if s.unreadable {
		return nil, swept{}, false
	}
	if nested && p.limit > 0 && writtenLen(out, p.cs) > p.limit {
		s = newValueSweep(sw, p, true)
		s.top = max(0, p.limit-writtenLen(v, p.cs))
		out, _ = s.value(v, path, p.limit, 0, false)
		if s.unreadable {
			return nil, swept{}, false
		}
	}
	return out, swept{counts: s.counts, unreadable: s.leaves}, true
}

// keptFields is the sweep of the fields that a rule keeps inside a
// serialized or JSON value (F-22): each string swept as a kept column's
// value is, with no name hint and no known user (M-004 D-01, D-27), so
// that free text in a kept field, such as a session's state, still has
// its emails and phone numbers replaced, and a kept type such as
// "order" stays. uniqueIn is that of the value's place, which the strings
// share. counts is what the sweep changed in them, per detector
// 0 or 1; unreadable, how many strings it emptied in them, a kept string
// itself or strings inside it, as they cannot be read whole (D-09);
// counted, that the first rewrite of the value is done, which meets each
// kept string once: a fit that rewrites the value again counts none;
// never, by kept string, what the never list kept in it (M-006 D-08).
type keptFields struct {
	uniqueIn   string
	counts     sweep.Counts
	unreadable int
	counted    bool
	never      map[string]int
}

// total returns counts with Never, the sum of never.
func (k *keptFields) total() sweep.Counts {
	c := k.counts
	for _, n := range k.never {
		c.Never += n
	}
	return c
}

// sweep returns old, a kept field's string, swept in limit characters
// (0 for none), its names written in cs.
func (k *keptFields) sweep(sw *sweep.Sweeper, old []byte, limit int, cs dump.Charset) []byte {
	p := place{limit: limit, kept: true, uniqueIn: k.uniqueIn, cs: cs}
	v, did, ok := sweepValue(sw, old, p)
	if !ok {
		v, did.unreadable = emptied(sw, old, p), 1
	}
	if !k.counted {
		k.unreadable += did.unreadable
	}
	if did.counts.Never > 0 {
		if k.never == nil {
			k.never = map[string]int{}
		}
		k.never[string(old)] = did.counts.Never
	}
	did.counts.Never = 0
	k.counts = either(k.counts, did.counts)
	return v
}

// errNoRoom is the error of a value that its field rules alone take past
// its column's declared length, with each replacement fitted too (M-005
// D-33): no sweep can make room for them, and a cut value would no
// longer read whole. It names no value.
var errNoRoom = errors.New("the column declares too few characters for the replacements of the value's fields")

// ruledValue returns v, a decoded PHP-serialized value, or a JSON value
// with json, with each string that rules name replaced, and each other
// string of it, and each key, swept at p as sweepValue sweeps those of a
// value that it reads whole (M-004 D-01; M-005 D-15). When p has a limit
// and the result is longer than both it and v, the rest is swept again
// with fit, in the characters that the rules leave in the column (M-002
// D-31). When that result still does not fit, the rules' replacements
// are fitted too, each drawn in the room that the value leaves in its
// column (fitRules; M-005 D-33), and the rest swept with fit in what
// they leave; errNoRoom when even that result does not fit. kept is what
// the rules of the kept fields sweep into.
//
// It returns the new value, every byte that neither a rule nor a
// detector changed as it is, and what the sweep did in it, as
// sweepValue. err is the rewrite's error, of a value that cannot be read
// with its rules, which comes before any rule's Replace, or errNoRoom.
func ruledValue(sw *sweep.Sweeper, v []byte, fields []fieldRule, json bool, p place, kept *keptFields) (out []byte, did swept, err error) {
	path := []string{p.name}
	rules := make([]rewrite.Rule, len(fields))
	for i, f := range fields {
		rules[i] = f.rule
	}
	rewriteWith := func(s *valueSweep, rules []rewrite.Rule) ([]byte, error) {
		if p.unswept {
			// The strings that no rule names keep their bytes (M-008 D-30).
			s = nil
		}
		if json {
			if s == nil {
				return rewrite.RewriteJSON(v, rules)
			}
			return rewrite.RewriteJSONWith(v, rules, s.jsonVisitor(path, 0))
		}
		if s == nil {
			return rewrite.Rewrite(v, rules)
		}
		return rewrite.RewriteWith(v, rules, s.visitor(path, 0, false))
	}
	vn := writtenLen(v, p.cs)
	over := func(out []byte) int {
		n := writtenLen(out, p.cs)
		if p.limit == 0 || n <= vn {
			return 0
		}
		return max(0, n-p.limit)
	}
	s := newValueSweep(sw, p, false)
	if out, err = rewriteWith(s, rules); err != nil {
		return nil, swept{}, err
	}
	kept.counted = true
	if over(out) > 0 {
		ruled, err := rewriteWith(nil, rules)
		if err != nil {
			return nil, swept{}, err // not reached: the same value read with the same rules
		}
		s = newValueSweep(sw, p, true)
		s.top = max(0, p.limit-writtenLen(ruled, p.cs))
		if out, err = rewriteWith(s, rules); err != nil {
			return nil, swept{}, err
		}
	}
	// The rules' replacements fitted too (M-005 D-33). A string's room is
	// counted from its decoded bytes, so an escape or a length's digit
	// can take a value past its column still: it is fitted again in that
	// much less room, until it has none.
	if over(out) == 0 {
		return out, swept{counts: s.counts, unreadable: s.leaves}, nil
	}
	ruled := 0 // the strings that the rules name, in the rewrite's order
	counting := slices.Clone(rules)
	for i := range counting {
		counting[i].Replace = func(old []byte) []byte { ruled++; return old }
	}
	if _, err = rewriteWith(nil, counting); err != nil {
		return nil, swept{}, err // not reached: the same value read with the same rules
	}
	fitted := false
	for room := max(0, p.limit-vn); over(out) > 0; {
		if fitted && room == 0 {
			return nil, swept{}, errNoRoom
		}
		fitted = true
		s = newValueSweep(sw, p, true)
		s.top = room
		if out, err = rewriteWith(s, s.fitRules(fields, json, ruled)); err != nil {
			return nil, swept{}, err
		}
		room = max(0, room-over(out))
	}
	return out, swept{counts: s.counts, unreadable: s.leaves}, nil
}

// fitRules returns the rules of fields, whose replacements take their
// parts of s.top, the characters that the value may still grow by in
// its column, in the order that the rewrite meets the ruled strings, n
// of them (M-005 D-33). Each string gets the full replacement when it
// fits in its share of the room left, an even part among it and the
// strings after it, else the one that the rule draws in fewer
// characters, as the sweep's fit mode gives a shorter name, a login and
// an email that fit; when none fits its share, the same in all the room
// left; and an empty string only when none fits that either. An email
// or a login keeps its tag, and its original keeps its one full
// replacement elsewhere in the run, as the full one is drawn first. A
// string's growth is counted as written in the value: inside a JSON
// string with its escapes, else with the digits of its s:. A literal
// rule's text (M-007 D-07) is never cut or emptied: it takes its full
// growth, so a value that it alone takes past its column has no room
// left, and ruledValue stops with errNoRoom (F-11).
func (s *valueSweep) fitRules(fields []fieldRule, json bool, n int) []rewrite.Rule {
	rules := make([]rewrite.Rule, len(fields))
	for i, f := range fields {
		rr, draw := f.rule, f.draw
		size := func(b []byte) int {
			if json {
				return writtenLen(rewrite.JSONBody(b, false, rr.ASCII), s.cs)
			}
			c := len(b)
			if rr.Count != nil {
				c = rr.Count(b)
			}
			return writtenLen(b, s.cs) + len(strconv.Itoa(c))
		}
		// fit returns the replacement of old, which takes was as
		// written, whose growth is room at most, and false when none is.
		fit := func(old []byte, was, room int) ([]byte, bool) {
			nb, err := draw(old, 0)
			for limit := 0; err == nil; {
				d := size(nb) - was
				if d <= room {
					return nb, true
				}
				next := utf8.RuneCount(nb) - (d - room)
				if limit > 0 {
					next = min(next, limit-1)
				}
				if next < 1 {
					break
				}
				limit = next
				nb, err = draw(old, limit)
			}
			return nil, false
		}
		if f.exact {
			rr.Replace = func(old []byte) []byte {
				n--
				nb, err := draw(old, 0)
				if err != nil {
					return old // not reached: a literal with no limit
				}
				s.top -= size(nb) - size(old)
				return nb
			}
			rules[i] = rr
			continue
		}
		rr.Replace = func(old []byte) []byte {
			was := size(old)
			share := s.top / max(1, n)
			n--
			nb, ok := fit(old, was, share)
			if !ok && share < s.top {
				nb, ok = fit(old, was, s.top)
			}
			if !ok {
				nb = []byte{}
			}
			s.top -= size(nb) - was
			return nb
		}
		rules[i] = rr
	}
	return rules
}

// writtenLen returns the characters of v as the server reads it in cs:
// a byte each under latin1, else a UTF-8 character each.
func writtenLen(v []byte, cs dump.Charset) int {
	if cs == dump.CharsetLatin1 {
		return len(v)
	}
	return utf8.RuneCount(v)
}

// swept is what the sweep did in one value.
type swept struct {
	counts sweep.Counts
	// unreadable is how many strings inside the value it emptied, as
	// they look or start serialized and cannot be read whole (D-09).
	unreadable int
}

// valueSweep is the sweep of one value and of the strings inside it.
type valueSweep struct {
	sw *sweep.Sweeper
	// fit: each string inside a serialized or JSON value gets its own
	// length as its limit.
	fit bool
	// kept: the value is one that a rule keeps (D-27); uniqueIn is that
	// of its place (D-29).
	kept     bool
	uniqueIn string
	// cs is the charset that the names of the sweep are written in
	// (M-010 D-03).
	cs dump.Charset
	// named: a name with a character from U+0080 was written in UTF-8
	// inside a JSON string under latin1, or under uni, since the JSON
	// string's leaf began (jsonVisitor); jsonName is the writer that
	// records it, made once. uni: the old string of the JSON leaf being
	// swept writes \u escapes, so that its new one does too.
	named    bool
	uni      bool
	jsonName func(name string, limit int) string
	// cp1252: a name was written in cp1252 bytes under latin1 outside
	// a JSON string since the serialized string's leaf began (visitor);
	// textName is the writer that records it, made once. utf8Name is the
	// writer of a name in UTF-8 with fit, made once.
	cp1252   bool
	textName func(name string, limit int) string
	utf8Name func(name string, limit int) string
	// levels, with fit, holds the strings around the leaf or key being
	// swept, the outermost first and its own last: each a leaf of a walk
	// of a serialized or JSON value, or a key as the last. top, with fit, is how many more
	// characters the value may take in its column.
	levels []level
	top    int
	counts sweep.Counts
	// unreadable: the value looks or starts serialized and cannot be read
	// whole; leaves: the strings inside it that do, each emptied alone.
	unreadable bool
	leaves     int
}

// newValueSweep returns the sweep of a value at p, with fit or not.
func newValueSweep(sw *sweep.Sweeper, p place, fit bool) *valueSweep {
	return &valueSweep{sw: sw, kept: p.kept, uniqueIn: p.uniqueIn, cs: p.cs, fit: fit}
}

// value sweeps v, a value or a string inside one at the depth whose
// column, key, and fields are path, and reports whether it read v as a
// serialized or JSON value. inJSON: v sits inside a JSON string, at any
// depth.
func (s *valueSweep) value(v []byte, path []string, limit, depth int, inJSON bool) ([]byte, bool) {
	if depth < maxNest {
		if rewrite.MaybeSerialized(v) {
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
			return s.emptyLeaf(v), false
		}
		if looksJSON(v) {
			// Text that is not JSON is swept as text below.
			if out, err := rewrite.WalkJSONWith(v, s.jsonVisitor(path, depth)); err == nil {
				return out, true
			}
		}
	}
	nv, c := s.sw.Sweep(string(v), sweep.Field{Path: path, Limit: limit, Kept: s.kept, Unique: s.uniqueIn != "", Column: s.uniqueIn,
		Name: s.nameWriter(inJSON), Latin1: s.cs == dump.CharsetLatin1})
	s.counts = either(s.counts, c)
	if nv == string(v) {
		return v, false
	}
	return []byte(nv), false
}

// emptyLeaf returns what takes the place of v (emptied), a string inside a
// value that looks or starts serialized and cannot be read whole, and
// counts it.
func (s *valueSweep) emptyLeaf(v []byte) []byte {
	s.leaves++
	return emptied(s.sw, v, place{uniqueIn: s.uniqueIn, limit: s.leafLimit(v)})
}

// nameWriter returns the writer of the names of the sweep in s.cs (see
// nameIn). Inside a JSON string under latin1, or whose old string
// writes \u escapes, it is the one that keeps a name in UTF-8 and
// records one with a character from U+0080, so that its JSON string is
// written with \u for each such character (jsonVisitor), as PHP's
// json_encode() writes it by default: the JSON text stays ASCII, which
// latin1 holds, and decodes to the accented name (M-010 AC-03). Outside
// a JSON string under latin1, it is the one that writes a name in
// cp1252 bytes and records it, so that its s: counts its UTF-8 bytes
// (visitor; M-010 D-22). With fit, each cuts the name to what is
// written (fitName), as does the one of a name in UTF-8.
func (s *valueSweep) nameWriter(inJSON bool) func(string, int) string {
	latin1 := s.cs == dump.CharsetLatin1
	switch {
	case inJSON && (latin1 || s.uni):
		if s.jsonName == nil {
			s.jsonName = func(name string, limit int) string {
				if s.fit {
					name = s.fitName(name, limit, true)
				}
				// An ASCII name needs no \u escape: its JSON string keeps
				// its style.
				if pseudo.ASCIIForm(name) != name {
					s.named = true
				}
				return name
			}
		}
		return s.jsonName
	case !inJSON && latin1:
		if s.textName == nil {
			s.textName = func(name string, limit int) string {
				s.cp1252 = true
				if s.fit {
					return s.fitName(name, limit, false)
				}
				return nameIn(name, dump.CharsetLatin1, limit)
			}
		}
		return s.textName
	case s.fit && s.cs == dump.CharsetUTF8:
		if s.utf8Name == nil {
			s.utf8Name = func(name string, limit int) string {
				return s.fitName(name, limit, false)
			}
		}
		return s.utf8Name
	}
	return nameWriter(s.cs)
}

// fitName returns name, which internal/pseudo gives in UTF-8 in limit
// characters (0 for none), as the leaf being swept with fit writes it:
// in cp1252 bytes under latin1 outside a JSON string (nameIn), else in
// UTF-8, written with \u escapes inside a JSON string with inJSON. It is
// the longest start of name, cut between whole characters and never
// with a space at the end, that fits: when the leaf is a JSON string
// itself, in limit characters with each \u escape counted, so that it
// keeps its accents and no escape is split (M-010 D-24), whereas a name
// in a serialized leaf, which no JSON escapes itself, is cut only so
// that its s: keeps its digits (D-23); and in every string around it
// and in the value's column, as written (place).
func (s *valueSweep) fitName(name string, limit int, inJSON bool) string {
	cp1252 := !inJSON && s.cs == dump.CharsetLatin1
	// own is the leaf's level when it is a JSON string, whose escapes
	// count in its limit.
	var own *level
	if n := len(s.levels); inJSON && n > 0 && s.levels[n-1].json {
		own = &s.levels[n-1]
	}
	for c := name; ; {
		x := c
		if cp1252 {
			x = nameIn(c, dump.CharsetLatin1, limit)
		}
		if (own == nil || limit == 0 || len(rewrite.JSONBody([]byte(c), own.slash, true)) <= limit) && s.place(x, cp1252, false) {
			s.place(x, cp1252, true)
			return x
		}
		if c == "" {
			return c
		}
		_, n := utf8.DecodeLastRuneInString(c)
		c = strings.TrimRight(c[:len(c)-n], " ")
	}
}

// level is a string around the leaf being swept with fit, the leaf's
// own included (valueSweep.levels): a leaf of a walk of a serialized or
// JSON value.
type level struct {
	// old is the string's old text, decoded.
	old []byte
	// json: a JSON string, which the walk writes again whole once it
	// changes: with \/ for each / with slash, and with \u for each
	// character from U+0080 with uni, as its old string is, or once a
	// name in it needs them (place). written is its text between the
	// quotes as the walk writes it now: as it is in the value until a
	// name changes it, then its old text in the style it took.
	//
	// Else a serialized string, whose s: may count room more bytes than
	// its old one, and each s: around it inside the same serialized
	// value too, with as many digits as before.
	json       bool
	slash, uni bool
	written    []byte
	room       int
}

// place reports whether x, a name as the leaf being swept with fit
// writes it (in cp1252 bytes with cp1252), fits in place of the leaf's
// old text: each serialized string around it within the room of its s:,
// and the value within its column (s.top), each counted exactly as the
// walk writes it at its level: through the escapes of each JSON string
// between, in the style the walk writes that string in (its \/, and its
// \u escapes, the ones that x needs in the nearest one around it under
// latin1 when it is in UTF-8 with a character from U+0080, included),
// and with what writing that string again whole in that style adds to
// its text as written now. With apply, x takes its part of each room,
// and each JSON string around it keeps that style. apply comes only
// after a check of the same x.
func (s *valueSweep) place(x string, cp1252, apply bool) bool {
	n := len(s.levels)
	if n == 0 || x == string(s.levels[n-1].old) {
		return true // no change: the walk writes nothing again
	}
	turned := -1 // the JSON string that x turns to \u escapes
	if s.cs == dump.CharsetLatin1 && !cp1252 && pseudo.ASCIIForm(x) != x {
		for i := n - 1; i >= 0; i-- {
			if s.levels[i].json {
				if !s.levels[i].uni {
					turned = i
				}
				break
			}
		}
	}
	// nb and ob are what changes at each level, as written there: x and
	// the leaf's old text, and for each JSON string inside the level
	// that is written again in another style than its text as written
	// now, its old text in the new style and as written now. A walk
	// encodes each character alone, so the lengths of the parts add up.
	nb, ob := []byte(x), s.levels[n-1].old
	for i := n - 1; i >= 0; i-- {
		l := &s.levels[i]
		if l.json {
			uni := l.uni || i == turned
			nb, ob = rewrite.JSONBody(nb, l.slash, uni), rewrite.JSONBody(ob, l.slash, uni)
			if w := rewrite.JSONBody(l.old, l.slash, uni); !bytes.Equal(w, l.written) {
				nb, ob = append(nb, w...), append(ob, l.written...)
				if apply {
					l.written = w
				}
			}
			if apply {
				l.uni = uni
			}
			continue
		}
		d := len(nb) - len(ob)
		if cp1252 {
			d = cp1252Len(nb) - len(ob)
		}
		if d > l.room {
			return false
		}
		if apply {
			l.room -= d
		}
	}
	d := writtenLen(nb, s.cs) - writtenLen(ob, s.cs)
	if d > s.top {
		return false
	}
	if apply {
		s.top -= d
	}
	return true
}

// visitor returns the visitor of a walk of a serialized value at path
// and depth, inside a JSON string when inJSON is true: each leaf swept
// as a value of its own one level deeper, with the path and the names
// that hold it (serialLeaf), each key with the names around it, and each
// string that cannot be read whole emptied alone (Q-021 D-10).
func (s *valueSweep) visitor(path []string, depth int, inJSON bool) rewrite.Visitor {
	v := rewrite.Visitor{Unreadable: s.emptyLeaf}
	v.KeyCount = func(fields []string, old []byte) ([]byte, int) {
		return s.serialString(old, 0, func() []byte { return s.key(path, fields, old, inJSON) })
	}
	v.IntKey = func(fields []string, old []byte) ([]byte, int) {
		return s.intKey(path, fields, old, inJSON)
	}
	if s.fit {
		v.KeyAgain = s.keyAgain(path)
		v.LeafRoom = func(fields []string, old []byte, room int) ([]byte, int) {
			return s.serialLeaf(path, fields, old, room, depth, inJSON)
		}
		return v
	}
	v.LeafCount = func(fields []string, old []byte) ([]byte, int) {
		return s.serialLeaf(path, fields, old, 0, depth, inJSON)
	}
	return v
}

// serialLeaf sweeps the leaf old of a serialized value at path, under
// fields, and returns it and what its s: counts (serialString).
func (s *valueSweep) serialLeaf(path, fields []string, old []byte, room, depth int, inJSON bool) ([]byte, int) {
	return s.serialString(old, room, func() []byte {
		nv, _ := s.value(old, append(path[:len(path):len(path)], fields...), s.leafLimit(old), depth+1, inJSON)
		return nv
	})
}

// serialString returns what sweep gives for old, a leaf or a key of a
// serialized value, and what its s: counts: its UTF-8 bytes when a name
// was written in it in cp1252 bytes (nameWriter; M-010 D-22), else its
// bytes. With fit, room is the most that its s: may count beyond
// len(old) (rewrite.Visitor.LeafRoom); it is 0 for a key, so that no s:
// around the key gains a digit either.
func (s *valueSweep) serialString(old []byte, room int, sweep func() []byte) ([]byte, int) {
	outer := s.cp1252
	s.cp1252 = false
	if s.fit {
		s.levels = append(s.levels, level{old: old, room: room})
	}
	nv := sweep()
	if s.fit {
		s.levels = s.levels[:len(s.levels)-1]
	}
	n := len(nv)
	if s.cp1252 {
		n = cp1252Len(nv)
	}
	s.cp1252 = outer
	return nv, n
}

// jsonVisitor returns the visitor of a walk of a JSON value at path and
// depth, as visitor does, whose leaves and keys sit inside a JSON string
// (jsonString).
func (s *valueSweep) jsonVisitor(path []string, depth int) rewrite.Visitor {
	leaf := func(fields []string, old []byte, style rewrite.JSONStyle) ([]byte, bool) {
		return s.jsonString(old, style, func() []byte {
			nv, _ := s.value(old, append(path[:len(path):len(path)], fields...), s.leafLimit(old), depth+1, true)
			return nv
		})
	}
	key := func(fields []string, old []byte, style rewrite.JSONStyle) ([]byte, bool) {
		return s.jsonString(old, style, func() []byte { return s.key(path, fields, old, true) })
	}
	v := rewrite.Visitor{LeafASCII: leaf, KeyASCII: key}
	if s.fit {
		v.KeyAgain = s.keyAgain(path)
	}
	return v
}

// jsonString returns what sweep gives for old, a leaf or a key of a JSON
// value that is written in style, and whether it is written with \u for
// each character from U+0080: when a name with such a character was
// written in it in UTF-8 under latin1, or under the \u escapes of its
// old string (nameWriter).
func (s *valueSweep) jsonString(old []byte, style rewrite.JSONStyle, sweep func() []byte) ([]byte, bool) {
	outer, outerUni := s.named, s.uni
	s.named, s.uni = false, style.Uni
	if s.fit {
		s.levels = append(s.levels, level{old: old, json: true, slash: style.Slash, uni: style.Uni, written: style.Raw})
	}
	nv := sweep()
	if s.fit {
		s.levels = s.levels[:len(s.levels)-1]
	}
	ascii := s.named
	s.named, s.uni = outer, outerUni
	return nv, ascii
}

// leafLimit returns the limit of a string old inside a value: its own
// length with fit, else none.
func (s *valueSweep) leafLimit(old []byte) int {
	if s.fit {
		return utf8.RuneCount(old)
	}
	return 0
}

// key sweeps old, a key of a serialized or JSON value at path, in an
// array or object under fields. inJSON is value's.
func (s *valueSweep) key(path, fields []string, old []byte, inJSON bool) []byte {
	k := string(old)
	nk, c := s.sw.Key(k, s.keyField(path, s.leafLimit(old), s.nameWriter(inJSON)), fields...)
	s.counts = either(s.counts, c)
	if nk == k {
		return old
	}
	return []byte(nk)
}

// keyField is the sweep.Field of a key of a value at path.
func (s *valueSweep) keyField(path []string, limit int, name func(string, int) string) sweep.Field {
	return sweep.Field{Path: path, Limit: limit, Kept: s.kept, Name: name, Latin1: s.cs == dump.CharsetLatin1}
}

// intKey sweeps old, an integer key of a serialized array, as key does
// (sweep.IntKey), and returns it and what its s: counts. A changed one is
// written as a string key, with more bytes around it, and more still
// inside a JSON string, which escapes its quotes: with fit, the new key is
// that much shorter, so that the element is no longer than before, and it
// is empty when that leaves no room. A name in it is in its ASCII form, of
// a byte each at any level.
func (s *valueSweep) intKey(path, fields []string, old []byte, inJSON bool) ([]byte, int) {
	sweepKey := func(limit int, name func(string, int) string) []byte {
		k := string(old)
		nk, c := s.sw.IntKey(k, s.keyField(path, limit, name), fields...)
		s.counts = either(s.counts, c)
		if nk == k {
			return old
		}
		return []byte(nk)
	}
	if !s.fit {
		return s.serialString(old, 0, func() []byte { return sweepKey(0, s.nameWriter(inJSON)) })
	}
	around := []byte(`s:1:"";`)
	for _, l := range slices.Backward(s.levels) {
		if l.json {
			around = rewrite.JSONBody(around, l.slash, l.uni)
		}
	}
	limit := len(old) - (len(around) - len(`i:;`)) // a key of 1 to 9 bytes
	if limit > 9 {
		limit = max(9, limit-1) // its length has one digit more
	}
	nk := sweepKey(max(1, limit), func(name string, limit int) string {
		v := pseudo.ASCIIForm(name)
		return strings.TrimRight(v[:min(len(v), limit)], " ")
	})
	if limit < 1 && !bytes.Equal(nk, old) {
		nk = nil
	}
	return nk, len(nk)
}

// keyAgain returns the Visitor.KeyAgain of a walk at path with fit: the
// new text of a key that takes a suffix of less characters, cut so that
// the two are no longer than the text that the key got first. The key is
// swept again in fewer characters, so that a login or an email keeps its
// tag. A name with an accent is the first text without its last
// characters, which took their room already (place), as an accent can take
// more than one character there.
func (s *valueSweep) keyAgain(path []string) func(fields []string, old, repl []byte, less int) ([]byte, int) {
	return func(fields []string, old, repl []byte, less int) ([]byte, int) {
		limit := utf8.RuneCount(repl) - less
		if limit < 1 {
			return nil, 0
		}
		named := false
		nk, _ := s.sw.Key(string(old), s.keyField(path, limit, func(name string, _ int) string {
			if pseudo.ASCIIForm(name) == name {
				return name
			}
			named = true
			cut := string(repl)
			for range less {
				_, n := utf8.DecodeLastRuneInString(cut)
				cut = cut[:len(cut)-n]
			}
			return strings.TrimRight(cut, " ")
		}), fields...)
		if named && s.cs == dump.CharsetLatin1 {
			return []byte(nk), cp1252Len(nk) // only a serialized key counts it
		}
		return []byte(nk), len(nk)
	}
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
// detector changed; and under Never the sum of a's and b's, so that each
// detection that the never list kept counts (M-006 D-08).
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
		Never:     a.Never + b.Never,
	}
}

// countsOf returns the sweep's counts of one value as the report's.
func countsOf(c sweep.Counts) report.Counts {
	return report.Counts{
		Email: c.Email, Phone: c.Phone, IP: c.IP, Token: c.Token,
		KnownUser: c.KnownUser, NameHint: c.NameHint,
	}
}
