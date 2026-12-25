package sweep_test

import (
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/stefanoginella/wanonymizer/internal/pseudo"
	"github.com/stefanoginella/wanonymizer/internal/sweep"
)

// Q-020 F-05, F-06, F-30: in a UNIQUE column, two values that differ only
// in what the sweep cuts out or replaces stay two values, equal ones stay
// equal, and each fits the column.
func TestUniqueColumnKeepsValuesWithSecretsInsideDistinct(t *testing.T) {
	token := func(tail string) string {
		return "Key ghp_" + "FakeScnrymvK9Q6A7QEWqayCOv4cxGjEX" + tail + " of the shop"
	}
	for _, c := range []struct{ name, a, b, start, end string }{
		{"a parameter of a link", "https://k.it/login?token=scnryAAA1&v=2", "https://k.it/login?token=scnryBBB2&v=2", "https://k.it/login?token=", "&v=2"},
		{"a download path", "https://k.it/package_download/scnryAAA1", "https://k.it/package_download/scnryBBB2", "https://k.it/package_download/", ""},
		{"a header", "Authorization: Bearer scnryAAA1", "Authorization: Bearer scnryBBB2", "Authorization: Bearer ", ""},
		{"a provider's token", token("w1n"), token("w2n"), "Key ", " of the shop"},
		{"two spellings of an address", "/r?u=scnry%2Bshop%40corp.it", "/r?u=scnry+shop%40corp.it", "/r?u=", "%40example.com"},
		{"two spellings alone", "scnry%2Bshop%40corp.it", "scnry+shop%40corp.it", "", "%40example.com"},
	} {
		for _, limit := range []int{0, utf8.RuneCountInString(c.a), 60} {
			s, _ := newSweeper(t, pseudo.Realistic, "unique secrets")
			f := sweep.Field{Path: []string{"acme_ref"}, Limit: limit, Unique: true}
			a, _ := s.Sweep(c.a, f)
			b, _ := s.Sweep(c.b, f)
			again, _ := s.Sweep(c.a, f)
			if a == b || again != a {
				t.Errorf("%s, limit %d: %q and %q, then %q for the first again; want two values, the first twice", c.name, limit, a, b, again)
			}
			for _, v := range []string{a, b} {
				if limit > 0 && utf8.RuneCountInString(v) > limit || strings.Contains(strings.ToLower(v), swept) {
					t.Errorf("%s: %q does not fit %d characters or holds the original", c.name, v, limit)
				}
				if limit == 0 && (!strings.HasPrefix(v, c.start) || !strings.HasSuffix(v, c.end)) {
					t.Errorf("%s: %q, want %q and %q around the replacement", c.name, v, c.start, c.end)
				}
			}
		}
	}
}

// Q-020 F-06: another letter case is no other original: the address
// keeps the one replacement that it has everywhere in the run.
func TestUniqueColumnKeepsOneReplacementForAnEncodedAddressInAnyCase(t *testing.T) {
	s, gen := newSweeper(t, pseudo.Realistic, "unique encoded case")
	want := strings.Replace(emailRule(t, gen, "scnry@corp.it"), "@", "%40", 1)
	for _, in := range []string{"scnry%40corp.it", "Scnry%40Corp.it"} {
		if got, _ := s.Sweep(in, sweep.Field{Path: []string{"acme_ref"}, Unique: true}); got != want {
			t.Errorf("%q: %q, want %q", in, got, want)
		}
	}
}

// Q-020 F-06: two spellings of an address stay two values also under an
// email name and for a known user, and the first one gets the replacement
// that the address has everywhere.
func TestUniqueColumnKeepsTwoSpellingsOfAnEncodedAddressDistinct(t *testing.T) {
	const addr = "scnry+shop@corp.it"
	for _, c := range []struct {
		name  string
		known bool
	}{{"contact_email", false}, {"acme_ref", true}} {
		s, gen := newSweeper(t, pseudo.Realistic, "unique spellings")
		repl := emailRule(t, gen, addr)
		if c.known {
			s.Know(addr, repl)
		}
		f := sweep.Field{Path: []string{c.name}, Unique: true}
		a, _ := s.Sweep("scnry%2Bshop%40corp.it", f)
		b, n := s.Sweep("scnry+shop%40corp.it", f)
		if a != strings.Replace(repl, "@", "%40", 1) || b == a || !strings.HasSuffix(b, "%40example.com") || n != (sweep.Counts{Email: 1}) {
			t.Errorf("%s, known %v: %q and %q, %+v; want %q with %%40, and another address", c.name, c.known, a, b, n, repl)
		}
	}
}
