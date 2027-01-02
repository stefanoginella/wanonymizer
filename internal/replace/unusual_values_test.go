package replace_test

import (
	"regexp"
	"strings"
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/replace"
)

// Risk: a personal value stays in the output.
func TestNoPartOfAnUnusuallyWrittenValueStays(t *testing.T) {
	r := replace.New()
	const server = `[a-z]{6,}\.example\.com`
	cases := []struct {
		kind        string
		replacement method
		value, form string
	}{
		{"numbers of letters in HTML codes", r.Words, "R&#111;se&#x6E;", name},
		{"percent codes in a page address", r.Words, "%e5%b0%8f%e9%b3%a5-rose", word + "-" + word},
		{"HTML code that does not exist", r.Words, "&rose;", "&" + word + ";"},
		{"name before an email", r.Email, "Rose Paris <rose@povidlo.test>", name + " " + name + " <" + word + `@example\.com`},
		{"text that is no email", r.Email, "@povidlo", "@" + word},
		{"password with signs of an address", r.URL, "https://rose:ge@he:im@post-haven.test/", "https://" + server + "/"},
		{"password in the place of the port", r.URL, "https://rose:geheim", "https://" + server},
		{"IPv6 address with an end like a port", r.URL, "https://2001:db8::171/", "https://" + server + "/"},
		{"address without its start", r.URL, "www.post-haven.test/rose", server + "/" + word},
		{"place with a number like a port", r.URL, "St.Gallen:90210", server},
		{"number that is too high for a port", r.URL, "https://post-haven.test:90210/rose", "https://" + server + "/" + word},
		{"address of an email", r.URL, "mailto:rose@povidlo.test", word + ":" + word + "@" + word + `\.` + word},
		{"start that is not of the web", r.URL, "rose://paris", word + "://" + word},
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

// Four words of one letter and the spaces between them need 7 characters.
//
// M-003.AC-03 (F-28)
func TestReplacementLosesItsLastWordsInAShortColumn(t *testing.T) {
	const value, limit = "bo li cy du", 6

	got := mustReplace(t, replace.New().Words, value, limit)

	if !regexp.MustCompile("^[a-z]{1,2}( [a-z]{1,2}){2}$").MatchString(got) || len(got) > limit {
		t.Errorf("%q became %q, want three words with at most %d characters", value, got, limit)
	}
}

// If each digit always became the same one, a few known people would show the
// digits of all others.
//
// Risk: a replacement can be turned back.
func TestSameDigitBecomesOtherOnesInOtherValues(t *testing.T) {
	r := replace.New()
	digits := map[string]bool{}
	for i := range 100 {
		value := "rose" + strings.Repeat("a", i) + "7"
		got := mustReplace(t, r.Words, value, 0)
		digits[got[len(got)-1:]] = true
	}
	if len(digits) == 1 {
		t.Error("the 7 of 100 values always became the same digit")
	}
}

// Many collations of MySQL and MariaDB take such values as equal. There are
// more of them than digits, so the first choice cannot fit for all.
//
// Risk: the output does not import.
func TestReplacementsDifferByMoreThanSpacesAtTheEndAndControlCharacters(t *testing.T) {
	r := replace.New()
	first := map[string]string{}
	for _, end := range []string{"", " ", "\x01"} {
		for digit := range 10 {
			value := string(rune('0'+digit)) + end
			got := mustReplace(t, r.Words, value, 0)
			seen := strings.TrimRight(got, " \x01")
			if other, ok := first[seen]; ok {
				t.Errorf("%q and %q both became %q with another end", other, value, seen)
			}
			first[seen] = value
		}
	}
}
