package replace_test

import (
	"regexp"
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/replace"
)

// A reader of the copy can put the public names of the live site next to
// their invented words. So no word of a password may become the same word as
// in a name or in another password.
//
// Risk: a replacement can be turned back. M-004.AC-01 (D-15, F-10)
func TestWordOfAPasswordBecomesAnotherWordThanInEachOtherValue(t *testing.T) {
	r := replace.New()
	const value = "Kolar-Bozena-58"

	got := mustReplace(t, r.Password, value, 0)

	if !regexp.MustCompile("^" + name + "-" + name + `-\d\d$`).MatchString(got) {
		t.Errorf("%q became %q, want two invented words and two digits", value, got)
	}
	checkNoWordStays(t, value, got)
	if again := mustReplace(t, r.Password, value, 0); again != got {
		t.Errorf("%q became %q, and then %q", value, got, again)
	}
	words := regexp.MustCompile("[A-Za-z]+")
	for other, replacement := range map[string]method{"Kolar Bozena": r.Words, "Kolar-Bozena-59": r.Password} {
		for i, word := range words.FindAllString(mustReplace(t, replacement, other, 0), -1) {
			if word == words.FindAllString(got, -1)[i] {
				t.Errorf("%q and %q both have the invented word %q", value, other, word)
			}
		}
	}
}

// A letter has only 25 replacements, so the first choice is often the same for
// both. Two equal ones would show that the password is the name.
//
// Risk: a replacement can be turned back. M-004.AC-01 (D-15, F-10)
func TestPasswordNeverGetsTheReplacementOfTheSameName(t *testing.T) {
	for range 500 { // each run of the loop has another key
		r := replace.New()
		if got := mustReplace(t, r.Password, "J", 0); got == mustReplace(t, r.Words, "J", 0) {
			t.Fatalf("the password J and the name J both became %q", got)
		}
	}
}
