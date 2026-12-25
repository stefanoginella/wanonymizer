package rewrite

import (
	"bytes"
	"fmt"
	"strconv"
	"strings"
)

// maxDepth is PHP's default unserialize_max_depth: the deepest nesting
// of arrays and objects that unserialize() reads.
const maxDepth = 4096

// kind is the kind of a node of a serialized value.
type kind uint8

const (
	kindScalar kind = iota // N, b:, i:, d:, E:
	kindString             // s: or S:
	kindArray              // a:
	kindObject             // O:
	kindRef                // r: or R:
)

// doc is a serialized value read whole: its bytes and its tree. The
// value sits in src[lo:hi]; the bytes around it are PHP's whitespace,
// which WordPress trims before it unserializes (M-003 D-23).
type doc struct {
	src    []byte
	lo, hi int
	root   *node
	refs   bool // the value holds an r: or R:
}

// node is one value of a serialized value, with its span in the bytes
// of its doc.
type node struct {
	kind       kind
	tok        byte // the token's letter: N, b, i, d, E, s, S, a, O, r, or R
	start, end int

	// kindString: the decoded bytes (for s:, a slice of the doc's bytes
	// with no room to append), the nesting at the string, and what a
	// rule did with it.
	str       []byte
	depth     int
	inner     *doc   // the string read as a serialized value
	unread    bool   // the string cannot be read whole as a serialized value
	newStr    []byte // the bytes of Replace
	replaced  bool
	extra     int // what the s: length of newStr counts beyond its bytes (Rule.Count, Visitor.LeafCount)
	innerSize int // the new s: length of inner, when it changed (set by size)

	// kindArray, kindObject: the offset after the {, and the elements.
	open  int
	items []item

	// kindRef: the value that the reference names.
	target *node

	// changed: a string in the value was replaced (set by mark).
	changed bool
}

// item is an element of an array or an object.
type item struct {
	name       []byte // the key that a path names: an int in decimal, a property without its class
	prefix     []byte // the \0Class\0 or \0*\0 before a private or protected property's name
	keyStart   int    // the offset of the key token; the value follows it
	intKey     bool   // the key is an i: integer, as in a list
	val        *node
	newKey     []byte // the new bytes of a key that a walk changed, written as a string key, when keyChanged
	keyChanged bool
	extra      int // what the s: of newKey counts beyond its bytes (Visitor.KeyCount)
}

// parser reads one serialized value as PHP's unserialize() does.
type parser struct {
	src   []byte
	pos   int
	depth int
	slots []*node // the values that r: and R: name, 1-based in PHP
	refs  bool
}

// unreadable is the error of a value that cannot be read whole. The
// reason is a fixed text: an error never holds a byte of the value.
func unreadable(reason string, at int) error {
	return fmt.Errorf("%w: %s at byte %d", ErrUnreadable, reason, at)
}

// parse reads src whole as one serialized value, at a nesting of depth
// (the strings that hold it count as one level each). As WordPress's
// maybe_unserialize() does, it reads the value inside PHP's whitespace
// (trim()); the offsets of the nodes are those of src.
func parse(src []byte, depth int) (*doc, error) {
	if depth > maxDepth {
		return nil, unreadable("nesting deeper than 4096", 0)
	}
	lo, hi := trimSpan(src)
	p := &parser{src: src[:hi], pos: lo, depth: depth}
	root, err := p.value()
	if err != nil {
		return nil, err
	}
	if p.pos != hi {
		return nil, unreadable("data after the end", p.pos)
	}
	return &doc{src: src, lo: lo, hi: hi, root: root, refs: p.refs}, nil
}

// value reads one value. Every value but R: takes a slot, before its
// own elements, as in PHP.
func (p *parser) value() (*node, error) {
	start := p.pos
	if len(p.src)-start < 2 {
		return nil, unreadable("a cut value", start)
	}
	c := p.src[start]
	n := &node{start: start, tok: c}
	if c != 'R' {
		p.slots = append(p.slots, n)
	}
	if c == 'N' {
		if p.src[start+1] != ';' {
			return nil, unreadable("a malformed N", start)
		}
		p.pos += 2
		n.end = p.pos
		return n, nil
	}
	if p.src[start+1] != ':' {
		return nil, unreadable("an unknown token", start)
	}
	p.pos += 2
	var err error
	switch c {
	case 'b':
		err = p.boolean()
	case 'i':
		_, err = p.integer()
		if err == nil {
			err = p.expect(';')
		}
	case 'd':
		err = p.float()
	case 's':
		err = p.plainString(n)
	case 'S':
		err = p.escapedString(n)
	case 'a':
		err = p.array(n)
	case 'O':
		err = p.object(n)
	case 'E':
		err = p.enum()
	case 'r', 'R':
		err = p.ref(n, c == 'r')
	default: // C: among others
		err = unreadable("an unknown token", start)
	}
	if err != nil {
		return nil, err
	}
	n.end = p.pos
	return n, nil
}

// expect reads the byte b.
func (p *parser) expect(b byte) error {
	if p.pos >= len(p.src) || p.src[p.pos] != b {
		return unreadable("a malformed value", p.pos)
	}
	p.pos++
	return nil
}

// expectQuoteEnd reads the `";` that closes a string, a class name, or
// an enum.
func (p *parser) expectQuoteEnd() error {
	if err := p.expect('"'); err != nil {
		return err
	}
	return p.expect(';')
}

// digits reads a run of decimal digits and returns its length.
func (p *parser) digits() int {
	s := p.pos
	for p.pos < len(p.src) && p.src[p.pos] >= '0' && p.src[p.pos] <= '9' {
		p.pos++
	}
	return p.pos - s
}

// count reads an unsigned decimal: a length, a count, or a slot.
func (p *parser) count() (int, error) {
	s := p.pos
	if p.digits() == 0 {
		return 0, unreadable("a missing length", s)
	}
	n, err := strconv.Atoi(string(p.src[s:p.pos]))
	if err != nil {
		return 0, unreadable("a length out of range", s)
	}
	return n, nil
}

// boolean reads the rest of b:0; or b:1;.
func (p *parser) boolean() error {
	if p.pos >= len(p.src) || (p.src[p.pos] != '0' && p.src[p.pos] != '1') {
		return unreadable("a malformed b", p.pos)
	}
	p.pos++
	return p.expect(';')
}

// integer reads [+-]?[0-9]+ and returns its decimal form. PHP reads an
// integer out of range as the nearest limit, with a warning.
func (p *parser) integer() ([]byte, error) {
	s := p.pos
	if p.pos < len(p.src) && (p.src[p.pos] == '+' || p.src[p.pos] == '-') {
		p.pos++
	}
	if p.digits() == 0 {
		return nil, unreadable("a malformed integer", s)
	}
	v, err := strconv.ParseInt(string(p.src[s:p.pos]), 10, 64)
	if err != nil && p.src[s] == '-' {
		v = -1 << 63
	} else if err != nil {
		v = 1<<63 - 1
	}
	return strconv.AppendInt(nil, v, 10), nil
}

// float reads the rest of a d: token: NAN, INF, -INF, or
// [+-]? digits, with an optional . and an optional exponent, then ;.
func (p *parser) float() error {
	for _, word := range []string{"NAN;", "INF;", "-INF;"} {
		if len(p.src)-p.pos >= len(word) && string(p.src[p.pos:p.pos+len(word)]) == word {
			p.pos += len(word)
			return nil
		}
	}
	s := p.pos
	if p.pos < len(p.src) && (p.src[p.pos] == '+' || p.src[p.pos] == '-') {
		p.pos++
	}
	n := p.digits()
	if p.pos < len(p.src) && p.src[p.pos] == '.' {
		p.pos++
		n += p.digits()
	}
	if n == 0 {
		return unreadable("a malformed float", s)
	}
	if p.pos < len(p.src) && (p.src[p.pos] == 'e' || p.src[p.pos] == 'E') {
		p.pos++
		if p.pos < len(p.src) && (p.src[p.pos] == '+' || p.src[p.pos] == '-') {
			p.pos++
		}
		if p.digits() == 0 {
			return unreadable("a malformed float", s)
		}
	}
	return p.expect(';')
}

// quoted reads len:" and then len raw bytes, and returns them.
func (p *parser) quoted() ([]byte, error) {
	n, err := p.count()
	if err != nil {
		return nil, err
	}
	if err := p.expect(':'); err != nil {
		return nil, err
	}
	if err := p.expect('"'); err != nil {
		return nil, err
	}
	if n > len(p.src)-p.pos {
		return nil, unreadable("a length past the end", p.pos)
	}
	b := p.src[p.pos : p.pos+n : p.pos+n]
	p.pos += n
	return b, nil
}

// plainString reads the rest of s:len:"…"; where len counts bytes.
func (p *parser) plainString(n *node) error {
	b, err := p.quoted()
	if err != nil {
		return err
	}
	if err := p.expectQuoteEnd(); err != nil {
		return err
	}
	n.kind, n.str, n.depth = kindString, b, p.depth
	return nil
}

// escapedString reads the rest of S:len:"…"; where each \xx is one
// byte in hex, and len counts the decoded bytes.
func (p *parser) escapedString(n *node) error {
	l, err := p.count()
	if err != nil {
		return err
	}
	if err := p.expect(':'); err != nil {
		return err
	}
	if err := p.expect('"'); err != nil {
		return err
	}
	if l > len(p.src)-p.pos {
		return unreadable("a length past the end", p.pos)
	}
	b := make([]byte, 0, l)
	for range l {
		if p.pos >= len(p.src) {
			return unreadable("a length past the end", p.pos)
		}
		c := p.src[p.pos]
		if c != '\\' {
			b = append(b, c)
			p.pos++
			continue
		}
		if len(p.src)-p.pos < 3 {
			return unreadable("a malformed escape", p.pos)
		}
		hi, ok1 := unhex(p.src[p.pos+1])
		lo, ok2 := unhex(p.src[p.pos+2])
		if !ok1 || !ok2 {
			return unreadable("a malformed escape", p.pos)
		}
		b = append(b, hi<<4|lo)
		p.pos += 3
	}
	if err := p.expectQuoteEnd(); err != nil {
		return err
	}
	n.kind, n.str, n.depth = kindString, b[:len(b):len(b)], p.depth
	return nil
}

func unhex(c byte) (byte, bool) {
	switch {
	case c >= '0' && c <= '9':
		return c - '0', true
	case c >= 'a' && c <= 'f':
		return c - 'a' + 10, true
	case c >= 'A' && c <= 'F':
		return c - 'A' + 10, true
	}
	return 0, false
}

// array reads the rest of a:count:{key value …}.
func (p *parser) array(n *node) error {
	c, err := p.count()
	if err != nil {
		return err
	}
	if err := p.expect(':'); err != nil {
		return err
	}
	n.kind = kindArray
	return p.elements(n, c)
}

// object reads the rest of O:len:"Class":count:{name value …}.
func (p *parser) object(n *node) error {
	name, err := p.quoted()
	if err != nil {
		return err
	}
	if !validClassName(name) {
		return unreadable("an invalid class name", p.pos)
	}
	if err := p.expect('"'); err != nil {
		return err
	}
	if err := p.expect(':'); err != nil {
		return err
	}
	c, err := p.count()
	if err != nil {
		return err
	}
	if err := p.expect(':'); err != nil {
		return err
	}
	n.kind = kindObject
	return p.elements(n, c)
}

// validClassName reports whether name is a class name that PHP reads:
// letters, digits, _, \, and bytes from 0x80.
func validClassName(name []byte) bool {
	if len(name) == 0 {
		return false
	}
	for _, c := range name {
		ok := c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9' ||
			c == '_' || c == '\\' || c >= 0x80
		if !ok {
			return false
		}
	}
	return true
}

// elements reads {key value …} with count pairs, one level deeper.
func (p *parser) elements(n *node, count int) error {
	if err := p.expect('{'); err != nil {
		return err
	}
	p.depth++
	if p.depth > maxDepth {
		return unreadable("nesting deeper than 4096", p.pos)
	}
	n.open = p.pos
	// Each element takes at least 4 bytes (i:0;N;): a count past the
	// bytes left fails below, without a large allocation first.
	n.items = make([]item, 0, min(count, (len(p.src)-p.pos)/4))
	for range count {
		ks := p.pos
		name, prefix, err := p.key(n.kind == kindObject)
		if err != nil {
			return err
		}
		v, err := p.value()
		if err != nil {
			return err
		}
		n.items = append(n.items, item{name: name, prefix: prefix, keyStart: ks, intKey: p.src[ks] == 'i', val: v})
	}
	if err := p.expect('}'); err != nil {
		return err
	}
	p.depth--
	return nil
}

// key reads an array key or an object property name: i:, s:, or S:,
// which take no slot. It returns the name that a path part matches: an
// integer in decimal, and a property without the class that PHP puts
// before a private or protected name (\0Class\0name, \0*\0name),
// and that class part, the prefix.
func (p *parser) key(property bool) (name, prefix []byte, err error) {
	s := p.pos
	if len(p.src)-s < 2 || p.src[s+1] != ':' {
		return nil, nil, unreadable("a malformed key", s)
	}
	p.pos += 2
	var k node
	switch p.src[s] {
	case 'i':
		name, err = p.integer()
		if err != nil {
			return nil, nil, err
		}
		return name, nil, p.expect(';')
	case 's':
		if err := p.plainString(&k); err != nil {
			return nil, nil, err
		}
	case 'S':
		if err := p.escapedString(&k); err != nil {
			return nil, nil, err
		}
	default:
		return nil, nil, unreadable("a malformed key", s)
	}
	name = k.str
	if property && len(name) > 0 && name[0] == 0 {
		for i := 1; i < len(name); i++ {
			if name[i] == 0 {
				return name[i+1:], name[:i+1], nil
			}
		}
	}
	return name, nil, nil
}

// enum reads the rest of E:len:"Class:Case";.
func (p *parser) enum() error {
	b, err := p.quoted()
	if err != nil {
		return err
	}
	if bytes.IndexByte(b, ':') < 0 {
		return unreadable("a malformed enum", p.pos)
	}
	return p.expectQuoteEnd()
}

// ref reads the rest of r:slot; or R:slot;. The slot is 1-based and
// names a value read before; r: takes a slot of its own, which it may
// not name.
func (p *parser) ref(n *node, own bool) error {
	s := p.pos
	id, err := p.count()
	if err != nil {
		return err
	}
	if err := p.expect(';'); err != nil {
		return err
	}
	last := len(p.slots)
	if own {
		last-- // the r:'s own slot
	}
	if id < 1 || id > last {
		return unreadable("a reference to no value", s)
	}
	n.kind, n.target = kindRef, p.slots[id-1]
	p.refs = true
	return nil
}

// looksSerialized reports whether WordPress's is_serialized() (strict)
// takes s for a serialized value, so that maybe_unserialize() would
// read it: after trimming PHP's whitespace, N;, or a value of s, a, O,
// E, b, i, or d with a ; or } at its end.
func looksSerialized(s []byte) bool {
	s = trimPHP(s)
	if string(s) == "N;" {
		return true
	}
	if len(s) < 4 || s[1] != ':' {
		return false
	}
	last := s[len(s)-1]
	if last != ';' && last != '}' {
		return false
	}
	digitsFrom := func(i int, more string) int {
		j := i
		for j < len(s) && (s[j] >= '0' && s[j] <= '9' || strings.IndexByte(more, s[j]) >= 0) {
			j++
		}
		return j - i
	}
	switch s[0] {
	case 's':
		if s[len(s)-2] != '"' {
			return false
		}
		fallthrough
	case 'a', 'O', 'E':
		n := digitsFrom(2, "")
		return n > 0 && 2+n < len(s) && s[2+n] == ':'
	case 'b', 'i', 'd':
		n := digitsFrom(2, ".E+-")
		return n > 0 && 2+n == len(s)-1
	}
	return false
}

// StartsSerialized reports whether value starts, after PHP's whitespace,
// as a serialized array (a:5:{), object (O:8:" or C:8:"), or string
// (s:12:"). LooksSerialized needs the end of a value too, so it is false
// for one that a database column cut in the middle. StartsSerialized does
// not tell whether the value can be read whole.
func StartsSerialized(value []byte) bool {
	s := bytes.TrimLeft(value, " \t\n\r\x00\v")
	if len(s) < 5 || s[1] != ':' { // a:0:{ is the shortest start
		return false
	}
	open := byte('"')
	switch s[0] {
	case 'a':
		open = '{'
	case 'O', 'C', 's':
	default:
		return false
	}
	i := 2
	for i < len(s) && s[i] >= '0' && s[i] <= '9' {
		i++
	}
	return i > 2 && i+1 < len(s) && s[i] == ':' && s[i+1] == open
}

// trimPHP trims what PHP's trim() does: space, \t, \n, \r, \0, \v.
func trimPHP(s []byte) []byte {
	lo, hi := trimSpan(s)
	return s[lo:hi]
}

// trimSpan returns the span of s that PHP's trim() keeps.
func trimSpan(s []byte) (lo, hi int) {
	isSpace := func(c byte) bool {
		return c == ' ' || c == '\t' || c == '\n' || c == '\r' || c == 0 || c == '\v'
	}
	lo, hi = 0, len(s)
	for lo < hi && isSpace(s[lo]) {
		lo++
	}
	for hi > lo && isSpace(s[hi-1]) {
		hi--
	}
	return lo, hi
}
