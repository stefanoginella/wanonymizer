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

	"github.com/stefanoginella/wanonymizer/internal/cp1252"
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
	// length of their values. slugs is the same for the slugs of the
	// users, but for one that is also the login of its user (KnowSlug).
	// knownRunes is the most characters of a value of the two.
	known      map[[sha256.Size]byte]string
	slugs      map[[sha256.Size]byte]string
	knownRunes int
	// around is the last answer of aroundUser: the keys of one array or
	// object have the same names around them.
	around aroundNames
	// issued maps each replacement given in a UNIQUE column (D-29), by
	// kind, to the digest of its original, so that no two originals get
	// the same one there; it grows with the distinct values of those
	// columns. A name and a known user's value are kept per column (hold);
	// columns holds the state of each, by Field.Column.
	issued  map[string][sha256.Size]byte
	columns map[string]*uniqueColumn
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

// uniqueColumn is the state of a UNIQUE column (Field.Column).
type uniqueColumn struct {
	// kind is the kind in issued of its names and its known users' values.
	kind string
	// spent: a value found no free name in maxUniqueDraws draws, so each
	// other value gets one draw only. draws holds, by the digest of the
	// original, the number of the draw that it got, but for the first one,
	// so that it gets the same name again.
	spent bool
	draws map[[sha256.Size]byte]int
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

// KnowSlug adds the slug (user_nicename) of a known user, as Know adds
// the user's other values, which come first (Q-021.AC-03). A value given
// to Know wins over an equal slug, also when Know gets it later: the slug
// of one user can be the login of another. Under a name with the word
// nicename, the slug wins (D-16).
//
// WordPress makes the slug from the login, so the two are often equal.
// Such a slug takes no memory: the new slug comes from the new login
// (slugOf).
func (s *Sweeper) KnowSlug(orig, repl string) {
	if orig == "" {
		return
	}
	key := foldDigest(orig)
	if known, ok := s.known[key]; ok && slugOf(known) == repl {
		return
	}
	if s.slugs == nil {
		s.slugs = map[[sha256.Size]byte]string{}
	}
	s.slugs[key] = repl
	s.knownRunes = max(s.knownRunes, utf8.RuneCountInString(orig))
}

// slugOf returns the new slug of the user whose new login is repl, as
// internal/pseudo makes it (pseudo.User.Slug), and the replacement of any
// other value of a user as it is.
func slugOf(repl string) string {
	if strings.ContainsAny(repl, "@/ ") {
		return repl // an email, a URL, or a display name
	}
	return strings.ReplaceAll(repl, ".", "-")
}

// spanKind is the detector that found a span.
type spanKind uint8

const (
	kindToken spanKind = iota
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
	// does not fit) gets a distinct filler instead, and a replacement
	// phone number, IP address, or name of a name hint that another
	// original holds, or that would equal an IP address that the column
	// keeps as it is (M-010 D-08), is drawn again, as is a kept IP address
	// that an earlier replacement of another original holds (M-010 D-21).
	// A name with no free draw, and the new value of a known user that
	// another original holds, give way to a filler too (Q-021 D-17).
	Unique bool
	// Column names the column of Unique, so that the names and the known
	// users' values of two columns do not count as clashes. "" is a column
	// of its own.
	Column string
	// Name, when not nil, writes a name that the sweep gives, which
	// internal/pseudo gives in UTF-8 (a known user's value, a name
	// hint's replacement), as the value's charset holds it, in limit
	// characters (0 for none) (M-010 D-03). Nil keeps it in UTF-8.
	Name func(name string, limit int) string
	// Latin1: the server reads the value in latin1, which MySQL reads as
	// cp1252, so the never list compares its entries' cp1252 bytes too
	// (M-006 D-16).
	Latin1 bool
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
// under its column, key, or field. Else a value equal as a whole,
// without case, to a value of a known user gets that user's
// replacement, cut to the limit (D-03), unless f is kept (D-27); the own
// name of the value decides about a slug (lookUp). Else a
// name of the path that holds a name hint gives the whole value its
// kind's replacement (D-04). Else the detectors run in their order, each
// on the parts that no earlier one found: tokens (cut out, D-08),
// emails (D-10), public IP addresses (D-07), and phone numbers (D-05,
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
// a distinct filler (D-29).
func (s *Sweeper) Sweep(value string, f Field) (string, Counts) {
	var again []span
	if f.Unique {
		again = s.takeKept(value, f.Path)
	}
	v, c := s.sweep(value, f, again)
	if v == "" && value != "" && f.Unique {
		// Empty values would clash in a UNIQUE column (D-29).
		v = s.Filler(value, f.Limit)
	}
	return v, c
}

// Filler returns the filler that a non-empty value of a UNIQUE column
// gets where Sweep, or its caller, would empty it (D-29), in a column of
// limit characters (0 for none). It is drawn per original, so equal values
// get the same one, and recorded with the run's other fillers of UNIQUE
// columns, so that two originals share one only when maxUniqueDraws
// draws find no free one, as in a short column.
func (s *Sweeper) Filler(value string, limit int) string {
	return s.unique(kindFiller, value, func(n int) (string, bool) {
		return s.gen.Distinct(value, limit, n), true
	})
}

// KeyFiller returns the filler of a value of a PRIMARY KEY or UNIQUE
// column that --strict would empty (Q-003 D-03), in a column of limit
// characters (0 for none). It is drawn per value, from the run key and
// a counter of the run, never from the value, so two equal values get
// two fillers. It is recorded with the fillers of Filler, so it equals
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
	limit, u := f.Limit, f.Unique
	kind, hinted := hintOfPath(f.Path)
	if hinted && (kind == hintSecret || kind == hintAddress) {
		return s.hintedCounts(value, f, kind)
	}
	if !f.Kept {
		if repl, ok := s.knownValue(value, f.Latin1, f.Path); ok {
			return s.replaceKnown(value, repl, f)
		}
	}
	if hinted && kind == hintPhone {
		return s.phoneHinted(value, f.Path, limit, u, false, true, f.Latin1)
	}
	if hinted {
		return s.hintedCounts(value, f, kind)
	}
	if dateTime(value) {
		// A date or a time holds nothing that a detector replaces
		// (AC-02), and the phone matcher is slow on its 7 digits or more.
		return value, Counts{}
	}
	spans, kept := s.dropNever(value, withFree(s.detect(value, f.Path), again), f.Latin1)
	if len(spans) == 0 {
		return value, Counts{Never: kept}
	}
	v, rc := s.replace(value, spans, limit, u, false)
	rc.Never = kept
	return v, rc
}

// replaceKnown returns the new text of value at f, a value of a known
// user whose replacement is repl: cut to the limit, and written by
// f.Name.
func (s *Sweeper) replaceKnown(value, repl string, f Field) (string, Counts) {
	if s.isNever(value, f.Latin1) {
		return value, Counts{Never: 1}
	}
	v := s.written(value, foldDigest(value), s.fitKnown(value, repl, f.Limit), f)
	if v == value {
		return value, Counts{}
	}
	return v, Counts{KnownUser: 1}
}

// withFree returns spans with each span of more that overlaps none of
// them, sorted by start; the two are sorted, each with no overlap of its
// own. It never writes into spans, which an Ahead may hold.
func withFree(spans, more []span) []span {
	out := slices.Clip(spans)
	j := 0 // the first of spans that can overlap the next of more
	for _, m := range more {
		for j < len(spans) && spans[j].end <= m.start {
			j++
		}
		if j == len(spans) || m.end <= spans[j].start {
			out = append(out, m)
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
// changes the time only. It reads no digit of an address that a host
// name holds (phoneFree), also when the IP detector keeps the address.
//
// detect reads path only through versionName, so the spans of a value at
// a path that names no version are those at any other such path (Ahead).
func detect(value string, path []string, phones *phoneCache) []span {
	version := versionName(path)
	spans := tokens().spans(value)
	spans = claim(spans, value, emailSpans)
	spans = claim(spans, value, func(v string, base int) []span {
		return ipSpans(v, base, value, version)
	})
	return claim(spans, value, func(v string, base int) []span {
		return phonesAround(phoneFree(v, base, value), v, base, value, phones)
	})
}

// phoneFree returns the addresses of part, a part of value at offset
// base, that a host name holds and in which the phone detector reads no
// digit. An address with one more number and a hyphen right before it is
// not one of them: 06-10-20-30-40.example.fr can start with a phone
// number. The 2 of ec2-10-62-92-49.example.net is no number.
func phoneFree(part string, base int, value string) []span {
	return slices.DeleteFunc(hostSpans(part, base, value, valid), func(sp span) bool {
		if sp.start == base || value[sp.start-1] != '-' {
			return false
		}
		i := sp.start - 1
		for i > base && isDigit(value[i-1]) {
			i--
		}
		return i < sp.start-1 && !alnumAt(value, i-1)
	})
}

// phonesAround returns the phone numbers of part, a part of value at
// offset base, in the text around hosts, the addresses in it that
// phoneFree gives.
func phonesAround(hosts []span, part string, base int, value string, phones *phoneCache) []span {
	var out []span
	at := 0
	for _, h := range hosts {
		out = append(out, phoneSpans(part[at:h.start-base], base+at, value, phones)...)
		at = h.end - base
	}
	return append(out, phoneSpans(part[at:], base+at, value, phones)...)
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
// no gap takes either (M-006 D-08); each counts under Never. latin1 is
// Field.Latin1.
func (s *Sweeper) phoneHinted(value string, path []string, limit int, unique, anyScript, never, latin1 bool) (string, Counts) {
	all := s.detect(value, path)
	if never && s.isNever(value, latin1) {
		if len(all) > 0 || digitCount(value) > 0 {
			return value, Counts{Never: 1} // the hint would replace it
		}
		return value, Counts{}
	}
	spans, kept := all, 0
	if never {
		spans, kept = s.dropNever(value, all, latin1)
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
	v, c := s.replace(b.String(), spans, limit, unique, anyScript)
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
	v, _ := s.phoneHinted(value, f.Path, f.Limit, f.Unique, true, false, false)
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

// replace writes value with each span replaced: a token cut out, an
// email by the email rule, an address by the IP rule, a phone number by
// one of D-06 with its calling code kept. Each replacement gets, in
// characters, what limit leaves after the rest of the value, the tokens
// cut out first. In a UNIQUE column, a value with a host name whose new
// address does not fit comes out empty as a whole, so that it gets a
// filler (Sweep): without its address, it could equal another one.
func (s *Sweeper) replace(value string, spans []span, limit int, unique, anyScript bool) (string, Counts) {
	var c Counts
	repl := make([]string, len(spans))
	total := utf8.RuneCountInString(value)
	for _, sp := range spans {
		if sp.kind == kindToken {
			total -= utf8.RuneCountInString(value[sp.start:sp.end])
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
				repl[i] = s.email(orig, room)
			}
		case kindIP:
			c.IP = 1
			if fits {
				repl[i] = s.ipSpan(orig, room, unique)
			}
			if unique && repl[i] == "" && inHostName(orig) {
				return "", c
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
// keeping its tag, as for a shorter users column (M-002 D-31).
func (s *Sweeper) email(orig string, limit int) string {
	return s.user(pseudo.Original{Email: orig}, pseudo.Lengths{Email: limit}).Email
}

// login returns the login rule's replacement of orig, the one that the
// same login gets everywhere in the run and no other login gets, cut to
// limit characters (0 for none) as email cuts an address; empty when no
// form of it fits.
func (s *Sweeper) login(orig string, limit int) string {
	return s.user(pseudo.Original{Login: orig}, pseudo.Lengths{Login: limit}).Login
}

// user returns the generator's replacement of orig in lengths, drawn
// with no length first when the first draw does not fit (email), and an
// empty one when no form of it fits.
func (s *Sweeper) user(orig pseudo.Original, lengths pseudo.Lengths) pseudo.User {
	u, err := s.gen.User(orig, lengths)
	if err != nil && lengths != (pseudo.Lengths{}) {
		if _, err = s.gen.User(orig, pseudo.Lengths{}); err == nil {
			u, err = s.gen.User(orig, lengths)
		}
	}
	if err != nil {
		return pseudo.User{}
	}
	return u
}

// userName returns the replacement of a value at f under a hint of a
// user name, by the value's form (Q-021 D-02): a new full name for two
// words or more with a space between them, else a new email address for
// a word that the email detector reads whole as one address, one at a
// reserved domain included, else a new login. Spaces at the ends of one
// word are no part of it and stay, so that the word gets the replacement
// that it gets without them. A space is any that Unicode names, such as
// a tab. A value of spaces alone stays.
func (s *Sweeper) userName(value string, f Field) string {
	parts := strings.Fields(value)
	switch len(parts) {
	case 0:
		return value
	case 1:
	default:
		return s.name(value, f, s.gen.Name)
	}
	word := parts[0]
	before, after, _ := strings.Cut(value, word)
	limit := f.Limit
	if limit > 0 {
		if limit -= utf8.RuneCountInString(before + after); limit < 1 {
			return ""
		}
	}
	var v string
	if a := Addresses(word); len(a) == 1 && a[0] == [2]int{0, len(word)} {
		v = s.email(word, limit)
	} else {
		v = s.login(word, limit)
	}
	if v == "" {
		return ""
	}
	return s.own(value, foldDigest(value), before+v+after, f)
}

// name returns the full, first, or last name that replaces a value at f,
// by draw, the generator's rule of that kind, and written by f.Name;
// empty when none fits. In a UNIQUE column (D-29), a name that another
// original holds is drawn again, up to maxUniqueDraws times, and then the
// value gets a filler: a list has about 950 first names, and a column can
// hold more values. Once that happens, every other value of the column has
// one draw only, so that a long column costs little more than a short one.
// The generator numbers no draws of a name, so another draw is the name of
// value, 0x00, and the number.
func (s *Sweeper) name(value string, f Field, draw func(orig string, p *pseudo.Person, limit int) (string, error)) string {
	owner := sha256.Sum256([]byte(value))
	if !f.Unique {
		v, err := draw(value, nil, f.Limit)
		if err != nil {
			return ""
		}
		return s.written(value, owner, v, f)
	}
	col, old := s.column(f), strings.TrimSpace(foldText(value))
	first, end := col.draws[owner], maxUniqueDraws
	if col.spent {
		end = first + 1
	}
	for n := first; n < end; n++ {
		orig := value
		if n > 0 {
			orig += "\x00" + strconv.Itoa(n)
		}
		v, err := draw(orig, nil, f.Limit)
		if err != nil {
			return "" // no name fits the limit
		}
		// The generator compares its draw with the text that it gets, so
		// another draw is compared with the old name here.
		if n > 0 && foldText(v) == old || !s.hold(owner, v, f) {
			continue
		}
		if n > 0 {
			col.draws[owner] = n
		}
		return s.written(value, owner, v, f)
	}
	col.spent = true
	return s.Filler(value, f.Limit)
}

// written returns the new text of the whole value at f that v gives, a
// name or a known user's value in UTF-8: v as f.Name writes it, or, in a
// UNIQUE column where another owner holds it, a filler (own).
func (s *Sweeper) written(value string, owner [sha256.Size]byte, v string, f Field) string {
	if o := s.own(value, owner, v, f); o != v || v == "" || f.Name == nil {
		return o
	}
	w := f.Name(v, f.Limit)
	n := utf8.RuneCountInString(w)
	if f.Unique && n > 0 && n < utf8.RuneCountInString(v) && !s.hold(owner, string([]rune(v)[:n]), f) {
		return s.Filler(value, n) // f.Name cut it to a text that is taken
	}
	return w
}

// own returns v, the new text of the whole value at f, or, in a UNIQUE
// column where another owner holds v, a distinct filler (Q-021 D-17). The
// owner of a value that is compared without case, one of a user, is its
// foldDigest: a key of several columns can hold a login in two cases.
func (s *Sweeper) own(value string, owner [sha256.Size]byte, v string, f Field) string {
	if !f.Unique || v == "" || s.hold(owner, v, f) {
		return v
	}
	return s.Filler(value, f.Limit)
}

// hold records owner, the digest of an original, as the holder of v, its
// whole new text in the UNIQUE column of f, and reports whether it is:
// false when another owner holds v there. Two texts that differ only in
// case or accents are one, as the collations of WordPress read them
// (foldText).
func (s *Sweeper) hold(owner [sha256.Size]byte, v string, f Field) bool {
	return s.take(s.column(f).kind+"\x00"+foldText(v), owner)
}

// column returns the state of the UNIQUE column of f.
func (s *Sweeper) column(f Field) *uniqueColumn {
	col, ok := s.columns[f.Column]
	if !ok {
		if s.columns == nil {
			s.columns = map[string]*uniqueColumn{}
		}
		col = &uniqueColumn{kind: kindColumn + strconv.Itoa(len(s.columns)), draws: map[[sha256.Size]byte]int{}}
		s.columns[f.Column] = col
	}
	return col
}

// foldText returns v in lower case with no accents and no spaces at its
// end. Text that is not UTF-8 is read as latin1.
func foldText(v string) string {
	if !utf8.ValidString(v) {
		r := make([]rune, len(v))
		for i := range len(v) {
			r[i] = cp1252.Rune(v[i])
		}
		v = string(r)
	}
	return strings.TrimRight(pseudo.LowerASCII(pseudo.ASCIIForm(v)), " ")
}

// ip returns the IP rule's replacement of orig (M-003 D-07) in limit
// characters (0 for none); empty when none fits. In a UNIQUE column
// (D-29), a replacement that another original holds, or that would
// equal an address that the column keeps (takeKept), is drawn again,
// IPv4 inside 240.0.0.0/4 (M-010 D-01).
func (s *Sweeper) ip(orig string, limit int, unique bool) string {
	return s.ipOwned(orig, orig, limit, unique)
}

// ipOwned returns ip's replacement of orig, which owner holds in a
// UNIQUE column.
func (s *Sweeper) ipOwned(owner, orig string, limit int, unique bool) string {
	if !unique {
		v, err := s.gen.IP(orig, limit)
		if err != nil {
			return ""
		}
		return v
	}
	return s.unique(uniqueIP, owner, func(n int) (string, bool) {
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
		if !s.keep(netip.MustParseAddr(plainAddr(value[sp.start:sp.end]))) { // kept parsed it
			again = append(again, sp)
		}
	}
	return again
}

// keep records a, an address of keptPrefixes in a UNIQUE column, as
// taken there, and reports whether it stays: false when an earlier
// replacement of another original holds it (M-010 D-21).
func (s *Sweeper) keep(a netip.Addr) bool {
	key := uniqueIP + "\x00" + a.String() // as the generator writes it, lower case
	return s.take(key, sha256.Sum256([]byte(key)))
}

// phone returns the number of D-06 that replaces orig, read with the
// calling code country. In a UNIQUE column (D-29), a number that another
// original holds is drawn again. With anyScript, a decimal digit of any
// script is a digit (the phone rule, M-005 D-40).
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
	// issued, those of Filler and KeyFiller; kindKeyFiller makes the
	// holder of each KeyFiller one of its own.
	kindFiller    = "filler"
	kindKeyFiller = "key filler"
	// kindColumn, and the number of a column, is the kind in issued of
	// the names and the known users' values of that column (hold).
	kindColumn = "column"
	// maxUniqueDraws bounds the draws of one value of a UNIQUE column;
	// the last one is kept, but for a name (name).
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
	last := ""
	for n := range maxUniqueDraws {
		v, ok := draw(n)
		if !ok {
			continue
		}
		last = v
		if s.take(kind+"\x00"+v, owner) {
			return v, true
		}
	}
	return last, false
}

// take records owner as the holder of key, a kind and a replacement, in
// issued, and reports whether it is: false when another holder has it.
func (s *Sweeper) take(key string, owner [sha256.Size]byte) bool {
	if s.issued == nil {
		s.issued = map[string][sha256.Size]byte{}
	}
	o, taken := s.issued[key]
	if !taken {
		s.issued[key] = owner
	}
	return !taken || o == owner
}

// hinted returns the replacement of a value whose name holds a hint of
// kind (D-04), whatever the value: a secret or an address part
// emptied, an email by the email rule, an IP address by the IP rule
// (one of keptPrefixes kept), a name of the style, written by f.Name, a
// user name by its form (userName). A replacement that cannot fit f's
// limit is empty. A value under a phone hint goes to phoneHinted. A
// value that it would replace and that equals an entry of the never list
// stays, counted under Never (M-006 D-08).
func (s *Sweeper) hinted(value string, kind hintKind, f Field) (string, Counts) {
	var v string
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
		v = s.email(value, limit)
	case hintIP:
		v = s.ip(value, limit, f.Unique)
	case hintFullName:
		v = s.name(value, f, s.gen.Name)
	case hintFirstName:
		v = s.name(value, f, s.gen.FirstName)
	case hintLastName:
		v = s.name(value, f, s.gen.LastName)
	case hintUserName:
		v = s.userName(value, f)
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
// with its slug cut before its tag; a login or a slug with its name cut
// before its tag; a display name cut at the limit, never inside a
// character. Every replacement but a display name is ASCII, so a byte is
// a character. It is empty when no form fits.
func (s *Sweeper) fitKnown(value, repl string, limit int) string {
	if limit == 0 || utf8.RuneCountInString(repl) <= limit {
		return repl
	}
	const site = "https://example.com"
	switch {
	case strings.HasSuffix(repl, "@example.com"):
		return s.email(value, limit)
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
// value without case, and false when there is none. path holds the names
// around value, which tell what a slug is there (lookUp).
//
// A JSON value holds its strings in UTF-8, also in a latin1 dump, whose
// users table gives a name in cp1252 bytes: with latin1, value is
// compared in both.
func (s *Sweeper) knownValue(value string, latin1 bool, path []string) (string, bool) {
	// A character takes 4 bytes at most, and lower case keeps the
	// characters' count, so a longer value equals no known one.
	if len(value) > utf8.UTFMax*s.knownRunes {
		return "", false
	}
	repl, ok := s.lookUp(value, path)
	if !ok && latin1 {
		if cp, held := cp1252.Encode(value); held && cp != value {
			repl, ok = s.lookUp(cp, path)
		}
	}
	return repl, ok
}

// lookUp returns the replacement of the value of a known user that value
// equals at path, whose own name (ownName) decides about a slug. Where a
// user's slug equals another value of a user, that value wins, but the
// slug wins under a name with the word nicename (Q-021 D-16). Under
// post_name, which holds the address of a page, no slug is looked for
// (D-12).
func (s *Sweeper) lookUp(value string, path []string) (string, bool) {
	key := foldDigest(value)
	repl, known := s.known[key]
	slug, isSlug := s.slugs[key]
	if !known && !isSlug {
		return "", false
	}
	name := ownName(path)
	switch {
	case slices.Contains(words(name), "nicename"):
		if isSlug {
			return slug, true
		}
		return slugOf(repl), true
	case known:
		return repl, true
	}
	return slug, !strings.EqualFold(name, "post_name")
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
