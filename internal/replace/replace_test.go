// These tests use the constructor of the package, and its method for each
// kind of value:
//
//	func New() *Replacer // with a new random key
//
//	func (r *Replacer) Words(value string, limit int) (string, error) // a name, a login, or a page address
//	func (r *Replacer) Email(value string, limit int) (string, error)
//	func (r *Replacer) URL(value string, limit int) (string, error)
//
// The value is the text of a cell without its quotes and escapes of SQL. The
// limit is the length of the column in characters, and 0 means that it has
// none. Each method returns the replacement, or an error when it cannot be
// short enough for the limit. The caller decides which method fits a cell. It
// calls Email for every login, and Email reads a login without @ as words.
//
// For one Replacer, a method gives the same value the same replacement when
// the limits are equal, or when both have room for all of it. Two values that
// differ by more than letter case never get the same replacement, also not
// from two different methods (D-19).
package replace_test

import (
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/replace"
)

// A method makes the replacement of one kind of value.
type method = func(value string, limit int) (string, error)

// The forms of an invented word, with small letters and as a name.
const (
	word = `[a-z]{6,}`
	name = `[A-Z][a-z]{5,}`
)

func mustReplace(t *testing.T, replacement method, value string, limit int) string {
	t.Helper()
	got, err := replacement(value, limit)
	if err != nil {
		t.Fatalf("%q with the limit %d: %v", value, limit, err)
	}
	return got
}

// M-003.AC-03
func TestReplacementKeepsTheFormOfTheOriginal(t *testing.T) {
	r := replace.New()
	const text = `[A-Za-z][a-z]{5,}` // the original has no capital and no small letters
	cases := []struct {
		kind        string
		replacement method
		value, form string
	}{
		{"name", r.Words, "Rose Paris", name + " " + name},
		{"name in small letters", r.Words, "rose", word},
		{"name in capital letters", r.Words, "ROSE", `[A-Z]{6,}`},
		// The apostrophe is a part of the word, so it can go away.
		{"name with signs", r.Words, "Zoë Müller-O'Connor", name + " " + name + "-[A-Z][A-Za-z']{5,}"},
		{"Japanese name", r.Words, "小鳥遊 ひなげし", text + " " + text},
		{"latin1 bytes", r.Words, "Zo\xeb M\xfcller", name + " " + name},
		{"UTF-8 bytes read as latin1", r.Words, "ZoÃ« MÃ¼ller", name + " " + name},
		{"initials", r.Words, "J. R. Vlinder", `[A-Z]\. [A-Z]\. ` + name},
		{"login with digits", r.Words, "rvl-1984", word + `-\d{4}`},
		{"spaces and other signs", r.Words, " rose_paris  (22)", " " + word + "_" + word + `  \(\d\d\)`},
		{"HTML code", r.Words, "Rose &amp; Paris", name + " &amp; " + name},

		{"email", r.Email, "zoe.mueller@example.net", word + `\.` + word + `@example\.com`},
		{"email with an initial and digits", r.Email, "r.vlinder+shop22@post-haven.test",
			`[a-z]\.` + word + `\+` + word + `\d\d@example\.com`},
		{"email with capital letters", r.Email, "Rose@Povidlo.Test", name + `@example\.com`},
		{"email with UTF-8 letters", r.Email, "müller@povidlo.test", word + `@example\.com`},

		{"address", r.URL, "https://post-haven.test/dagboek", `https://[a-z]{6,}\.example\.com/` + word},
		{"address without a path", r.URL, "http://post-haven.test", `http://[a-z]{6,}\.example\.com(/` + word + `)?`},
		{"address with a port", r.URL, "http://post-haven.test:8080/dagboek/1984/",
			`http://[a-z]{6,}\.example\.com:8080/` + word + `/\d{4}/`},
		{"address with a query", r.URL, "https://zoe-schreibt.test/start?von=blog&amp;sprache=de",
			`https://[a-z]{6,}\.example\.com/` + word + `\?` + word + "=" + word + "&amp;" + word + "=" + word},
		{"address with a fragment", r.URL, "https://post-haven.test/dagboek#winter",
			`https://[a-z]{6,}\.example\.com/` + word + "#" + word},
		{"address with percent codes", r.URL, "https://post-haven.test/m%C3%BCller%20rose",
			`https://[a-z]{6,}\.example\.com/` + word + "%20" + word},
		{"address with a login and a password", r.URL, "https://rose:geheim@post-haven.test/dagboek",
			`https://.*\.example\.com/` + word},
		{"text that is no address", r.URL, "Rose Paris", name + " " + name},
	}
	for _, c := range cases {
		t.Run(c.kind, func(t *testing.T) {
			got := mustReplace(t, c.replacement, c.value, 0)

			if !regexp.MustCompile("^" + c.form + "$").MatchString(got) {
				t.Errorf("%q became %q, want the form %s", c.value, got, c.form)
			}
			checkNoWordStays(t, c.value, got)
		})
	}
}

// checkNoWordStays fails when a word or a number of the original is also in
// the replacement. Runs of one or two letters or digits can come back by
// chance.
func checkNoWordStays(t *testing.T, value, got string) {
	t.Helper()
	parts := regexp.MustCompile(`\pL+|\d+`)
	kept := parts.FindAllString(strings.ToLower(got), -1)
	for _, part := range parts.FindAllString(strings.ToLower(value), -1) {
		fixed := []string{"http", "https", "example", "com", "amp", "8080"}
		if len(part) > 2 && !slices.Contains(fixed, part) && slices.Contains(kept, part) {
			t.Errorf("%q became %q, and %q stays", value, got, part)
		}
	}
}

// M-003.AC-03
func TestInitialAndDigitsBecomeOtherOnes(t *testing.T) {
	for range 100 { // each run of the loop has another key
		r := replace.New()
		if got := mustReplace(t, r.Words, "J", 0); strings.EqualFold(got, "J") {
			t.Fatalf("J became %q", got)
		}
		if got := mustReplace(t, r.Words, "7", 0); got == "7" {
			t.Fatal("7 stays")
		}
	}
}

// M-003.AC-03
func TestValueOfOnlySignsStaysAsItIs(t *testing.T) {
	const signs = "-- (!) ?"
	if got := mustReplace(t, replace.New().Words, signs, 0); got != signs {
		t.Errorf("%q became %q, want it unchanged", signs, got)
	}
}

// M-003.AC-03
func TestInventedWordHasAboutTheLengthOfTheOriginal(t *testing.T) {
	r := replace.New()
	for _, value := range []string{"Birken", "Birkenfel", "Birkenfeldter", "Birkenfeldterstrasse"} {
		got := mustReplace(t, r.Words, value, 0)
		if len(got) < max(6, len(value)-3) || len(got) > len(value)+3 {
			t.Errorf("%q with %d letters became %q with %d", value, len(value), got, len(got))
		}
	}
}

// Two values stay different over all three methods together (D-19), so no
// value here is only another form of an earlier one.
//
// M-003.AC-03
func TestSameWordGetsTheSameInventedWordInEachKindOfValue(t *testing.T) {
	r := replace.New()
	first := func(replacement method, value, before, after string) string {
		t.Helper()
		got := mustReplace(t, replacement, value, 0)
		_, got, ok := strings.Cut(got, before)
		if !ok {
			t.Fatalf("the replacement of %q has no %q", value, before)
		}
		got, _, _ = strings.Cut(got, after)
		return got
	}
	rose := first(r.Words, "Rose Paris", "", " ")
	mueller := first(r.Words, "Müller Paris", "", " ")
	cases := []struct{ value, got, want string }{
		{"rose", first(r.Words, "rose", "", " "), strings.ToLower(rose)},
		{"rose-1984", first(r.Words, "rose-1984", "", "-"), strings.ToLower(rose)},
		{"ROSE van Vlinderen", first(r.Words, "ROSE van Vlinderen", "", " "), strings.ToUpper(rose)},
		{"rose@povidlo.test", first(r.Email, "rose@povidlo.test", "", "@"), strings.ToLower(rose)},
		{"https://povidlo.test/rose", first(r.URL, "https://povidlo.test/rose", ".example.com/", "\n"), strings.ToLower(rose)},
		{"Rose Lind, no address", first(r.URL, "Rose Lind", "", " "), rose},
		{"MÜLLER Lind", first(r.Words, "MÜLLER Lind", "", " "), strings.ToUpper(mueller)},
		{"M&uuml;ller Vlinder", first(r.Words, "M&uuml;ller Vlinder", "", " "), mueller},
		{"https://povidlo.test/m%C3%BCller", first(r.URL, "https://povidlo.test/m%C3%BCller", ".example.com/", "\n"), strings.ToLower(mueller)},
	}
	for _, c := range cases {
		if c.got != c.want {
			t.Errorf("the word in %q became %q, want %q", c.value, c.got, c.want)
		}
	}
}

// M-003.AC-03
func TestReplacementOfAValueAsLongAsItsColumnFits(t *testing.T) {
	r := replace.New()
	cases := []struct {
		kind        string
		replacement method
		value, form string
	}{
		{"one word", r.Words, "vlinder", `[a-z]+`},
		{"name", r.Words, "Annelore Birkenfeldt", `[A-Z][a-z]+ [A-Z][a-z]+`},
		{"many short words", r.Words, "bo li cy du ef gi ha jo ku", `[a-z]+( [a-z]+)*`},
		{"name with UTF-8 letters", r.Words, "Zoë Müller", `[A-Z][a-z]*( [A-Z][a-z]*)?`},
		{"email", r.Email, "r.vlinder@post-haven.test", `[a-z.]+@example\.com`},
		{"address", r.URL, "https://post-haven.test/dagboek?seite=zwei", `https://[a-z]+\.example\.com([/?].*)?`},
	}
	for _, c := range cases {
		t.Run(c.kind, func(t *testing.T) {
			limit := len([]rune(c.value))

			got := mustReplace(t, c.replacement, c.value, limit)

			if len(got) > limit {
				t.Errorf("%q became %q with %d characters, want at most %d", c.value, got, len(got), limit)
			}
			if !regexp.MustCompile("^" + c.form + "$").MatchString(got) {
				t.Errorf("%q became %q, want the form %s", c.value, got, c.form)
			}
			checkNoWordStays(t, c.value, got)
		})
	}
}

// Words of six letters do not fit, and many of the shorter ones are equal.
//
// M-003.AC-03, M-003.AC-04
func TestShortenedReplacementsStayDifferent(t *testing.T) {
	r := replace.New()
	const limit = 9
	first := map[string]string{}
	for i := range 500 {
		value := "user-" + string([]byte{'a' + byte(i/26%26), 'a' + byte(i%26), 'x', 'y'})
		got := mustReplace(t, r.Words, value, limit)
		if len(got) > limit {
			t.Errorf("%q became %q with %d characters, want at most %d", value, got, len(got), limit)
		}
		if other, ok := first[strings.ToLower(got)]; ok {
			t.Fatalf("%q and %q both became %q", other, value, got)
		}
		first[strings.ToLower(got)] = value
	}
}

// M-003.AC-03
func TestValueWithoutRoomForItsReplacementGivesAnErrorThatHidesIt(t *testing.T) {
	r := replace.New()
	cases := []struct {
		replacement method
		value       string
	}{
		{r.Email, "vo@odeh.test"},
		{r.URL, "https://odehnal.test"},
	}
	for _, c := range cases {
		limit := len(c.value)
		if got, err := c.replacement(c.value, limit); err == nil {
			t.Errorf("%q became %q, want an error for the limit %d", c.value, got, limit)
		} else if strings.Contains(err.Error(), "odeh") {
			t.Errorf("the error %q holds a part of the value", err)
		}
	}
}
