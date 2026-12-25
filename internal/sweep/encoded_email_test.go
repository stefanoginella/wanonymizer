package sweep_test

import (
	"strings"
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/pseudo"
	"github.com/stefanoginella/wanonymizer/internal/sweep"
)

// Q-020.AC-06, edges of an address written with %40: where its name starts
// and ends beside other escapes, a name with escapes of its own, an address
// that is encoded twice, and what is no address. In a want, <addr> is the
// replacement of addr with its @ written as %40, and <<addr>> as %2540. The
// spans of the workers give the same result.
func TestSweepFindsWhereAPercentEncodedEmailStartsAndEnds(t *testing.T) {
	s, gen := newSweeper(t, pseudo.Realistic, "encoded emails")
	ahead := sweep.New(gen)
	for _, c := range []struct{ in, addr, want string }{
		{"%3Duser%3Dscnry%40mail.it", "scnry@mail.it", "%3Duser%3D<>"},
		{"a%26scnry%40mail.it%26b", "scnry@mail.it", "a%26<>%26b"},
		{"to%20scnry%40mail.it%20now", "scnry@mail.it", "to%20<>%20now"},
		{"%3cscnry%40mail.it%3e", "scnry@mail.it", "%3c<>%3e"},
		{"Kcnry ..scnry%40mail.it.", "scnry@mail.it", "Kcnry ..<>."},
		{"scnry%2Bshop%40mail.it", "scnry+shop@mail.it", "<>"},
		{"scnry+shop%40mail.it", "scnry+shop@mail.it", "<>"},
		{"scnry%2ejane%5f1%40mail.it", "scnry.jane_1@mail.it", "<>"},
		{"?u=https%3A%2F%2Fk.it%3Fe%3Dscnry%2540mail.it%26v", "scnry@mail.it", "?u=https%3A%2F%2Fk.it%3Fe%3D<<>>%26v"},
		{"%253Dscnry%252Bshop%2540mail.it%2526", "scnry+shop@mail.it", "%253D<<>>%2526"},
		{"https://scnry%40mail.it@host.it/", "scnry@mail.it", "https://<>@host.it/"},
		{"kcnry%40mail.test or scnry%40mail.it", "scnry@mail.it", "kcnry%40mail.test or <>"},
		{"%40mail.it 50%40 kcnry%40 kcnry%40localhost %", "", "%40mail.it 50%40 kcnry%40 kcnry%40localhost %"},
	} {
		want, count := c.want, sweep.Counts{}
		if c.addr != "" {
			repl := emailRule(t, gen, c.addr)
			want = strings.Replace(want, "<<>>", strings.Replace(repl, "@", "%2540", 1), 1)
			want = strings.Replace(want, "<>", strings.Replace(repl, "@", "%40", 1), 1)
			count.Email = 1
		}
		if got, n := s.Sweep(c.in, sweep.Field{}); got != want || n != count {
			t.Errorf("%q:\n got %q, %+v\nwant %q, %+v", c.in, got, n, want, count)
		}
		a := sweep.NewAhead()
		ahead.Detect(a, []byte(c.in))
		ahead.UseAhead(a, nil)
		if got, n := ahead.Sweep(c.in, sweep.Field{}); got != want || n != count {
			t.Errorf("%q with its spans ahead: %q, %+v; want %q, %+v", c.in, got, n, want, count)
		}
	}
}

// Q-020.AC-06: a whole value written with %40 gets the replacement of the
// same value written with @ under an email name and for a known user, also
// where the detector of emails reads only a part of the address.
func TestSweepReadsAWholePercentEncodedEmailAsTheSameOneWithAnAtSign(t *testing.T) {
	s, gen := newSweeper(t, pseudo.Realistic, "encoded whole emails")
	for in, addr := range map[string]string{
		"j%C3%B6.scnry%40mail.it": "jö.scnry@mail.it",
		"o%27scnry%40mail.it":     "o'scnry@mail.it",
		"scnry%40example.com":     "scnry@example.com",
	} {
		repl := emailRule(t, gen, addr)
		want := strings.Replace(repl, "@", "%40", 1)
		s.Know(addr, repl)
		for _, name := range []string{"note", "contact_email"} {
			if got, n := s.Value(in, name, 0); got != want || n.Email+n.NameHint != 1 || n.KnownUser != 0 {
				t.Errorf("%s = %q: %q, %+v; want %q, counted once", name, in, got, n, want)
			}
		}
	}
}

// Q-020.AC-06, F-32: the replacement written with %40 fits the length of
// its column, whether the detector, an email name, or a known user gives
// it. It is the one that the address written with @ gets in a column that
// is as much shorter as @ is than %40, and it is empty only where that one
// is.
func TestSweepFitsAPercentEncodedEmailInItsColumn(t *testing.T) {
	const in, addr, longer = "scnry%40mail.it", "scnry@mail.it", len("%40") - len("@")
	for limit := 1; limit <= 40; limit++ {
		for _, c := range []struct {
			from, name string
			known      bool
		}{{"detector", "note", false}, {"email name", "contact_email", false}, {"known user", "note", true}} {
			sweepOne := func(value string, limit int) string {
				s, gen := newSweeper(t, pseudo.Realistic, "encoded lengths")
				if c.known {
					s.Know(addr, emailRule(t, gen, addr))
				}
				v, _ := s.Value(value, c.name, limit)
				return v
			}
			want := ""
			if limit > longer {
				want = strings.Replace(sweepOne(addr, limit-longer), "@", "%40", 1)
			}
			if got := sweepOne(in, limit); got != want || limit == 40 && got == "" {
				t.Errorf("%s in %d characters: %q, want %q", c.from, limit, got, want)
			}
		}
	}
}

// Q-020.AC-06: an entry of the never list keeps its address in both
// spellings, in a text, under an email name, and for a known user.
func TestSweepKeepsAPercentEncodedEmailOfTheNeverList(t *testing.T) {
	s, _ := newSweeper(t, pseudo.Realistic, "encoded never list")
	s.Never([]string{"help@acme-shop.it", "desk%40acme-shop.it"})
	s.Know("help@acme-shop.it", "ann.example@example.com")
	for _, c := range []struct{ in, name string }{
		{"Write to Help%40Acme-Shop.it now", "note"},
		{"?to=desk%40acme-shop.it", "note"},
		{"help%40acme-shop.it", "note"},
		{"help%40acme-shop.it", "contact_email"},
	} {
		if got, n := s.Value(c.in, c.name, 0); got != c.in || n != (sweep.Counts{Never: 1}) {
			t.Errorf("%s = %q: %q, %+v; want it as it is, counted under Never", c.name, c.in, got, n)
		}
	}
}
