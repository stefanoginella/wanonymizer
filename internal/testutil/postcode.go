package testutil

import (
	"fmt"
	"regexp"
	"strings"
	"testing"
)

// PostcodePatterns are the postcode patterns of the countries of the
// WooCommerce fixture, as the MIT npm package postcode-validator 3.13.3
// (lib/esm/postcode-regexes.js, tarball SHA-256
// cbebafe926f19b3d68696b93f48f42ad5af852990ca08a5d3c44e6a67b8f6f34)
// writes them, its /i flag as (?i). They are written here by hand from
// that source, not taken from the code under test, so that they check it
// (M-005 D-10). GH, the fixture's country without a pattern, is not here.
var PostcodePatterns = map[string]*regexp.Regexp{
	"GB": regexp.MustCompile(`(?i)^(([A-Z]){1}([0-9][0-9]|[0-9]|[A-Z][0-9][A-Z]|[A-Z][0-9][0-9]|[A-Z][0-9]|[0-9][A-Z]){1}([ ])?([0-9][A-Z][A-Z]){1}|GIR[ ]?0AA|BFPO[ ]?[0-9]{1,4})$`),
	"US": regexp.MustCompile(`^([0-9]{5})(?:-([0-9]{4}))?$`),
	"CA": regexp.MustCompile(`(?i)^([ABCEGHJKLMNPRSTVXY][0-9][ABCEGHJKLMNPRSTVWXYZ])\s*([0-9][ABCEGHJKLMNPRSTVWXYZ][0-9])$`),
	"IE": regexp.MustCompile(`^([AC-FHKNPRTV-Y][0-9]{2}|D6W)[ -]?[0-9AC-FHKNPRTV-Y]{4}$`),
	"DE": regexp.MustCompile(`^\d{5}$`),
	"NL": regexp.MustCompile(`^\d{4}[ ]?[A-Z]{2}$`),
}

// PostcodeRedrawError returns why got is not a postcode drawn again from
// orig for country cc (M-005 D-09, D-10), or "": got has orig's byte
// length, a letter where orig has one, a digit where orig has one, and
// every other byte of orig in place; it is not orig in any case of its
// letters; and it passes cc's
// pattern of PostcodePatterns, when cc has one.
//
// With cc "-", the postcode of a form entry with no country (M-008
// D-13), got keeps every letter of orig in its case, and only the
// digits are drawn again.
func PostcodeRedrawError(cc, orig, got string) string {
	if cc == "-" {
		for i := 0; i < len(orig) && i < len(got); i++ {
			if isASCIILetter(orig[i]) && got[i] != orig[i] {
				return fmt.Sprintf("byte %d is not the original's letter %q: with no country, letters stay", i, orig[i])
			}
		}
	}
	if len(got) != len(orig) {
		return fmt.Sprintf("%d bytes, want the %d of the original", len(got), len(orig))
	}
	if strings.EqualFold(got, orig) {
		return "the original, maybe in another case"
	}
	for i := 0; i < len(orig); i++ {
		switch o, g := orig[i], got[i]; {
		case isASCIILetter(o) && !isASCIILetter(g):
			return fmt.Sprintf("no letter at byte %d, where the original has one", i)
		case isASCIIDigit(o) && !isASCIIDigit(g):
			return fmt.Sprintf("no digit at byte %d, where the original has one", i)
		case !isASCIILetter(o) && !isASCIIDigit(o) && g != o:
			return fmt.Sprintf("byte %d is not the original's separator %q", i, o)
		}
	}
	if re, ok := PostcodePatterns[cc]; ok && !re.MatchString(got) {
		return "it does not pass the " + cc + " pattern of postcode-validator"
	}
	return ""
}

func isASCIILetter(c byte) bool { return c >= 'A' && c <= 'Z' || c >= 'a' && c <= 'z' }
func isASCIIDigit(c byte) bool  { return c >= '0' && c <= '9' }

// checkWooValues checks the postcode placeholders of the WooCommerce pack
// (M-005), as MatchGoldenInput says.
func checkWooValues(t testing.TB, segs []segment, vals []Value) {
	t.Helper()
	var holders []segment
	for _, s := range segs {
		if s.lit == nil {
			holders = append(holders, s)
		}
	}
	byGroup := map[string]string{}
	for i, v := range vals {
		s := holders[i]
		if v.Kind != KindPostcode {
			continue
		}
		where := fmt.Sprintf("template line %d, {{%s}}", v.Line, s.raw)
		if why := PostcodeRedrawError(s.country, s.orig, v.Value); why != "" {
			t.Errorf("%s: %q is not a postcode drawn again from %q in %s: %s", where, v.Value, s.orig, s.country, why)
		}
		key := s.group + " " + s.country
		if prev, ok := byGroup[key]; ok && prev != v.Value {
			t.Errorf("%s: %q differs from %q of the same original", where, v.Value, prev)
		}
		byGroup[key] = v.Value
	}
}
