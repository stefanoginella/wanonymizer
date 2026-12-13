package pseudo

import "strconv"

// kindAlways is the rule kind of the filler of an entry of the
// always-anonymize list of a project's local config file (M-006 D-06).
const kindAlways = "always"

// lettersBelow is the largest multiple of 26 that a byte holds: a byte
// of the word stream from it is drawn again, so that each letter is as
// likely as the others.
const lettersBelow = 26 * (256 / 26)

// Always returns the filler of entry, an entry of the always-anonymize
// list (M-006 D-06): ASCII letters, one per byte of the entry, with a
// space where the entry has one and each word's first letter in upper
// case, so that one word stays one word and the filler has the entry's
// length in bytes. It comes from the HMAC of the run key, the kind, and
// the entry in ASCII lower case, so the entry gets one filler in the
// run in any ASCII case, and another one in another run. n is the draw:
// n 0 is the first, and a later one comes from the HMAC of the kind with
// againSuffix and the entry, 0x00, and n, for a filler that the caller
// cannot take, such as one that is an entry itself. An empty entry gives
// an empty filler.
func (g *Generator) Always(entry string, n int) string {
	if entry == "" {
		return ""
	}
	orig := LowerASCII(entry)
	s := g.sum(kindAlways, orig)
	if n > 0 {
		s = g.sum(kindAlways+againSuffix, orig+"\x00"+strconv.Itoa(n))
	}
	w := wordStream{seed: s}
	b := make([]byte, len(entry))
	start := true
	for i := range len(entry) {
		if entry[i] == ' ' {
			b[i], start = ' ', true
			continue
		}
		c := w.next()
		for c >= lettersBelow {
			c = w.next()
		}
		b[i] = 'a' + c%26
		if start {
			b[i] -= 'a' - 'A'
		}
		start = false
	}
	return string(b)
}
