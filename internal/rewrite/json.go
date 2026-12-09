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
	s := &jsonScan{src: value}
	if err := s.top(); err != nil {
		return nil, err
	}
	s = &jsonScan{src: value, visit: v.Leaf, visitASCII: v.LeafASCII, key: v.Key, walk: v.Leaf != nil || v.LeafASCII != nil}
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

// jsonScan reads JSON text. Without walk it only checks the text.
type jsonScan struct {
	src   []byte
	pos   int
	depth int
	// walk: visit, or visitASCII in its place, takes each leaf.
	walk       bool
	visit      func(path []string, old []byte) []byte
	visitASCII func(path []string, old []byte, style JSONStyle) ([]byte, bool)
	key        func(old []byte) []byte
	edits      []jsonEdit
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
	if err := s.value(nil); err != nil {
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
// strings.
func (s *jsonScan) value(path []string) error {
	s.space()
	if s.pos >= len(s.src) {
		return notJSON("a cut value", s.pos)
	}
	switch c := s.src[s.pos]; {
	case c == '{':
		return s.object(path)
	case c == '[':
		return s.array(path)
	case c == '"':
		str, err := s.str()
		if err != nil {
			return err
		}
		if s.walk {
			s.leaf(path, str)
		}
		return nil
	case c == 't':
		return s.word("true")
	case c == 'f':
		return s.word("false")
	case c == 'n':
		return s.word("null")
	case c == '-' || c >= '0' && c <= '9':
		return s.number()
	}
	return notJSON("an unknown token", s.pos)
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
// object and their name.
func (s *jsonScan) object(path []string) error {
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
		if s.walk {
			old := s.decode(key)
			name = string(old)
			if s.key != nil {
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
		if err := s.value(append(path[:len(path):len(path)], name)); err != nil {
			return err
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

// array reads [value, …], whose values take the path of the array.
func (s *jsonScan) array(path []string) error {
	if err := s.enter(); err != nil {
		return err
	}
	if s.pos < len(s.src) && s.src[s.pos] == ']' {
		s.pos++
		s.depth--
		return nil
	}
	for {
		if err := s.value(path); err != nil {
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
