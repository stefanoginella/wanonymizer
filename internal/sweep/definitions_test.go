package sweep_test

import (
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/pseudo"
	"github.com/stefanoginella/wanonymizer/internal/sweep"
	"github.com/stefanoginella/wanonymizer/internal/testutil"
)

// Q-019.AC-03 (risk: personal data stays in the output): the settings of a
// form field definition are those of docs/sweep.md, each once, and none is
// a name that can hold an answer, a default value, a choice, or a secret.
func TestTheFieldSettingsAreThoseOfTheDocsAndHoldNoAnswer(t *testing.T) {
	page, err := os.ReadFile(filepath.Join("..", "..", "docs", "sweep.md"))
	if err != nil {
		t.Fatal(err)
	}
	names := slices.Sorted(slices.Values(sweep.FieldSettings()))
	listed := slices.Sorted(slices.Values(testutil.DocsList(page, testutil.FieldSettingsHeading)))
	if !slices.Equal(names, listed) {
		t.Errorf("the field settings of docs/sweep.md %q differ from the sweep's %q", listed, names)
	}
	if len(slices.Compact(slices.Clone(names))) != len(names) {
		t.Errorf("a field setting is listed twice: %q", names)
	}
	for _, n := range []string{
		"default", "default_value", "value", "values", "answer", "key", "options", "choices", "content", "name",
		"id", "title", "description", "instructions", "message",
	} {
		if slices.Contains(names, n) {
			t.Errorf("the field setting %q can hold what a person typed, or a secret", n)
		}
	}
}

// Q-019.AC-03 (D-07) with AC-01: a value that no name hint covers is swept
// as one whose names hold no hint, a known user's value included, but a
// flag under a hint stays also when it is the login of a user.
func TestSweepReadsAValueWithNoHintByTheDetectorsAndKnownUsers(t *testing.T) {
	s, _ := newSweeper(t, pseudo.Realistic, "no hint")
	s.Know("1", "new.one-abcd")
	s.Know("scnry.login", "new.login-abcd")
	for _, name := range []string{"account_password", "billing_email", "billing_city", "billing_phone"} {
		f := sweep.Field{Path: []string{name, "label"}, NoHint: true}
		for _, c := range []struct {
			value, want string
			counts      sweep.Counts
		}{
			{"Kcnry label 55501", "Kcnry label 55501", sweep.Counts{}},
			{"1", "1", sweep.Counts{}},
			{"scnry.login", "new.login-abcd", sweep.Counts{KnownUser: 1}},
		} {
			if got, n := s.Sweep(c.value, f); got != c.want || n != c.counts {
				t.Errorf("%q under %s with no hint: %q, %+v; want %q, %+v", c.value, name, got, n, c.want, c.counts)
			}
		}
	}
}
