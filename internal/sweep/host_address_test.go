package sweep_test

import (
	"net/netip"
	"strings"
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/pseudo"
	"github.com/stefanoginella/wanonymizer/internal/sweep"
)

// plainForm returns the replacement that the plain address orig gets in
// the run of gen.
func plainForm(t *testing.T, gen *pseudo.Generator, orig string) string {
	t.Helper()
	v, err := gen.IP(orig, 0)
	if err != nil {
		t.Fatal(err)
	}
	return v
}

// hostForm returns plainForm as a host name holds it.
func hostForm(t *testing.T, gen *pseudo.Generator, orig string) string {
	t.Helper()
	return strings.NewReplacer(".", "-", ":", "-").Replace(plainForm(t, gen, orig))
}

// Q-021.AC-05 (D-05, D-06): the public address of a host name gets its
// replacement and every other byte stays, in the forms that the AC test
// does not hold: what can come before the address and after the domain,
// and the domains that are also a file type. {4} and {6} are the
// addresses 81.2.69.142 and 2a00:1450:4001:82a::200e.
func TestSweepFindsTheAddressOfAHostNameInEachForm(t *testing.T) {
	s, gen := newSweeper(t, pseudo.Realistic, "host name forms")
	new4, new6 := hostForm(t, gen, "81.2.69.142"), hostForm(t, gen, "2a00:1450:4001:82a::200e")
	for _, c := range []struct{ value, name string }{
		{"ip{4}.example.net", ""},
		{"HOST-{4}.EXAMPLE.NET", ""},
		{"host-5-{4}.example.net", ""},
		{"2026-12-25-{4}.example.net", ""},
		{"{4}.{4}.example.net", ""},
		{"ftp://ada@{4}.example.net:8080/a.jpg", ""},
		{"[{4}.example.net]", ""},
		{"from {4}.example.net. Then", ""},
		{"{4}.example.net-login", ""},
		{"https://example.net/{4}.example.net/", ""},
		{"{4}.dsl.example.pl", ""},
		{"{4}.dsl.example.md", ""},
		{"{4}.dsl.example.AI", ""},
		{"{4}.dsl.example.ps", ""},
		{"{4}.dsl.example.mobi", ""},
		{"{4}.example.xn--p1ai", ""},
		{"{4}.example.net", "server_version"},
		{"ip{6}.example.net", ""},
		{"node{6}.example.net", ""},
		{"%2F{6}.example.net", ""},
		{"host--{6}.example.net", ""},
	} {
		want := strings.NewReplacer("{4}", new4, "{6}", new6).Replace(c.value)
		for _, six := range []string{"2a00-1450-4001-82a--200e", "2A00-1450-4001-082A-0-0-0-200E"} {
			if strings.HasPrefix(c.value, "host--{6}") && strings.Contains(six, "--") {
				continue // two double hyphens
			}
			v := strings.NewReplacer("{4}", "81-2-69-142", "{6}", six).Replace(c.value)
			if got, n := s.Value(v, c.name, 0); got != want || n != (sweep.Counts{IP: 1}) {
				t.Errorf("Value(%q, %q) = %q, %+v; want %q, 1 IP", v, c.name, got, n, want)
			}
		}
	}
}

// Q-021.AC-05 (D-06): text with a similar form stays, and so do the
// replacements of an earlier run. The phone detector finds a number with a
// + next to a private address and changes no digit of the address.
func TestSweepKeepsWhatOnlyLooksLikeAnAddressInAHostName(t *testing.T) {
	s, gen := newSweeper(t, pseudo.Realistic, "host name lookalikes")
	for _, v := range []string{
		"a--b.example.com",
		"cafe--bed.example.com",
		"12024--1.example.com",
		"1381-2-69-142.example.net",
		"81-2-69--142.example.net",
		"550e8400-e29b-41d4-a716-446655440000.example.net",
		"81-2-69-142.min.map",
		"81-2-69-142.inc.php",
		"81-2-69-142.icons.woff",
		"81-2-69-142.min.js?ver=5",
		"81-2-69-142.min.js-extra",
		"81-2-69-142.min.woff2",
		"81-2-69-142.example.1",
		"81-2-69-142.2.2026-11-30",
		"81-2-69-142.example.net.log",
		"81-2-69-142.example.net.log.2",
		"81-2-69-142.my_photo.jpg",
		"81-2-69-142.b\u00fccher.pdf",
		"https://example.net/a-81-2-69-142.jpg",
		"https://example.net/a-81-2-69-142.min.css",
		"host-" + hostForm(t, gen, "81.2.69.142") + ".example.net",
		"host-" + hostForm(t, gen, "2a00:1450::1") + ".example.net",
	} {
		if got, n := s.Value(v, "", 0); got != v || n != (sweep.Counts{}) {
			t.Errorf("Value(%q) = %q, %+v; want it as it is", v, got, n)
		}
	}
	const phone, host = "+1 202-555-0199", "10-62-92-49.example.net"
	want, _ := s.Value(phone, "", 0)
	if want == phone {
		t.Fatalf("the phone number %q stays", phone)
	}
	for _, c := range [][2]string{{phone + " " + host, want + " " + host}, {host + " " + phone, host + " " + want}} {
		if got, n := s.Value(c[0], "", 0); got != c[1] || n != (sweep.Counts{Phone: 1}) {
			t.Errorf("Value(%q) = %q, %+v; want %q, 1 phone", c[0], got, n, c[1])
		}
	}
}

// Q-021.AC-05 (M-004 D-29, M-010 D-21): a UNIQUE column stays unique
// when two host names differ only in the form of one address, and
// when a host name already holds the address that an earlier one got.
func TestSweepKeepsTheHostNamesOfAUniqueColumnDistinct(t *testing.T) {
	s, _ := newSweeper(t, pseudo.Realistic, "unique host names")
	f := sweep.Field{Path: []string{"entry"}, Unique: true}
	first, _ := s.Sweep("81-2-69-142.example.net", f)
	seen := map[string]string{}
	for _, v := range []string{
		"81-2-69-142.example.net",
		"081-002-069-142.example.net",
		first,
		"2a00-1450-4001-82a--200e.example.net",
		"2a00-1450-4001-82a-0-0-0-200e.example.net",
		"2a00-1450-4001-082a-0000-0000-0000-200e.example.net",
	} {
		got, n := s.Sweep(v, f)
		if n != (sweep.Counts{IP: 1}) || !strings.HasSuffix(got, ".example.net") {
			t.Errorf("Sweep(%q) = %q, %+v; want a new address, 1 IP", v, got, n)
		}
		if prev, ok := seen[got]; ok {
			t.Errorf("%q and %q both got %q", prev, v, got)
		}
		seen[got] = v
	}
}

// Q-021.AC-05: the new address fits what the column's length leaves, or
// is left out as a plain one is, and an entry of the never list keeps
// the form that it is written in.
func TestSweepFitsAndKeepsTheAddressOfAHostNameAsAPlainOne(t *testing.T) {
	s, _ := newSweeper(t, pseudo.Realistic, "host name limits")
	const rest = "a-.example.net"
	for _, c := range []struct{ addr, plain string }{
		{"81-2-69-142", "81.2.69.142"},
		{"2a00-1450-4001-82a--200e", "2a00:1450:4001:82a::200e"},
	} {
		for _, room := range []int{8, 9, 15, 28, 29} {
			plain, _ := s.Value(c.plain, "", room)
			if a, err := netip.ParseAddr(plain); (err != nil || len(plain) > room) && plain != "" {
				t.Fatalf("Value(%q) in %d characters = %q (%v)", c.plain, room, plain, a)
			}
			want := "a-" + strings.NewReplacer(".", "-", ":", "-").Replace(plain) + ".example.net"
			if got, _ := s.Value("a-"+c.addr+".example.net", "", len(rest)+room); got != want {
				t.Errorf("%s with room for %d characters: %q, want %q", c.addr, room, got, want)
			}
		}
	}
	s.Never([]string{"81.2.69.142", "93-184-216-34"})
	if got, n := s.Value("81-2-69-142.example.net", "", 0); strings.Contains(got, "81-2-69-142") || n != (sweep.Counts{IP: 1}) {
		t.Errorf("with the entry 81.2.69.142: %q, %+v; want a new address", got, n)
	}
	const kept = "93-184-216-34.example.net"
	if got, n := s.Value(kept, "", 0); got != kept || n != (sweep.Counts{Never: 1}) {
		t.Errorf("with the entry 93-184-216-34: %q, %+v; want %q", got, n, kept)
	}
}
