package anonymize

import (
	"strings"
	"unicode/utf8"

	"github.com/stefanoginella/wanonymizer/internal/cp1252"
	"github.com/stefanoginella/wanonymizer/internal/dump"
	"github.com/stefanoginella/wanonymizer/internal/pseudo"
)

// nameIn returns a display, first, or last name, which internal/pseudo
// gives in UTF-8, as the statement's connection charset cs holds it
// (M-010 D-03): its UTF-8 bytes under utf8mb4, utf8mb3, and utf8; its
// cp1252 bytes under latin1, which MySQL reads as cp1252, with each
// letter that cp1252 does not hold in its ASCII form; and its ASCII form
// under any other charset or none declared. A form longer than the name
// is cut to limit characters (0 for none), a byte each, never with a
// space at the end of the cut. An ASCII name is the same in each.
func nameIn(name string, cs dump.Charset, limit int) string {
	if cs == dump.CharsetUTF8 {
		return name
	}
	var v string
	if cs == dump.CharsetLatin1 {
		b := make([]byte, 0, len(name))
		for _, r := range name {
			if c, ok := cp1252.Byte(r); ok {
				b = append(b, c)
			} else {
				b = append(b, pseudo.ASCIIForm(string(r))...)
			}
		}
		v = string(b)
	} else {
		v = pseudo.ASCIIForm(name)
	}
	if limit > 0 && len(v) > limit {
		v = strings.TrimRight(v[:limit], " ")
	}
	return v
}

// nameWriters are the sweep's writers of a name in each charset of
// nameIn, made once so that a sweep allocates none; UTF-8 needs none.
var nameWriters = [...]func(string, int) string{
	dump.CharsetOther:  func(name string, limit int) string { return nameIn(name, dump.CharsetOther, limit) },
	dump.CharsetLatin1: func(name string, limit int) string { return nameIn(name, dump.CharsetLatin1, limit) },
	dump.CharsetUTF8:   nil,
}

// nameWriter returns the sweep's writer of a name in cs, nil for UTF-8.
func nameWriter(cs dump.Charset) func(string, int) string {
	if int(cs) < len(nameWriters) {
		return nameWriters[cs]
	}
	return nameWriters[dump.CharsetOther]
}

// cp1252Len returns the bytes of b, latin1 bytes as MySQL reads them, in
// UTF-8: what the s: of a name in cp1252 bytes counts, as a WordPress
// that reads latin1 tables over a UTF-8 connection writes it (M-010
// D-22).
func cp1252Len[T string | []byte](b T) int {
	n := 0
	for i := range len(b) {
		switch c := b[i]; {
		case c < 0x80:
			n++
		case c < 0xA0:
			n += utf8.RuneLen(cp1252.Rune(c))
		default:
			n += 2
		}
	}
	return n
}

// choiceText returns b, a plain or serialized value that the server
// reads in cs, as UTF-8 text, to compare it with a choice of its field
// (Q-005 D-01, Q-008 D-01), and a second reading of it, "" for none
// (forms.Where's Alt). A Gravity Forms choice comes from display_meta
// JSON, in UTF-8; a Contact Form 7 choice from the _form text, in the
// bytes of the dump. Latin1 bytes have two readings: as MySQL reads them,
// cp1252; and the bytes as they are, for a Contact Form 7 choice, and for
// a choice stored as UTF-8 bytes in a latin1 table (a double-encoded
// site, B-027). Both are the admin's choice text when
// they match one, so neither keeps a typed value. UTF-8 bytes, and the
// bytes of any other charset or none declared, have one, as they are,
// so that there only the UTF-8 bytes of a choice match it (fail closed).
func choiceText(b []byte, cs dump.Charset) (string, string) {
	if cs != dump.CharsetLatin1 {
		return string(b), ""
	}
	var s strings.Builder
	s.Grow(len(b))
	ascii := true
	for _, c := range b {
		s.WriteRune(cp1252.Rune(c))
		ascii = ascii && c < 0x80
	}
	if ascii {
		return s.String(), ""
	}
	return s.String(), string(b)
}
