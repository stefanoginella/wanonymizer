package sweep_test

import (
	"net/netip"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/pseudo"
	"github.com/stefanoginella/wanonymizer/internal/sweep"
	"github.com/stefanoginella/wanonymizer/internal/testutil"
)

// The public API that these tests define (M-004 plan, Approach and
// T-02):
//
//	type Counts struct {
//		Email, Phone, IP, Token, KnownUser, NameHint int // values changed, per detector
//	}
//	type Sweeper struct{ ... }
//	func New(gen *pseudo.Generator) *Sweeper
//	func (s *Sweeper) Value(value, name string, limit int) (string, Counts)
//	func NameHints() []string
//
// Value sweeps one string value: the value's column, key, or field name
// (empty for none, as for a value that a rule keeps), and its column's
// declared length in characters (0 for none). It returns the new value,
// with every byte that no detector changes as it is, and how many values
// each detector changed in it. Every replacement comes from gen, the only
// holder of the run key. NameHints is the name-hint list of D-04, the
// one that docs/sweep.md prints.

// The canary of the values that a detector must replace or cut out.
const swept = "scnry"

func newSweeper(t *testing.T, style pseudo.Style, seed string) (*sweep.Sweeper, *pseudo.Generator) {
	t.Helper()
	gen, err := pseudo.New(testutil.SeededReader(seed), style, pseudo.LocaleEN)
	if err != nil {
		t.Fatal(err)
	}
	return sweep.New(gen), gen
}

// emailRule returns the replacement that the email rule gives the
// original in the run of gen (M-002 D-10).
func emailRule(t *testing.T, gen *pseudo.Generator, orig string) string {
	t.Helper()
	u, err := gen.User(pseudo.Original{Email: orig}, pseudo.Lengths{})
	if err != nil {
		t.Fatal(err)
	}
	return u.Email
}

var styles = []struct {
	name  string
	style pseudo.Style
	email *regexp.Regexp
}{
	{"realistic", pseudo.Realistic, testutil.ReRealisticEmail},
	{"synthetic", pseudo.Synthetic, regexp.MustCompile(`^user-[a-z2-7]{4,}@example\.com$`)},
}

// M-004.AC-02 (D-10): an email at any other domain, alone or inside
// text, holds the email rule's replacement of the same address compared
// without case, in the run's style; two addresses in one value are both
// replaced, and only the email detector counts; every other byte stays.
func TestSweepReplacesAnEmailWithTheReplacementThatTheSameAddressGetsEverywhere(t *testing.T) {
	for _, st := range styles {
		t.Run(st.name, func(t *testing.T) {
			s, gen := newSweeper(t, st.style, "emails "+st.name)
			want := emailRule(t, gen, "jane.scnry@scnry-shop.com")
			if !st.email.MatchString(want) {
				t.Fatalf("the email rule gave %q, not the %s form", want, st.name)
			}
			for _, orig := range []string{"jane.scnry@scnry-shop.com", "Jane.Scnry@SCNRY-Shop.COM"} {
				got, c := s.Value(orig, "", 0)
				if got != want || c != (sweep.Counts{Email: 1}) {
					t.Errorf("Value(%q) = %q, %+v; want %q, 1 email", orig, got, c, want)
				}
			}
			got, c := s.Value("Write to Jane.Scnry@scnry-shop.com, or to bo+news@scnry-mail.it.", "", 0)
			other := emailRule(t, gen, "bo+news@scnry-mail.it")
			if wantText := "Write to " + want + ", or to " + other + "."; got != wantText || c.Email == 0 || c != (sweep.Counts{Email: c.Email}) {
				t.Errorf("in text: %q, %+v; want %q, emails counted and nothing else", got, c, wantText)
			}
			if other == want {
				t.Errorf("two addresses got one replacement %q", want)
			}
		})
	}
}

// M-004.AC-02 (D-10): the addresses at the reserved domains of RFC 2606
// stay, alone and inside text, and nothing is counted.
func TestSweepKeepsEmailsAtTheReservedDomains(t *testing.T) {
	s, _ := newSweeper(t, pseudo.Realistic, "reserved")
	for _, v := range []string{
		"someone@example.com", "a.b@example.net", "x@example.org", "Info@Shop.Example.COM",
		"jane@mail.test", "bo@site.example", "no-reply@host.invalid", "dev@app.localhost",
		"Mail jane@mail.test or x@example.org today",
	} {
		if got, c := s.Value(v, "", 0); got != v || c != (sweep.Counts{}) {
			t.Errorf("Value(%q) = %q, %+v; want it as it is, nothing counted", v, got, c)
		}
	}
}

// phones are numbers of D-05: with + and 00, and the national forms of
// each region, as libphonenumber's example numbers and the fictional
// ranges write them.
var phones = []string{
	"+39 312 345 6789", "0039 312 345 6789", "+1 201-555-0123", "+44 20 7946 0123", "0044 20 7946 0123",
	"(201) 555-0123",  // US
	"(506) 234-5678",  // CA
	"020 7946 0123",   // GB
	"085 012 3456",    // IE
	"030 123456",      // DE
	"01 23 45 67 89",  // FR
	"312 345 6789",    // IT
	"612 34 56 78",    // ES
	"010 123 4567",    // NL
	"0450 00 12 34",   // BE
	"078 123 45 67",   // CH
	"0664 123456",     // AT
	"0412 345 678",    // AU
	"(11) 96123-4567", // BR
	"081234 56789",    // IN
}

// samePhoneShape reports why got is not a number of D-06 for orig, or "".
func samePhoneShape(got, orig string) string {
	if len(got) != len(orig) {
		return "another length"
	}
	if got == orig {
		return "the original"
	}
	for i := 0; i < len(orig); i++ {
		d := orig[i] >= '0' && orig[i] <= '9'
		if d && (got[i] < '0' || got[i] > '9') || !d && got[i] != orig[i] {
			return "another shape"
		}
	}
	for _, p := range []string{"+39 ", "0039 ", "+1 ", "+44 ", "0044 "} {
		if strings.HasPrefix(orig, p) && !strings.HasPrefix(got, p) {
			return "another country code"
		}
	}
	return ""
}

// M-004.AC-02 (D-05, D-06): a phone number with + or 00, or in the
// national form of a D-05 region, alone and inside text, holds a number
// with its +, country code, separators, and length, other digits, the
// same for the same number in a run.
func TestSweepReplacesPhoneNumbersWithNumbersOfTheSameShape(t *testing.T) {
	s, _ := newSweeper(t, pseudo.Realistic, "phones")
	for _, orig := range phones {
		got, c := s.Value(orig, "", 0)
		if why := samePhoneShape(got, orig); why != "" || c != (sweep.Counts{Phone: 1}) {
			t.Errorf("Value(%q) = %q (%s), %+v; want a number of the same shape, 1 phone", orig, got, why, c)
			continue
		}
		again, _ := s.Value(orig, "", 0)
		inText, c := s.Value("Call "+orig+" now.", "", 0)
		if again != got || inText != "Call "+got+" now." || c != (sweep.Counts{Phone: 1}) {
			t.Errorf("%q: again %q, in text %q (%+v); want %q both times", orig, again, inText, c, got)
		}
	}
}

// M-010.AC-05 (D-01), M-004.AC-02 (D-07): a public IPv4 or IPv6
// address, alone and inside text, holds the IP rule's replacement of the
// same address, in its family: an IPv4 address of 240.0.0.0/4, an IPv6
// address of the documentation range 2001:db8::/32.
func TestSweepReplacesPublicIPAddressesWithAddressesOfTheirFamilysRange(t *testing.T) {
	pool4 := netip.MustParsePrefix("240.0.0.0/4")
	doc6 := netip.MustParsePrefix("2001:db8::/32")
	s, gen := newSweeper(t, pseudo.Realistic, "ips")
	for _, orig := range []string{"93.184.216.34", "8.8.4.4", "151.101.1.69", "2a00:1450:4001:82a::200e", "2606:4700::6810:84e5"} {
		want, err := gen.IP(orig, 0)
		if err != nil {
			t.Fatal(err)
		}
		a, err := netip.ParseAddr(want)
		in := err == nil && (a.Is4() && pool4.Contains(a) || a.Is6() && doc6.Contains(a))
		if !in || a.Is4() != strings.Contains(orig, ".") {
			t.Fatalf("the IP rule gave %q for %q, not an address of its family's range", want, orig)
		}
		if got, c := s.Value(orig, "", 0); got != want || c != (sweep.Counts{IP: 1}) {
			t.Errorf("Value(%q) = %q, %+v; want %q, 1 IP", orig, got, c, want)
		}
		if got, c := s.Value("login from "+orig+" at noon", "", 0); got != "login from "+want+" at noon" || c != (sweep.Counts{IP: 1}) {
			t.Errorf("in text: %q, %+v; want the address %q in its place, 1 IP", got, c, want)
		}
	}
}

// M-004.AC-02 (D-07): loopback, private, link-local, unspecified, and
// documentation addresses stay, alone and inside text.
func TestSweepKeepsLocalPrivateAndDocumentationAddresses(t *testing.T) {
	s, _ := newSweeper(t, pseudo.Realistic, "kept ips")
	for _, v := range []string{
		"127.0.0.1", "10.1.2.3", "172.16.5.4", "192.168.1.10", "169.254.1.1", "0.0.0.0",
		"192.0.2.10", "198.51.100.7", "203.0.113.9",
		"::1", "fe80::1", "fd00:1234::abcd", "::", "2001:db8::5",
		"redis at 127.0.0.1:6379 and smtp at 192.168.1.10",
	} {
		if got, c := s.Value(v, "", 0); got != v || c != (sweep.Counts{}) {
			t.Errorf("Value(%q) = %q, %+v; want it as it is", v, got, c)
		}
	}
}

// tokens are synthetic keys of the provider families of D-08, built from
// their parts so that no whole one sits in the repository; each matches
// its Betterleaks v1.10.1 rule (D-11) and passes its entropy filter.
var tokens = map[string]string{
	"Stripe":    "sk_" + "test_" + "FakeScnryEq9K1lT2VNjfYGvf0ho82ReC",
	"GitHub":    "ghp_" + "FakeScnrymvK9Q6A7QEWqayCOv4cxGjEXw1n",
	"AWS":       "AKIA" + "SCNRYFAKEQD2U3BP",
	"Slack":     "xoxb-" + "1234567890-9876543210-FakeScnryybdE5yyKmUKZEF4C",
	"Google":    "AIza" + "FakeScnry0seEPXkehSgVr_-12_VSDdX1OM",
	"SendGrid":  "SG." + "FakeScnryCGpVefAe7okdbQXENu13KMjX74bWVcltGGvFV2QjaqDaBiOC97OH0NzYB",
	"Brevo":     "xkeysib-" + "583e9f75b6e106c2bc9446cf20a275697a08bf9142b2c7fb3603605e84580c9e-FakeScnrykp6C7qu",
	"OpenAI":    "sk-" + "FakeScnrybxcn4P3QHLL" + "T3BlbkFJ" + "Vd6mmkK5UWitz6BZpeER",
	"Anthropic": "sk-ant-" + "api03-" + "FakeScnryFwLG4isHJlI2kbEniuurw8bFW5MCgcAxahrcdvObWdE687fKCVo93wgpTVhoN8lwI5we0-4j-o7ZHEK6epXEAA",
	"JWT": "ey" + "JhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9" + ".eyJzdWIiOiJzY25yeS1mYWtlLXVzZXIiLCJpYXQiOjE3MDAwMDAwMDB9" +
		".f2BsVPKDcsAlnL2q0EyGhf1ugFtEtmcp4UpbHo67Gef",
	"PEM": "-----BEGIN " + "PRIVATE KEY-----\nFakeScnryEqS3Oh5tQje2hZhAgcyyltPyeyUBPCtE6LwcDDkFZTlK4LnkOONFZQ6\n" +
		"lQiFbtDMPY2nAAZK9RyCMzy97H75sVs0iZieR8K2bq2L8G62WRxMO1ZguvNbJu2k\n-----END " + "PRIVATE KEY-----",
}

// M-004.AC-02 (D-08, D-11): a token of each provider family is cut out
// of the text around it, every other byte kept, and a value that is all
// token is empty.
func TestSweepCutsOutATokenOfEachProviderFamily(t *testing.T) {
	s, _ := newSweeper(t, pseudo.Realistic, "tokens")
	for family, tok := range tokens {
		if got, c := s.Value(tok, "", 0); got != "" || c != (sweep.Counts{Token: 1}) {
			t.Errorf("%s: the whole-token value gave %q, %+v; want empty, 1 token", family, got, c)
		}
		if got, c := s.Value("the key is "+tok+" and more", "", 0); got != "the key is  and more" || c != (sweep.Counts{Token: 1}) {
			t.Errorf("%s: in text %q, %+v; want the token cut out, 1 token", family, got, c)
		}
	}
}

// M-004.AC-02 (D-05, D-07, D-08): values that only look like data stay,
// alone and inside text: four-part version numbers under a name that
// holds version and after a v, order IDs, Unix timestamps, dates,
// prices, ZIP and ZIP+4 codes, a UUID, MD5 and SHA-1 digests, a
// WordPress nonce, and phpass and bcrypt password hashes.
func TestSweepKeepsValuesThatOnlyLookLikeData(t *testing.T) {
	s, _ := newSweeper(t, pseudo.Realistic, "look alikes")
	if got, c := s.Value("4.2.1.0", "my_plugin_version", 0); got != "4.2.1.0" || c != (sweep.Counts{}) {
		t.Errorf("4.2.1.0 under my_plugin_version: %q, %+v; want it as it is", got, c)
	}
	for _, v := range []string{
		"v1.2.3.4", "Order #10234", "ORD-58213", "1700000000", "1716000000", "1764547200", "2026-11-30", "30/11/2026", "2026-11-30 10:00:00",
		"€1,234.56", "$ 19.99", "1.299,00 EUR", "90210", "90210-1234",
		"550e8400-e29b-41d4-a716-446655440000",
		"d41d8cd98f00b204e9800998ecf8427e", "da39a3ee5e6b4b0d3255bfef95601890afd80709",
		"a1b2c3d4e5",
		"$P$BkM3Z9qL2x7Yw4Rn8Tc1Vb6Hd5Fg0Js.",
		"$2y$10$abcdefghijklmnopqrstuv0123456789ABCDEFGHIJKLMNOPQRSTU",
		"$wp$2y$10$abcdefghijklmnopqrstuv0123456789ABCDEFGHIJKLMNOPQRSTU",
	} {
		for _, text := range []string{v, "see " + v + " here"} {
			if got, c := s.Value(text, "", 0); got != text || c != (sweep.Counts{}) {
				t.Errorf("Value(%q) = %q, %+v; want it as it is", text, got, c)
			}
		}
	}
	// The same four parts are an address under a name with no version.
	if got, c := s.Value("4.2.1.0", "last_seen_from", 0); got == "4.2.1.0" || c != (sweep.Counts{IP: 1}) {
		t.Errorf("4.2.1.0 under last_seen_from: %q, %+v; want a documentation address, 1 IP", got, c)
	}
}

// M-004.AC-02, edge: a replacement longer than its column's declared
// length is cut to fit it.
func TestSweepCutsAReplacementToTheDeclaredLength(t *testing.T) {
	s, _ := newSweeper(t, pseudo.Realistic, "cut")
	got, c := s.Value("a@scnry-mail.it", "", 20)
	if got == "" || len(got) > 20 || strings.Contains(got, swept) || c != (sweep.Counts{Email: 1}) {
		t.Errorf("an email in a varchar(20): %q (%d characters), %+v; want a replacement of at most 20, 1 email", got, len(got), c)
	}
}

// hinted is one field of plugin data with a name of the name-hint list
// and a value that no value detector matches.
type hinted struct {
	name, value string
	check       func(t *testing.T, gen *pseudo.Generator, st pseudo.Style, got string) string
}

func nameForm(realistic func(string) bool, synthetic string) func(*testing.T, *pseudo.Generator, pseudo.Style, string) string {
	syn := regexp.MustCompile(synthetic)
	return func(_ *testing.T, _ *pseudo.Generator, st pseudo.Style, got string) string {
		if st == pseudo.Synthetic && !syn.MatchString(got) || st == pseudo.Realistic && !realistic(got) {
			return "not a name of the style"
		}
		return ""
	}
}

func emptied(_ *testing.T, _ *pseudo.Generator, _ pseudo.Style, got string) string {
	if got != "" {
		return "not empty"
	}
	return ""
}

// The realistic names of the default locale, en, as the sweep gives them
// before the run writes them in its charset: UTF-8 (M-010.AC-01).
var (
	isGivenName   = func(v string) bool { return testutil.GivenNameOf(testutil.LocaleEN, v, testutil.CharsetUTF8) }
	isLastName    = func(v string) bool { return testutil.LastNameOf(testutil.LocaleEN, v, testutil.CharsetUTF8) }
	isDisplayName = func(v string) bool { return testutil.DisplayNameOf(testutil.LocaleEN, v, testutil.CharsetUTF8) }
)

var hints = []hinted{
	{"billing_first_name", "Scnry Mario", nameForm(isGivenName, `^User$`)},
	{"billingLastName", "Scnry Rossi", nameForm(isLastName, `^[a-z2-7]{4,}$`)},
	{"full_name", "Scnry Mario Rossi", nameForm(isDisplayName, `^User [a-z2-7]{4,}$`)},
	{"contact_email", "Scnry Mario", func(t *testing.T, gen *pseudo.Generator, _ pseudo.Style, got string) string {
		if want := emailRule(t, gen, "Scnry Mario"); got != want {
			return "not the email rule's " + want
		}
		return ""
	}},
	{"billing_phone", "5550100", phoneHint},
	{"billingPhone", "5550100", phoneHint},
	{"client_ip", "n/a", func(_ *testing.T, _ *pseudo.Generator, _ pseudo.Style, got string) string {
		if !isReplacementAddr(got) {
			return "not an address of 240.0.0.0/4 or 2001:db8::/32"
		}
		return ""
	}},
	{"smtp_password", "Scnry-pass-77", emptied},
	{"client_secret", "Scnry-secret-77", emptied},
	{"access_token", "Scnry-token-77", emptied},
	{"api_key", "Scnry-key-77", emptied},
	{"street", "Via Scnry 1", emptied},
	{"city", "Scnryville", emptied},
	{"postcode", "20121", emptied},
	{"birth_date", "1980-01-31", emptied},
}

func phoneHint(_ *testing.T, _ *pseudo.Generator, _ pseudo.Style, got string) string {
	if why := samePhoneShape(got, "5550100"); why != "" {
		return "not a number of D-06: " + why
	}
	return ""
}

// Q-019.AC-01 (supersedes M-004.AC-04) (M-004 D-04): a field whose name
// is on the name-hint list, as whole words split at _, -, ., and case
// changes, holds its kind's replacement for a value that has not the
// form of a setting: a name of the style for a first, last, or full
// name, the email rule's replacement, a number of D-06 for a phone
// written as digits only, a documentation address for an IP, and an
// empty value for a password, secret, token, or API key and for an
// address part.
func TestSweepGivesANameHintedFieldItsKindsReplacement(t *testing.T) {
	for _, st := range styles {
		t.Run(st.name, func(t *testing.T) {
			s, gen := newSweeper(t, st.style, "hints "+st.name)
			for _, h := range hints {
				got, c := s.Value(h.value, h.name, 0)
				if why := h.check(t, gen, st.style, got); why != "" || c != (sweep.Counts{NameHint: 1}) {
					t.Errorf("%s = %q: %q (%s), %+v; want its kind's replacement, 1 name hint", h.name, h.value, got, why, c)
				}
				if strings.Contains(strings.ToLower(got), swept) {
					t.Errorf("%s: %q holds the original", h.name, got)
				}
			}
		})
	}
}

// Q-019.AC-01 (supersedes M-004.AC-04) (M-004 D-04), edges: a hint is a
// whole word of the name, so telephone_id is no IP field and zip_file
// no address part; a value with no name keeps its bytes.
func TestSweepMatchesNameHintsAsWholeWordsOnly(t *testing.T) {
	s, _ := newSweeper(t, pseudo.Realistic, "hint words")
	if got, c := s.Value("Kcnry-77", "telephone_id", 0); c.IP != 0 || isAddr(got) {
		t.Errorf("telephone_id = Kcnry-77 gave %q, %+v: ip is not a word of the name", got, c)
	}
	for _, f := range [][2]string{{"zip_file", "backup-2026.zip"}, {"", "Scnry Mario"}} {
		if got, c := s.Value(f[1], f[0], 0); got != f[1] || c != (sweep.Counts{}) {
			t.Errorf("%q = %q: %q, %+v; want it as it is", f[0], f[1], got, c)
		}
	}
}

func isAddr(s string) bool {
	_, err := netip.ParseAddr(s)
	return err == nil
}

// reHeading is a Markdown heading line.
var reHeading = regexp.MustCompile(`^(#{1,6}) `)

// Q-019.AC-01 (supersedes M-004.AC-04) (M-004 D-04): the name-hint list
// of docs/sweep.md, the code spans of the section whose heading says
// name hint, is the list that the sweep uses, no name more or less.
func TestNameHintsAreTheListThatTheDocsName(t *testing.T) {
	doc, err := os.ReadFile(filepath.Join("..", "..", "docs", "sweep.md"))
	if err != nil {
		t.Fatal(err)
	}
	var section []string
	level := 0
	for _, line := range strings.Split(string(doc), "\n") {
		m := reHeading.FindStringSubmatch(line)
		switch {
		case m != nil && level == 0 && strings.Contains(strings.ToLower(line), "name hint"):
			level = len(m[1])
		case m != nil && level > 0 && len(m[1]) <= level:
			level = -1
		case level > 0:
			section = append(section, line)
		}
	}
	if len(section) == 0 {
		t.Fatal("docs/sweep.md has no section whose heading says name hint")
	}
	var listed []string
	for _, m := range regexp.MustCompile("`([^`]+)`").FindAllStringSubmatch(strings.Join(section, "\n"), -1) {
		listed = append(listed, m[1])
	}
	code := sweep.NameHints()
	if len(code) == 0 {
		t.Fatal("NameHints is empty")
	}
	slices.Sort(listed)
	listed = slices.Compact(listed)
	sorted := slices.Sorted(slices.Values(code))
	if !slices.Equal(listed, sorted) {
		t.Errorf("the name hints of docs/sweep.md %q differ from the sweep's %q", listed, sorted)
	}
}
