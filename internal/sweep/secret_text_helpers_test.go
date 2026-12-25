package sweep_test

import (
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/pseudo"
	"github.com/stefanoginella/wanonymizer/internal/sweep"
)

// secretText is a text and what the sweep makes of it. An empty want is
// the text itself: nothing in it is a secret.
type secretText struct{ in, want string }

// checkSecretTexts sweeps each text with no name, and fails for each that
// is not its want, or that is not counted as one token when it changed.
func checkSecretTexts(t *testing.T, texts []secretText) {
	t.Helper()
	s, _ := newSweeper(t, pseudo.Realistic, "secret texts")
	for _, c := range texts {
		want, count := c.want, sweep.Counts{Token: 1}
		if want == "" {
			want, count = c.in, sweep.Counts{}
		}
		if got, n := s.Sweep(c.in, sweep.Field{Path: []string{"acme_note"}}); got != want || n != count {
			t.Errorf("%q:\n got %q, %+v\nwant %q, %+v", c.in, got, n, want, count)
		}
	}
}

// hintedField is a value at a path of names.
type hintedField struct {
	path  []string
	value string
}

// checkHintedFields fails for each of emptied that is not empty after the
// sweep, and for each of kept that is not as it was.
func checkHintedFields(t *testing.T, emptied, kept []hintedField) {
	t.Helper()
	s, _ := newSweeper(t, pseudo.Realistic, "hinted fields")
	for _, f := range emptied {
		if got, n := s.Sweep(f.value, sweep.Field{Path: f.path}); got != "" || n.NameHint+n.Token+n.Email != 1 {
			t.Errorf("%q = %q: %q, %+v; want it empty, counted once", f.path, f.value, got, n)
		}
	}
	for _, f := range kept {
		if got, n := s.Sweep(f.value, sweep.Field{Path: f.path}); got != f.value || n != (sweep.Counts{}) {
			t.Errorf("%q = %q: %q, %+v; want it as it is", f.path, f.value, got, n)
		}
	}
}
