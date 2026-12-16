package anonymize

import (
	"math"
	"strings"
	"unsafe"

	"github.com/stefanoginella/wanonymizer/internal/dump"
	"github.com/stefanoginella/wanonymizer/internal/pseudo"
	"github.com/stefanoginella/wanonymizer/internal/rewrite"
	"github.com/stefanoginella/wanonymizer/internal/wcloc"
	"github.com/stefanoginella/wanonymizer/packs"
)

// The city and postcode rules read their address (M-005 D-22, D-25): its
// country and state, which a pack keeps, and its city and postcode, so
// that a postcode keeps the shop's tax rates and shipping zone that it
// matches (D-09, D-12) and a city that a tax rate names stays (D-11). An
// address is read in four places:
//
//   - a row of a table: the run holds the row until it has read every
//     column of its addresses (ready), then draws them;
//   - a key set of a table of keys: the rows of one order, else of one
//     user, else every row of the table (the store options), in its
//     INSERTs that follow one another. A key set writes its keys in any
//     order, a postcode before its country, so from a city or postcode
//     whose country or state is not read yet the run holds its output
//     (pending) until they are, or until the key set ends: at a row of
//     another order or user, at a statement other than an INSERT into
//     the same table, or at the end of the input;
//   - a serialized or JSON value: the run reads the fields of each
//     address in it first, then draws them as the rules rewrite it.
//
// Any of them can hold the country and the state in one value, as the
// store's options do (country-state).
// Each address with a postcode or a city is counted once in the report:
// as kept when a rule kept its postcode or city, and, on stdin, as
// replaced before the rules when location rows of its site come later
// in the dump (D-02, D-44): an address whose site gets no more location
// rows, none at all or only empty tables, is not.

// The roles of an address's fields.
const (
	roleCountry = iota
	roleState
	roleCity
	rolePostcode
	roles
)

// addressRead is the fields of one address as read so far.
type addressRead struct {
	addr    packs.Address
	vals    [roles]string
	read    [roles]bool
	kept    bool // a rule kept the postcode or the city drawn so far
	counted bool // the report counts it
}

// set records the value of a field of the address.
func (a *addressRead) set(role int, v []byte) {
	a.vals[role], a.read[role] = string(v), true
}

// located reports whether the country, and the state when the address
// names one, are read: a city or postcode can be drawn.
func (a *addressRead) located() bool {
	return a.read[roleCountry] && (a.addr.State == "" || a.read[roleState])
}

// complete reports whether every field that the address names is read.
func (a *addressRead) complete() bool {
	for role, f := range [roles]string{a.addr.Country, a.addr.State, a.addr.City, a.addr.Postcode} {
		if f != "" && !a.read[role] {
			return false
		}
	}
	return true
}

// location returns the address as wcloc reads it: the country and the
// state of one country-state value split at its first ':'.
func (a *addressRead) location() wcloc.Address {
	l := wcloc.Address{Country: a.vals[roleCountry], State: a.vals[roleState], City: a.vals[roleCity],
		Postcode: a.vals[rolePostcode]}
	if a.addr.CountryState {
		l.Country, l.State, _ = strings.Cut(l.Country, ":")
	}
	return l
}

// draw returns the value of the city or the postcode of the address, by
// role, from the fields read so far, in limit characters (zero for none),
// and records whether a rule kept it.
func (r *run) draw(a *addressRead, role int, limit int) string {
	loc := a.location()
	var rules *wcloc.Rules
	if r.site != nil {
		rules = &r.site.rules
	}
	var v string
	var kept bool
	switch role {
	case roleCity:
		v, kept = pseudo.City(loc, rules, limit)
	default:
		v, kept = r.gen.Postcode(loc, rules)
	}
	a.kept = a.kept || kept
	return v
}

// count counts the address in the report once, when it has a city or a
// postcode.
func (r *run) count(a *addressRead) {
	if a.counted || a.vals[roleCity] == "" && a.vals[rolePostcode] == "" {
		return
	}
	a.counted = true
	r.rep.Address(a.kept)
	r.shop.wait(r.siteKey)
}

// rowAddresses draws the addresses of a decided row of a table: the city
// and postcode of each, from the values that the row holds, into
// row.addrOut by column, and counts them (ready holds the row until it
// has every one of their columns).
func (r *run) rowAddresses() {
	row := &r.row
	if cap(row.addrOut) < len(r.cols) {
		row.addrOut = make([]string, len(r.cols))
	}
	row.addrOut = row.addrOut[:len(r.cols)]
	for i, a := range r.table.Addresses() {
		ar := addressRead{addr: a}
		for role, c := range r.addrCols[i] {
			if c >= 0 {
				ar.set(role, r.heldValue(c))
			} else {
				ar.read[role] = true // not in the INSERT: empty
			}
		}
		for _, role := range []int{roleCity, rolePostcode} {
			if c := r.addrCols[i][role]; c >= 0 {
				row.addrOut[c] = r.draw(&ar, role, r.cols[c].length)
			}
		}
		r.count(&ar)
	}
}

// keySet is the current key set of a table of keys with addresses: the
// rows of one order or user, or every row of the table, in its INSERTs
// that follow one another (mysqldump splits a table's rows into several,
// F-20).
type keySet struct {
	open   bool
	id     string
	table  string // the dump table's name, and its database, segment
	seg    int
	addrs  []addressRead
	forced bool // the output held for it outgrew its bound: no more holding
}

// continues reports whether st, the statement after the set's rows,
// goes on with the set: an INSERT into the same table of the same
// database.
func (s *keySet) continues(st *dump.Statement, seg int) bool {
	return st.Class == dump.ClassInsert && seg == s.seg && strings.EqualFold(st.Table, s.table)
}

// keyAddress is the address and the role of a key of a key set.
type keyAddress struct {
	addr, role int
}

// startSet begins the key set of the order or user id.
func (r *run) startSet(id string) {
	s := &r.set
	s.open, s.id, s.forced = true, id, false
	s.table, s.seg = r.stmt.Table, r.segment
	addrs := r.table.Keys().Addresses()
	s.addrs = s.addrs[:0]
	for _, a := range addrs {
		s.addrs = append(s.addrs, addressRead{addr: a})
	}
}

// endSet ends the current key set: it draws each city and postcode held
// with what its address has read, counts each address that it has not
// counted, and writes the output held.
func (r *run) endSet() error {
	s := &r.set
	if !s.open {
		return nil
	}
	for i := range s.addrs {
		r.resolve(i)
		r.count(&s.addrs[i])
	}
	s.open = false
	if r.pend.waiting() {
		// A postcode of a form entry's address still waits (M-008).
		return nil
	}
	return r.pend.flush(r.out)
}

// resolve draws the held city and postcode of the address i of the key
// set with what it has read.
func (r *run) resolve(i int) {
	p := &r.pend
	for _, c := range p.ops {
		for j := range c {
			op := &c[j]
			if op.kind == opAddress && !op.done && int(op.addr) == i {
				op.val, op.done = p.keep(r.final([]byte(r.draw(&r.set.addrs[i], int(op.role), int(op.limit))), r.stmt.Charset())), true
			}
		}
	}
}

// keyAddressValue writes the value of a row of a key set whose key is a
// field of an address, and records it: a country or a state kept and
// swept (keep), a city or a postcode drawn once its address is located,
// else held until it is. When the address is complete, it is counted,
// and the output held is written once no other address holds it.
func (r *run) keyAddressValue(tok dump.Token, ka keyAddress) error {
	a := &r.set.addrs[ka.addr]
	switch ka.role {
	case roleCountry, roleState:
		if err := r.sweepKeyValue(tok); err != nil {
			return err
		}
		a.set(ka.role, tok.Decode())
		if a.located() {
			r.resolve(ka.addr)
		}
	default:
		a.set(ka.role, tok.Decode())
		limit := r.cols[r.valueCol].length
		switch {
		case tok.Type == dump.TokNull || tok.Empty():
			if err := r.writeToken(tok); err != nil {
				return err
			}
		case a.located() || r.set.forced:
			if err := r.writeValue([]byte(r.draw(a, ka.role, limit))); err != nil {
				return err
			}
		default:
			r.pend.add(pendOp{kind: opAddress, addr: int32(ka.addr), role: int32(ka.role), //nolint:gosec // G115: an address and a role of a pack, a few
				limit: int32(min(limit, math.MaxInt32))}) //nolint:gosec // G115: capped
		}
	}
	if a.complete() {
		r.count(a)
	}
	if !r.pend.waiting() {
		return r.pend.flush(r.out)
	}
	return r.bound()
}

// bound draws and writes the output held once it costs more than
// maxHeld bytes of memory (pending.cost): each held city and postcode
// with what its address has read, and the key set holds no more, so that
// memory stays bounded.
func (r *run) bound() error {
	if r.pend.cost() <= maxHeld {
		return nil
	}
	for i := range r.set.addrs {
		r.resolve(i)
	}
	r.set.forced = true
	r.resolveForms(-1)
	r.fset.forced = true
	return r.pend.flush(r.out)
}

// pending is the output that the run holds while a city or a postcode of
// a key set waits for its country or state: every write goes to it, in
// order, until the drawn values are known. Its writes sit in chunks of
// opChunk structs, and their bytes in chunks of an arena, so that a held
// write costs its struct and its bytes and no allocation of its own, and
// the hold grows without copying what it holds (F-18).
type pending struct {
	ops   [][]pendOp // chunks of opChunk writes
	arena [][]byte   // chunks of arenaChunk bytes, or of one larger token
	n     int        // the writes held
	size  int        // the memory of the chunks
}

// The kinds of a held write.
const (
	opToken     = iota // a token as it is
	opValue            // a value, as WriteValue writes it
	opValueLike        // a value in the form of a token, as WriteValueLike writes it
	opAddress          // a city or postcode drawn later, as WriteValue writes it
	opForm             // a form entry's postcode drawn later (M-008), its original in tok, as WriteValue writes it
)

// pendOp is a held write.
type pendOp struct {
	tok span // opToken and opValueLike: the token's bytes in the arena
	val span // opValue and opValueLike; opAddress once drawn
	// opAddress: the address of the key set, the role, and the declared
	// length of the value column.
	addr, role, limit int32
	kind              uint8
	typ               dump.TokenType // opToken and opValueLike: the token's type
	done              bool           // opAddress: it is drawn
}

// span is a run of bytes of a chunk of the arena of a pending.
type span struct{ chunk, start, end int }

const (
	// pendOpSize is what a held write's struct takes in memory.
	pendOpSize = int(unsafe.Sizeof(pendOp{}))
	// opChunk and arenaChunk are the sizes of the chunks of a pending.
	opChunk    = 1024
	arenaChunk = 64 << 10
)

// cost returns the memory that p holds: the chunks of its writes'
// structs and of its arena, by their capacity, which is what they take.
func (p *pending) cost() int { return p.size }

// active reports whether the run holds its output.
func (p *pending) active() bool { return p.n > 0 }

// waiting reports whether a held city or postcode is not drawn yet.
func (p *pending) waiting() bool {
	for _, c := range p.ops {
		for _, op := range c {
			if (op.kind == opAddress || op.kind == opForm) && !op.done {
				return true
			}
		}
	}
	return false
}

// keep copies b into the arena and returns where it sits: in the last
// chunk when it has room, else in a new chunk.
func (p *pending) keep(b []byte) span {
	last := len(p.arena) - 1
	if last < 0 || cap(p.arena[last])-len(p.arena[last]) < len(b) {
		c := make([]byte, 0, max(arenaChunk, len(b)))
		p.arena = append(p.arena, c)
		p.size += cap(c)
		last++
	}
	a := p.arena[last]
	p.arena[last] = append(a, b...)
	return span{chunk: last, start: len(a), end: len(a) + len(b)}
}

func (p *pending) add(op pendOp) {
	last := len(p.ops) - 1
	if last < 0 || len(p.ops[last]) == opChunk {
		p.ops = append(p.ops, make([]pendOp, 0, opChunk))
		p.size += opChunk * pendOpSize
		last++
	}
	p.ops[last] = append(p.ops[last], op)
	p.n++
}

// bytes returns the bytes of s.
func (p *pending) bytes(s span) []byte { return p.arena[s.chunk][s.start:s.end] }

// flush writes the held output to out, each city and postcode drawn, and
// empties it. It keeps its first chunk of each kind, when of the usual
// size, for the next key set, and gives back the rest.
func (p *pending) flush(out *dump.Output) error {
	for _, c := range p.ops {
		for _, op := range c {
			var err error
			tok := dump.Token{Type: op.typ, Raw: p.bytes(op.tok)}
			switch op.kind {
			case opToken:
				err = out.WriteToken(tok)
			case opValue, opAddress, opForm:
				err = out.WriteValue(p.bytes(op.val))
			case opValueLike:
				err = out.WriteValueLike(tok, p.bytes(op.val))
			}
			if err != nil {
				return err
			}
		}
	}
	p.n, p.size = 0, 0
	if len(p.ops) > 0 {
		first := p.ops[0][:0]
		clear(p.ops)
		p.ops = append(p.ops[:0], first)
		p.size += opChunk * pendOpSize
	}
	var first []byte
	if len(p.arena) > 0 && cap(p.arena[0]) == arenaChunk {
		first = p.arena[0][:0]
	}
	clear(p.arena)
	p.arena = p.arena[:0]
	if first != nil {
		p.arena = append(p.arena, first)
		p.size += arenaChunk
	}
	return nil
}

// writeToken writes a token as it is, or holds it while a key set waits.
// A string literal that holds an entry of the always list, a row value
// or one of another statement (a COMMENT or a DEFAULT of a CREATE
// TABLE), is written with them replaced (final; M-006 D-07); a hex or
// bit literal keeps its bytes, as the always list reads strings only
// (D-15).
func (r *run) writeToken(tok dump.Token) error {
	if r.always != nil && tok.Type == dump.TokString && !tok.Empty() {
		if v, n := r.always.ReplaceIn(tok.Decode(), tok.Charset(r.stmt.Charset()) == dump.CharsetLatin1); n > 0 {
			r.alwaysN += n
			r.domainHit()
			return r.writeFinal(tok, v)
		}
	}
	if r.pend.active() {
		r.pend.add(pendOp{kind: opToken, typ: tok.Type, tok: r.pend.keep(tok.Raw)})
		return r.bound()
	}
	return r.out.WriteToken(tok)
}

// writeValue writes a replaced value, or holds it while a key set waits.
func (r *run) writeValue(v []byte) error {
	v = r.final(v, r.stmt.Charset())
	if r.pend.active() {
		r.pend.add(pendOp{kind: opValue, val: r.pend.keep(v)})
		return r.bound()
	}
	return r.out.WriteValue(v)
}

// writeValueLike writes a value in the form of tok, or holds it while a
// key set waits. A value in the form of a hex or bit literal is written
// without the always list, which reads strings only (D-15).
func (r *run) writeValueLike(tok dump.Token, v []byte) error {
	if tok.Type == dump.TokString {
		v = r.final(v, tok.Charset(r.stmt.Charset()))
	}
	return r.writeFinal(tok, v)
}

// writeFinal writes v in the form of tok as writeValueLike does, with
// the always list already applied to v.
func (r *run) writeFinal(tok dump.Token, v []byte) error {
	if r.pend.active() {
		r.pend.add(pendOp{kind: opValueLike, typ: tok.Type, tok: r.pend.keep(tok.Raw), val: r.pend.keep(v)})
		return r.bound()
	}
	return r.out.WriteValueLike(tok, v)
}

// final returns v, a string value that the run writes, which the server
// reads in cs, with the entries of the always list replaced, last
// (M-006 D-07, D-16), and counts them.
func (r *run) final(v []byte, cs dump.Charset) []byte {
	if r.always == nil {
		return v
	}
	v, n := r.always.ReplaceIn(v, cs == dump.CharsetLatin1)
	if n > 0 {
		r.alwaysN += n
		r.domainHit()
	}
	return v
}

// domainHit records in the report that the always list changed the
// site domain, when the value that it changed is the siteurl or home of
// a site's options or network meta (M-006 D-07): the report then says
// that the domain changed, not that it was kept.
func (r *run) domainHit() {
	if r.domainRow {
		r.rep.DomainChanged()
	}
}

// valueAddresses is the addresses of a serialized or JSON value (D-25):
// the city and postcode of each, drawn from the fields of its address,
// in the order that the rewrite meets them, per field.
type valueAddresses struct {
	// drawn holds, by field path, the values of the field's strings in
	// the order the rewrite meets them; next, how many it took so far.
	drawn map[string][]string
	next  map[string]int
	found []addressRead // each address of the value, to count
}

// readValueAddresses reads the fields of the addresses of v, a decoded
// value whose rules are kr, and draws each city and postcode in it. It
// reads them with a rewrite that changes nothing and meets each field's
// strings in the order that the run's rewrite will: an address is the
// fields of one array or object (the paths of one address differ only
// in their last part), told apart by the keys that hold them, so the
// fields of one element of a * path never join another element's
// (F-26); a field that an element lacks, or holds as no string, such as
// a null country, is not read. It returns nil when v cannot be read: the
// run's rewrite then finds it unreadable too.
func (r *run) readValueAddresses(v []byte, kr packs.KeyRule) *valueAddresses {
	type met struct {
		addr, role int
		value      string
		parent     string // the keys of the array or object that holds it
	}
	var seen []met
	var rules []rewrite.Rule
	var parent string
	for i, a := range kr.Addresses {
		for role, f := range [roles]string{a.Country, a.State, a.City, a.Postcode} {
			if f == "" {
				continue
			}
			rules = append(rules, rewrite.Rule{Path: f,
				Keys: func(keys []string) { parent = strings.Join(keys[:max(0, len(keys)-1)], "\x00") },
				Replace: func(old []byte) []byte {
					seen = append(seen, met{i, role, string(old), parent})
					return old
				}})
		}
	}
	var err error
	if kr.JSON {
		_, err = rewrite.RewriteJSON(v, rules)
	} else {
		_, err = rewrite.Rewrite(v, rules)
	}
	if err != nil {
		return nil
	}
	va := &valueAddresses{drawn: map[string][]string{}, next: map[string]int{}}
	type group struct {
		addr   int
		parent string
	}
	at := map[group]int{} // per address and its array or object, its index in found
	// Group the fields met into addresses, then draw each address's city
	// and postcode once all of its fields are known.
	var order []met
	for _, m := range seen {
		g := group{m.addr, m.parent}
		i, ok := at[g]
		if !ok {
			va.found = append(va.found, addressRead{addr: kr.Addresses[m.addr]})
			i = len(va.found) - 1
			at[g] = i
		}
		va.found[i].set(m.role, []byte(m.value))
		order = append(order, met{addr: i, role: m.role, value: m.value})
	}
	for _, m := range order {
		if m.role != roleCity && m.role != rolePostcode {
			continue
		}
		a := &va.found[m.addr]
		path := a.addr.City
		if m.role == rolePostcode {
			path = a.addr.Postcode
		}
		va.drawn[path] = append(va.drawn[path], r.draw(a, m.role, 0))
	}
	return va
}

// value returns the drawn value of the next string of the field path,
// and false when the read met none: the rewrite meets each field's
// strings in the read's order, once per rewrite, so the values repeat
// when the run rewrites the value again.
func (va *valueAddresses) value(path string) (string, bool) {
	if va == nil || len(va.drawn[path]) == 0 {
		return "", false
	}
	vs := va.drawn[path]
	i := va.next[path] % len(vs)
	va.next[path]++
	return vs[i], true
}
