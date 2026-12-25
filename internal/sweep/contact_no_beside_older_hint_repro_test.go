package sweep_test

import (
	"strings"
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/pseudo"
)

// Q-021 F-60: contact_no beside an older hint of an address part or of a
// name does not take the value from that hint: the address part is emptied
// and the name replaced, as before Q-021. contact_no alone gives a phone
// number, and phone_address keeps the order of the older kinds.
func TestContactNoLeavesTheKindOfAnOlderHint(t *testing.T) {
	s, _ := newSweeper(t, pseudo.Realistic, "contact_no beside older hints")
	for _, c := range []struct{ name, value string }{
		{"contact_no_address", "12 Scnry Street"},
		{"contact_no_city", "Scnry Roma"},
		{"contact_no_birth_date", "Scnry Marzo"},
	} {
		if got, n := s.Value(c.value, c.name, 0); got != "" {
			t.Errorf("%s = %q gave %q, %+v; want it emptied", c.name, c.value, got, n)
		}
	}
	for _, c := range []struct{ name, value, original string }{
		{"first_name_contact_no", "Mario", "Mario"},
		{"last_name_contact_no", "Scnry", "Scnry"},
		{"full_name_contact_no", "Mario Scnry 333", "Scnry"},
	} {
		if got, n := s.Value(c.value, c.name, 0); got == "" || strings.Contains(got, c.original) {
			t.Errorf("%s = %q gave %q, %+v; want a new name", c.name, c.value, got, n)
		}
	}
}

// Q-021 F-60 (D-19): a name with one of the six new hints and an older one
// gives what it gives with other words in the place of the new hint, as
// before Q-021. Only user_name and username win over a phone or an IP hint.
func TestAnOlderHintDecidesBesideANewOne(t *testing.T) {
	s, _ := newSweeper(t, pseudo.Realistic, "older hints decide")
	const value = "12 Scnry Street"
	give := func(words ...string) string {
		got, _ := s.Value(value, strings.Trim(strings.ReplaceAll(strings.Join(words, "_"), "__", "_"), "_"), 0)
		return got
	}
	// The words that take the place of a new hint hold no hint and end alike.
	newer := map[string]string{
		"f_name": "q_name", "l_name": "q_name", "contact_no": "acme_no", "author_name": "writer_name", "user_name": "owner_name", "username": "owner",
	}
	extra := []string{"", "show", "acme", "name", "type", "only"}
	for _, older := range []string{"password", "email", "phone", "ip", "full_name", "first_name", "last_name", "address", "birth_date"} {
		for hint, other := range newer {
			wins := (hint == "user_name" || hint == "username") && (older == "phone" || older == "ip")
			for _, a := range extra {
				for _, b := range extra {
					for _, c := range extra {
						for _, w := range [][2][]string{
							{{a, older, b, hint, c}, {a, older, b, other, c}},
							{{a, hint, b, older, c}, {a, other, b, older, c}},
						} {
							got, want := give(w[0]...), give(w[1]...)
							if wins {
								if got != value && got != give("username") {
									t.Errorf("%q gave %q, want a user name or a setting", w[0], got)
								}
							} else if got != want {
								t.Errorf("%q gave %q, want %q", w[0], got, want)
							}
						}
					}
				}
			}
		}
	}
}

// The controls of the first test: a phone hint with no older hint of another
// kind, and the older phone hint, which comes before an address part.
func TestPhoneHintsKeepTheirOrderBesideAnAddressPart(t *testing.T) {
	s, _ := newSweeper(t, pseudo.Realistic, "contact_no beside older hints")
	if got, n := s.Value("3125550147", "contact_no", 0); got == "3125550147" || len(got) != 10 || strings.Trim(got, "0123456789") != "" {
		t.Errorf("contact_no gave %q, %+v; want a new number of 10 digits", got, n)
	}
	if got, n := s.Value("12 Scnry Street", "phone_address", 0); got == "12 Scnry Street" || !strings.HasSuffix(got, " Scnry Street") {
		t.Errorf("phone_address gave %q, %+v; want new digits and the same text", got, n)
	}
}
