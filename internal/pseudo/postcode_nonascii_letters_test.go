package pseudo_test

import (
	"testing"
	"unicode"

	"github.com/stefanoginella/wanonymizer/internal/pseudo"
	"github.com/stefanoginella/wanonymizer/internal/wcloc"
)

// D-48 (F-46): a non-ASCII letter of a postcode is a letter position of
// the redraw, drawn as an ASCII upper-case letter, so a Cyrillic
// postcode is redrawn, not kept: its digits stay digits of their script
// and its spaces stay in place.
func TestPostcodeNonASCIILettersRedrawnAsASCII(t *testing.T) {
	g := newGenerator(t, "postcode non-ascii letters", pseudo.Realistic)
	for _, p := range []string{"ЕКБ", "ЕК 123"} {
		got, kept := g.Postcode(wcloc.Address{Country: "RU", Postcode: p}, &wcloc.Rules{})
		if got == p || kept {
			t.Errorf("Postcode(RU, %q) = %q, kept=%v: want a redraw", p, got, kept)
			continue
		}
		orig, drawn := []rune(p), []rune(got)
		if len(drawn) != len(orig) {
			t.Errorf("Postcode(RU, %q) = %q: %d characters, want %d", p, got, len(drawn), len(orig))
			continue
		}
		for i, o := range orig {
			switch c := drawn[i]; {
			case unicode.IsLetter(o) && (c < 'A' || c > 'Z'):
				t.Errorf("Postcode(RU, %q) = %q: %q at %d, want an ASCII upper-case letter", p, got, c, i)
			case unicode.IsDigit(o) && (c < '0' || c > '9'):
				t.Errorf("Postcode(RU, %q) = %q: %q at %d, want a digit", p, got, c, i)
			case !unicode.IsLetter(o) && !unicode.IsDigit(o) && c != o:
				t.Errorf("Postcode(RU, %q) = %q: %q at %d, want %q kept", p, got, c, i, o)
			}
		}
	}
}
