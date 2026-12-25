// Package sweep finds the personal data and secrets that a value holds
// without a rule (M-004): emails, IP addresses, phone numbers, keys and
// tokens, and the fields whose name says what they hold. It replaces
// what it finds and keeps every other byte. Every replacement comes from
// internal/pseudo, the only holder of the run key, so the sweep holds
// no key.
package sweep

import (
	"crypto/sha256"
	"net/netip"
	"slices"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/stefanoginella/wanonymizer/internal/pseudo"
)

// Counts holds, per detector, how many values it changed, and Never, how
// many detections, and hinted or known user's values, the sweep would
// have replaced and the never list kept (M-006 D-08).
type Counts struct {
	Email, Phone, IP, Token, KnownUser, NameHint int
	Never                                        int
}

// Sweeper sweeps the values of one run. It is not safe for concurrent
// use, as its generator is not, but for Detect (ahead.go).
type Sweeper struct {
	gen *pseudo.Generator
	// known maps the digest of each value of a known user (D-03), in
	// lower case, to the replacement that the user's row got for it, so
	// that it grows with the users of the dump only, not with the
	// length of their values. knownRunes is the most characters of one.
	known      map[[sha256.Size]byte]string
	knownRunes int
	// issued maps each replacement given in a UNIQUE column (D-29), by
	// kind, to the digest of its original, so that no two originals get
	// the same one there; it grows with the distinct values of those
	// columns.
	issued map[string][sha256.Size]byte
	// keyFillers counts the fillers that KeyFiller drew.
	keyFillers uint64
	// phones is the run's cache of phone-window matches (M-009 D-02),
	// bounded at phoneCacheBytes and safe for concurrent use.
	phones *phoneCache
	// ahead holds the spans that workers found ahead of the sweep (M-009
	// D-01), the current Ahead first; see UseAhead.
	ahead [2]*Ahead
	// never holds the entries of the never list in ASCII lower case, nil
	// for none, neverCP those whose cp1252 bytes differ, in those bytes,
	// and neverLen the bytes of the longest (never.go).
	never    map[string]struct{}
	neverCP  map[string]struct{}
	neverLen int
}

// New returns a sweeper whose replacements come from gen.
func New(gen *pseudo.Generator) *Sweeper {
	return &Sweeper{gen: gen, phones: newPhoneCache()}
}

// Know adds a value of a known user (D-03): the login, email, display
// name, or URL that a users row held, and the replacement that the row
// got for it. A swept value equal to orig as a whole, compared without
// case, then gets repl. An empty orig is no value; the first repl of
// one orig stays.
func (s *Sweeper) Know(orig, repl string) {
	if orig == "" {
		return
	}
	if s.known == nil {
		s.known = map[[sha256.Size]byte]string{}
	}
	key := foldDigest(orig)
	if _, ok := s.known[key]; !ok {
		s.known[key] = repl
		s.knownRunes = max(s.knownRunes, utf8.RuneCountInString(orig))
	}
}

// spanKind is the detector that found a span.
type spanKind uint8

const (
	kindToken spanKind = iota // also a secret of authSpans or linkSpans
	kindEmail
	kindIP
	kindPhone
)

// span is the part [start, end) of a value that a detector found.
type span struct {
	start, end int
	kind       spanKind
	country    int // a phone number's calling code
}

// Field is where a swept value sits.
type Field struct {
	// Path holds the names of the column or key and of the fields that
	// hold the value, the outermost first: a column or key name, then
	// the array keys and properties of the serialized and JSON values
	// around it. An empty name is no name, as for a value that a rule
	// keeps (D-15).
	Path []string
	// Limit is the value's column's declared length in characters, 0
	// for none.
	Limit int
	// Kept: a rule keeps the value, or the value sits inside one, so no
	// known user's value is matched (D-27).
	Kept bool
	// Unique: the value's column is in a UNIQUE or PRIMARY KEY of its
	// CREATE TABLE (D-29), so that two originals never get one
	// replacement there: a value that would come out empty (under a
	// secret or an address hint, all token, or with a replacement that
	// does not fit) and each token inside a longer value get a distinct
	// filler instead, and a replacement
	// phone number or IP address that another original holds, or that
	// would equal an IP address that the column keeps as it is (M-010
	// D-08), is drawn again, as is a kept IP address that an earlier
	// replacement of another original holds (M-010 D-21).
	Unique bool
	// Name, when not nil, writes a name that the sweep gives, which
	// internal/pseudo gives in UTF-8 (a known user's value, a name
	// hint's replacement), as the value's charset holds it, in limit
	// characters (0 for none) (M-010 D-03). Nil keeps it in UTF-8.
	Name func(name string, limit int) string
	// Latin1: the server reads the value in latin1, which MySQL reads as
	// cp1252, so the never list compares its entries' cp1252 bytes too
	// (M-006 D-16).
	Latin1 bool

	// redraw is the number of times that an address written with %40 is
	// drawn again, so that the value equals no other one of a UNIQUE
	// column (Sweep).
	redraw int
}

// Value sweeps one string value whose column, key, or field is name
// (empty for none) with no rule, in a column of limit characters (0 for
// none), as Sweep does.
func (s *Sweeper) Value(value, name string, limit int) (string, Counts) {
	return s.Sweep(value, Field{Path: []string{name}, Limit: limit})
}

// Sweep sweeps one string value at f.
//
// A hint of a secret or an address part, as the path's kind (below),
// empties the value (D-04, D-31, D-32): a hint covers every string
// under its column, key, or field. A secret name that counts only at the
// end of a name (endNames, joinedSecrets) and the name of an authorization
// header do the same, but a flag under them stays (Q-020 D-01). Under a
// license name, and under key directly inside a license or settings group
// (holdsKeyName), only a value with the form of a key is emptied, and any
// other goes on as if the name were not there (Q-020 D-05). Else a value
// equal as a whole, without case, to a value of a known user gets that
// user's replacement, cut to the limit (D-03), unless f is kept (D-27); an
// address written with %40 is compared as the same one with @, and counts as
// an email (Q-020.AC-06). Else a name of the path that holds a name hint
// gives the whole value its kind's replacement (D-04). Else the detectors
// run in their order, each on the parts that no earlier one found: tokens,
// the credentials of authorization headers, and the secrets in links (cut
// out, D-08, Q-020.AC-02, Q-020.AC-05), emails (D-10), also written with %40
// (Q-020.AC-06), public IP addresses (D-07), and phone numbers (D-05,
// D-06). Where the path holds hints of several kinds, a secret hint
// wins wherever it sits, and else the innermost name with a hint gives
// the kind (D-36); a name with no hint of its own, one that names a
// setting included, keeps the outer kind. A name with hints of several
// kinds gets the first kind of the list. A known user's value, a hinted
// value, or a detector's span equal to an entry of the never list stays
// as it is (Never; M-006 D-08).
//
// It returns the new value, every byte that no detector changed as it
// is, and how many values each detector changed: 0 or 1 each. A
// replacement that does not fit in what the limit leaves of the value is
// emptied. A value that a name hint changed counts under the value
// detectors that find something in it, and as a name hint only when
// none does. In a UNIQUE column, a value that would come out empty gets
// a distinct filler (D-29), and so does each token that is cut out of a
// longer value. There, an address written with %40 is drawn again when the
// new value is the one of another original, as jane%2Bshop%40mail.com and
// jane+shop%40mail.com are one address.
func (s *Sweeper) Sweep(value string, f Field) (string, Counts) {
	if !f.Unique {
		return s.sweep(value, f, nil)
	}
	again := s.takeKept(value, f.Path)
	v, c := s.sweep(value, f, again)
	switch {
	case v == "" && value != "":
		// Empty values would clash in a UNIQUE column (D-29).
		v = s.filler(value, f.Limit)
	case v != value && holdsEncodedAt(value):
		// In another letter case the original is the same one, as its
		// address gets one replacement everywhere.
		v = s.unique(kindEncoded, strings.ToLower(value), func(n int) (string, bool) {
			if n == 0 {
				return v, true
			}
			f.redraw = n
			w, _ := s.sweep(value, f, again)
			return w, w != ""
		})
	}
	return v, c
}

// filler returns the filler that a non-empty value of a UNIQUE column
// gets where Sweep would empty it (D-29), in a column of limit
// characters (0 for none). It is drawn per original, so equal values
// get the same one, and recorded with the run's other fillers of UNIQUE
// columns, so that two originals share one only when maxUniqueDraws
// draws find no free one, as in a short column.
func (s *Sweeper) filler(value string, limit int) string {
	return s.unique(kindFiller, value, func(n int) (string, bool) {
		return s.gen.Distinct(value, limit, n), true
	})
}

// KeyFiller returns the filler of a value of a PRIMARY KEY or UNIQUE
// column that --strict would empty (Q-003 D-03), in a column of limit
// characters (0 for none). It is drawn per value, from the run key and
// a counter of the run, never from the value, so two equal values get
// two fillers. It is recorded with the fillers of filler, so it equals
// no other filler of the run, swept ones included. ok is false when
// maxUniqueDraws draws find no free filler of limit characters; the
// value then has none.
func (s *Sweeper) KeyFiller(limit int) (v string, ok bool) {
	s.keyFillers++
	draw := "\x00key filler " + strconv.FormatUint(s.keyFillers, 10)
	owner := sha256.Sum256([]byte(kindKeyFiller + "\x00" + draw))
	return s.claim(kindFiller, owner, func(n int) (string, bool) {
		return s.gen.Distinct(draw, limit, n), true
	})
}

// sweep sweeps one string value at f, as Sweep does, with no filler.
// The detectors' spans take again too, the kept addresses of value that
// a UNIQUE column draws again (takeKept), each where no span sits.
func (s *Sweeper) sweep(value string, f Field, again []span) (string, Counts) {
	if value == "" {
		return value, Counts{}
	}
	limit := f.Limit
	kind, hinted := hintOfPath(f.Path)
	switch {
	case hinted && kind == hintEndSecret:
		if flags[value] {
			return value, Counts{}
		}
		kind = hintSecret
	case (!hinted || kind != hintSecret) && holdsKeyName(f.Path) && keyForm(value):
		kind, hinted = hintSecret, true
	}
	if hinted && (kind == hintSecret || kind == hintAddress) {
		return s.hintedCounts(value, f, kind)
	}
	if !f.Kept {
		orig, at, count := value, "@", Counts{KnownUser: 1}
		repl, ok := s.knownValue(value)
		if !ok {
			if addr, enc, encoded := decodeAddress(value); encoded {
				orig, at, count = addr, enc, Counts{Email: 1}
				if repl, ok = s.knownValue(addr); ok && f.redraw > 0 {
					return s.email(value, limit, f.redraw), count
				}
			}
		}
		if ok {
			if s.isNever(value, f.Latin1) {
				return value, Counts{Never: 1}
			}
			repl = writeAt(at, limit, func(limit int) string {
				v := s.fitKnown(orig, repl, limit)
				if f.Name != nil {
					v = f.Name(v, limit)
				}
				return v
			})
			if repl == value {
				return value, Counts{}
			}
			return repl, count
		}
	}
	if hinted && kind == hintPhone {
		return s.phoneHinted(value, f, false, true)
	}
	if hinted {
		return s.hintedCounts(value, f, kind)
	}
	if dateTime(value) {
		// A date or a time holds nothing that a detector replaces
		// (AC-02), and the phone matcher is slow on its 7 digits or more.
		return value, Counts{}
	}
	spans, kept := s.dropNever(value, withAgain(s.detect(value, f.Path), again), f.Latin1)
	if len(spans) == 0 {
		return value, Counts{Never: kept}
	}
	v, rc := s.replace(value, spans, f, false)
	rc.Never = kept
	return v, rc
}

// withAgain returns spans, sorted by start, with each span of again
// that overlaps none of them. It never writes into spans, which an
// Ahead may hold.
func withAgain(spans, again []span) []span {
	out := slices.Clip(spans)
	for _, a := range again {
		if !slices.ContainsFunc(spans, func(sp span) bool { return sp.start < a.end && a.start < sp.end }) {
			out = append(out, a)
		}
	}
	if len(out) > len(spans) {
		slices.SortFunc(out, func(a, b span) int { return a.start - b.start })
	}
	return out
}

// dateTime reports whether v is a MySQL date, datetime, or time as a
// dump writes it: 2026-11-30, 2026-11-30 09:00:00, or 09:00:00, the two
// with a time maybe with a fraction of up to 6 digits.
func dateTime(v string) bool {
	shape := func(v, form string) bool {
		if len(v) != len(form) {
			return false
		}
		for i := 0; i < len(form); i++ {
			if form[i] == 'd' && !isDigit(v[i]) || form[i] != 'd' && v[i] != form[i] {
				return false
			}
		}
		return true
	}
	if i := strings.IndexByte(v, '.'); i >= 0 {
		frac := v[i+1:]
		if len(frac) == 0 || len(frac) > 6 || digitCount(frac) != len(frac) {
			return false
		}
		v = v[:i]
		return shape(v, "dddd-dd-dd dd:dd:dd") || shape(v, "dd:dd:dd")
	}
	return shape(v, "dddd-dd-dd") || shape(v, "dddd-dd-dd dd:dd:dd") || shape(v, "dd:dd:dd")
}

// detect returns the spans of value at path that the detectors find, in
// their order, each on the parts that no earlier one found. The phone
// detector keeps its windows' matches in phones, when not nil, which
// changes the time only. It reads path only through versionName, so the
// spans of a value at a path that names no version are those at any
// other such path (Ahead).
func detect(value string, path []string, phones *phoneCache) []span {
	version := versionName(path)
	// The secrets of a text, each read in the whole value, and cut out.
	spans := slices.Concat(tokens().spans(value), authSpans(value), linkSpans(value))
	// Those with %40 first: in https://jo%40mail.com@host.com, the address
	// is jo@mail.com.
	spans = claim(spans, value, encodedEmailSpans)
	spans = claim(spans, value, emailSpans)
	spans = claim(spans, value, func(v string, base int) []span {
		return ipSpans(v, base, value, version)
	})
	return claim(spans, value, func(v string, base int) []span {
		return phoneSpans(v, base, value, phones)
	})
}

// hintedCounts returns the replacement of a value at f whose names hold
// a hint of kind, as hinted does, counted under the kinds of the spans
// that the detectors find in the value, or as a name hint when they
// find none.
func (s *Sweeper) hintedCounts(value string, f Field, kind hintKind) (string, Counts) {
	v, c := s.hinted(value, kind, f)
	if c == (Counts{}) || c.Never > 0 {
		return v, c
	}
	var found Counts
	for _, sp := range s.detect(value, f.Path) {
		switch sp.kind {
		case kindToken:
			found.Token = 1
		case kindEmail:
			found.Email = 1
		case kindIP:
			found.IP = 1
		case kindPhone:
			found.Phone = 1
		}
	}
	if found != (Counts{}) {
		return v, found
	}
	return v, c
}

// phoneHinted returns the replacement of a value at path under a phone
// hint. A phone number of D-06 keeps the value's other bytes, so the
// detectors replace what they find in it first (an email, a token, an
// IP address, a phone number), and each other part of it that holds a
// digit gets a number of D-06, so that a phone written as digits only is
// replaced too. It counts under the detectors that found something, and
// as a name hint only when none did (D-23). With anyScript, the phone
// rule's, a decimal digit of any script is a digit (pseudo.PhoneAnyScript;
// M-005 D-40); the sweep keeps its ASCII digits (the M-009 base values).
// With never, the sweep's, a value equal to an entry of the never list
// as a whole stays, and so does each span whose text equals one, which
// no gap takes either (M-006 D-08); each counts under Never.
func (s *Sweeper) phoneHinted(value string, f Field, anyScript, never bool) (string, Counts) {
	unique := f.Unique
	all := s.detect(value, f.Path)
	if never && s.isNever(value, f.Latin1) {
		if len(all) > 0 || digitCount(value) > 0 {
			return value, Counts{Never: 1} // the hint would replace it
		}
		return value, Counts{}
	}
	spans, kept := all, 0
	if never {
		spans, kept = s.dropNever(value, all, f.Latin1)
	}
	if len(all) == 0 {
		v := s.phone(value, phoneCountry(value), unique, anyScript)
		if v == value {
			return value, Counts{}
		}
		return v, Counts{NameHint: 1}
	}
	// A number of D-06 has the length of its original, so the spans
	// keep their offsets. A phone span carries the calling code that the
	// matcher read, which replace reuses; a gap holds no span, so it is
	// parsed for its own.
	var b strings.Builder
	b.Grow(len(value))
	at := 0
	gap := func(end int) {
		if g := value[at:end]; digitCount(g) > 0 || anyScript && strings.IndexFunc(g, unicode.IsDigit) >= 0 {
			b.WriteString(s.phone(g, phoneCountry(g), unique, anyScript))
		} else {
			b.WriteString(g)
		}
	}
	for _, sp := range all {
		gap(sp.start)
		b.WriteString(value[sp.start:sp.end])
		at = sp.end
	}
	gap(len(value))
	v, c := s.replace(b.String(), spans, f, anyScript)
	if kept > 0 {
		if c == (Counts{}) && v != value {
			c.NameHint = 1 // only a gap changed
		}
		c.Never = kept
	}
	return v, c
}

// Phone returns the phone rule's replacement of a value at f (M-005):
// what Sweep gives the value under a phone hint, with no known user
// matched, no never list read (M-006 D-08), and nothing counted. A number that the phone detector finds
// gets the number of D-06 that it gets in any other value, with the
// calling code that the detector read, and each other part with a digit,
// a number written as digits only included, gets one too. A decimal
// digit of any script is a digit here, drawn in its own script (M-005
// D-40). An empty value stays empty.
func (s *Sweeper) Phone(value string, f Field) string {
	if value == "" {
		return value
	}
	v, _ := s.phoneHinted(value, f, true, false)
	return v
}

// claim merges the spans of an earlier detector into a sorted list
// without overlaps, then adds what find finds in each part of value
// between them; find gets a part and its offset in value.
func claim(spans []span, value string, find func(part string, base int) []span) []span {
	spans = merge(spans)
	var out []span
	at := 0
	for _, sp := range spans {
		if sp.start > at {
			out = append(out, find(value[at:sp.start], at)...)
		}
		out = append(out, sp)
		at = sp.end
	}
	if at < len(value) {
		out = append(out, find(value[at:], at)...)
	}
	return out
}

// merge sorts spans by start and joins those that overlap: the joined
// span takes the kind of the one that starts first.
func merge(spans []span) []span {
	if len(spans) < 2 {
		return spans
	}
	slices.SortFunc(spans, func(a, b span) int { return a.start - b.start })
	out := spans[:1]
	for _, sp := range spans[1:] {
		last := &out[len(out)-1]
		if sp.start < last.end {
			last.end = max(last.end, sp.end)
			continue
		}
		out = append(out, sp)
	}
	return out
}

// replace writes value, a value at f, with each span replaced: a token cut
// out, an email by the email rule, an address by the IP rule, a phone
// number by one of D-06 with its calling code kept. Each replacement gets,
// in characters, what the limit leaves after the rest of the value, the
// tokens cut out first. In a UNIQUE column, each token gets the filler of
// its original in its place, so that two values that differ only in it stay
// two (D-29).
func (s *Sweeper) replace(value string, spans []span, f Field, anyScript bool) (string, Counts) {
	var c Counts
	limit, unique := f.Limit, f.Unique
	repl := make([]string, len(spans))
	total := utf8.RuneCountInString(value)
	for i, sp := range spans {
		if sp.kind == kindToken {
			orig := value[sp.start:sp.end]
			total -= utf8.RuneCountInString(orig)
			if unique && (limit == 0 || limit > total) {
				repl[i] = s.filler(orig, max(0, limit-total))
				total += len(repl[i])
			}
			c.Token = 1
		}
	}
	for i, sp := range spans {
		if sp.kind == kindToken {
			continue
		}
		orig := value[sp.start:sp.end]
		rest := total - utf8.RuneCountInString(orig)
		room := 0 // no limit
		if limit > 0 {
			room = limit - rest
		}
		fits := limit == 0 || room > 0
		switch sp.kind {
		case kindEmail:
			c.Email = 1
			if fits {
				repl[i] = s.email(orig, room, f.redraw)
			}
		case kindIP:
			c.IP = 1
			if fits {
				repl[i] = s.ip(orig, room, unique)
			}
		case kindPhone:
			// A number of D-06 has the length of orig.
			c.Phone = 1
			if limit == 0 || utf8.RuneCountInString(orig) <= room {
				repl[i] = s.phone(orig, sp.country, unique, anyScript)
			}
		}
		total = rest + utf8.RuneCountInString(repl[i])
	}
	var b strings.Builder
	b.Grow(len(value))
	at := 0
	for i, sp := range spans {
		b.WriteString(value[at:sp.start])
		b.WriteString(repl[i])
		at = sp.end
	}
	b.WriteString(value[at:])
	return b.String(), c
}

// email returns the email rule's replacement of orig, the one that the
// same address gets everywhere in the run, cut to limit characters (0
// for none); empty when no form of it fits. An address seen for the
// first time whose replacement does not fit limit gets its replacement
// with no limit first, so that the generator cuts that one to fit,
// keeping its tag, as for a shorter users column (M-002 D-31). An orig
// written with %40 gets the replacement of the same one with @, written
// with %40 too (Q-020.AC-06), or, with redraw, its redraw-th other one.
func (s *Sweeper) email(orig string, limit, redraw int) string {
	if addr, at, ok := decodeAddress(orig); ok {
		if redraw > 0 {
			addr += "\x00" + strconv.Itoa(redraw)
		}
		return writeAt(at, limit, func(limit int) string { return s.email(addr, limit, 0) })
	}
	u, err := s.gen.User(pseudo.Original{Email: orig}, pseudo.Lengths{Email: limit})
	if err != nil && limit > 0 {
		if _, err = s.gen.User(pseudo.Original{Email: orig}, pseudo.Lengths{}); err == nil {
			u, err = s.gen.User(pseudo.Original{Email: orig}, pseudo.Lengths{Email: limit})
		}
	}
	if err != nil {
		return ""
	}
	return u.Email
}

// ip returns the IP rule's replacement of orig (M-003 D-07) in limit
// characters (0 for none); empty when none fits. In a UNIQUE column
// (D-29), a replacement that another original holds, or that would
// equal an address that the column keeps (takeKept), is drawn again,
// IPv4 inside 240.0.0.0/4 (M-010 D-01).
func (s *Sweeper) ip(orig string, limit int, unique bool) string {
	if !unique {
		v, err := s.gen.IP(orig, limit)
		if err != nil {
			return ""
		}
		return v
	}
	return s.unique(uniqueIP, orig, func(n int) (string, bool) {
		v, err := s.gen.IPAgain(orig, limit, n)
		return v, err == nil
	})
}

// takeKept records each IP address of value at path that the sweep
// keeps as it is, one of keptPrefixes that ipSpans would find but for
// its range, as taken in a UNIQUE column (D-29; M-010 D-08), so that no
// original gets it there: a rerun on an output keeps its addresses and
// draws the new ones around them. It returns the spans of those that
// an earlier replacement of another original already holds, which the
// column draws again so that it stays unique (M-010 D-21).
func (s *Sweeper) takeKept(value string, path []string) []span {
	var again []span
	for _, sp := range addrSpans(value, 0, value, versionName(path), kept) {
		if !s.keep(netip.MustParseAddr(value[sp.start:sp.end])) { // kept parsed it
			again = append(again, sp)
		}
	}
	return again
}

// keep records a, an address of keptPrefixes in a UNIQUE column, as
// taken there, and reports whether it stays: false when an earlier
// replacement of another original holds it (M-010 D-21).
func (s *Sweeper) keep(a netip.Addr) bool {
	if s.issued == nil {
		s.issued = map[string][sha256.Size]byte{}
	}
	key := uniqueIP + "\x00" + a.String() // as the generator writes it, lower case
	self := sha256.Sum256([]byte(key))
	o, taken := s.issued[key]
	if !taken {
		s.issued[key] = self
	}
	return !taken || o == self
}

// phone returns the number of D-06 that replaces orig, read with the
// original holds is drawn again. With anyScript, a decimal digit of any
// script is a digit (the phone rule, M-005 D-40).
// original holds is drawn again.
func (s *Sweeper) phone(orig string, country int, unique, anyScript bool) string {
	draw := s.gen.PhoneAgain
	if anyScript {
		draw = s.gen.PhoneAnyScript
	}
	if !unique {
		return draw(orig, country, 0)
	}
	return s.unique("phone", orig, func(n int) (string, bool) {
		return draw(orig, country, n), true
	})
}

const (
	// uniqueIP is the kind of the IP addresses of a UNIQUE column in
	// issued.
	uniqueIP = "ip"
	// kindFiller is the kind of the fillers of a UNIQUE column in
	// issued, those of filler and KeyFiller; kindKeyFiller makes the
	// holder of each KeyFiller one of its own.
	kindFiller    = "filler"
	kindKeyFiller = "key filler"
	// kindEncoded is the kind of the new values of a UNIQUE column in
	// issued whose originals hold an address written with %40.
	kindEncoded = "encoded"
	// maxUniqueDraws bounds the draws of one value of a UNIQUE column;
	// the last one is kept.
	maxUniqueDraws = 64
)

// unique returns the first of draw(0), draw(1), and so on, that no
// other original holds as a replacement of kind in a UNIQUE column, and
// records orig as its holder (D-29); a draw that is not ok is skipped.
// After maxUniqueDraws draws it keeps the last ok one, which may clash.
func (s *Sweeper) unique(kind, orig string, draw func(n int) (string, bool)) string {
	v, _ := s.claim(kind, sha256.Sum256([]byte(kind+"\x00"+orig)), draw)
	return v
}

// claim returns the first of draw(0), draw(1), and so on, that no other
// holder than owner holds as a replacement of kind, records owner as
// its holder, and returns true; a draw that is not ok is skipped. After
// maxUniqueDraws draws it returns the last ok one, unrecorded, and false.
func (s *Sweeper) claim(kind string, owner [sha256.Size]byte, draw func(n int) (string, bool)) (string, bool) {
	if s.issued == nil {
		s.issued = map[string][sha256.Size]byte{}
	}
	last := ""
	for n := range maxUniqueDraws {
		v, ok := draw(n)
		if !ok {
			continue
		}
		last = v
		key := kind + "\x00" + v
		if o, taken := s.issued[key]; !taken || o == owner {
			s.issued[key] = owner
			return v, true
		}
	}
	return last, false
}

// hinted returns the replacement of a value whose name holds a hint of
// kind (D-04), whatever the value: a secret or an address part
// emptied, an email by the email rule, an IP address by the IP rule
// (one of keptPrefixes kept), a name of the style, written by f.Name. A
// replacement that cannot fit f's limit is empty. A value under a phone
// hint goes to phoneHinted. A value that it would replace and that
// equals an entry of the never list stays, counted under Never (M-006
// D-08).
func (s *Sweeper) hinted(value string, kind hintKind, f Field) (string, Counts) {
	var v string
	var err error
	limit := f.Limit
	if kind == hintIP {
		if a, err := netip.ParseAddr(value); err == nil && inKept(a.Unmap()) && (!f.Unique || s.keep(a)) {
			// An address of keptPrefixes stays, as the detectors keep it
			// (M-010 AC-05); a UNIQUE column counts it as taken, and
			// draws it again when another original holds it (D-21).
			return value, Counts{}
		}
	}
	if s.isNever(value, f.Latin1) {
		return value, Counts{Never: 1}
	}
	switch kind {
	case hintEmail:
		v = s.email(value, limit, f.redraw)
	case hintIP:
		v = s.ip(value, limit, f.Unique)
	case hintFullName:
		v, err = s.gen.Name(value, nil, limit)
	case hintFirstName:
		v, err = s.gen.FirstName(value, nil, limit)
	case hintLastName:
		v, err = s.gen.LastName(value, nil, limit)
	}
	if err != nil {
		v = ""
	}
	if f.Name != nil {
		switch kind {
		case hintFullName, hintFirstName, hintLastName:
			v = f.Name(v, limit)
		}
	}
	if v == value {
		return value, Counts{}
	}
	return v, Counts{NameHint: 1}
}

// fitKnown returns repl, the replacement of a known user's value, in
// limit characters (0 for none), cut as the users rules cut that kind
// of value (M-002 D-31), so that it keeps its form and its tag: an
// email by the email rule's cut of value, the address it replaces; a URL
// with its slug cut before its tag; a login with its name cut before its
// tag; a display name cut at the limit, never inside a character. Every
// replacement but a display name is ASCII, so a byte is a character. It
// is empty when no form fits.
func (s *Sweeper) fitKnown(value, repl string, limit int) string {
	if limit == 0 || utf8.RuneCountInString(repl) <= limit {
		return repl
	}
	const site = "https://example.com"
	switch {
	case strings.HasSuffix(repl, "@example.com"):
		return s.email(value, limit, 0)
	case strings.HasPrefix(repl, site+"/"):
		if v, ok := cutTagged(repl[len(site)+1:], limit-len(site)-1); ok {
			return site + "/" + v
		}
		if limit >= len(site) {
			return repl[:limit] // as the url rule cuts a URL (M-002)
		}
		return ""
	case !strings.Contains(repl, " "):
		v, _ := cutTagged(repl, limit)
		return v
	}
	n := 0
	for i := range repl {
		if n == limit {
			return strings.TrimRight(repl[:i], " ")
		}
		n++
	}
	return repl
}

// cutTagged returns v, a login or a slug with a tag after its last . or
// -, with its name part cut so that the whole fits limit and the tag
// stays, and false when no such form fits.
func cutTagged(v string, limit int) (string, bool) {
	i := strings.LastIndexAny(v, ".-")
	if i <= 0 || limit-(len(v)-i) < 1 {
		return "", false
	}
	name, tag := v[:i], v[i:]
	return strings.TrimRight(name[:min(len(name), limit-len(tag))], ".-") + tag, true
}

// knownValue returns the replacement of a value of a known user equal to
// value without case, and false when there is none.
func (s *Sweeper) knownValue(value string) (string, bool) {
	// A character takes 4 bytes at most, and lower case keeps the
	// characters' count, so a longer value equals no known one.
	if len(s.known) == 0 || len(value) > utf8.UTFMax*s.knownRunes {
		return "", false
	}
	repl, ok := s.known[foldDigest(value)]
	return repl, ok
}

// foldDigest returns the SHA-256 digest of v in lower case: each
// character as unicode.ToLower gives it, and each byte that is no UTF-8
// character (a latin1 dump's) as it is, so that the case of ASCII
// letters never matters and no byte is lost.
func foldDigest(v string) [sha256.Size]byte {
	h := sha256.New()
	var buf [64]byte
	b := buf[:0]
	for i := 0; i < len(v); {
		r, n := utf8.DecodeRuneInString(v[i:])
		if r == utf8.RuneError && n == 1 {
			b = append(b, v[i])
		} else {
			b = utf8.AppendRune(b, unicode.ToLower(r))
		}
		i += n
		if len(b) > len(buf)-utf8.UTFMax {
			h.Write(b)
			b = b[:0]
		}
	}
	h.Write(b)
	return [sha256.Size]byte(h.Sum(nil))
}
