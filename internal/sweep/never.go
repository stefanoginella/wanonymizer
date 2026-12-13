package sweep

// The never list of the run's config (M-006 D-08) stops the sweep, and
// only the sweep: a value that the sweep would replace and that equals
// an entry, in ASCII without case, stays as it is. The entries are held
// in ASCII lower case, and are read by the one goroutine that sweeps,
// after the detectors: an Ahead holds the spans that the detectors find,
// never filtered, so the output is the same with workers or without.
// The list is never written to an error, a log, or the report: the
// sweep counts the values that it kept (Counts.Never).

// Never sets the entries of the never list (M-006 D-08): a detection
// (an email, a phone number, an IP address, a token) whose matched text
// equals an entry, and a known user's value or a hinted value equal to
// one as a whole, compared in ASCII without case, stays as it is, and
// its value counts under Never. Phone, the phone rule's, does not read
// the list: rules still replace such a value. An empty entry is none.
// It is called once, before the sweep.
func (s *Sweeper) Never(entries []string) {
	for _, e := range entries {
		if e == "" {
			continue
		}
		if s.never == nil {
			s.never = map[string]struct{}{}
		}
		s.never[lowerASCII(e)] = struct{}{}
		s.neverLen = max(s.neverLen, len(e))
	}
}

// lowerASCII returns v with each ASCII capital letter in lower case and
// every other byte as it is.
func lowerASCII(v string) string {
	b := []byte(v)
	for i, c := range b {
		if 'A' <= c && c <= 'Z' {
			b[i] = c + 'a' - 'A'
		}
	}
	return string(b)
}

// isNever reports whether v equals an entry of the never list in ASCII
// without case. Without a list it does no work.
func (s *Sweeper) isNever(v string) bool {
	if len(s.never) == 0 || len(v) > s.neverLen {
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
	_, ok := s.never[string(b)] // a look-up copies no bytes
	return ok
}

// dropNever returns spans without each span whose text in value equals
// an entry of the never list, and whether it dropped one. It never
// writes into spans, which an Ahead may hold.
func (s *Sweeper) dropNever(value string, spans []span) ([]span, bool) {
	if len(s.never) == 0 {
		return spans, false
	}
	var out []span
	dropped := false
	for i, sp := range spans {
		if !s.isNever(value[sp.start:sp.end]) {
			if dropped {
				out = append(out, sp)
			}
			continue
		}
		if !dropped {
			out = append(make([]span, 0, len(spans)-1), spans[:i]...)
			dropped = true
		}
	}
	if !dropped {
		return spans, false
	}
	return out, true
}
