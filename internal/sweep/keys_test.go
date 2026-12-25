package sweep_test

import (
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/pseudo"
	"github.com/stefanoginella/wanonymizer/internal/sweep"
)

// Q-021.AC-04 (D-03, D-04): under a name of a user, a key that is a
// user's URL, a common word, or an entry of the never list stays, and so
// does a login inside a value that a rule keeps. The detectors still run
// on a key that equals no value of a user.
func TestKeyKeepsWhatIsNoLoginEmailNameOrSlugOfAUser(t *testing.T) {
	s, _ := newSweeper(t, pseudo.Realistic, "keys of users")
	s.Know("ada", "new.login-abcd")
	s.Know("support", "new.support-abcd")
	s.Know("helpdesk.acme", "new.desk-abcd")
	s.Know("https://ada.test/", "https://example.com/new-abcd")
	s.KnowSlug("ada-mail", "new-slug-abcd")
	// Two display names of a latin1 dump, the second a common word.
	s.Know("Ren\xe9e", "Ann Example")
	s.Know("CONTABILIT\xc0", "Bob Example")
	s.Never([]string{"Helpdesk.Acme"})
	users := []string{"acme_users"}
	if got, n := s.Key("ada", sweep.Field{Path: []string{"acme_usernames"}}); got != "new.login-abcd" || n != (sweep.Counts{KnownUser: 1}) {
		t.Errorf("the key ada under acme_usernames: %q, %+v; want the new login", got, n)
	}
	for _, c := range []struct {
		key  string
		f    sweep.Field
		want string
		n    sweep.Counts
	}{
		{"Ada", sweep.Field{Path: users}, "new.login-abcd", sweep.Counts{KnownUser: 1}},
		{"ada-mail", sweep.Field{Path: users}, "new-slug-abcd", sweep.Counts{KnownUser: 1}},
		{"Ren\xe9e", sweep.Field{Path: users, Latin1: true}, "Ann Example", sweep.Counts{KnownUser: 1}},
		{"Ren\u00e9e", sweep.Field{Path: users, Latin1: true}, "Ann Example", sweep.Counts{KnownUser: 1}},
		{"https://ada.test/", sweep.Field{Path: users}, "https://ada.test/", sweep.Counts{}},
		{"Support", sweep.Field{Path: users}, "Support", sweep.Counts{}},
		{"Contabilit\xe0", sweep.Field{Path: users, Latin1: true}, "Contabilit\xe0", sweep.Counts{}},
		{"Contabilit\u00e0", sweep.Field{Path: users, Latin1: true}, "Contabilit\u00e0", sweep.Counts{}},
		{"helpdesk.acme", sweep.Field{Path: users}, "helpdesk.acme", sweep.Counts{Never: 1}},
		{"ada", sweep.Field{Path: users, Kept: true}, "ada", sweep.Counts{}},
		{"ada", sweep.Field{}, "ada", sweep.Counts{}},
	} {
		if got, n := s.Key(c.key, c.f); got != c.want || n != c.n {
			t.Errorf("the key %q at %+v: %q, %+v; want %q, %+v", c.key, c.f, got, n, c.want, c.n)
		}
	}
	if got, n := s.Key("81.2.69.142", sweep.Field{Path: users}); got == "81.2.69.142" || n != (sweep.Counts{IP: 1}) {
		t.Errorf("the key 81.2.69.142: %q, %+v; want another address", got, n)
	}
}

// Q-021.AC-04 (Q-021 F-04, D-13): a login of 7 digits or more changes also
// as an integer key of a serialized array, under a name of a user. A
// shorter one stays, as it can be the ID of a user, and so does a number
// that is no login: no detector reads an integer key.
func TestIntKeyReplacesALoginOfSevenDigitsOrMore(t *testing.T) {
	s, _ := newSweeper(t, pseudo.Realistic, "integer keys of users")
	for _, login := range []string{"123456", "1234567", "12025550143"} {
		s.Know(login, "new.login-abcd")
	}
	users := []string{"acme_users"}
	for _, c := range []struct {
		key  string
		f    sweep.Field
		want string
		n    sweep.Counts
	}{
		{"1234567", sweep.Field{Path: users}, "new.login-abcd", sweep.Counts{KnownUser: 1}},
		{"12025550143", sweep.Field{Path: users}, "new.login-abcd", sweep.Counts{KnownUser: 1}},
		{"123456", sweep.Field{Path: users}, "123456", sweep.Counts{}},
		{"12025550144", sweep.Field{Path: users}, "12025550144", sweep.Counts{}},
		{"1234567", sweep.Field{Path: []string{"acme_counts"}}, "1234567", sweep.Counts{}},
		{"1234567", sweep.Field{Path: users, Kept: true}, "1234567", sweep.Counts{}},
	} {
		if got, n := s.IntKey(c.key, c.f); got != c.want || n != c.n {
			t.Errorf("the integer key %s at %+v: %q, %+v; want %q, %+v", c.key, c.f, got, n, c.want, c.n)
		}
	}
	if got, _ := s.IntKey("1234567", sweep.Field{Path: []string{"acme_state"}}, "users", "today"); got != "new.login-abcd" {
		t.Errorf("the integer key 1234567 under acme_state, users, and today: %q, want the new login", got)
	}
}
