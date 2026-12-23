package pseudo_test

import (
	"testing"
	"unicode"

	"github.com/stefanoginella/wanonymizer/internal/pseudo"
	"github.com/stefanoginella/wanonymizer/internal/wcloc"
)

// scriptZero returns the zero of r's decimal-digit run, or -1.
func scriptZero(r rune) rune {
	if !unicode.IsDigit(r) {
		return -1
	}
	s := r
	for unicode.IsDigit(s - 1) {
		s--
	}
	return r - (r-s)%10
}

// D-40, docs/woocommerce.md "each other digit a digit of its own
// script": a redrawn postcode keeps each digit in the script of the
// original digit there.
func TestPostcodeDigitKeepsItsScript(t *testing.T) {
	g := newGenerator(t, "postcode digit script", pseudo.Realistic)
	for _, p := range []string{"١٢٣٤٥", "１２３４５", "۱۲۳۴۵۶۷۸۹۰", "1٢3٤5"} {
		got, kept := g.Postcode(wcloc.Address{Country: "DE", Postcode: p}, &wcloc.Rules{})
		if kept || got == p {
			t.Errorf("Postcode(DE, %q) = %q, kept=%v: want a redraw", p, got, kept)
			continue
		}
		in, out := []rune(p), []rune(got)
		if len(in) != len(out) {
			t.Errorf("Postcode(DE, %q) = %q: %d runes, want %d", p, got, len(out), len(in))
			continue
		}
		for i := range in {
			if scriptZero(in[i]) != scriptZero(out[i]) {
				t.Errorf("Postcode(DE, %q) = %q: digit %d %q is not in the script of %q", p, got, i, out[i], in[i])
			}
		}
	}
}
