package sweep_test

import (
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/pseudo"
	"github.com/stefanoginella/wanonymizer/internal/sweep"
)

// M-004 F-82, accepted (F-85, D-36): a Fluent Forms validation message
// under an email field takes the email hint, as every name with no hint
// of its own does, until the pack of the form plugins names those fields.
func TestReproNestedSettingNameUnderEmailHintTakesIt(t *testing.T) {
	s, _ := newSweeper(t, pseudo.Realistic, "repro nested setting")
	const msg = "This field must contain a valid email"
	alone, _ := s.Sweep(msg, sweep.Field{Path: []string{"validation_rules", "required", "message"}})
	if alone != msg {
		t.Fatalf("control: message under required changed to %q", alone)
	}
	got, cnt := s.Sweep(msg, sweep.Field{Path: []string{"validation_rules", "email", "message"}})
	if got == msg || cnt.NameHint != 1 {
		t.Errorf("validation_rules.email.message: got %q (counts %+v), want the email hint's replacement", got, cnt)
	}
}

// M-004 F-82: a secret hint anywhere in the path still covers every string
// under it, a setting name inside included (D-31).
func TestReproNestedSettingNameUnderSecretHintIsEmptied(t *testing.T) {
	s, _ := newSweeper(t, pseudo.Realistic, "repro nested setting secret")
	for _, path := range [][]string{
		{"acme_secret", "settings", "label"},
		{"acme_secret", "email", "message"},
		{"acme_settings", "api_key", "message"},
	} {
		if got, cnt := s.Sweep("Kcnry-key-13", sweep.Field{Path: path}); got != "" {
			t.Errorf("%v: got %q (counts %+v), want it emptied", path, got, cnt)
		}
	}
}
