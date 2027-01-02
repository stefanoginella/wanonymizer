package main

import (
	"encoding/binary"
	"slices"
	"strings"
	"unicode"
)

// A graph holds all ways to write a list of values. A way through it goes
// from position 0, one character of a value at a time, to a last position,
// which belongs to one value. A character can have several ways, also some
// with more characters than the value has.
type graph struct {
	moves  [][]move       // by position
	values map[int32]int  // the value that is complete, by its last position
	trees  map[rune]int32 // the root of the written forms of a character
	nodes  []node         // the trees
}

// A move leads to a position, over the written forms of one character.
type move struct {
	tree, to int32
}

// A node is one byte of the written forms of a character. Node 0 does not
// exist. All bytes of ASCII are in lower case.
type node struct {
	b       byte
	repeats bool // more of the same byte can follow
	zeros   bool // zeros can follow
	last    bool // a form ends here
	child   int32
	sibling int32
}

func newGraph(values []string) *graph {
	g := &graph{
		moves:  make([][]move, 1),
		values: map[int32]int{},
		trees:  map[rune]int32{},
		nodes:  make([]node, 1),
	}
	lines := strings.NewReplacer("\r\n", "\n", "\r", "\n")
	for i, value := range values {
		at := int32(0)
		for _, c := range lines.Replace(value) {
			next := g.position()
			g.add(at, c, next)
			at = next
		}
		g.values[at] = i
	}
	return g
}

func (g *graph) position() int32 {
	g.moves = append(g.moves, nil)
	return int32(len(g.moves) - 1) //nolint:gosec // a list has far fewer characters
}

// add adds all ways from one position to another over a character of a
// value.
func (g *graph) add(from int32, c rune, to int32) {
	switch {
	case c == '\n':
		// A line break can be several of these, such as <br> and \r\n.
		for _, next := range []int32{from, to} {
			for _, text := range []string{"\n", "\r", "<br>", "<br/>", "<br />"} {
				g.text(from, []rune(text), next)
			}
		}
	case c < 0x80:
		g.char(from, c, to)
	default:
		g.char(from, c, to)
		for _, variant := range letterCases(c) {
			g.text(from, latin1(variant), to)
			if variant == 'ß' { // its upper case is SS
				g.text(from, []rune("ss"), to)
			}
		}
	}
}

// text adds a way over several characters.
func (g *graph) text(from int32, text []rune, to int32) {
	last := len(text) - 1
	for _, c := range text[:last] {
		next := g.position()
		g.char(from, c, next)
		from = next
	}
	g.char(from, text[last], to)
}

// char adds a way over one character. Backslashes can be before each sign,
// because SQL, JSON, PHP, and patterns escape different ones. SQL also
// writes a quote twice.
func (g *graph) char(from int32, c rune, to int32) {
	if c > ' ' && c < 0x7f && !unicode.IsLetter(c) && !unicode.IsDigit(c) {
		g.move(from, '\\', from)
	}
	if c == '\'' || c == '"' {
		g.move(from, c, from)
	}
	g.move(from, c, to)
}

func (g *graph) move(from int32, c rune, to int32) {
	c = letterCases(c)[0]
	tree, ok := g.trees[c]
	if !ok {
		tree = g.node(0)
		for _, form := range forms(c) {
			g.grow(tree, form)
		}
		g.trees[c] = tree
	}
	g.moves[from] = append(g.moves[from], move{tree, to})
}

func (g *graph) node(b byte) int32 {
	g.nodes = append(g.nodes, node{b: b})
	return int32(len(g.nodes) - 1) //nolint:gosec // a tree has some hundred nodes
}

// grow adds a written form to a tree.
func (g *graph) grow(tree int32, form string) {
	at := tree
	for _, b := range []byte(form) {
		if b == zeros[0] {
			g.nodes[at].zeros = true
			continue
		}
		b = lower(b)
		next := g.after(at, b)
		if next == 0 {
			next = g.node(b)
			g.nodes[next].sibling = g.nodes[at].child
			g.nodes[at].child = next
			g.nodes[next].repeats = b == '\\'
		}
		at = next
	}
	g.nodes[at].last = true
}

// after returns the node that follows a node over a byte, or 0.
func (g *graph) after(at int32, b byte) int32 {
	if g.nodes[at].repeats && g.nodes[at].b == b || g.nodes[at].zeros && b == '0' {
		return at
	}
	for next := g.nodes[at].child; next != 0; next = g.nodes[next].sibling {
		if g.nodes[next].b == b {
			return next
		}
	}
	return 0
}

func lower(b byte) byte {
	if b >= 'A' && b <= 'Z' {
		return b + 'a' - 'A'
	}
	return b
}

// maxBytes limits what a search keeps about its states.
const maxBytes = 64 << 20

// A search reads a text once and finds all values of a graph in it. It
// keeps its place between two calls of Write, so a value can lie across two
// blocks.
//
// A state is the set of all ways that the text so far has started. The
// search works out what follows a state only when the text needs it, and
// then keeps it in a table. So most bytes cost one look into the table.
type search struct {
	graph  *graph
	found  []bool // by value
	state  int32
	states map[string]int32
	ways   [][]way // by state; state 0 does not exist
	table  []int32 // the next state, by state and byte; 0 is not known yet
	starts [][]way // the ways that start with a byte
	bytes  int     // about the size of states, ways, and table
}

// A way is a node in the tree of a character, and the position after that
// character.
type way struct {
	node, to int32
}

func newSearch(g *graph) *search {
	s := &search{graph: g, found: make([]bool, len(g.values)), starts: make([][]way, 256)}
	s.forget()
	s.state = s.stateOf(nil)
	return s
}

// Write searches the next block. It returns no error.
func (s *search) Write(block []byte) (int, error) {
	state, table := s.state, s.table
	for _, b := range block {
		next := table[int(state)<<8|int(b)]
		if next == 0 {
			next = s.learn(state, b)
			table = s.table
		}
		state = next
	}
	s.state = state
	return len(block), nil
}

// learn works out the next state. It marks the values that are complete:
// the text has just reached them, because nothing is worked out before.
func (s *search) learn(state int32, b byte) int32 {
	if s.starts[b] == nil {
		s.starts[b] = []way{}
		for _, m := range s.graph.moves[0] {
			s.starts[b] = s.follow(s.starts[b], way{m.tree, m.to}, b)
		}
	}
	next := slices.Clone(s.starts[b])
	for _, w := range s.ways[state] {
		next = s.follow(next, w, b)
	}
	slices.SortFunc(next, func(a, b way) int {
		if a.to != b.to {
			return int(a.to - b.to)
		}
		return int(a.node - b.node)
	})
	next = slices.Compact(next)

	if s.bytes >= maxBytes {
		s.forget()
		return s.stateOf(next)
	}
	id := s.stateOf(next)
	s.table[int(state)<<8|int(b)] = id
	return id
}

// follow adds what is left of a way after a byte.
func (s *search) follow(ways []way, w way, b byte) []way {
	at := s.graph.after(w.node, lower(b))
	if at == 0 {
		return ways
	}
	node := s.graph.nodes[at]
	if node.child != 0 || node.repeats {
		ways = append(ways, way{at, w.to})
	}
	if !node.last {
		return ways
	}
	if value, ok := s.graph.values[w.to]; ok {
		s.found[value] = true
	}
	if w.to != 0 { // each byte starts at position 0 anyway
		for _, m := range s.graph.moves[w.to] {
			ways = append(ways, way{m.tree, m.to})
		}
	}
	return ways
}

// stateOf returns the number of a set of ways, and gives a new set a number.
func (s *search) stateOf(ways []way) int32 {
	key := make([]byte, 0, 8*len(ways))
	for _, w := range ways {
		key = binary.LittleEndian.AppendUint32(key, uint32(w.node)) //nolint:gosec // never negative
		key = binary.LittleEndian.AppendUint32(key, uint32(w.to))   //nolint:gosec // never negative
	}
	id, ok := s.states[string(key)]
	if !ok {
		id = int32(len(s.ways)) //nolint:gosec // maxBytes is far below its limit
		s.states[string(key)] = id
		s.ways = append(s.ways, ways)
		s.table = append(s.table, make([]int32, 256)...)
		s.bytes += 256*4 + 2*len(key)
	}
	return id
}

// forget drops all states. A search that needs them again works them out
// again.
func (s *search) forget() {
	s.states = map[string]int32{}
	s.ways = make([][]way, 1)
	s.table = make([]int32, 256)
	s.bytes = 0
}
