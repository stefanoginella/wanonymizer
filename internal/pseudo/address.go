package pseudo

import (
	"encoding/binary"
	"math"
	"math/bits"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/stefanoginella/wanonymizer/internal/wcloc"
)

// The replacements of the address rules of the WooCommerce pack (M-005):
// the fixed street, company, and city values (D-08, D-11, I-001 D-16,
// report D-17), and the postcode drawn again in its shape (D-09, D-10,
// D-12). An empty original gives an empty value.

// The fixed values of the address rules (report D-17), the same in every
// locale; the README names them.
const (
	FixedStreet  = "1 Example Street" // every non-empty street line
	FixedCompany = "Example Company"  // every non-empty company (D-08)
	FixedCity    = "Example City"     // every non-empty city that no tax rate names (D-11)
	// SecondCity replaces FixedCity when a tax rate of the shop names
	// FixedCity, so that no replaced city matches a rate.
	SecondCity = "Sample City"
)

// Street returns the street rule's value: FixedStreet cut to limit
// characters (zero is no limit), or "" for an empty original.
func Street(orig string, limit int) string {
	if orig == "" {
		return ""
	}
	return cutChars(FixedStreet, limit)
}

// Company returns the company rule's value (D-08): FixedCompany cut to
// limit characters (zero is no limit), or "" for an empty original.
func Company(orig string, limit int) string {
	if orig == "" {
		return ""
	}
	return cutChars(FixedCompany, limit)
}

// City returns the city rule's value for the city of a (D-11), and
// whether a rule kept it. A city that a tax rate fitting a names stays as
// it is, kept. Any other non-empty city becomes FixedCity, or SecondCity
// when a tax rate of the shop names FixedCity, each cut to limit
// characters (zero is no limit); when rates name both, it becomes "", so
// that no replaced city matches a rate. An empty city stays empty. nil
// rules hold no row, as on stdin before the rule tables (D-02).
func City(a wcloc.Address, rules *wcloc.Rules, limit int) (string, bool) {
	if a.City == "" {
		return "", false
	}
	if rules == nil {
		rules = &wcloc.Rules{}
	}
	if rules.CityRule(a) {
		return a.City, true
	}
	for _, v := range [...]string{FixedCity, SecondCity} {
		if v = cutChars(v, limit); !rules.NamesCity(v) {
			return v, false
		}
	}
	return "", false
}

// kindPostcode is the rule kind of a postcode, in the HMAC input kind ||
// 0x00 || country || 0x00 || normalized postcode.
const kindPostcode = "postcode"

// maxPostcodeDraws bounds the draws of one postcode (D-12): after them
// the original stays, kept by a rule, so a narrow rule never loops a run.
const maxPostcodeDraws = 64

// Postcode returns the postcode rule's value for the postcode of a (D-09,
// D-10, D-12), and whether a rule kept the original: a postcode that a
// location of rules names exactly (the whole postcode), one whose rules
// leave no character free or no other postcode inside a range, and one
// for which no draw fitted in maxPostcodeDraws, stay as they are, kept.
// An empty postcode stays empty, and one with no ASCII letter or digit to
// draw and no rule stays as it is, not kept. nil rules hold no row, as
// on stdin before the rule tables (D-02).
//
// Every other postcode is drawn again in its shape: the letters and
// digits that a matched wildcard (or the 5-digit ZIP of a ZIP+4) needs at
// its start stay as they are, every other ASCII letter becomes an
// upper-case letter and every other digit a digit, and every other byte
// (spaces, hyphens) stays in place; inside a matched range, the drawn
// characters stay inside the range. A draw is taken when it differs from
// the original (without case and separators), passes the country's
// postcode-validator pattern (when the original passes it), and matches
// the same rule set as the original, so the address keeps its tax rates
// and shipping zone. The draws come from the HMAC of the kind, the
// country, and the normalized postcode under the run key, so the same
// postcode of the same address gets the same value in a run.
func (g *Generator) Postcode(a wcloc.Address, rules *wcloc.Rules) (string, bool) {
	orig := a.Postcode
	if orig == "" {
		return "", false
	}
	if rules == nil {
		rules = &wcloc.Rules{}
	}
	set := rules.Match(a)
	keep := 0
	var ranges []*wcloc.Rules
	for _, r := range set.Rules {
		switch r.Kind {
		case wcloc.Exact:
			if r.Keep >= len(wcloc.Normalize(orig)) {
				return orig, true
			}
			keep = max(keep, r.Keep) // the ZIP of a ZIP+4
		case wcloc.Wildcard:
			keep = max(keep, r.Keep)
		case wcloc.Range:
			one := &wcloc.Rules{}
			one.AddZoneLocation("0", r.Code, "postcode")
			ranges = append(ranges, one)
		}
	}
	d := newPostcodeDraw(a, keep)
	if len(d.free) == 0 {
		return orig, !set.Empty()
	}
	lo, hi, ok := d.bounds(ranges)
	if ok && lo == hi {
		return orig, true // a range that holds only the original
	}
	country := strings.ToUpper(strings.TrimSpace(a.Country))
	strict := validPostcode(country, orig)
	norm := wcloc.Normalize(orig)
	w := wordStream{seed: g.sum(kindPostcode, country+"\x00"+norm)}
	for range maxPostcodeDraws {
		var v string
		if ok {
			v = d.render(lo + w.below(hi-lo+1))
		} else {
			v = d.drawEach(&w)
		}
		if wcloc.Normalize(v) == norm || strict && !validPostcode(country, v) {
			continue
		}
		b := a
		b.Postcode = v
		if rules.Match(b).Equal(set) {
			return v, false
		}
	}
	return orig, true
}

// validPostcode reports whether p passes the country's pattern as it is
// written or in upper case, as WooCommerce formats it.
func validPostcode(country, p string) bool {
	return wcloc.ValidPostcode(country, p) || wcloc.ValidPostcode(country, strings.ToUpper(p))
}

// postcodeDraw is the shape of a postcode to draw again: the original's
// bytes, and the positions of the letters and digits that a draw
// replaces, the first first.
type postcodeDraw struct {
	addr wcloc.Address
	b    []byte
	free []int // byte indexes of b
}

// newPostcodeDraw returns the shape of a's postcode with the first keep
// characters of its normalized form kept: every later ASCII letter and
// digit is free.
func newPostcodeDraw(a wcloc.Address, keep int) postcodeDraw {
	d := postcodeDraw{addr: a, b: []byte(a.Postcode)}
	n := 0 // the bytes of the normalized postcode before i
	for i, r := range a.Postcode {
		if unicode.IsSpace(r) || r == '-' {
			continue
		}
		if c := d.b[i]; n >= keep && r < utf8.RuneSelf && (isDigit(c) || isLetter(c)) {
			d.free = append(d.free, i)
		}
		n += len(strings.ToUpper(string(r)))
	}
	return d
}

func isLetter(c byte) bool { return 'A' <= c && c <= 'Z' || 'a' <= c && c <= 'z' }

// radix returns the number of values of the free position i: 10 for a
// digit, 26 for a letter.
func (d postcodeDraw) radix(i int) uint64 {
	if isDigit(d.b[d.free[i]]) {
		return 10
	}
	return 26
}

// space returns the number of draws of the free positions, and false
// when it does not fit 64 bits.
func (d postcodeDraw) space() (uint64, bool) {
	n := uint64(1)
	for i := range d.free {
		hi, lo := bits.Mul64(n, d.radix(i))
		if hi != 0 {
			return 0, false
		}
		n = lo
	}
	return n, true
}

// index returns the draw that the original is: its free positions as a
// number in mixed radix, the first position the most significant, a
// letter A to Z (in any case) as 0 to 25. A draw's order is the order of
// its normalized postcode, letter by letter.
func (d postcodeDraw) index() uint64 {
	x := uint64(0)
	for i, at := range d.free {
		c := d.b[at]
		v := uint64(c - '0')
		if !isDigit(c) {
			v = uint64(c|0x20) - 'a'
		}
		x = x*d.radix(i) + v
	}
	return x
}

// render returns the postcode of draw x: the original with each free
// position replaced by its digit or upper-case letter of x.
func (d postcodeDraw) render(x uint64) string {
	b := append([]byte(nil), d.b...)
	for i := len(d.free) - 1; i >= 0; i-- {
		r := d.radix(i)
		v := byte(x % r) //nolint:gosec // G115: below 26
		x /= r
		if r == 10 {
			b[d.free[i]] = '0' + v
		} else {
			b[d.free[i]] = 'A' + v
		}
	}
	return string(b)
}

// drawEach returns a draw of each free position on its own, for a
// postcode with too many of them to number.
func (d postcodeDraw) drawEach(w *wordStream) string {
	b := append([]byte(nil), d.b...)
	for i, at := range d.free {
		if d.radix(i) == 10 {
			b[at] = w.digit()
		} else {
			b[at] = w.letter()
		}
	}
	return string(b)
}

// bounds returns the lowest and the highest draw that every range of
// ranges (each a Rules of one postcode location) still holds, and false
// when the draws cannot be numbered. A range holds the draws of an
// interval, as each compares the postcode letter by letter, so a binary
// search from the original, which each range holds, finds its ends.
func (d postcodeDraw) bounds(ranges []*wcloc.Rules) (uint64, uint64, bool) {
	n, ok := d.space()
	if !ok {
		return 0, 0, false
	}
	lo, hi := uint64(0), n-1
	x0 := d.index()
	for _, r := range ranges {
		holds := func(x uint64) bool {
			a := d.addr
			a.Postcode = d.render(x)
			return !r.Match(a).Empty()
		}
		// The lowest draw in [lo, x0] that the range holds.
		l, h := lo, x0
		for l < h {
			m := l + (h-l)/2
			if holds(m) {
				h = m
			} else {
				l = m + 1
			}
		}
		lo = l
		// The highest draw in [x0, hi] that the range holds.
		l, h = x0, hi
		for l < h {
			m := h - (h-l)/2
			if holds(m) {
				l = m
			} else {
				h = m - 1
			}
		}
		hi = h
	}
	return lo, hi, true
}

// below returns a number in [0, n), each as likely, from the next bytes
// of the stream; n is not 0.
func (w *wordStream) below(n uint64) uint64 {
	limit := math.MaxUint64 - math.MaxUint64%n // a multiple of n
	for {
		var b [8]byte
		for i := range b {
			b[i] = w.next()
		}
		if v := binary.BigEndian.Uint64(b[:]); v < limit {
			return v % n
		}
	}
}

// letter returns an upper-case letter, A to Z, each as likely, from the
// next bytes of the stream: a byte of 234 or more is skipped.
func (w *wordStream) letter() byte {
	for {
		if c := w.next(); c < 234 {
			return 'A' + c%26
		}
	}
}
