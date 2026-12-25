package sweep_test

import (
	"strings"
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/pseudo"
	"github.com/stefanoginella/wanonymizer/internal/sweep"
)

// Q-020 F-08, F-21: an address whose domain has escapes of its own, and
// one with a plain @ and a %40 beside each other. In a want, <addr> stands
// for the replacement of the address.
func TestSweepReadsTheDomainOfAPercentEncodedEmail(t *testing.T) {
	s, gen := newSweeper(t, pseudo.Realistic, "encoded domains")
	for _, c := range []struct{ in, addr, at, want string }{
		{"EMAIL=scnry%40mail%2ecom&TIMESTAMP=2007", "scnry@mail.com", "%40", "EMAIL=<addr>&TIMESTAMP=2007"},
		{"to scnry%40my%2Dshop.it now", "scnry@my-shop.it", "%40", "to <addr> now"},
		{"?u=scnry%2540my%252Dshop%252Eit%2526v", "scnry@my-shop.it", "%2540", "?u=<addr>%2526v"},
		{"scnry%2540mail%2Eit%2E", "scnry@mail.it", "%2540", "<addr>%2E"},
		{"ftp://scnry@corp.it%40host.it/a", "scnry@corp.it", "@", "ftp://<addr>%40host.it/a"},
		{"https://jo%40mail.com@host.com", "jo@mail.com", "%40", "https://<addr>@host.com"},
		{"kcnry@home scnry%40mail.it", "scnry@mail.it", "%40", "kcnry@home <addr>"},
		{"kcnry@scnry%40mail.it", "scnry@mail.it", "%40", "kcnry@<addr>"},
	} {
		want := strings.Replace(c.want, "<addr>", strings.Replace(emailRule(t, gen, c.addr), "@", c.at, 1), 1)
		if got, n := s.Sweep(c.in, sweep.Field{}); got != want || n != (sweep.Counts{Email: 1}) {
			t.Errorf("%q:\n got %q, %+v\nwant %q, one email", c.in, got, n, want)
		}
	}
}

// Q-020 F-31: under an email name, an address of no known user that is
// written with %40 gets the replacement of the same one with @.
func TestSweepGivesAnEncodedEmailUnderAnEmailNameItsReplacement(t *testing.T) {
	s, gen := newSweeper(t, pseudo.Realistic, "encoded email name")
	want := strings.Replace(emailRule(t, gen, "scnry.jane@mail.it"), "@", "%40", 1)
	if got, n := s.Value("scnry.jane%40mail.it", "contact_email", 0); got != want || n != (sweep.Counts{Email: 1}) {
		t.Errorf("got %q, %+v, want %q, one email", got, n, want)
	}
}
