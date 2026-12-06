package sweep

import (
	"regexp"
	"sync"
)

// A tokenRule is one fixed-prefix rule of Betterleaks (D-08, D-11), as
// scripts/gen-token-patterns.py writes it into tokens_gen.go, or one of
// this project's own (tokens_own.go, D-30).
type tokenRule struct {
	id       string
	keywords []string // in lower case: the rule runs only on a value that holds one, in any case
	group    int      // the capture group that holds the token; 0 for the first non-empty one, else the whole match
	pattern  string   // RE2
}

// tokenMatcher runs the token rules: a keyword automaton picks the rules
// whose keywords a value holds, and only their patterns run.
type tokenMatcher struct {
	rules    []tokenRule
	res      []*regexp.Regexp
	keywords keywordAutomaton
}

// tokens is the matcher of tokenRules and ownTokenRules, compiled at its
// first use.
var tokens = sync.OnceValue(func() *tokenMatcher {
	all := append(tokenRules[:len(tokenRules):len(tokenRules)], ownTokenRules[:]...)
	m := &tokenMatcher{rules: all, res: make([]*regexp.Regexp, len(all))}
	var words []string
	var rules []int
	for i, r := range all {
		m.res[i] = regexp.MustCompile(r.pattern)
		for _, k := range r.keywords {
			words = append(words, k)
			rules = append(rules, i)
		}
	}
	m.keywords = newKeywordAutomaton(words, rules, len(all))
	return m
})

// spans returns the spans of v that hold a token, in the order of the
// rules, overlapping ones included.
func (m *tokenMatcher) spans(v string) []span {
	var out []span
	hit := m.keywords.rules(v)
	for i, re := range m.res {
		if hit[i/64]&(1<<(i%64)) == 0 {
			continue
		}
		for _, loc := range re.FindAllStringSubmatchIndex(v, -1) {
			if s, e, ok := secretOf(loc, m.rules[i].group); ok {
				out = append(out, span{start: s, end: e, kind: kindToken})
			}
		}
	}
	return out
}

// secretOf returns the bounds of the token in one match, as Betterleaks
// reads them: the rule's group, else the first capture group that is
// not empty, else the whole match.
func secretOf(loc []int, group int) (int, int, bool) {
	if group > 0 {
		if 2*group+1 >= len(loc) || loc[2*group] < 0 || loc[2*group] == loc[2*group+1] {
			return 0, 0, false
		}
		return loc[2*group], loc[2*group+1], true
	}
	for g := 1; 2*g+1 < len(loc); g++ {
		if loc[2*g] >= 0 && loc[2*g] < loc[2*g+1] {
			return loc[2*g], loc[2*g+1], true
		}
	}
	return loc[0], loc[1], loc[0] < loc[1]
}

// keywordAutomaton finds, in one pass over a value, every keyword that
// it holds in ASCII lower case (Aho-Corasick, with every failure link
// resolved into a transition).
type keywordAutomaton struct {
	class  [256]uint8 // the input class of each byte; 0 for a byte that no keyword holds
	n      int        // the number of classes
	next   []int32    // the next state of each state and class
	out    [][]int    // the rules of the keywords that end at each state
	nRules int
}

func newKeywordAutomaton(words []string, rules []int, nRules int) keywordAutomaton {
	a := keywordAutomaton{n: 1, nRules: nRules}
	for _, w := range words {
		for i := 0; i < len(w); i++ {
			if a.class[w[i]] == 0 {
				a.class[w[i]] = uint8(a.n) //nolint:gosec // G115: the keywords hold far fewer than 255 distinct bytes
				a.n++
			}
		}
	}
	for c := byte('A'); c <= 'Z'; c++ {
		a.class[c] = a.class[c+'a'-'A']
	}
	// The trie: -1 is no edge yet.
	a.next = make([]int32, a.n)
	for i := range a.next {
		a.next[i] = -1
	}
	a.out = [][]int{nil}
	for i, w := range words {
		s := int32(0)
		for j := 0; j < len(w); j++ {
			edge := int(s)*a.n + int(a.class[w[j]])
			if a.next[edge] < 0 {
				a.next[edge] = int32(len(a.out)) //nolint:gosec // G115: the states are fewer than the bytes of the keywords
				a.out = append(a.out, nil)
				for range a.n {
					a.next = append(a.next, -1)
				}
			}
			s = a.next[edge]
		}
		a.out[s] = append(a.out[s], rules[i])
	}
	// The failure links, breadth first: a missing edge of a state takes
	// the edge of its failure state, and a state's rules take those of
	// its failure state.
	fail := make([]int32, len(a.out))
	var queue []int32
	for c := range a.n {
		if t := a.next[c]; t < 0 {
			a.next[c] = 0
		} else {
			queue = append(queue, t)
		}
	}
	for len(queue) > 0 {
		s := queue[0]
		queue = queue[1:]
		for c := range a.n {
			t := a.next[int(s)*a.n+c]
			if t < 0 {
				a.next[int(s)*a.n+c] = a.next[int(fail[s])*a.n+c]
				continue
			}
			fail[t] = a.next[int(fail[s])*a.n+c]
			a.out[t] = append(a.out[t], a.out[fail[t]]...)
			queue = append(queue, t)
		}
	}
	return a
}

// rules returns a bit set of the rules whose keywords v holds.
func (a *keywordAutomaton) rules(v string) []uint64 {
	hit := make([]uint64, (a.nRules+63)/64)
	s := int32(0)
	for i := 0; i < len(v); i++ {
		s = a.next[int(s)*a.n+int(a.class[v[i]])]
		for _, r := range a.out[s] {
			hit[r/64] |= 1 << (r % 64)
		}
	}
	return hit
}
