package sweep_test

import (
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/pseudo"
	"github.com/stefanoginella/wanonymizer/internal/sweep"
)

// M-004 F-76: a phone hint on an outer name must not keep the name and
// address fields nested under it (AC-04).
func TestReproF76PhoneHintOutranksNestedNameAndAddressHints(t *testing.T) {
	s, _ := newSweeper(t, pseudo.Realistic, "repro f76")
	for _, c := range []struct{ field, value string }{
		{"first_name", "Marguerite"},
		{"last_name", "Vandersloot"},
		{"city", "Thessaloniki"},
		{"street", "Via Garibaldi"},
	} {
		alone, _ := s.Sweep(c.value, sweep.Field{Path: []string{"acme_book", "0", c.field}})
		got, cnt := s.Sweep(c.value, sweep.Field{Path: []string{"acme_phone_book", "0", c.field}})
		t.Logf("%s: alone %q, under acme_phone_book %q %+v", c.field, alone, got, cnt)
		if got == c.value || got != alone {
			t.Errorf("%s under acme_phone_book = %q, want %q as alone: its own hint", c.field, got, alone)
		}
	}
}

// F-76, the bug class: the nearest name of the path that holds a hint
// gives a nested string its kind, whatever the kind of an outer hint;
// a string with no hint of its own takes the outer one; and a secret
// hint covers every string under it, wherever it sits (D-31).
func TestReproF76NearestHintDecidesTheKind(t *testing.T) {
	s, _ := newSweeper(t, pseudo.Realistic, "repro f76 class")
	for _, c := range []struct {
		outer, inner, value string
		want                []string // the path that gives the same result alone
	}{
		{"acme_email_list", "first_name", "Marguerite", []string{"first_name"}},
		{"acme_ip_log", "last_name", "Vandersloot", []string{"last_name"}},
		{"acme_address", "email", "Marguerite", []string{"email"}},
		{"acme_address", "full_name", "Marguerite Vandersloot", []string{"full_name"}},
		{"acme_first_name", "city", "Thessaloniki", []string{"city"}},
		{"acme_phone_book", "note", "5550100", []string{"acme_phone_book"}},
		{"acme_email", "note", "Marguerite", []string{"acme_email"}},
		{"acme_address", "note", "Marguerite", []string{"acme_address"}},
		{"acme_secret", "first_name", "Marguerite", []string{"acme_secret"}},
		{"acme_phone_book", "password", "Marguerite", []string{"password"}},
	} {
		want, _ := s.Sweep(c.value, sweep.Field{Path: c.want})
		got, cnt := s.Sweep(c.value, sweep.Field{Path: []string{c.outer, "0", c.inner}})
		t.Logf("%s/0/%s: %q -> %q %+v, want %q", c.outer, c.inner, c.value, got, cnt, want)
		if got != want || got == c.value {
			t.Errorf("%s/0/%s = %q gave %q, want %q (as %v)", c.outer, c.inner, c.value, got, want, c.want)
		}
	}
}
