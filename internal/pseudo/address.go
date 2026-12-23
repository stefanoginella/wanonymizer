package pseudo

import (
	"encoding/binary"
	"math"
	"math/bits"
	"strconv"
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
// locale; docs/woocommerce.md names them.
const (
	FixedStreet  = "1 Example Street" // every non-empty street line
	FixedCompany = "Example Company"  // every non-empty company (D-08)
	FixedCity    = "Example City"     // every non-empty city that no tax rate names (D-11)
	// SecondCity replaces FixedCity when a tax rate of the shop names
	// FixedCity, and ThirdCity both, so that no replaced city matches a
	// rate; when rates name all three, FixedCity and a number follow
	// (D-37).
	SecondCity = "Sample City"
	ThirdCity  = "Example Town"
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
// it is, kept. Any other non-empty city becomes the first of FixedCity,
// SecondCity, ThirdCity, then FixedCity and 2, 3, and so on ("Example
// City 2"), that no tax rate of the shop names (D-37), each cut to limit
// characters (zero is no limit), so that no replaced city matches a rate.
// An empty city stays empty. nil rules hold no row, as for a site with
// no location rows (D-02).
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
	for _, v := range [...]string{FixedCity, SecondCity, ThirdCity} {
		if v = cutChars(v, limit); !rules.NamesCity(v) {
			return v, false
		}
	}
	// The shop's rates name finitely many cities, so a number is found;
	// a column too short for the whole value takes its end, the number's
	// digits last, and one too short for the number gives up empty rather
	// than match a rate.
	for n := 2; ; n++ {
		num := strconv.Itoa(n)
		if limit > 0 && len(num) > limit {
			return "", false
		}
		v := FixedCity + " " + num
		if limit > 0 && len(v) > limit {
			v = v[len(v)-limit:]
		}
		if !rules.NamesCity(v) {
			return v, false
		}
	}
}

// kindPostcode is the rule kind of a postcode, in the HMAC input kind ||
// 0x00 || country || 0x00 || normalized postcode.
const kindPostcode = "postcode"

// maxPostcodeDraws bounds the random draws of one stage of a postcode's
// redraw (D-36): a stage with no more values than that tries each of
// them, so a stage never loops a run.
const maxPostcodeDraws = 64

// maxPostcodeStages bounds the stages of a postcode's redraw (D-36,
// F-42): more letters and digits than any country's postcode holds, so
// a real postcode runs every stage it has, and one of any length takes
// at most maxPostcodeStages times maxPostcodeDraws draws, each as long
// as the postcode.
const maxPostcodeStages = 16

// countryPrefixes are the countries whose postcode WooCommerce formats
// with the country code before it (LV-, DK-, CZ-, SK-), and whose stored
// postcodes match with and without it (report D-24): a postcode with the
// prefix is valid when the rest passes the country's pattern.
var countryPrefixes = map[string]bool{"LV": true, "DK": true, "CZ": true, "SK": true}

// Postcode returns the postcode rule's value for the postcode of a (D-09,
// D-10, D-12, D-36), and whether a rule kept the original: a postcode that
// a location of rules names exactly (the whole postcode), one whose rules
// leave no character free or no other postcode inside a range, and one
// whose country's pattern allows no other value of its shape (STHL 1ZZ,
// GIR 0AA), stay as they are, kept. So does one with no letter or digit
// to draw. An empty postcode stays empty. nil rules hold no row, as for
// a site with no location rows (D-02).
//
// Every other postcode is drawn again in its shape: the letters and
// digits that a matched wildcard (or the 5-digit ZIP of a ZIP+4) needs at
// its start stay as they are, every other letter of any script becomes
// an ASCII upper-case letter (D-48) and every other decimal digit a
// digit of its own script (D-40), and every other character (spaces,
// hyphens) stays in
// place; inside a matched range, the drawn characters stay inside the
// range. A draw is taken when it differs from the original (without case
// and separators), passes the country's postcode-validator pattern (when
// the original passes it), and matches the same rule set as the
// original, so the address keeps its tax rates and shipping zone.
//
// The redraw goes in stages (D-36): first with every such character
// free, then with the first one kept, then the first two, and so on, so
// that a literal prefix of the country's pattern (LV-, SE-, AX-, JE,
// D6W, 980, BFPO) stays and the rest is drawn. A stage draws at most
// maxPostcodeDraws times, and one with no more values than that tries
// each; after maxPostcodeStages stages, the first 15 characters kept,
// the original stays, kept, so the work of one redraw grows only
// linearly with the postcode's length (F-42). The draws come from the HMAC of the kind, the country, and the
// normalized postcode under the run key, so the same postcode of the
// same address gets the same value in a run.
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
	country := strings.ToUpper(strings.TrimSpace(a.Country))
	strict := validPostcode(country, orig)
	norm := wcloc.Normalize(orig)
	accept := func(v string) bool {
		if wcloc.Normalize(v) == norm || strict && !validPostcode(country, v) {
			return false
		}
		b := a
		b.Postcode = v
		return rules.Match(b).Equal(set)
	}
	w := wordStream{seed: g.sum(kindPostcode, country+"\x00"+norm)}
	for stage := range maxPostcodeStages {
		d := newPostcodeDraw(a, keep, stage)
		if len(d.free) == 0 {
			break
		}
		if v, ok := d.draw(&w, ranges, accept); ok {
			return v, false
		}
	}
	return orig, true
}

// draw returns the first draw of d's free positions that accept takes,
// and false when none of the stage's draws is: inside ranges when they
// can be numbered, each value once when they hold maxPostcodeDraws or
// fewer, else maxPostcodeDraws draws.
func (d postcodeDraw) draw(w *wordStream, ranges []*wcloc.Rules, accept func(string) bool) (string, bool) {
	lo, hi, numbered := d.bounds(ranges)
	if !numbered {
		for range maxPostcodeDraws {
			if v := d.drawEach(w); accept(v) {
				return v, true
			}
		}
		return "", false
	}
	n := hi - lo + 1
	if n <= maxPostcodeDraws {
		start := w.below(n)
		for i := range n {
			if v := d.render(lo + (start+i)%n); accept(v) {
				return v, true
			}
		}
		return "", false
	}
	for range maxPostcodeDraws {
		if v := d.render(lo + w.below(n)); accept(v) {
			return v, true
		}
	}
	return "", false
}

// validPostcode reports whether p passes the country's pattern as it is
// written or in upper case, as WooCommerce formats it, and for a country
// of countryPrefixes also with the country code (and a - after it) cut
// from its start.
func validPostcode(country, p string) bool {
	for _, v := range []string{p, strings.ToUpper(p)} {
		if wcloc.ValidPostcode(country, v) {
			return true
		}
		if rest, ok := strings.CutPrefix(v, country); ok && countryPrefixes[country] &&
			wcloc.ValidPostcode(country, strings.TrimPrefix(rest, "-")) {
			return true
		}
	}
	return false
}

// postcodeDraw is the shape of a postcode to draw again: the original's
// bytes, and the positions of the letters and digits that a draw
// replaces, the first first.
type postcodeDraw struct {
	addr wcloc.Address
	b    []byte
	free []freeChar
}

// freeChar is a character of a postcode that a draw replaces: its byte
// index in the shape, and the zero of its script for a decimal digit, 0
// for a letter. A digit is drawn in its own script, whose digits are as
// long in UTF-8 as each other, and a letter is one byte in the shape, so
// a draw keeps the shape's bytes in place.
type freeChar struct {
	at   int
	zero rune
}

// newPostcodeDraw returns the shape of a's postcode with the first keep
// characters of its normalized form kept, and after them the first skip
// letters and digits (the stage of the redraw): every later letter of
// any script and decimal digit of any script is free. A free letter is
// drawn as an ASCII upper-case letter (D-48), so a free letter outside
// ASCII stands in the shape as the one byte A, which every draw
// replaces; a kept one keeps its bytes.
func newPostcodeDraw(a wcloc.Address, keep, skip int) postcodeDraw {
	d := postcodeDraw{addr: a, b: make([]byte, 0, len(a.Postcode))}
	n := 0 // the bytes of the normalized postcode before r
	for i := 0; i < len(a.Postcode); {
		r, size := utf8.DecodeRuneInString(a.Postcode[i:])
		at := len(d.b)
		d.b = append(d.b, a.Postcode[i:i+size]...) // its bytes as written
		i += size
		if unicode.IsSpace(r) || r == '-' {
			continue
		}
		before := n
		n += len(strings.ToUpper(string(r)))
		zero, _, digit := digitZero(r)
		switch {
		case before < keep, !digit && !unicode.IsLetter(r):
		case skip > 0:
			skip--
		case digit:
			d.free = append(d.free, freeChar{at, zero})
		default:
			if r >= utf8.RuneSelf {
				d.b = append(d.b[:at], 'A')
			}
			d.free = append(d.free, freeChar{at, 0})
		}
	}
	return d
}

// radix returns the number of values of the free position i: 10 for a
// digit, 26 for a letter.
func (d postcodeDraw) radix(i int) uint64 {
	if d.free[i].zero != 0 {
		return 10
	}
	return 26
}

// set writes v, a digit's or a letter's value, at the free position f.
func (d postcodeDraw) set(b []byte, f freeChar, v byte) {
	if f.zero != 0 {
		utf8.EncodeRune(b[f.at:], f.zero+rune(v))
		return
	}
	b[f.at] = 'A' + v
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
	for i, f := range d.free {
		var v uint64
		if f.zero != 0 {
			r, _ := utf8.DecodeRune(d.b[f.at:])
			_, n, _ := digitZero(r)
			v = uint64(n) //nolint:gosec // G115: a digit's value, 0 to 9
		} else {
			v = uint64(d.b[f.at]|0x20) - 'a'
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
		d.set(b, d.free[i], v)
	}
	return string(b)
}

// drawEach returns a draw of each free position on its own, for a
// postcode with too many of them to number.
func (d postcodeDraw) drawEach(w *wordStream) string {
	b := append([]byte(nil), d.b...)
	for _, f := range d.free {
		if f.zero != 0 {
			d.set(b, f, w.digit()-'0')
		} else {
			d.set(b, f, w.letter()-'A')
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
