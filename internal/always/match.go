package always

import (
	"slices"
	"unicode"
	"unicode/utf8"
)

// pattern is a byte form of an entry that the matcher finds: the entry
// as it is, or as a JSON string writes it (jsonForms), or a part of that
// which a JSON string inside another one writes the same way (a hint).
type pattern struct {
	n     int  // its length in bytes
	entry int  // the entry's index
	plain bool // it is the entry as it is, so its filler has its length
	// hint: no occurrence, only a reason to read the value's strings,
	// where the entry may sit with more escapes than its JSON forms.
	hint bool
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

// match is an occurrence of a pattern in a value: v[start:end].
type match struct {
	start, end int
	pat        int
}

// find returns the occurrences of the patterns in v that are whole words
// or phrases (wordAt), left to right and none inside another: where
// several start at one byte, the longest; plainOnly leaves out the
// patterns that are not the entry as it is. It returns nil for none.
func (m *matcher) find(v []byte, plainOnly bool) []match {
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
			if wordAt(v, start, end) {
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
// D-07): neither the character before it nor the one after it is an
// ASCII letter, digit, or _, or a letter of a multibyte UTF-8 character.
func wordAt(v []byte, start, end int) bool {
	r, n := utf8.DecodeLastRune(v[:start])
	if joinsWord(r, n) {
		return false
	}
	r, n = utf8.DecodeRune(v[end:])
	return !joinsWord(r, n)
}

// joinsWord reports whether the character r, n bytes long, next to an
// occurrence makes it part of a longer word. A byte that is no UTF-8
// character joins none.
func joinsWord(r rune, n int) bool {
	switch {
	case n == 0, r == utf8.RuneError && n == 1:
		return false
	case r < utf8.RuneSelf:
		return r == '_' || 'a' <= r && r <= 'z' || 'A' <= r && r <= 'Z' || '0' <= r && r <= '9'
	}
	return unicode.IsLetter(r)
}
