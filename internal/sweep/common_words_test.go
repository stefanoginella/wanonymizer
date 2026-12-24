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

// Q-019.AC-05 (D-04; risk: personal data stays in the output): the common
// words of the sweep are those of docs/sweep.md.
func TestTheCommonWordsAreThoseOfTheDocs(t *testing.T) {
	page, err := os.ReadFile(filepath.Join("..", "..", "docs", "sweep.md"))
	if err != nil {
		t.Fatal(err)
	}
	words := slices.Sorted(slices.Values(sweep.CommonWords()))
	listed := slices.Sorted(slices.Values(testutil.DocsList(page, testutil.CommonWordsHeading)))
	if !slices.Equal(words, listed) {
		t.Errorf("the common words of docs/sweep.md %q differ from the sweep's %q", listed, words)
	}
}

// Q-019.AC-05 (D-08): a common word that is a login gets the new login
// under a name that holds one of the eight words as a whole word, past
// the indexes of the lists that hold it, and where no name is known; under
// every other nearest name it stays.
func TestSweepMatchesACommonWordOnlyWhereTheNearestNameNamesAUser(t *testing.T) {
	s, _ := newSweeper(t, pseudo.Realistic, "common word fields")
	s.Know("info", "new.login-abcd")
	for _, path := range [][]string{
		{"user"}, {"wp_users"}, {"acme_login"}, {"last-logins"}, {"postAuthor"}, {"authors"}, {"username"}, {"acme.usernames"},
		{"acme_log", "user"}, {"acme_users", "0"}, {"acme_users", "2", "11"}, {"acme_users", "-1"},
		{""}, {"", "0"}, {"7"}, {},
	} {
		if got, c := s.Sweep("Info", sweep.Field{Path: path}); got != "new.login-abcd" || c != (sweep.Counts{KnownUser: 1}) {
			t.Errorf("the login info at %q: %q, %+v; want the new login of its user", path, got, c)
		}
	}
	for _, path := range [][]string{
		{"log_type"}, {"user_settings", "color"}, {"acme_users", "0", "kind"}, {"", "log_type"},
		{"authority"}, {"blogin"}, {"superuser"},
	} {
		if got, c := s.Sweep("Info", sweep.Field{Path: path}); got != "Info" || c != (sweep.Counts{}) {
			t.Errorf("the login info at %q: %q, %+v; want it as it is, nothing counted", path, got, c)
		}
	}
}

// Q-019.AC-05 (D-10): under a name hint, a common word that is a login gets
// the replacement of the hint, not the one of the user, and one that is
// also a setting word stays under an email or IP hint.
func TestSweepGivesACommonWordUnderAHintTheReplacementOfTheHint(t *testing.T) {
	s, gen := newSweeper(t, pseudo.Realistic, "common words under a hint")
	for _, w := range []string{"info", "none"} {
		s.Know(w, "new."+w+"-abcd")
	}
	for _, h := range noPhone {
		checkReplaced(t, s, gen, h, "info")
	}
	checkKept(t, s, phoneName, "info") // no digit, so a phone hint has nothing to replace
	checkKept(t, s, emailHint, "none")
	checkKept(t, s, ipHint, "none")
	if got, _ := s.Value("info", "user_email", 0); got != "new.info-abcd" {
		t.Errorf("the login info under user_email: %q, want the new login of its user", got)
	}
}

// Q-019.AC-01 (D-12): a flag that is a login stays under a hint of every
// kind, also when the name names a user, and gets the new login of its
// user in every field with no hint.
func TestSweepKeepsAFlagThatIsALoginUnderEveryNameHint(t *testing.T) {
	s, _ := newSweeper(t, pseudo.Realistic, "known flags")
	for _, flag := range []string{"1", "yes"} {
		s.Know(flag, "new.login-abcd")
		for _, h := range append(slices.Clone(noPhone), phoneName, hintedName{"email", "user_email", nil}) {
			checkKept(t, s, h, flag)
		}
		if got, c := s.Value(flag, "acme_state", 0); got != "new.login-abcd" || c != (sweep.Counts{KnownUser: 1}) {
			t.Errorf("the login %s under acme_state: %q, %+v; want the new login of its user", flag, got, c)
		}
	}
}

// Q-019.AC-05 (D-04), edge: a common word with an accent, a display name in
// a latin1 dump, stays too, with the accent in lower and in upper case.
func TestSweepKeepsACommonWordWithAnAccentInLatin1(t *testing.T) {
	s, _ := newSweeper(t, pseudo.Realistic, "latin1 common words")
	for _, name := range []string{"Contabilit\xe0", "CONTABILIT\xc0"} {
		s.Know(name, "Ann Example")
		if got, c := s.Sweep(name, sweep.Field{Path: []string{"topic"}, Latin1: true}); got != name || c != (sweep.Counts{}) {
			t.Errorf("%q in latin1 under topic: %q, %+v; want it as it is", name, got, c)
		}
		if got, _ := s.Sweep(name, sweep.Field{Path: []string{"author"}, Latin1: true}); got != "Ann Example" {
			t.Errorf("%q in latin1 under author: %q, want the user's new name", name, got)
		}
	}
}
