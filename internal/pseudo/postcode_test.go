package pseudo_test

import (
	"fmt"
	"math/rand/v2"
	"slices"
	"strings"
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/pseudo"
	"github.com/stefanoginella/wanonymizer/internal/testutil"
	"github.com/stefanoginella/wanonymizer/internal/wcloc"
)

// postcodeShapes are the shapes of the generated postcodes per country:
// A a letter, 9 a digit, every other byte as it is. GH has no pattern.
var postcodeShapes = map[string][]string{
	"GB": {"A9 9AA", "A99 9AA", "AA9 9AA", "AA99 9AA", "A9A 9AA", "AA9A 9AA"},
	"US": {"99999", "99999-9999"},
	"CA": {"A9A 9A9"},
	"NL": {"9999 AA"},
	"IE": {"A99 9A99", "A99 A9AA"},
	"DE": {"99999"},
	"GH": {"AA-999-9999"},
}

// genPostcode returns a postcode of country cc that passes its pattern of
// testutil.PostcodePatterns, in GB and CA sometimes in lower case.
func genPostcode(t *testing.T, r *rand.Rand, cc string) string {
	t.Helper()
	letters := map[string]string{
		"CA": "ABCEGHJKLMNPRSTVXY", // also a valid second letter
		"IE": "ACDEFHKNPRTVWXY",
	}[cc]
	if letters == "" {
		letters = "ABCDEFGHIJKLMNOPRSTUVWY"
	}
	shapes := postcodeShapes[cc]
	for {
		var b strings.Builder
		for _, c := range shapes[r.IntN(len(shapes))] {
			switch c {
			case 'A':
				b.WriteByte(letters[r.IntN(len(letters))])
			case '9':
				b.WriteByte("0123456789"[r.IntN(10)])
			default:
				b.WriteRune(c)
			}
		}
		p := b.String()
		if re, ok := testutil.PostcodePatterns[cc]; ok && !re.MatchString(p) {
			continue // GB A9A: not every letter fits the third place
		}
		if (cc == "GB" || cc == "CA") && r.IntN(4) == 0 {
			p = strings.ToLower(p)
		}
		return p
	}
}

// genRule returns a postcode location for the postcode p of country cc,
// and whether it names p so narrowly that no other postcode of its shape
// matches it (D-12): none (""), p exactly, a wildcard of a prefix of p at
// any depth, a range around p, or a rule of another postcode.
func genRule(t *testing.T, r *rand.Rand, cc, p string) (string, bool) {
	t.Helper()
	f := wcloc.Format(cc, p)
	norm := wcloc.Normalize(p)
	switch r.IntN(7) {
	case 1:
		return []string{norm, f}[r.IntN(2)], true
	case 2:
		return f[:1+r.IntN(len(f)-1)] + "*", false
	case 3:
		return f + "*", true
	case 4:
		if (cc == "US" || cc == "DE") && len(norm) >= 5 {
			var v int
			_, _ = fmt.Sscanf(norm[:5], "%d", &v)
			return fmt.Sprintf("%05d...%05d", max(0, v-r.IntN(40)), min(99999, v+r.IntN(40))), false
		}
		m := 1 + r.IntN(len(norm)-1)
		low, high := []byte(norm[:m]), []byte(norm[:m])
		for i := m; i < len(norm); i++ {
			if norm[i] >= '0' && norm[i] <= '9' {
				low, high = append(low, '0'), append(high, '9')
			} else {
				low, high = append(low, 'A'), append(high, 'Z')
			}
		}
		return string(low) + "..." + string(high), false
	case 5:
		other := genPostcode(t, r, cc)
		return []string{wcloc.Normalize(other), wcloc.Format(cc, other)[:2] + "*"}[r.IntN(2)], false
	}
	return "", false
}

// M-005.AC-04 (D-09, D-10, D-12), property: on generated shops (four
// addresses each, their countries, postcodes, and tax and zone postcode
// locations drawn at random: none, exact, a wildcard with free characters
// or with none, a numeric or letter range, a rule of another postcode),
// each postcode drawn again keeps its shape, passes its country's
// pattern, and matches the same rule set as the original; a postcode is
// kept, and reported kept, only when a rule matches it, and always when a
// rule names it exactly or leaves no free character; the same postcode
// of the same address gets the same value in a run.
func TestPostcodeRedrawKeepsTheRuleSetOrKeepsTheOriginal(t *testing.T) {
	g := newGenerator(t, "postcode property", pseudo.Realistic)
	r := rand.New(rand.NewPCG(3, 2026)) //nolint:gosec // G404: test shops drawn from a seed, no secret
	countries := slices.Sorted(func(yield func(string) bool) {
		for cc := range postcodeShapes {
			if !yield(cc) {
				return
			}
		}
	})
	redrawn, kept := 0, 0
	for shop := range 150 {
		var rules wcloc.Rules
		var addrs []wcloc.Address
		narrow := map[int]bool{}
		for i := range 4 {
			cc := countries[r.IntN(len(countries))]
			a := wcloc.Address{Country: cc, Postcode: genPostcode(t, r, cc), City: "Rcnry-Town"}
			addrs = append(addrs, a)
			rate := fmt.Sprint(i)
			rules.AddTaxRate(rate, cc, "")
			rules.AddZoneLocation(rate, cc, "country")
			if loc, n := genRule(t, r, cc, a.Postcode); loc != "" {
				rules.AddTaxRateLocation(rate, loc, "postcode")
				narrow[i] = narrow[i] || n
			}
			if loc, n := genRule(t, r, cc, a.Postcode); loc != "" {
				rules.AddZoneLocation(rate, loc, "postcode")
				narrow[i] = narrow[i] || n
			}
		}
		for i, a := range addrs {
			where := fmt.Sprintf("shop %d: %s %q", shop, a.Country, a.Postcode)
			set := rules.Match(a)
			got, isKept := g.Postcode(a, &rules)
			if again, againKept := g.Postcode(a, &rules); again != got || againKept != isKept {
				t.Errorf("%s: %q (kept %v), then %q (kept %v): want one value in a run", where, got, isKept, again, againKept)
			}
			switch {
			case isKept:
				kept++
				if got != a.Postcode {
					t.Errorf("%s: reported kept, but it became %q", where, got)
				}
				if set.Empty() {
					t.Errorf("%s: no rule matches it, but it was kept", where)
				}
			case narrow[i]:
				t.Errorf("%s: a rule names it exactly or leaves no free character, but it became %q", where, got)
			default:
				redrawn++
				if why := testutil.PostcodeRedrawError(a.Country, a.Postcode, got); why != "" {
					t.Errorf("%s: %q is not a postcode drawn again from it: %s", where, got, why)
				}
				b := a
				b.Postcode = got
				if !rules.Match(b).Equal(set) {
					t.Errorf("%s: %q matches %+v, the original %+v", where, got, rules.Match(b).Rules, set.Rules)
				}
			}
		}
	}
	if redrawn == 0 || kept == 0 {
		t.Errorf("%d postcodes drawn again and %d kept: want both cases", redrawn, kept)
	}
}

// Risk "a replacement value can be reversed or confirmed by a guess"
// (testing.md): the postcodes of the same originals (M-005 D-09) differ
// between two run keys, so they come from the key, not from the
// originals alone.
func TestPostcodeChangesWithTheRunKey(t *testing.T) {
	draw := func(seed string) []string {
		g := newGenerator(t, seed, pseudo.Realistic)
		var out []string
		for i := range 20 {
			p, _ := g.Postcode(wcloc.Address{Country: "DE", Postcode: fmt.Sprintf("101%02d", i)}, nil)
			out = append(out, p)
		}
		return out
	}
	if a, b := draw("pseudo run key a"), draw("pseudo run key b"); slices.Equal(a, b) {
		t.Errorf("two run keys give the same postcodes %q", a)
	}
}
