package always

import (
	"slices"
	"strings"
	"unicode"
	"unicode/utf16"
	"unicode/utf8"

	"github.com/stefanoginella/wanonymizer/internal/cp1252"
)

// pattern is a byte form of an entry that the matcher finds: the entry
// as it is, or as a JSON string writes it (jsonForms), or a part of that
// which a JSON string inside another one writes the same way (a hint).
type pattern struct {
	n     int  // its length in bytes
	entry int  // the entry's index
	plain bool // it is the entry as it is
	// slash and uni: the flags of a JSON form (jsonForm).
	slash, uni bool
	// repl: the replacement of an occurrence, the entry's filler in the
	// form and charset of the pattern, of its length (Replacer.fill).
	repl []byte
	// hint: no occurrence, only a reason to read the value's strings,
	// where the entry may sit with more escapes than its JSON forms.
	hint bool
	// latin1: the entry in cp1252 bytes, whose replacement is in cp1252
	// bytes too, and which only a name that is not UTF-8 can hold
	// (Replacer.Name).
	latin1 bool
}

// matcher finds patterns in a value in one pass over it, whatever their
// number: an Aho-Corasick automaton over the bytes of the patterns in
// ASCII lower case, whose input byte is folded the same way, so that it
// matches in any ASCII case. Its tables do not change after newMatcher,
// so one matcher serves any number of values.
type matcher struct {
	class  [256]uint16 // a byte's class: 0 for a byte in no pattern, A to Z as a to z
	nclass int
	next   []int32 // next[state*nclass+class]: the state after a byte of the class
	out    []int32 // the pattern that ends in a state, or -1
	link   []int32 // the next state on a state's suffix chain whose pattern ends there, or -1
	hit    []bool  // a pattern ends in the state or on its suffix chain
	pats   []pattern
}

// newMatcher returns the matcher of the forms, in ASCII lower case, with
// their patterns: a form equal to one before it is left out.
func newMatcher(forms []string, pats []pattern) *matcher {
	m := &matcher{nclass: 1}
	for _, f := range forms {
		for i := 0; i < len(f); i++ {
			if m.class[f[i]] == 0 {
				m.class[f[i]] = uint16(m.nclass) //nolint:gosec // G115: at most 257 classes
				m.nclass++
			}
		}
	}
	for c := 'A'; c <= 'Z'; c++ {
		m.class[c] = m.class[c+'a'-'A']
	}
	states := 1
	for _, f := range forms {
		states += len(f)
	}
	m.next = make([]int32, 0, states*m.nclass)
	m.out = make([]int32, 0, states)
	add := func() int32 {
		for range m.nclass {
			m.next = append(m.next, -1)
		}
		m.out = append(m.out, -1)
		return int32(len(m.out) - 1) //nolint:gosec // G115: the states of a list
	}
	add()
	for p, f := range forms {
		s := int32(0)
		for i := 0; i < len(f); i++ {
			at := int(s)*m.nclass + int(m.class[f[i]])
			if m.next[at] < 0 {
				t := add()
				m.next[at] = t
			}
			s = m.next[at]
		}
		if m.out[s] < 0 {
			m.out[s] = int32(p)
		}
	}
	m.pats = pats

	// The failure of each state, breadth first, turns the trie into the
	// automaton: a byte that has no edge goes where its failure goes.
	n := len(m.out)
	fail := make([]int32, n)
	m.link = make([]int32, n)
	m.hit = make([]bool, n)
	m.link[0] = -1
	queue := make([]int32, 0, n)
	for c := range m.nclass {
		switch t := m.next[c]; {
		case t < 0:
			m.next[c] = 0
		default:
			fail[t], m.link[t] = 0, -1
			queue = append(queue, t)
		}
	}
	for len(queue) > 0 {
		s := queue[0]
		queue = queue[1:]
		m.hit[s] = m.out[s] >= 0 || m.link[s] >= 0
		row := int(s) * m.nclass
		for c := range m.nclass {
			t := m.next[row+c]
			via := m.next[int(fail[s])*m.nclass+c]
			if t < 0 {
				m.next[row+c] = via
				continue
			}
			fail[t] = via
			if m.out[via] >= 0 {
				m.link[t] = via
			} else {
				m.link[t] = m.link[via]
			}
			queue = append(queue, t)
		}
	}
	return m
}

// any reports whether a pattern or a hint is in v, whole word or not.
func (m *matcher) any(v []byte) bool {
	s := int32(0)
	for _, c := range v {
		s = m.next[int(s)*m.nclass+int(m.class[c])]
		if m.hit[s] {
			return true
		}
	}
	return false
}

// within returns every occurrence of a pattern in v, whole word or not,
// overlapping ones included, in the order of their ends: the hints left
// out, and the patterns in cp1252 bytes too when v is not UTF-8. It
// returns nil for none.
func (m *matcher) within(v []byte) []match {
	latin1 := !utf8.Valid(v)
	var found []match
	s := int32(0)
	for i, c := range v {
		s = m.next[int(s)*m.nclass+int(m.class[c])]
		if !m.hit[s] {
			continue
		}
		o := s
		if m.out[o] < 0 {
			o = m.link[o]
		}
		for ; o >= 0; o = m.link[o] {
			p := int(m.out[o])
			if m.pats[p].hint || m.pats[p].latin1 && !latin1 {
				continue
			}
			found = append(found, match{start: i + 1 - m.pats[p].n, end: i + 1, pat: p})
		}
	}
	return found
}

// freeByte returns the first byte of maskBytes, else of the printable
// ASCII bytes, that no pattern holds in any ASCII case, or 0 for none.
func (m *matcher) freeByte() byte {
	for _, c := range []byte(maskBytes) {
		if m.class[c] == 0 {
			return c
		}
	}
	for c := byte('!'); c <= '~'; c++ {
		if m.class[c] == 0 {
			return c
		}
	}
	return 0
}

// match is an occurrence of a pattern in a value: v[start:end].
type match struct {
	start, end int
	pat        int
}

// find returns the occurrences of the patterns in v that are whole words
// or phrases (wordAt, with latin1), left to right and none inside
// another: where several start at one byte, the longest; plainOnly leaves
// out the patterns that are not the entry as it is. It returns nil for
// none.
func (m *matcher) find(v []byte, plainOnly, latin1 bool) []match {
	var found []match
	s := int32(0)
	for i, c := range v {
		s = m.next[int(s)*m.nclass+int(m.class[c])]
		if !m.hit[s] {
			continue
		}
		o := s
		if m.out[o] < 0 {
			o = m.link[o]
		}
		for ; o >= 0; o = m.link[o] {
			p := int(m.out[o])
			if m.pats[p].hint || plainOnly && !m.pats[p].plain {
				continue
			}
			start, end := i+1-m.pats[p].n, i+1
			if wordAt(v, start, end, latin1) {
				found = append(found, match{start: start, end: end, pat: p})
			}
		}
	}
	if len(found) < 2 {
		return found
	}
	slices.SortFunc(found, func(a, b match) int {
		if a.start != b.start {
			return a.start - b.start
		}
		return b.end - a.end
	})
	kept, last := found[:0], 0
	for _, f := range found {
		if f.start >= last {
			kept = append(kept, f)
			last = f.end
		}
	}
	return kept
}

// wordAt reports whether v[start:end] is a whole word or phrase (M-006
// D-07): neither the character before it nor the one after it joins a
// word (joinsWord). A JSON escape next to it, as a value that is read as
// text holds one (Gutenberg's block attributes in post_content), is the
// character that it writes: \n or \" parts words, \u00e9 joins them.
// With latin1, a byte that is no UTF-8 character is its cp1252
// character (M-006 D-16).
func wordAt(v []byte, start, end int, latin1 bool) bool {
	r, ok := escapeBefore(v, start)
	if !ok {
		r = lastRune(v[:start], latin1)
	}
	if joinsWord(r) {
		return false
	}
	if r, ok = escapeAt(v, end); !ok {
		r = firstRune(v[end:], latin1)
	}
	return !joinsWord(r)
}

// noRune is the character of no byte: at an end of a value, or a byte
// that is no character.
const noRune = -1

// lastRune returns the last character of b: a UTF-8 character, else
// with latin1 the cp1252 character of its last byte, else noRune.
func lastRune(b []byte, latin1 bool) rune {
	r, n := utf8.DecodeLastRune(b)
	switch {
	case n == 0:
		return noRune
	case r != utf8.RuneError || n > 1:
		return r
	case latin1:
		return cp1252.Rune(b[len(b)-1])
	}
	return noRune
}

// firstRune returns the first character of b as lastRune reads it.
func firstRune(b []byte, latin1 bool) rune {
	r, n := utf8.DecodeRune(b)
	switch {
	case n == 0:
		return noRune
	case r != utf8.RuneError || n > 1:
		return r
	case latin1:
		return cp1252.Rune(b[0])
	}
	return noRune
}

// joinsWord reports whether the character r next to an occurrence makes
// it part of a longer word: an ASCII letter, digit, or _, or a letter of
// any other script.
func joinsWord(r rune) bool {
	switch {
	case r < 0:
		return false
	case r < utf8.RuneSelf:
		return r == '_' || 'a' <= r && r <= 'z' || 'A' <= r && r <= 'Z' || '0' <= r && r <= '9'
	}
	return unicode.IsLetter(r)
}

// escapeBefore returns the character that a JSON escape ending at v[at]
// writes, and false when no escape ends there: \uXXXX (with the high
// surrogate before a low one), or a backslash and one of "\/bfnrt, whose
// characters join no word. A backslash that a backslash before it
// escapes starts no escape.
func escapeBefore(v []byte, at int) (rune, bool) {
	if at >= 6 && v[at-6] == '\\' && v[at-5] == 'u' && escaped(v, at-6) {
		u, ok := hex4(v[at-4 : at])
		if !ok {
			return 0, false
		}
		if utf16.IsSurrogate(u) && at >= 12 && v[at-12] == '\\' && v[at-11] == 'u' && escaped(v, at-12) {
			if hi, ok := hex4(v[at-10 : at-6]); ok {
				return utf16.DecodeRune(hi, u), true
			}
		}
		return u, true
	}
	if at >= 2 && v[at-2] == '\\' && strings.IndexByte(`"\/bfnrt`, v[at-1]) >= 0 && escaped(v, at-2) {
		return ' ', true
	}
	return 0, false
}

// escapeAt returns the character that a JSON escape starting at v[at]
// writes, as escapeBefore reads one: v[at] follows an occurrence, so no
// backslash escapes it.
func escapeAt(v []byte, at int) (rune, bool) {
	if at+1 >= len(v) || v[at] != '\\' {
		return 0, false
	}
	if v[at+1] == 'u' && at+6 <= len(v) {
		u, ok := hex4(v[at+2 : at+6])
		if !ok {
			return 0, false
		}
		if utf16.IsSurrogate(u) && at+12 <= len(v) && v[at+6] == '\\' && v[at+7] == 'u' {
			if lo, ok := hex4(v[at+8 : at+12]); ok {
				return utf16.DecodeRune(u, lo), true
			}
		}
		return u, true
	}
	if strings.IndexByte(`"\/bfnrt`, v[at+1]) >= 0 {
		return ' ', true
	}
	return 0, false
}

// escaped reports whether the backslash at v[at] starts an escape: an
// even number of backslashes comes right before it.
func escaped(v []byte, at int) bool {
	n := 0
	for i := at - 1; i >= 0 && v[i] == '\\'; i-- {
		n++
	}
	return n%2 == 0
}

// hex4 returns the code unit of 4 hex digits, and false for other bytes.
func hex4(b []byte) (rune, bool) {
	var u rune
	for _, c := range b {
		switch {
		case '0' <= c && c <= '9':
			u = u<<4 | rune(c-'0')
		case 'a' <= c && c <= 'f':
			u = u<<4 | rune(c-'a'+10)
		case 'A' <= c && c <= 'F':
			u = u<<4 | rune(c-'A'+10)
		default:
			return 0, false
		}
	}
	return u, true
}
