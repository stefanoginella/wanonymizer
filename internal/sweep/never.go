package sweep

import (
	"github.com/stefanoginella/wanonymizer/internal/cp1252"
	"github.com/stefanoginella/wanonymizer/internal/pseudo"
)

// The never list of the run's config (M-006 D-08) stops the sweep, and
// only the sweep: a value that the sweep would replace and that equals
// an entry, in ASCII without case, stays as it is. The entries are held
// in ASCII lower case, and are read by the one goroutine that sweeps,
// after the detectors: an Ahead holds the spans that the detectors find,
// never filtered, so the output is the same with workers or without.
// The list is never written to an error, a log, or the report: the
// sweep counts what it kept (Counts.Never).

// Never sets the entries of the never list (M-006 D-08): a detection
// (an email, a phone number, an IP address, a token) whose matched text
// equals an entry, and a known user's value or a hinted value equal to
// one as a whole, compared in ASCII without case, stays as it is, and
// counts under Never, once per detection. Phone, the phone rule's, does
// not read the list: rules still replace such a value. An empty entry is
// none. It is called once, before the sweep.
//
// An entry is compared in the bytes of the value's charset (M-006
// D-16): its UTF-8 bytes, and in a latin1 value (Field.Latin1) also its
// cp1252 bytes, when latin1 holds it; a latin1 value can hold UTF-8 too,
// in the strings that a JSON value writes with \u escapes.
func (s *Sweeper) Never(entries []string) {
	for _, e := range entries {
		if e == "" {
			continue
		}
		if s.never == nil {
			s.never, s.neverCP = map[string]struct{}{}, map[string]struct{}{}
		}
		low := pseudo.LowerASCII(e)
		s.never[low] = struct{}{}
		if cp, ok := cp1252.Encode(low); ok && cp != low {
			s.neverCP[cp] = struct{}{}
		}
		s.neverLen = max(s.neverLen, len(e))
	}
}

// isNever reports whether v equals an entry of the never list in ASCII
// without case, in UTF-8, or with latin1 also in cp1252 (Never). Without
// a list it does no work. An address written with %40 also equals the entry
// that writes it with @ (Q-020.AC-06).
func (s *Sweeper) isNever(v string, latin1 bool) bool {
	if len(s.never) == 0 {
		return false
	}
	if s.inNever(v, latin1) {
		return true
	}
	addr, _, ok := decodeAddress(v)
	return ok && s.inNever(addr, latin1)
}

// inNever is isNever for v as it is written.
func (s *Sweeper) inNever(v string, latin1 bool) bool {
	if len(v) > s.neverLen {
		return false
	}
	var buf [64]byte
	b := buf[:0]
	for i := 0; i < len(v); i++ {
		c := v[i]
		if 'A' <= c && c <= 'Z' {
			c += 'a' - 'A'
		}
		b = append(b, c)
	}
	if _, ok := s.never[string(b)]; ok { // a look-up copies no bytes
		return true
	}
	_, ok := s.neverCP[string(b)]
	return ok && latin1
}

// dropNever returns spans without each span whose text in value equals
// an entry of the never list (isNever, with latin1), and how many it
// dropped. It never writes into spans, which an Ahead may hold.
func (s *Sweeper) dropNever(value string, spans []span, latin1 bool) ([]span, int) {
	if len(s.never) == 0 {
		return spans, 0
	}
	var out []span
	dropped := 0
	for i, sp := range spans {
		if !s.isNever(value[sp.start:sp.end], latin1) {
			if dropped > 0 {
				out = append(out, sp)
			}
			continue
		}
		if dropped == 0 {
			out = append(make([]span, 0, len(spans)-1), spans[:i]...)
		}
		dropped++
	}
	if dropped == 0 {
		return spans, 0
	}
	return out, dropped
}
