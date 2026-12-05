package pseudo_test

import (
	"fmt"
	"net/netip"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/pseudo"
	"github.com/stefanoginella/wanonymizer/internal/testutil"
)

func newGenerator(t *testing.T, seed string, style pseudo.Style) *pseudo.Generator {
	t.Helper()
	g, err := pseudo.New(testutil.SeededReader(seed), style)
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	return g
}

// Risk "a replacement value can be reversed or confirmed by a guess"
// (testing.md): the names, nicknames, IP addresses, and fillers of the
// same originals differ between two run keys, so they come from the
// key, not from the originals alone.
func TestCoreKindsChangeWithTheRunKey(t *testing.T) {
	draw := func(seed string) map[string][]string {
		g := newGenerator(t, seed, pseudo.Realistic)
		out := map[string][]string{}
		for i := range 20 {
			orig := fmt.Sprintf("Rcnry Person %02d", i)
			first, err := g.FirstName(orig, nil, 0)
			if err != nil {
				t.Fatalf("FirstName: %v", err)
			}
			last, err := g.LastName(orig, nil, 0)
			if err != nil {
				t.Fatalf("LastName: %v", err)
			}
			nick, err := g.Nickname(orig, nil, 0)
			if err != nil {
				t.Fatalf("Nickname: %v", err)
			}
			name, err := g.Name(orig, nil, 0)
			if err != nil {
				t.Fatalf("Name: %v", err)
			}
			ip, err := g.IP(fmt.Sprintf("fd00:1234::%x", i), 0)
			if err != nil {
				t.Fatalf("IP: %v", err)
			}
			out["first"] = append(out["first"], first)
			out["last"] = append(out["last"], last)
			out["nickname"] = append(out["nickname"], nick)
			out["name"] = append(out["name"], name)
			out["ip"] = append(out["ip"], ip)
			out["filler"] = append(out["filler"], g.Filler(orig+" says hello to everyone", 0))
		}
		return out
	}
	a, b := draw("pseudo run key a"), draw("pseudo run key b")
	for _, kind := range []string{"first", "last", "nickname", "name", "ip", "filler"} {
		if slices.Equal(a[kind], b[kind]) {
			t.Errorf("%s: two run keys give the same values %q", kind, a[kind])
		}
	}
}

// M-004.AC-01 (supersedes M-003.AC-02) (D-02), edges: a filler has exactly the original's byte
// length, also for one or two bytes and for a multibyte original, cut
// to the declared length, and it is ASCII words that start with a
// letter.
func TestFillerHasTheOriginalsByteLengthCutToTheColumn(t *testing.T) {
	form := regexp.MustCompile(`^[A-Za-z][A-Za-z .,]*$`)
	g := newGenerator(t, "pseudo filler", pseudo.Realistic)
	for _, c := range []struct {
		name  string
		orig  string
		limit int
		want  int
	}{
		{"one byte", "x", 0, 1},
		{"two bytes", "ok", 65535, 2},
		{"multibyte", "Perché così? Ünïcödé — rcnry 🙂 body", 65535, len("Perché così? Ünïcödé — rcnry 🙂 body")},
		{"longer than the column", strings.Repeat("rcnry body ", 7000), 65535, 65535},
		{"cut to a short column", strings.Repeat("è", 20), 20, 20},
	} {
		t.Run(c.name, func(t *testing.T) {
			v := g.Filler(c.orig, c.limit)
			if len(v) != c.want {
				t.Errorf("filler of %d bytes, want %d", len(v), c.want)
			}
			if !form.MatchString(v) {
				t.Errorf("%.80q is not ASCII filler words that start with a letter", v)
			}
		})
	}
}

// M-004.AC-01 (supersedes M-003.AC-02 and M-003.AC-05; D-07), edges: an IPv6 original gets an IPv6
// address of 2001:db8::/32 that fits the 30 characters of
// registration_log's IP column, an IPv4 original an address of the
// three IPv4 ranges, and an IPv6 original in a column too short for an
// IPv6 address an IPv4 one.
func TestIPStaysInTheDocumentationRangesOfItsFamily(t *testing.T) {
	ip4 := []netip.Prefix{
		netip.MustParsePrefix("192.0.2.0/24"),
		netip.MustParsePrefix("198.51.100.0/24"),
		netip.MustParsePrefix("203.0.113.0/24"),
	}
	in4 := func(a netip.Addr) bool {
		return a.Is4() && slices.ContainsFunc(ip4, func(p netip.Prefix) bool { return p.Contains(a) })
	}
	ip6 := netip.MustParsePrefix("2001:db8::/32")
	g := newGenerator(t, "pseudo ip", pseudo.Realistic)
	for i := range 2000 {
		for _, c := range []struct {
			orig  string
			limit int
			ok    func(netip.Addr) bool
			want  string
		}{
			{fmt.Sprintf("2a02:%x:ffff:ffff:ffff:ffff:ffff:%x", i, i), 30, func(a netip.Addr) bool { return a.Is6() && ip6.Contains(a) }, "IPv6 in 2001:db8::/32"},
			{fmt.Sprintf("10.%d.%d.%d", i%256, i/256, i%7), 15, in4, "IPv4 of the D-07 ranges"},
			{fmt.Sprintf("fd00:%x::1", i), 15, in4, "IPv4 of the D-07 ranges"},
		} {
			v, err := g.IP(c.orig, c.limit)
			if err != nil {
				t.Fatalf("IP(%q, %d): %v", c.orig, c.limit, err)
			}
			a, err := netip.ParseAddr(v)
			if err != nil || !c.ok(a) || len(v) > c.limit {
				t.Fatalf("IP(%q, %d) = %q, want an %s of at most %d characters", c.orig, c.limit, v, c.want, c.limit)
			}
		}
	}
}
