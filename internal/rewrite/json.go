package rewrite

import (
	"bytes"
	"errors"
	"fmt"
	"slices"
	"strconv"
	"unicode/utf16"
	"unicode/utf8"
)

// maxJSONDepth is the depth of PHP's json_decode(): the deepest nesting
// of objects and arrays that it reads.
const maxJSONDepth = 512

// errNotJSON is the error of text that WalkJSON does not read as JSON.
// The reason is a fixed text: an error never holds a byte of the value.
var errNotJSON = errors.New("not a JSON value")

func notJSON(reason string, at int) error {
	return fmt.Errorf("%w: %s at byte %d", errNotJSON, reason, at)
}

// WalkJSON reads value whole as a JSON object or array (RFC 8259, with
// optional whitespace around it) and calls visit with each string value
// in the order of the text: its name and its decoded bytes. The name is
// the property that holds the string; for an element of an array, the
// name of the array, and "" at the top. Property names are no leaves.
//
// WalkJSON calls visit only once the text is read whole, so an error
// comes before any call. It writes each changed string as a JSON string
// in the style of the old one (\/ for / and \u for each character from
// U+0080, when the old one escaped them) and keeps every other byte,
// escapes and whitespace included; when nothing changes it returns a
// copy of value. Text that is not an object or an array, not valid
// UTF-8, nested deeper than PHP's 512, or that holds a lone UTF-16
// surrogate gives an error: the caller treats it as text.
func WalkJSON(value []byte, visit visitFunc) ([]byte, error) {
	return WalkJSONWith(value, Visitor{Leaf: lastName(visit)})
}

// WalkJSONWith walks value as WalkJSON does, and calls v.Leaf, or
// v.LeafASCII when it is not nil, with each string value and its path:
// the property of each object level, the outermost first; and v.Key,
// when it is not nil, with each property name, which it writes again as
// a changed string is written.
func WalkJSONWith(value []byte, v Visitor) ([]byte, error) {
	return RewriteJSONWith(value, nil, v)
}

// RewriteJSON reads value whole as WalkJSON does and returns it with the
// strings that the rules name, or that are under the path of an All
// rule, replaced, each written as WalkJSON writes a changed string (with
// \u for each character from U+0080 with the rule's ASCII too), and
// every other byte as read. With no rule, or when no rule changes a
// string, it returns a copy of value. A string that two rules name takes
// the first rule whose path ends at it, else the first All rule above it
// (record D-16).
//
// A rule's path names the strings of a JSON value as it names those of
// a serialized one (Rule): an object's property by its name, compared
// byte for byte with its decoded name (each property of that name, when
// an object holds it twice), an array's element by its index in
// decimal, and * for each element of an array, or, in a middle part,
// each property of an object too (M-008 D-30). As for a serialized
// value, a path that meets its data in another shape than a string makes
// the value unreadable, so that no ruled field is copied in a shape that
// no rule reads: it ends at an object, an array, or a number, goes on
// through a number or through a string that is not empty, or a * last
// part meets an object. A number at the end of the path stays where the
// rule asks for it (Rule.Numbers). A path that ends at or meets true,
// false, or null, or that the value does not hold, changes nothing. Under
// the path of an All rule, every string is replaced and every other value stays.
//
// A recursive path, **.name (M-005 D-32), names the value of each
// property name of each object, at any depth, in objects inside arrays
// too, and under another rule's path: a string there is the rule's, and
// any other value does not match, so it changes nothing and is read on
// as any value is. With All, an object or array there is the rule's
// whole, as under a fixed path (record D-16). It never makes the value
// unreadable.
//
// An error comes before any call of a rule's Replace: the error of
// WalkJSON for text that is not JSON, or ErrUnreadable for a path that
// meets another shape. An error never holds a byte of the value.
func RewriteJSON(value []byte, rules []Rule) ([]byte, error) {
	return RewriteJSONWith(value, rules, Visitor{})
}

// RewriteJSONWith rewrites value as RewriteJSON does and walks it as
// WalkJSONWith does, with v, over the strings that no rule names, so
// that the sweep reads the fields that no rule names (M-004 D-01, M-005
// D-15): a string that a rule names is no leaf. Its errors are those of
// RewriteJSON, and come before any call of v.
func RewriteJSONWith(value []byte, rules []Rule, v Visitor) ([]byte, error) {
	s := &jsonScan{src: value}
	s.setRules(rules)
	if err := s.top(); err != nil {
		return nil, err
	}
	s = &jsonScan{src: value, visit: v.Leaf, visitASCII: v.LeafASCII, key: v.Key, ruled: v.Ruled, unvisited: v.Ruled}
	s.setRules(rules)
	s.walk = v.Leaf != nil || v.LeafASCII != nil || len(s.rules) > 0
	if err := s.top(); err != nil {
		return nil, err // not reached: the first pass read the same text
	}
	if len(s.edits) == 0 {
		return bytes.Clone(value), nil
	}
	size := len(value)
	for _, e := range s.edits {
		size += len(e.text) - (e.end - e.start)
	}
	out := make([]byte, 0, size)
	at := 0
	for _, e := range s.edits {
		out = append(out, value[at:e.start]...)
		out = append(out, e.text...)
		at = e.end
	}
	return append(out, value[at:]...), nil
}

// jsonScan reads JSON text. Without walk it only checks the text, and
// the paths of the rules against it.
type jsonScan struct {
	src   []byte
	pos   int
	depth int
	// walk: the rules replace their strings, and visit, or visitASCII in
	// its place, takes each other leaf.
	walk       bool
	visit      func(path []string, old []byte) []byte
	visitASCII func(path []string, old []byte, style JSONStyle) ([]byte, bool)
	key        func(old []byte) []byte
	// ruled: only the elements of the top level that a rule's path enters
	// are visited (Visitor.Ruled); unvisited: the scan is not inside one.
	ruled, unvisited bool
	edits            []jsonEdit
	// rules are the rules with a Replace, parts their paths split at ".",
	// and states the state of each at the top: at the first part. A
	// recursive rule (**.name) has no state at the top: recs are their
	// indexes in rules, and each property of their name starts one at
	// the end of its path.
	rules  []Rule
	parts  [][]string
	states []state
	recs   []int
	// keys holds the key of each level above the value being read, a
	// property's name or an array's index, when a rule wants them
	// (wantKeys; Rule.Keys).
	keys     []string
	wantKeys bool
}

// setRules keeps the rules that replace a string.
func (s *jsonScan) setRules(rules []Rule) {
	for _, r := range rules {
		if r.Replace == nil {
			continue
		}
		parts := splitPath(r.Path)
		if isRecursive(parts) {
			s.recs = append(s.recs, len(s.rules))
		} else {
			s.states = append(s.states, state{rule: len(s.rules)})
		}
		s.rules = append(s.rules, r)
		s.parts = append(s.parts, parts)
		s.wantKeys = s.wantKeys || r.Keys != nil
	}
}

// isRecursive reports whether a path's parts are those of a recursive
// path, **.name.
func isRecursive(parts []string) bool {
	return len(parts) == 2 && parts[0] == "**"
}

// loose reports whether st is a state whose value may hold another
// shape than a string, which then changes nothing: an All rule at or
// under the end of its path, where every string is its and every other
// value stays, or a recursive rule.
func (s *jsonScan) loose(st state) bool {
	return st.part == len(s.parts[st.rule]) && (s.rules[st.rule].All || isRecursive(s.parts[st.rule]))
}

// keepsNumber reports whether a number is at the end of st's path and its
// rule keeps it (Rule.Numbers); whole: it is written in digits only.
func (s *jsonScan) keepsNumber(st state, whole bool) bool {
	return st.part == len(s.parts[st.rule]) && s.rules[st.rule].Numbers.keep(whole)
}

// endsHere reports whether a state of states that is not loose ends at
// the value: a path that ends at an object, an array, or a number.
func (s *jsonScan) endsHere(states []state) bool {
	return slices.ContainsFunc(states, func(st state) bool {
		return st.part == len(s.parts[st.rule]) && !s.loose(st)
	})
}

// recursive returns next with a state, at the end of its path, of each
// recursive rule of the property name.
func (s *jsonScan) recursive(next []state, name []byte) []state {
	for _, r := range s.recs {
		if string(name) == s.parts[r][1] {
			next = append(next, state{rule: r, part: len(s.parts[r])})
		}
	}
	return next
}

// enterItem returns the states of states that reach an element of an
// object or array: the one of the property name in an object (array
// false), else the one of index in an array, and an error when a *
// part meets a property, which only an array's element has.
func (s *jsonScan) enterItem(states []state, array bool, name string, index int) ([]state, error) {
	if len(states) == 0 {
		return nil, nil
	}
	var next []state
	for _, st := range states {
		parts := s.parts[st.rule]
		switch {
		case st.part >= len(parts):
			// An All rule, a recursive one too (record D-16): every
			// element is under its path. A recursive rule's value that
			// is no string does not match without All: each property of
			// its name inside starts its own state.
			if s.rules[st.rule].All {
				next = append(next, state{rule: st.rule, part: st.part, under: true})
			}
		case parts[st.part] == "*":
			// At the end of a path, * names an array's elements only; in a
			// middle part, each property of an object too (M-008 D-30).
			if !array && st.part == len(parts)-1 {
				return nil, unreadable("a ruled list element in an object", s.pos)
			}
			next = append(next, state{rule: st.rule, part: st.part + 1})
		case array && parts[st.part] == strconv.Itoa(index), !array && partNames(parts[st.part], name, false):
			next = append(next, state{rule: st.rule, part: st.part + 1})
		}
	}
	return next, nil
}

// jsonEdit is a changed string: the span of the old string, quotes
// included, and the new string as JSON text.
type jsonEdit struct {
	start, end int
	text       []byte
	style      jsonString // a key's old string, whose escapes its new one follows
}

// jsonString is a string token: its span, quotes included, and what its
// escapes hold.
type jsonString struct {
	start, end int
	escaped    bool // it holds an escape
	slash      bool // it holds \/
	uni        bool // it holds a \u escape of a character from U+0080
}

// top reads the whole text: an object or an array inside whitespace.
func (s *jsonScan) top() error {
	s.space()
	if s.pos >= len(s.src) || s.src[s.pos] != '{' && s.src[s.pos] != '[' {
		return notJSON("no object or array", s.pos)
	}
	if err := s.value(nil, s.states); err != nil {
		return err
	}
	s.space()
	if s.pos != len(s.src) {
		return notJSON("data after the end", s.pos)
	}
	return nil
}

// space skips JSON whitespace.
func (s *jsonScan) space() {
	for s.pos < len(s.src) {
		switch s.src[s.pos] {
		case ' ', '\t', '\n', '\r':
			s.pos++
		default:
			return
		}
	}
}

// value reads one value after any whitespace; path is the path of its
// strings, and states the states of the rules that reach it.
func (s *jsonScan) value(path []string, states []state) error {
	s.space()
	if s.pos >= len(s.src) {
		return notJSON("a cut value", s.pos)
	}
	switch c := s.src[s.pos]; {
	case c == '{':
		return s.object(path, states)
	case c == '[':
		return s.array(path, states)
	case c == '"':
		str, err := s.str()
		if err != nil {
			return err
		}
		return s.stringValue(path, states, str)
	case c == 't':
		return s.word("true")
	case c == 'f':
		return s.word("false")
	case c == 'n':
		return s.word("null")
	case c == '-' || c >= '0' && c <= '9':
		at := s.pos
		if err := s.number(); err != nil {
			return err
		}
		// A path that ends at a number, or goes on through one, finds its
		// data in another shape than a string (fails closed, as a
		// serialized integer does), but for a number that the rule keeps at
		// the end of its path. Under an All rule, a number stays, and a
		// recursive rule's number does not match.
		whole := digitsOnly(s.src[at:s.pos])
		for _, st := range states {
			if !s.loose(st) && !s.keepsNumber(st, whole) {
				return unreadable("a ruled field that is not a string", at)
			}
		}
		return nil
	}
	return notJSON("an unknown token", s.pos)
}

// stringValue handles string t at path, which states reach: the rule of
// firstRule replaces it; a path that goes on through it makes the value
// unreadable unless it is empty, as it holds no field; any other string
// is a leaf.
func (s *jsonScan) stringValue(path []string, states []state, t jsonString) error {
	first, through := firstRule(states, s.parts, nil)
	switch {
	case first >= 0:
		if s.walk {
			s.replace(t, s.rules[first])
		}
		return nil
	case through && t.end-t.start > 2:
		return unreadable("a ruled field inside a string", t.start)
	}
	if s.walk {
		s.leaf(path, t)
	}
	return nil
}

// replace keeps the edit of string t that rule r replaces, when it
// changes: in the style of the old string, with \u for each character
// from U+0080 with r.ASCII too.
func (s *jsonScan) replace(t jsonString, r Rule) {
	old := s.decode(t)
	if r.Keys != nil {
		r.Keys(s.keys)
	}
	nb := r.Replace(old)
	if bytes.Equal(nb, old) {
		return
	}
	s.edits = append(s.edits, jsonEdit{start: t.start, end: t.end, text: encodeJSONString(nb, t.slash, t.uni || r.ASCII)})
}

// enter reads the { or [ that opens a level.
func (s *jsonScan) enter() error {
	s.depth++
	if s.depth > maxJSONDepth {
		return notJSON("nesting deeper than 512", s.pos)
	}
	s.pos++
	s.space()
	return nil
}

// object reads {"name": value, …}, whose values take the path of the
// object and their name, and the states of states that reach them.
func (s *jsonScan) object(path []string, states []state) error {
	if s.endsHere(states) {
		return unreadable("a ruled field that is not a string", s.pos)
	}
	if err := s.enter(); err != nil {
		return err
	}
	if s.pos < len(s.src) && s.src[s.pos] == '}' {
		s.pos++
		s.depth--
		return nil
	}
	var keys []levelKey
	var edits []int // per key of keys, its edit, or -1
	for {
		s.space()
		if s.pos >= len(s.src) || s.src[s.pos] != '"' {
			return notJSON("a missing property name", s.pos)
		}
		key, err := s.str()
		if err != nil {
			return err
		}
		var name string
		var old []byte
		if s.walk || len(states) > 0 || len(s.recs) > 0 {
			old = s.decode(key)
			name = string(old)
			if s.walk && s.key != nil && !s.unvisited {
				k, edit := levelKey{old: old}, -1
				if nk := s.key(old); !bytes.Equal(nk, old) {
					// Its text comes once the object's keys are settled.
					k.repl, k.changed, edit = nk, true, len(s.edits)
					s.edits = append(s.edits, jsonEdit{start: key.start, end: key.end, style: key})
				}
				keys, edits = append(keys, k), append(edits, edit)
			}
		}
		s.space()
		if s.pos >= len(s.src) || s.src[s.pos] != ':' {
			return notJSON("a missing colon", s.pos)
		}
		s.pos++
		next, err := s.enterItem(states, false, name, 0)
		if err != nil {
			return err
		}
		if s.ruled && s.depth == 1 {
			s.unvisited = len(next) == 0
		}
		next = s.recursive(next, old)
		if err := s.itemValue(append(path[:len(path):len(path)], name), next, name); err != nil {
			return err
		}
		if s.ruled && s.depth == 1 {
			s.unvisited = true
		}
		done, err := s.next('}')
		if err != nil {
			return err
		}
		if done {
			s.settle(keys, edits)
			return nil
		}
	}
}

// settle writes the changed keys of one object, settled by settleKeys,
// into their edits.
func (s *jsonScan) settle(keys []levelKey, edits []int) {
	if !slices.ContainsFunc(keys, func(k levelKey) bool { return k.changed }) {
		return
	}
	settleKeys(keys, false)
	for i, k := range keys {
		if k.changed {
			e := &s.edits[edits[i]]
			e.text = encodeJSONString(k.repl, e.style.slash, e.style.uni)
		}
	}
}

// itemValue reads the value of an element of an object or array, whose
// key is key, as value reads it, with key on s.keys while a rule wants
// them.
func (s *jsonScan) itemValue(path []string, states []state, key string) error {
	if !s.wantKeys {
		return s.value(path, states)
	}
	s.keys = append(s.keys, key)
	err := s.value(path, states)
	s.keys = s.keys[:len(s.keys)-1]
	return err
}

// array reads [value, …], whose values take the path of the array, and
// the states of states that reach each by its index.
func (s *jsonScan) array(path []string, states []state) error {
	if s.endsHere(states) {
		return unreadable("a ruled field that is not a string", s.pos)
	}
	if err := s.enter(); err != nil {
		return err
	}
	if s.pos < len(s.src) && s.src[s.pos] == ']' {
		s.pos++
		s.depth--
		return nil
	}
	for i := 0; ; i++ {
		next, err := s.enterItem(states, true, "", i)
		if err != nil {
			return err
		}
		if s.ruled && s.depth == 1 {
			s.unvisited = len(next) == 0
		}
		key := ""
		if s.wantKeys {
			key = strconv.Itoa(i)
		}
		if err := s.itemValue(path, next, key); err != nil {
			return err
		}
		if done, err := s.next(']'); done || err != nil {
			return err
		}
	}
}

// next reads the , between two elements, or the closing byte, and then
// reports that the level is done.
func (s *jsonScan) next(closing byte) (bool, error) {
	s.space()
	if s.pos >= len(s.src) {
		return false, notJSON("a cut value", s.pos)
	}
	switch s.src[s.pos] {
	case ',':
		s.pos++
		return false, nil
	case closing:
		s.pos++
		s.depth--
		return true, nil
	}
	return false, notJSON("a missing comma", s.pos)
}

// word reads true, false, or null.
func (s *jsonScan) word(w string) error {
	if !bytes.HasPrefix(s.src[s.pos:], []byte(w)) {
		return notJSON("an unknown token", s.pos)
	}
	s.pos += len(w)
	return nil
}

// number reads -?(0|[1-9][0-9]*)(\.[0-9]+)?([eE][+-]?[0-9]+)?.
func (s *jsonScan) number() error {
	start := s.pos
	if s.src[s.pos] == '-' {
		s.pos++
	}
	switch {
	case s.pos < len(s.src) && s.src[s.pos] == '0':
		s.pos++
	case s.digits() == 0:
		return notJSON("a malformed number", start)
	}
	if s.pos < len(s.src) && s.src[s.pos] == '.' {
		s.pos++
		if s.digits() == 0 {
			return notJSON("a malformed number", start)
		}
	}
	if s.pos < len(s.src) && (s.src[s.pos] == 'e' || s.src[s.pos] == 'E') {
		s.pos++
		if s.pos < len(s.src) && (s.src[s.pos] == '+' || s.src[s.pos] == '-') {
			s.pos++
		}
		if s.digits() == 0 {
			return notJSON("a malformed number", start)
		}
	}
	return nil
}

// digits reads a run of decimal digits and returns its length.
func (s *jsonScan) digits() int {
	start := s.pos
	for s.pos < len(s.src) && s.src[s.pos] >= '0' && s.src[s.pos] <= '9' {
		s.pos++
	}
	return s.pos - start
}

// str reads a string token: no control character, valid UTF-8, valid
// escapes, and each \u surrogate in a pair.
func (s *jsonScan) str() (jsonString, error) {
	t := jsonString{start: s.pos}
	s.pos++ // "
	for s.pos < len(s.src) {
		c := s.src[s.pos]
		switch {
		case c == '"':
			s.pos++
			t.end = s.pos
			return t, nil
		case c < 0x20:
			return t, notJSON("a control character in a string", s.pos)
		case c == '\\':
			t.escaped = true
			if err := s.escape(&t); err != nil {
				return t, err
			}
		case c < utf8.RuneSelf:
			s.pos++
		default:
			r, n := utf8.DecodeRune(s.src[s.pos:])
			if r == utf8.RuneError && n <= 1 {
				return t, notJSON("invalid UTF-8 in a string", s.pos)
			}
			s.pos += n
		}
	}
	return t, notJSON("a cut string", t.start)
}

// escape reads one escape of a string.
func (s *jsonScan) escape(t *jsonString) error {
	at := s.pos
	if len(s.src)-s.pos < 2 {
		return notJSON("a cut escape", at)
	}
	switch s.src[s.pos+1] {
	case '"', '\\', 'b', 'f', 'n', 'r', 't':
		s.pos += 2
		return nil
	case '/':
		t.slash = true
		s.pos += 2
		return nil
	case 'u':
	default:
		return notJSON("an unknown escape", at)
	}
	r, ok := hex4(s.src[s.pos+2:])
	if !ok {
		return notJSON("a malformed \\u escape", at)
	}
	s.pos += 6
	if r >= 0x80 {
		t.uni = true
	}
	switch {
	case utf16.IsSurrogate(r) && r < 0xDC00:
		lo, ok := rune(0), false
		if len(s.src)-s.pos >= 6 && s.src[s.pos] == '\\' && s.src[s.pos+1] == 'u' {
			lo, ok = hex4(s.src[s.pos+2:])
		}
		if !ok || lo < 0xDC00 || lo > 0xDFFF {
			return notJSON("a lone surrogate", at)
		}
		s.pos += 6
	case utf16.IsSurrogate(r):
		return notJSON("a lone surrogate", at)
	}
	return nil
}

// hex4 reads 4 hex digits.
func hex4(b []byte) (rune, bool) {
	if len(b) < 4 {
		return 0, false
	}
	var r rune
	for _, c := range b[:4] {
		v, ok := unhex(c)
		if !ok {
			return 0, false
		}
		r = r<<4 | rune(v)
	}
	return r, true
}

// decode returns the bytes that string t holds: a slice of the text,
// with no room to append, when it holds no escape.
func (s *jsonScan) decode(t jsonString) []byte {
	raw := s.src[t.start+1 : t.end-1 : t.end-1]
	if !t.escaped {
		return raw
	}
	out := make([]byte, 0, len(raw))
	for i := 0; i < len(raw); {
		if raw[i] != '\\' {
			out = append(out, raw[i])
			i++
			continue
		}
		switch c := raw[i+1]; c {
		case 'b':
			out = append(out, '\b')
		case 'f':
			out = append(out, '\f')
		case 'n':
			out = append(out, '\n')
		case 'r':
			out = append(out, '\r')
		case 't':
			out = append(out, '\t')
		case 'u':
			r, _ := hex4(raw[i+2:])
			if utf16.IsSurrogate(r) {
				lo, _ := hex4(raw[i+8:])
				r = utf16.DecodeRune(r, lo)
				i += 6
			}
			out = utf8.AppendRune(out, r)
			i += 6
			continue
		default: // " \ /
			out = append(out, c)
		}
		i += 2
	}
	return out
}

// leaf hands string t to visit, or to visitASCII, and keeps an edit
// when it changes: with \u for each character from U+0080 when the old
// string has one, or when visitASCII asks for it.
func (s *jsonScan) leaf(path []string, t jsonString) {
	if s.visit == nil && s.visitASCII == nil || s.unvisited {
		return // rules only
	}
	old := s.decode(t)
	var nb []byte
	ascii := false
	if s.visitASCII != nil {
		nb, ascii = s.visitASCII(path, old, s.style(t))
	} else {
		nb = s.visit(path, old)
	}
	if bytes.Equal(nb, old) {
		return
	}
	s.edits = append(s.edits, jsonEdit{start: t.start, end: t.end, text: encodeJSONString(nb, t.slash, t.uni || ascii)})
}

// style returns the JSONStyle of string t.
func (s *jsonScan) style(t jsonString) JSONStyle {
	return JSONStyle{Raw: s.src[t.start+1 : t.end-1 : t.end-1], Slash: t.slash, Uni: t.uni}
}

// JSONStyle is a JSON string as a walk reads it: Raw, its text between
// the quotes as it is written; Slash, it holds \/, so that a changed one
// is written with \/ for each /; and Uni, it holds a \u escape of a
// character from U+0080, so that a changed one is written with \u for
// each such character. A changed string is written whole in that style
// (JSONBody), its untouched text included.
type JSONStyle struct {
	Raw        []byte
	Slash, Uni bool
}

// JSONBody returns b as the text between the quotes of the JSON string
// that a walk writes for it: with \/ for each / with slash, and with \u
// for each character from U+0080 with uni.
func JSONBody(b []byte, slash, uni bool) []byte {
	e := encodeJSONString(b, slash, uni)
	return e[1 : len(e)-1]
}

// encodeJSONString writes b as a JSON string that PHP's json_decode()
// reads back as b: ", \, and control characters escaped, / as \/ with
// slash, each character from U+0080 as \u with uni, and each byte that
// is not UTF-8 as �.
func encodeJSONString(b []byte, slash, uni bool) []byte {
	out := make([]byte, 0, len(b)+2)
	out = append(out, '"')
	for i := 0; i < len(b); {
		c := b[i]
		if c < utf8.RuneSelf {
			i++
			switch {
			case c == '"' || c == '\\':
				out = append(out, '\\', c)
			case c == '/' && slash:
				out = append(out, `\/`...)
			case c == '\b':
				out = append(out, `\b`...)
			case c == '\f':
				out = append(out, `\f`...)
			case c == '\n':
				out = append(out, `\n`...)
			case c == '\r':
				out = append(out, `\r`...)
			case c == '\t':
				out = append(out, `\t`...)
			case c < 0x20:
				out = appendU(out, rune(c))
			default:
				out = append(out, c)
			}
			continue
		}
		r, n := utf8.DecodeRune(b[i:])
		switch {
		case r == utf8.RuneError && n <= 1:
			out = appendU(out, utf8.RuneError)
		case uni && r > 0xFFFF:
			hi, lo := utf16.EncodeRune(r)
			out = appendU(appendU(out, hi), lo)
		case uni:
			out = appendU(out, r)
		default:
			out = append(out, b[i:i+n]...)
		}
		i += n
	}
	return append(out, '"')
}

// appendU appends \u and r as 4 lower-case hex digits, as PHP writes it.
func appendU(out []byte, r rune) []byte {
	out = append(out, `\u`...)
	h := strconv.FormatInt(int64(r), 16)
	for range 4 - len(h) {
		out = append(out, '0')
	}
	return append(out, h...)
}
