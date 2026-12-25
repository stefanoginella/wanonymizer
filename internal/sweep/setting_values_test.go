package sweep_test

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/pseudo"
	"github.com/stefanoginella/wanonymizer/internal/sweep"
	"github.com/stefanoginella/wanonymizer/internal/testutil"
)

// hintedName is a name of one kind of hint, and why got is not what that
// hint gives orig in the realistic style, or "".
type hintedName struct {
	kind, name string
	check      func(t *testing.T, gen *pseudo.Generator, orig, got string) string
}

func isName(of func(string) bool) func(*testing.T, *pseudo.Generator, string, string) string {
	return func(_ *testing.T, _ *pseudo.Generator, _, got string) string {
		if !of(got) {
			return "not a name of the locale"
		}
		return ""
	}
}

func isEmptied(_ *testing.T, _ *pseudo.Generator, _, got string) string {
	if got != "" {
		return "not empty"
	}
	return ""
}

var (
	emailHint = hintedName{"email", "contact_email", func(t *testing.T, gen *pseudo.Generator, orig, got string) string {
		if want := emailRule(t, gen, orig); got != want {
			return "not the email rule's " + want
		}
		return ""
	}}
	ipHint = hintedName{"IP", "client_ip", func(_ *testing.T, _ *pseudo.Generator, _, got string) string {
		if !isReplacementAddr(got) {
			return "not an address of 240.0.0.0/4 or 2001:db8::/32"
		}
		return ""
	}}
	secretHint    = hintedName{"secret", "api_token", isEmptied}
	addressHint   = hintedName{"address part", "city", isEmptied}
	firstNameHint = hintedName{"first name", "first_name", isName(isGivenName)}
	otherNames    = []hintedName{
		{"last name", "last_name", isName(isLastName)},
		{"full name", "full_name", isName(isDisplayName)},
	}
	phoneName = hintedName{"phone", "billing_phone", func(_ *testing.T, _ *pseudo.Generator, orig, got string) string {
		return samePhoneShape(got, orig)
	}}
	// noPhone holds a name of each kind of hint but phone, which replaces
	// only the digits of a value.
	noPhone = append([]hintedName{secretHint, addressHint, emailHint, ipHint, firstNameHint}, otherNames...)
)

// hintPaths are the paths at which the hint of name covers a value: its
// own name, an element of a list under it, and a field with no hint of
// its own under it.
func hintPaths(name string) [][]string {
	return [][]string{{name}, {"acme_box", name, "0"}, {name, "acme_note"}}
}

// checkKept fails when the hint of h changes value at one of its paths,
// in a UNIQUE column or not, or counts it as changed.
func checkKept(t *testing.T, s *sweep.Sweeper, h hintedName, value string) {
	t.Helper()
	for _, path := range hintPaths(h.name) {
		for _, unique := range []bool{false, true} {
			if got, c := s.Sweep(value, sweep.Field{Path: path, Unique: unique}); got != value || c != (sweep.Counts{}) {
				t.Errorf("%q at %v (%s hint, unique %v): %q, %+v; want it as it is, nothing counted", value, path, h.kind, unique, got, c)
			}
		}
	}
}

// checkReplaced fails when value does not get the replacement of the hint
// of h at one of its paths.
func checkReplaced(t *testing.T, s *sweep.Sweeper, gen *pseudo.Generator, h hintedName, value string) {
	t.Helper()
	for _, path := range hintPaths(h.name) {
		got, c := s.Sweep(value, sweep.Field{Path: path})
		if why := h.check(t, gen, value, got); why != "" || c == (sweep.Counts{}) {
			t.Errorf("%q at %v (%s hint): %q (%s), %+v; want the hint's replacement, counted", value, path, h.kind, got, why, c)
		}
	}
}

// Q-019.AC-01 (supersedes M-004.AC-04; D-02, D-05): each of the eight
// flags stays as it is under a hint of every kind, also under an outer
// name with the hint and in a UNIQUE column, and is not counted; a flag
// in another case, with a space around it, or inside a longer text gets
// the replacement of the hint's kind, as No and On are surnames too.
func TestSweepKeepsAFlagUnderEveryNameHint(t *testing.T) {
	s, gen := newSweeper(t, pseudo.Realistic, "flags")
	for _, flag := range []string{"yes", "no", "on", "off", "true", "false", "0", "1"} {
		for _, h := range append(slices.Clone(noPhone), phoneName) {
			checkKept(t, s, h, flag)
		}
	}
	for _, v := range []string{"Yes", "No", "ON", "True", " yes", "yes ", "yes, daily", "no thanks", "1 2"} {
		for _, h := range noPhone {
			checkReplaced(t, s, gen, h, v)
		}
	}
	for _, v := range []string{" 1", "1 0"} {
		checkReplaced(t, s, gen, phoneName, v)
	}
}

// Q-019.AC-01 (supersedes M-004.AC-04; D-01, D-05, D-06): a setting word,
// a number of 1 to 5 digits, and a placeholder, one name in single or
// double braces, stay under an email or IP hint when they are the whole
// value, and are not counted; every other value there is replaced: a
// longer number, a word in another case, a longer text that holds such a
// form, a placeholder that holds an address or a space, a name, and a
// hash of an address.
func TestSweepKeepsTheFormsOfASettingUnderAnEmailOrIPHint(t *testing.T) {
	s, gen := newSweeper(t, pseudo.Realistic, "setting forms")
	for _, h := range []hintedName{emailHint, ipHint} {
		for _, v := range []string{
			"weekly", "none", "7", "42", "10234", "00012",
			"{admin_email}", "{{admin_email}}", "{user:email-1}", "{{contact.email}}", "{a}",
		} {
			checkKept(t, s, h, v)
		}
		for _, v := range []string{
			"123456", "1764547200", "10 23",
			"Weekly", " weekly", "none ", "weekly none", "weekly, to Mario",
			"{admin_email} ", "Mail {admin_email}", "{admin_email},{user_email}", "{jo@scnry-mail.it}", "{Scnry Mario}",
			"{1scnry}", "{_scnry}", "{}", "{{scnry}", "{scnry}}", "{scnry", "{{{scnry}}}", "[scnry]", "%scnry%",
			"Scnry Mario", "scnry", "5f4dcc3b5aa765d61d8327deb882cf99",
		} {
			checkReplaced(t, s, gen, h, v)
		}
	}
}

// Q-019.AC-01 (supersedes M-004.AC-04; D-01), edge: a setting word, a
// short number, and a placeholder stay only under an email or IP hint:
// under each other kind they still get its replacement.
func TestSweepReplacesTheFormsOfASettingUnderEveryOtherHint(t *testing.T) {
	s, gen := newSweeper(t, pseudo.Realistic, "other hints")
	checkKept(t, s, emailHint, "weekly") // the control: the form is one that a hint keeps
	for _, v := range []string{"weekly", "none", "7", "10234", "{admin_email}", "{{admin_email}}"} {
		for _, h := range append([]hintedName{secretHint, addressHint, firstNameHint}, otherNames...) {
			checkReplaced(t, s, gen, h, v)
		}
	}
	checkReplaced(t, s, gen, phoneName, "10234")
}

// Q-019.AC-01 (supersedes M-004.AC-04; D-05): each setting word of
// docs/sweep.md, weekly and none among them, is in lower case, stays
// under an email and an IP hint, and still gets the replacement of a
// secret and of a first-name hint.
func TestSweepKeepsEachSettingWordOfTheDocs(t *testing.T) {
	page, err := os.ReadFile(filepath.Join("..", "..", "docs", "sweep.md"))
	if err != nil {
		t.Fatal(err)
	}
	listed := testutil.DocsList(page, testutil.SettingWordsHeading)
	for _, w := range []string{"weekly", "none"} {
		if !slices.Contains(listed, w) {
			t.Errorf("the section %q of docs/sweep.md does not list %q: %q", testutil.SettingWordsHeading, w, listed)
		}
	}
	s, gen := newSweeper(t, pseudo.Realistic, "docs setting words")
	for _, w := range listed {
		if w != strings.ToLower(w) || w != strings.TrimSpace(w) {
			t.Errorf("the setting word %q is not in lower case with no space around it", w)
		}
		checkKept(t, s, emailHint, w)
		checkKept(t, s, ipHint, w)
		checkReplaced(t, s, gen, secretHint, w)
		checkReplaced(t, s, gen, firstNameHint, w)
	}
}

// visitorAddressNames are the names of the server variables and request
// headers that carry the visitor's address, in the two forms: as PHP
// names them in $_SERVER, and as a request writes them.
var visitorAddressNames = []string{
	"REMOTE_ADDR", "HTTP_X_FORWARDED_FOR", "HTTP_X_REAL_IP", "HTTP_CLIENT_IP", "HTTP_CF_CONNECTING_IP",
	"X-Real-IP", "X-Forwarded-For", "CF-Connecting-IP", "True-Client-IP",
}

// Q-019.AC-02: the name of a server variable or a request header that
// carries the visitor's address stays as it is under an IP hint, and is
// not counted; an address there is replaced, readable or as 4 or 16 raw
// bytes, and so are such a name next to other text and a word that is no
// such name; under a hint of another kind the name is replaced.
func TestSweepKeepsTheNameOfAnAddressHeaderUnderAnIPHint(t *testing.T) {
	s, gen := newSweeper(t, pseudo.Realistic, "address headers")
	for _, v := range visitorAddressNames {
		checkKept(t, s, ipHint, v)
		checkKept(t, s, hintedName{"IP", "ip_header", nil}, v)
		checkReplaced(t, s, gen, emailHint, v)
		checkReplaced(t, s, gen, secretHint, v)
		checkReplaced(t, s, gen, firstNameHint, v)
	}
	for _, v := range []string{
		"93.184.216.34", "2a00:1450:4001:82a::200e",
		"\x5d\xb8\xd8\x22", "\x2a\x00\x14\x50\x40\x01\x08\x2a\x00\x00\x00\x00\x00\x00\x20\x0e",
		"REMOTE_ADDR of Mario", "the X-Real-IP header", "HTTP_X_FORWARDED_FOR: 93.184.216.34", " REMOTE_ADDR",
		"scnryhost", "proxy-scnry", "Scnry-Maria",
	} {
		checkReplaced(t, s, gen, ipHint, v)
	}
}
