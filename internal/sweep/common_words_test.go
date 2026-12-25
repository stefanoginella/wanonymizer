package sweep_test

import (
	"slices"
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/sweep"
	"github.com/stefanoginella/wanonymizer/internal/testutil"
)

// Q-021.AC-04 (D-04; risk: personal data stays in the output): the
// common words of the sweep are those of docs/sweep.md, each once, and none
// is one of the names that no shipped name list holds and that were left
// out on purpose (Q-019 F-15, F-37).
func TestTheCommonWordsAreThoseOfTheDocsAndHoldNoNameLeftOut(t *testing.T) {
	words := sweep.CommonWords()
	checkDocsList(t, testutil.CommonWordsHeading, words)
	for _, name := range []string{"post", "sales", "dev"} {
		if slices.Contains(words, name) {
			t.Errorf("the common word %q is also the name of a person", name)
		}
	}
}
