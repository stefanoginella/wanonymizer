package replace_test

import (
	"fmt"
	"net/netip"
	"strings"
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/replace"
)

// By chance, 100,000 addresses get about 20 pairs of equal new ones, so this
// also tests how a second value finds another one.
//
// M-004.AC-03
func TestManyIPv4AddressesGetDifferentReplacementsThatStayTheSame(t *testing.T) {
	r := replace.New()
	const number = 100_000
	address := func(i int) string { return fmt.Sprintf("10.%d.%d.%d", i>>16, i>>8&0xff, i&0xff) }
	first := map[string]string{}
	var all []string
	for i := range number {
		got := mustReplace(t, r.IP, address(i), 0)
		if other, taken := first[got]; taken {
			t.Fatalf("%s and %s both became %s", other, address(i), got)
		}
		first[got] = address(i)
		all = append(all, got)
	}
	for i, want := range all {
		if got := mustReplace(t, r.IP, address(i), 0); got != want {
			t.Fatalf("%s became %s, and %s the second time", address(i), want, got)
		}
	}
}

// By chance, one of the 256 addresses keeps its last number, and no two are
// in one network again.
//
// Risk: a replacement can be turned back.
func TestIPAddressesOfOneNetworkDoNotStayTogether(t *testing.T) {
	r := replace.New()
	for _, network := range []struct {
		start string
		bits  int
	}{{"203.0.113.", 24}, {"2001:db8:4a:9::", 64}} {
		networks := map[netip.Prefix]bool{}
		kept := 0
		for i := range 256 {
			end := fmt.Sprint(i)
			got, err := netip.ParseAddr(mustReplace(t, r.IP, network.start+end, 0))
			if err != nil {
				t.Fatal(err)
			}
			networks[netip.PrefixFrom(got, network.bits).Masked()] = true
			if text := got.String(); strings.HasSuffix(text, "."+end) || strings.HasSuffix(text, ":"+end) {
				kept++
			}
		}
		if len(networks) < 250 {
			t.Errorf("256 addresses of %s0 are in %d networks, want about 256", network.start, len(networks))
		}
		if kept > 20 {
			t.Errorf("%d of 256 addresses of %s0 keep their last number, want about 1", kept, network.start)
		}
	}
}

// M-004.AC-01, M-004.AC-03
func TestIPv6AddressWithAZoneOrAnIPv4AddressInsideBecomesAPlainOne(t *testing.T) {
	r := replace.New()
	groups := []struct {
		kind  string
		forms []string // of one address
	}{
		{"IPv4 inside IPv6", []string{"::ffff:203.0.113.7", "::FFFF:cb00:7107", "0:0:0:0:0:ffff:203.0.113.7"}},
		{"zone", []string{"fe80::1%odehnal-wlan0", "FE80:0:0:0:0:0:0:1%odehnal-wlan0"}},
		{"another zone", []string{"fe80::1%odehnal-wlan1"}},
		{"no zone", []string{"fe80::1"}},
		{"IPv4 inside IPv6 with a zone", []string{"::ffff:203.0.113.7%odehnal"}},
	}
	first := map[string]string{}
	for _, group := range groups {
		want := mustReplace(t, r.IP, group.forms[0], 0)
		address, err := netip.ParseAddr(want)
		if err != nil || !netip.MustParsePrefix("2001:db8::/32").Contains(address) {
			t.Errorf("%s: %q became %q, want an address in 2001:db8::/32 without a zone", group.kind, group.forms[0], want)
		}
		if other, taken := first[want]; taken {
			t.Errorf("%s: %q and %q both became %q", group.kind, other, group.forms[0], want)
		}
		first[want] = group.forms[0]
		for _, form := range group.forms[1:] {
			if got := mustReplace(t, r.IP, form, 0); got != want {
				t.Errorf("%s: %q became %q, want %q as for %q", group.kind, form, got, want, group.forms[0])
			}
		}
	}
}

// Most browsers on iOS and Android have a mark of their own. On an iPad,
// they can say that it is a Mac.
//
// M-004.AC-01
func TestBrowserIsFoundByItsOtherMarks(t *testing.T) {
	r := replace.New()
	const (
		windows = "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) "
		android = "Mozilla/5.0 (Linux; Android 10; K) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/143.0.0.0 Mobile Safari/537.36"
		iPhone  = "Mozilla/5.0 (iPhone; CPU iPhone OS 18_7 like Mac OS X) AppleWebKit/605.1.15 (KHTML, like Gecko) "
		iPad    = "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) "
	)
	cases := []struct{ agent, want string }{
		{android + " EdgA/143.0.0.0", "Edge, Android"},
		{iPhone + "Version/18.0 EdgiOS/143.0.3650.80 Mobile/15E148 Safari/604.1", "Edge, iOS"},
		{iPad + "EdgiOS/143 Version/18.0 Safari/605.1.15", "Edge, iOS"},
		{windows + "Chrome/70.0.3538.102 Safari/537.36 Edge/18.19045", "Edge, Windows"},
		{android + " OPR/93.0.0.0", "Opera, Android"},
		{android + " OPX/3.1", "Opera, Android"},
		{iPhone + "Version/26.0 Mobile/15E148 Safari/604.1 OPT/6.2.0", "Opera, iOS"},
		{iPhone + "OPiOS/16.0.15.124050 Mobile/15E148 Safari/9537.53", "Opera, iOS"},
		{"Opera/9.80 (Android; Opera Mini/81.0.2254/191.303; U; en) Presto/2.12.423 Version/12.16", "Opera, Android"},
		{iPhone + "CriOS/143.0.7499.108 Mobile/15E148 Safari/604.1", "Chrome, iOS"},
		{iPad + "CriOS/143 Version/18.0 Safari/605.1.15", "Chrome, iOS"},
		{iPhone + "FxiOS/146.0 Mobile/15E148 Safari/605.1.15", "Firefox, iOS"},
		{iPad + "FxiOS/146.0 Safari/605.1.15", "Firefox, iOS"},
		{"Microsoft Office/16.0 (Windows NT 10.0; Microsoft Outlook 16.0.17928; Pro)", "Windows"},
	}
	for _, c := range cases {
		if got := mustReplace(t, r.Browser, c.agent, 0); got != c.want {
			t.Errorf("%q became %q, want %q", c.agent, got, c.want)
		}
	}
}

// M-004.AC-01
func TestIPAddressOrBrowserWithoutRoomGivesAnErrorThatHidesIt(t *testing.T) {
	r := replace.New()
	const computer, page = "203.0.113.5", "2001:db8:4a:9::17"
	const agent = "Mozilla/5.0 (X11; Linux x86_64; rv:146.0) Gecko/20100101 Firefox/146.0"
	cases := []struct {
		replacement method
		value       string
		enough      int
	}{
		{r.IP, computer, len(mustReplace(t, r.IP, computer, 0))},
		{r.IP, page, len(mustReplace(t, r.IP, page, 0))},
		{r.Browser, agent, len("Firefox, Linux")},
	}
	for _, c := range cases {
		if got, want := mustReplace(t, c.replacement, c.value, c.enough), mustReplace(t, c.replacement, c.value, 0); got != want {
			t.Errorf("%q became %q with the limit %d, want %q", c.value, got, c.enough, want)
		}
		if got, err := c.replacement(c.value, c.enough-1); err == nil {
			t.Errorf("%q became %q, want an error for the limit %d", c.value, got, c.enough-1)
		} else if strings.Contains(err.Error(), c.value) || got != "" {
			t.Errorf("%q gives %q and the error %q, want no part of an address or a browser", c.value, got, err)
		}
	}
}
