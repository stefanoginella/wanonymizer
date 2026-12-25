package sweep_test

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/pseudo"
	"github.com/stefanoginella/wanonymizer/internal/sweep"
	"github.com/stefanoginella/wanonymizer/internal/testutil"
)

// uniqueField is a UNIQUE column named column whose name in the sweep is
// name.
func uniqueField(column, name string) sweep.Field {
	return sweep.Field{Path: []string{name}, Unique: true, Column: column}
}

// Q-021 F-15 and F-50 (D-17; risk: a rewritten value breaks the dump): in
// a UNIQUE column, a drawn full name that a known user's new name already
// takes is drawn again, and a known user's new name that a drawn one
// already takes gives way to a filler. In another column, the known user
// keeps the new name.
func TestUniqueColumnKeepsDrawnNamesApartFromTheNamesOfKnownUsers(t *testing.T) {
	const visitor, user = "Scnry Rossi", "Rcnry Ada"
	for _, first := range []string{user, visitor} {
		t.Run(first+" first", func(t *testing.T) {
			s, gen := newSweeper(t, pseudo.Realistic, "unique known names")
			name, err := gen.Name(visitor, nil, 0)
			if err != nil {
				t.Fatal(err)
			}
			s.Know(user, name)
			f := uniqueField("acme.username", "username")
			got := map[string]string{}
			second := visitor
			if first == visitor {
				second = user
			}
			for _, v := range []string{first, second} {
				got[v], _ = s.Sweep(v, f)
			}
			if got[first] != name {
				t.Errorf("%q, the first value: %q, want %q", first, got[first], name)
			}
			if got[second] == name || got[second] == second || got[second] == "" {
				t.Errorf("%q, the second value: %q, want another text than %q", second, got[second], name)
			}
			if second == visitor && !isDisplayName(got[visitor]) {
				t.Errorf("%q: %q, want another full name", visitor, got[visitor])
			}
			if v, _ := s.Sweep(user, uniqueField("other.username", "username")); v != name {
				t.Errorf("%q in another column: %q, want %q", user, v, name)
			}
		})
	}
}

// Q-021 F-15: a key of several columns can hold one login more than once,
// also in another case: each gets the user's new login.
func TestUniqueColumnGivesALoginInAnotherCaseTheSameNewLogin(t *testing.T) {
	s, _ := newSweeper(t, pseudo.Realistic, "unique login case")
	s.Know("rcnry_ada", "ann.example.abcd")
	f := uniqueField("acme.username", "username")
	for _, v := range []string{"rcnry_ada", "RCNRY_ADA", "rcnry_ada"} {
		if got, n := s.Sweep(v, f); got != "ann.example.abcd" || n != (sweep.Counts{KnownUser: 1}) {
			t.Errorf("Sweep(%q) = %q, %+v; want the new login", v, got, n)
		}
	}
}

// Q-021 F-14 and F-56: in a UNIQUE column with more originals than first
// names, each original gets the same text again, a name or a filler, no two
// texts differ only in case or accents, and no original stays.
func TestUniqueColumnGivesOneNameToOneOriginalWhenTheListIsSpent(t *testing.T) {
	for _, l := range []pseudo.Locale{pseudo.LocaleEN, pseudo.LocaleFR, pseudo.LocaleES} {
		t.Run(string(l), func(t *testing.T) {
			gen, err := pseudo.New(testutil.SeededReader("spent names"), pseudo.Realistic, l)
			if err != nil {
				t.Fatal(err)
			}
			s := sweep.New(gen)
			names := pseudo.GivenNames(l)
			f := uniqueField("acme.first_name", "first_name")
			originals := slices.Clone(names)
			for i := range 1000 {
				originals = append(originals, fmt.Sprintf("Scnry%d", i))
			}
			first, taken, drawn := map[string]string{}, map[string]string{}, 0
			for _, v := range originals {
				got, _ := s.Sweep(v, f)
				first[v] = got
				fold := strings.ToLower(pseudo.ASCIIForm(got))
				if prev, ok := taken[fold]; ok {
					t.Errorf("%q and %q both became %q", prev, v, got)
				}
				taken[fold] = v
				if got == "" || got == v {
					t.Errorf("%q became %q", v, got)
				}
				if strings.ToLower(got) != got {
					drawn++ // a name: a filler has no capital letter
				}
			}
			if least := len(names) / 2; drawn < least || drawn == len(originals) {
				t.Errorf("%d of %d originals got a name, want %d or more, and not all", drawn, len(originals), least)
			}
			for _, v := range originals {
				if got, _ := s.Sweep(v, f); got != first[v] {
					t.Errorf("%q became %q, then %q", v, first[v], got)
				}
			}
		})
	}
}

// Q-021 F-14 (M-010 D-03): a name that Field.Name cuts to a text that
// another original holds gives way to a filler.
func TestUniqueColumnKeepsNamesApartThatTheCharsetCuts(t *testing.T) {
	s, _ := newSweeper(t, pseudo.Realistic, "unique cut names")
	f := uniqueField("acme.first_name", "first_name")
	f.Name = func(name string, _ int) string { return name[:min(3, len(name))] }
	seen := map[string]string{}
	for i := range 200 {
		v := fmt.Sprintf("Scnry%d", i)
		got, _ := s.Sweep(v, f)
		if prev, ok := seen[got]; ok || got == "" || len(got) > 3 {
			t.Fatalf("%q became %q, which is the text of %q; want one of its own of 1 to 3 characters", v, got, prev)
		}
		seen[got] = v
	}
}

// Q-021 F-17 (D-17): a value of a UNIQUE column with a host name whose new
// address does not fit gets a filler as a whole, and counts as an address.
func TestUniqueColumnGivesAHostNameWithNoRoomForItsAddressAFiller(t *testing.T) {
	s, _ := newSweeper(t, pseudo.Realistic, "unique host room")
	seen := map[string]bool{}
	for _, v := range []string{"h-8-8-4-4.example.net", "h-8-8-4-5.example.net", "h-08-8-4-4.example.net"} {
		f := uniqueField("acme.host", "host")
		f.Limit = 21
		got, n := s.Sweep(v, f)
		if strings.Contains(got, "example") || got == "" || len(got) > f.Limit || seen[got] || n != (sweep.Counts{IP: 1}) {
			t.Errorf("Sweep(%q) = %q, %+v; want a filler of its own, 1 IP", v, got, n)
		}
		seen[got] = true
	}
}
