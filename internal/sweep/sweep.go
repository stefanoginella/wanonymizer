// Package sweep finds the personal data and secrets that a value holds
// without a rule (M-004): emails, IP addresses, phone numbers, keys and
// tokens, and the fields whose name says what they hold. It replaces
// what it finds and keeps every other byte. Every replacement comes from
// internal/pseudo, the only holder of the run key, so the sweep holds
// no key.
package sweep

import (
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/stefanoginella/wanonymizer/internal/pseudo"
)

// Counts holds, per detector, how many values it changed.
type Counts struct {
	Email, Phone, IP, Token, KnownUser, NameHint int
}

// Sweeper sweeps the values of one run. It is not safe for concurrent
// use, as its generator is not.
type Sweeper struct {
	gen *pseudo.Generator
}

// New returns a sweeper whose replacements come from gen.
func New(gen *pseudo.Generator) *Sweeper {
	return &Sweeper{gen: gen}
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

// Value sweeps one string value. name is the value's column, key, or
// field name, empty for none (as for a value that a rule keeps, D-15);
// limit is its column's declared length in characters, 0 for none.
//
// A name that holds a name hint gives the whole value its kind's
// replacement (D-04). Else the detectors run in their order, each on
// the parts that no earlier one found: tokens (cut out, D-08), emails
// (D-10), public IP addresses (D-07), and phone numbers (D-05, D-06).
// It returns the new value, every byte that no detector changed as it
// is, and how many values each detector changed: 0 or 1 each. A
// replacement that does not fit in what limit leaves of the value is
// emptied.
func (s *Sweeper) Value(value, name string, limit int) (string, Counts) {
	if value == "" {
		return value, Counts{}
	}
	if kind, ok := hintOf(name); ok {
		return s.hinted(value, kind, limit)
	}
	spans := tokens().spans(value)
	spans = claim(spans, value, emailSpans)
	spans = claim(spans, value, func(v string, base int) []span {
		return ipSpans(v, base, value, name)
	})
	spans = claim(spans, value, func(v string, base int) []span {
		return phoneSpans(v, base, value)
	})
	if len(spans) == 0 {
		return value, Counts{}
	}
	return s.replace(value, spans, limit)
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
// cut out first.
func (s *Sweeper) replace(value string, spans []span, limit int) (string, Counts) {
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
				repl[i] = s.ip(orig, room)
			}
		case kindPhone:
			// A number of D-06 has the length of orig.
			c.Phone = 1
			if limit == 0 || utf8.RuneCountInString(orig) <= room {
				repl[i] = s.gen.Phone(orig, sp.country)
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
// for none); empty when no form of it fits.
func (s *Sweeper) email(orig string, limit int) string {
	u, err := s.gen.User(pseudo.Original{Email: orig}, pseudo.Lengths{Email: limit})
	if err != nil {
		return ""
	}
	return u.Email
}

// ip returns the IP rule's replacement of orig (M-003 D-07) in limit
// characters (0 for none); empty when none fits.
func (s *Sweeper) ip(orig string, limit int) string {
	v, err := s.gen.IP(orig, limit)
	if err != nil {
		return ""
	}
	return v
}

// hinted returns the replacement of a value whose name holds a hint of
// kind (D-04), whatever the value: a secret or an address part
// emptied, an email by the email rule, a phone number of D-06 with the
// calling code of a value that parses as a number of D-05 kept (a value
// with no digit stays: it holds no number), an IP address of the
// documentation ranges, a name of the style. A replacement that cannot
// fit limit is empty.
func (s *Sweeper) hinted(value string, kind hintKind, limit int) (string, Counts) {
	var v string
	var err error
	switch kind {
	case hintSecret, hintAddress:
	case hintEmail:
		v = s.email(value, limit)
	case hintPhone:
		v = s.gen.Phone(value, phoneCountry(value))
	case hintIP:
		v = s.ip(value, limit)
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
	if v == value {
		return value, Counts{}
	}
	return v, Counts{NameHint: 1}
}
