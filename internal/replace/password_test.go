package replace_test

import (
	"regexp"
	"strings"
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/replace"
)

// The form of a password would make it easy to guess: with its signs or the
// number of its digits, a few tries can be enough. And the live site shows
// names next to the invented words of the copy, so a word of a name in the new
// password would show the old one.
//
// Risk: a replacement can be turned back. M-004.AC-01 (D-15, D-18, F-10, F-48)
func TestPasswordBecomesOneWordThatShowsNothingOfIt(t *testing.T) {
	r := replace.New()
	first := map[string]string{} // the password of each new word
	for _, value := range []string{
		"Kolar Bozena", "Kolar-Bozena-58", "kolar-bozena-58", "Kolar_Bozena_58", "Kolar-Bozena-59", "Kolar-Bozena-58 ",
		"Kolar", "kolar", "KOLAR", "bozena@post.test", "https://post.test/kolar", "!#%&/()=7", "x7#Kp!2$",
		"!!!", "!!!!", "-_-", " ", "%21", "&amp;", "&", "7", "8", "e", "E", "🔑", "🔑!", "小鳥遊", "\xfc", strings.Repeat("Kolar", 2000),
	} {
		got := mustReplace(t, r.Password, value, 0)

		if !regexp.MustCompile("^[a-z]{12}$").MatchString(got) {
			t.Errorf("%.40q became %q, want one word of 12 small letters", value, got)
		}
		if strings.Contains(got, strings.ToLower(value)) {
			t.Errorf("%.40q became %q, which holds it", value, got)
		}
		if other, ok := first[got]; ok {
			t.Errorf("%.40q and %.40q both became %q", other, value, got)
		}
		first[got] = value
		if again := mustReplace(t, r.Password, value, 0); again != got {
			t.Errorf("%.40q became %q, and then %q", value, got, again)
		}
	}
	for _, word := range strings.Fields(strings.ToLower(mustReplace(t, r.Words, "Kolar Bozena", 0))) {
		for got, value := range first {
			if strings.Contains(got, word) {
				t.Errorf("the password %.40q became %q, which holds %q, an invented word of a name", value, got, word)
			}
		}
	}
	if got := mustReplace(t, r.Password, "", 0); got != "" {
		t.Errorf("the empty password became %q", got)
	}
}

// Two letters make only 80 words, so the first choice is often the same for two
// of these passwords.
//
// M-004.AC-01 (D-18, F-48)
func TestPasswordsInAShortColumnStayDifferentAndKeepTheirLength(t *testing.T) {
	r := replace.New()
	const limit = 2
	first := map[string]string{}
	for letter := 'a'; letter <= 'z'; letter++ {
		for _, value := range []string{string(letter), strings.ToUpper(string(letter))} {
			got := mustReplace(t, r.Password, value, limit)
			if !regexp.MustCompile("^[a-z]{2}$").MatchString(got) {
				t.Errorf("%q became %q, want %d small letters", value, got, limit)
			}
			if other, ok := first[got]; ok {
				t.Errorf("%q and %q both became %q", other, value, got)
			}
			first[got] = value
		}
	}
}

// One letter has so few replacements that the first choice is often the same
// for both. Two equal ones would show that the password is the name.
//
// Risk: a replacement can be turned back. M-004.AC-01 (D-15, F-10)
func TestPasswordNeverGetsTheReplacementOfTheSameName(t *testing.T) {
	for range 500 { // each run of the loop has another key
		r := replace.New()
		name := mustReplace(t, r.Words, "J", 0)
		if got := mustReplace(t, r.Password, "J", 1); strings.EqualFold(got, name) {
			t.Fatalf("the password J became %q, and the name J became %q", got, name)
		}
	}
}
