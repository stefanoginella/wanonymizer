package sweep_test

import (
	"fmt"
	"strings"
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/pseudo"
	"github.com/stefanoginella/wanonymizer/internal/sweep"
)

// loginRule returns the replacement that the login rule gives the
// original in the run of gen, in limit characters (0 for none).
func loginRule(t *testing.T, gen *pseudo.Generator, orig string, limit int) string {
	t.Helper()
	u, err := gen.User(pseudo.Original{Login: orig}, pseudo.Lengths{Login: limit})
	if err != nil {
		t.Fatal(err)
	}
	return u.Login
}

// Q-021.AC-02, edges of the form of a value: a login and an email get the
// replacement of their rules, spaces at the ends of one word stay, and an
// address inside other text is no email address. In a name with hints of
// several kinds, a password, an email, and any older hint of a name win.
func TestSweepReadsTheFormOfAValueUnderAUserName(t *testing.T) {
	s, gen := newSweeper(t, pseudo.Realistic, "user name forms")
	email := func(v string) string { return emailRule(t, gen, v) }
	login := func(v string) string { return loginRule(t, gen, v, 0) }
	for _, c := range []struct {
		name, value, want string
		counts            sweep.Counts
	}{
		{"username", "scnry_bob", login("scnry_bob"), sweep.Counts{NameHint: 1}},
		{"username", " scnry_bob\t", " " + login("scnry_bob") + "\t", sweep.Counts{NameHint: 1}},
		{"username", "bob@scnry-mail.it ", email("bob@scnry-mail.it") + " ", sweep.Counts{Email: 1}},
		{"username", "scnry.bob@example.com", email("scnry.bob@example.com"), sweep.Counts{NameHint: 1}},
		{"username", "<bob@scnry-mail.it>", login("<bob@scnry-mail.it>"), sweep.Counts{Email: 1}},
		{"username", "  ", "  ", sweep.Counts{}},
		{"username_password", "scnry_bob", "", sweep.Counts{NameHint: 1}},
		{"user_name_email", "scnry_bob", email("scnry_bob"), sweep.Counts{NameHint: 1}},
		{"author_user_name", "scnry_bob", login("scnry_bob"), sweep.Counts{NameHint: 1}},
	} {
		if got, n := s.Value(c.value, c.name, 0); got != c.want || n != c.counts {
			t.Errorf("%s = %q: %q, %+v; want %q, %+v", c.name, c.value, got, n, c.want, c.counts)
		}
	}
	for _, v := range []string{"Scnry\u00a0Rossi", "bob@scnry-mail.it Scnry"} {
		if got, _ := s.Value(v, "username", 0); !isDisplayName(got) {
			t.Errorf("username = %q: %q, want a full name", v, got)
		}
	}
}

// Q-021.AC-02: a full name goes through Field.Name, which writes it in
// the charset of the dump.
func TestSweepWritesTheFullNameOfAUserNameInTheCharsetOfTheDump(t *testing.T) {
	s, _ := newSweeper(t, pseudo.Realistic, "user name charset")
	f := sweep.Field{Path: []string{"username"}, Name: func(name string, _ int) string { return "[" + name + "]" }}
	if got, _ := s.Sweep("Scnry Rossi", f); !strings.HasPrefix(got, "[") || !isDisplayName(strings.Trim(got, "[]")) {
		t.Errorf("username = Scnry Rossi: %q, want a full name that Field.Name wrote", got)
	}
}

// Q-021.AC-02: a new login that is longer than its column is cut before
// its tag, the spaces at the ends of the value counted.
func TestSweepCutsTheLoginOfAUserNameBeforeItsTag(t *testing.T) {
	s, gen := newSweeper(t, pseudo.Realistic, "user name cut")
	full := loginRule(t, gen, "scnry_bob", 0)
	tag := full[strings.LastIndexByte(full, '.'):]
	for _, value := range []string{"scnry_bob", " scnry_bob "} {
		got, _ := s.Value(value, "username", 11)
		if len(got) > 11 || !strings.HasSuffix(strings.TrimSpace(got), tag) || !strings.HasPrefix(full, strings.TrimSuffix(strings.TrimSpace(got), tag)) {
			t.Errorf("username = %q in 11 characters: %q, want %q cut before its tag", value, got, full)
		}
	}
}

// Q-021.AC-02 (M-004 D-29): in a UNIQUE column, no two user names get one
// replacement: a full name that another original holds is drawn again,
// and a login that does not fit gets a filler.
func TestUniqueColumnUserNamesStayDistinct(t *testing.T) {
	for _, c := range []struct {
		name, form string
		limit      int
	}{
		{"full names", "Scnry Rossi %d", 0},
		{"logins that do not fit", "scnry_bob_%d", 5},
	} {
		t.Run(c.name, func(t *testing.T) {
			clashes := func(unique bool) int {
				s, _ := newSweeper(t, pseudo.Realistic, "user name unique")
				seen, n := map[string]bool{}, 0
				for i := range 4000 {
					got, _ := s.Sweep(fmt.Sprintf(c.form, i), sweep.Field{Path: []string{"username"}, Limit: c.limit, Unique: unique})
					if seen[got] {
						n++
					}
					seen[got] = true
				}
				return n
			}
			if clashes(false) == 0 {
				t.Fatal("no two originals share a replacement outside a UNIQUE column: the test proves nothing")
			}
			if n := clashes(true); n > 0 {
				t.Errorf("%d user names of a UNIQUE column got the replacement of another", n)
			}
		})
	}
}
