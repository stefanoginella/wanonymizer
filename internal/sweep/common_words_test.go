package sweep_test

import (
	"slices"
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/pseudo"
	"github.com/stefanoginella/wanonymizer/internal/sweep"
	"github.com/stefanoginella/wanonymizer/internal/testutil"
)

// Q-021.AC-04 (D-04; risk: personal data stays in the output): the
// common words of the sweep are those of docs/sweep.md, each once, and none
// is post or dev, two names that no shipped name list holds and that were
// left out on purpose (Q-019 F-15, F-37).
func TestTheCommonWordsAreThoseOfTheDocsAndHoldNoNameLeftOut(t *testing.T) {
	words := sweep.CommonWords()
	checkDocsList(t, testutil.CommonWordsHeading, words)
	for _, name := range []string{"post", "dev"} {
		if slices.Contains(words, name) {
			t.Errorf("the common word %q is also the name of a person", name)
		}
	}
}

// Q-021.AC-04 (D-04, F-29; risk: personal data stays in the output): no
// common word is a given name or a surname of the name lists of a locale,
// compared without case and accents, as docs/sweep.md says. A login that is
// a common word stays as a key.
func TestNoCommonWordIsANameOfTheNameLists(t *testing.T) {
	names := map[string]string{}
	for _, l := range testutil.Locales {
		given, surnames := pseudo.GivenNames(pseudo.Locale(l)), pseudo.Surnames(pseudo.Locale(l))
		if len(given) == 0 || len(surnames) == 0 {
			t.Fatalf("the locale %q has %d given names and %d surnames", l, len(given), len(surnames))
		}
		for _, n := range append(given, surnames...) {
			names[testutil.LoginForm(n)] = n + " (" + l + ")"
		}
	}
	for _, w := range sweep.CommonWords() {
		if n, ok := names[testutil.LoginForm(w)]; ok {
			t.Errorf("the common word %q is the name %s", w, n)
		}
	}
}
