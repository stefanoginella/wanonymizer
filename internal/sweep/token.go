package sweep

import (
	"regexp"
	"regexp/syntax"
	"sync"
)

// A tokenRule is one fixed-prefix rule of Betterleaks (D-08, D-11), as
// scripts/gen-token-patterns.py writes it into tokens_gen.go, or one of
// this project's own (tokens_own.go, D-30).
type tokenRule struct {
	id       string
	keywords []string // in lower case: the rule runs only on a value that holds one, in any case
	group    int      // the capture group that holds the token; 0 for the one that secretPattern picks
	pattern  string   // RE2
}

// tokenMatcher runs the token rules: a keyword automaton picks the rules
// whose keywords a value holds, and only their patterns run.
type tokenMatcher struct {
	groups   []int // per rule, the capture group of its token
	res      []*regexp.Regexp
	keywords keywordAutomaton
}

// tokens is the matcher of tokenRules and ownTokenRules, compiled at its
// first use.
var tokens = sync.OnceValue(func() *tokenMatcher {
	all := append(tokenRules[:len(tokenRules):len(tokenRules)], ownTokenRules[:]...)
	m := &tokenMatcher{groups: make([]int, len(all)), res: make([]*regexp.Regexp, len(all))}
	var words []string
	var rules []int
	for i, r := range all {
		pattern, group := r.pattern, r.group
		if group == 0 {
			pattern, group = secretPattern(pattern)
		}
		m.res[i], m.groups[i] = regexp.MustCompile(pattern), group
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
		g := m.groups[i]
		for _, loc := range re.FindAllStringSubmatchIndex(v, -1) {
			if 2*g+1 < len(loc) && loc[2*g] >= 0 && loc[2*g] < loc[2*g+1] {
				out = append(out, span{start: loc[2*g], end: loc[2*g+1], kind: kindToken})
			}
		}
	}
	return out
}

// secretPattern returns a rule's pattern with its token in a capture
// group, and the group's number. Betterleaks reads a rule's first
// capture group as its secret. Where that group is a part of the
// pattern's top level, it is the secret, and the URL or address around
// it stays (sidekiq-sensitive-url, gitlab-incoming-mail-address-token).
// Where it sits inside a repeat or an alternation, it is only a part of
// the token (the first part of a Teams webhook, or of a JWT), and a
// rule with no group would cut its whole match, context included; for
// these, the token is the whole match but the context that a
// Betterleaks rule matches around it, a group at its start that may
// match the start of the text (as (?:^|[^A-Za-z0-9_-])) and a group at
// its end that may match the end (as (?:['"\s;]|$)) (D-08: a token is
// cut out, every other byte stays). A pattern that does not parse comes
// back as it is, with group 0, the whole match.
func secretPattern(pattern string) (string, int) {
	re, err := syntax.Parse(pattern, syntax.Perl)
	if err != nil {
		return pattern, 0
	}
	subs := []*syntax.Regexp{re}
	if re.Op == syntax.OpConcat {
		subs = re.Sub
	}
	for _, sub := range subs {
		if sub.Op == syntax.OpCapture && sub.Cap == 1 {
			return pattern, 1
		}
	}
	lo, hi := 0, len(subs)
	for lo < hi && context(subs[lo], syntax.OpBeginLine, syntax.OpBeginText) {
		lo++
	}
	for hi > lo && context(subs[hi-1], syntax.OpEndLine, syntax.OpEndText) {
		hi--
	}
	if lo == hi {
		return pattern, 0
	}
	whole := &syntax.Regexp{Op: syntax.OpCapture, Cap: 1, Sub: []*syntax.Regexp{{Op: syntax.OpConcat, Sub: subs[lo:hi]}}}
	out := ""
	for _, sub := range subs[:lo] {
		out += sub.String()
	}
	out += whole.String()
	for _, sub := range subs[hi:] {
		out += sub.String()
	}
	return out, 1
}

// context reports whether sub is context around a token: an empty-width
// assertion, or a group with no capture that may match one of the
// anchors ops.
func context(sub *syntax.Regexp, ops ...syntax.Op) bool {
	switch sub.Op {
	case syntax.OpWordBoundary, syntax.OpNoWordBoundary, syntax.OpBeginLine, syntax.OpBeginText,
		syntax.OpEndLine, syntax.OpEndText, syntax.OpEmptyMatch:
		return true
	case syntax.OpAlternate:
		hasAnchor := false
		for _, alt := range sub.Sub {
			if hasCapture(alt) {
				return false
			}
			for _, op := range ops {
				hasAnchor = hasAnchor || alt.Op == op
			}
		}
		return hasAnchor
	}
	return false
}

// hasCapture reports whether re holds a capture group.
func hasCapture(re *syntax.Regexp) bool {
	if re.Op == syntax.OpCapture {
		return true
	}
	for _, sub := range re.Sub {
		if hasCapture(sub) {
			return true
		}
	}
	return false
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
