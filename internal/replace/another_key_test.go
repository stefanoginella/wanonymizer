package replace_test

import (
	"regexp"
	"slices"
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/replace"
)

// Risk: a replacement can be turned back.
//
// M-003.AC-05 (F-12)
func TestAnotherKeyGivesEachWordAndNumberAnotherReplacement(t *testing.T) {
	one, two := replace.New(), replace.New()
	parts := regexp.MustCompile("[a-zA-Z]+|[0-9]+")
	fixed := []string{"https", "example", "com"}
	cases := []struct {
		value    string
		one, two method
	}{
		{"Annelore Birkenfeldt 198419841984", one.Words, two.Words},
		{"annelore.birkenfeldt@povidlo.test", one.Email, two.Email},
		{"https://post-haven.test/birkenfeldt?annelore=198419841984", one.URL, two.URL},
	}
	for _, c := range cases {
		first := parts.FindAllString(mustReplace(t, c.one, c.value, 0), -1)
		second := parts.FindAllString(mustReplace(t, c.two, c.value, 0), -1)
		if len(first) != len(second) {
			t.Fatalf("%q became %q and %q, want the same form", c.value, first, second)
		}
		for i, part := range first {
			if part == second[i] && !slices.Contains(fixed, part) {
				t.Errorf("%q: the part %q is the same with another key", c.value, part)
			}
		}
	}
}
