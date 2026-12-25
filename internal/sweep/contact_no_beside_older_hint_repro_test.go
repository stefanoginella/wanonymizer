package sweep_test

import (
	"slices"
	"strings"
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/pseudo"
	"github.com/stefanoginella/wanonymizer/internal/sweep"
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

// Q-021.AC-01, Q-021.AC-02 (Q-021 F-60, D-19): where the older hints of a
// name make it a setting, a new hint in it still gives its kind. A name that
// is a setting with the new hint too keeps its value.
func TestANewHintGivesItsKindWhereTheOlderHintsMakeASetting(t *testing.T) {
	s, _ := newSweeper(t, pseudo.Realistic, "new hints beside settings")
	const value = "Scnry"
	for name, like := range map[string]string{
		"billing_address_f_name":    "first_name",
		"address_f_name":            "first_name",
		"email_f_name":              "first_name",
		"phone_f_name":              "first_name",
		"shipping_address_l_name":   "last_name",
		"contact_email_author_name": "full_name",
		"billing_address_user_name": "username",
		"phone_username":            "username",
		"address_first_name":        "first_name",
		"email_username":            "email",
	} {
		want, _ := s.Value(value, like, 0)
		if got, n := s.Value(value, name, 0); got != want || got == value || n != (sweep.Counts{NameHint: 1}) {
			t.Errorf("%s gave %q, %+v; want %q, as %s gives", name, got, n, want, like)
		}
	}
	for _, name := range []string{"username_email_label", "show_email_username", "hide_address_f_name"} {
		if got, n := s.Value(value, name, 0); got != value || n != (sweep.Counts{}) {
			t.Errorf("%s gave %q, %+v; want the setting as it is", name, got, n)
		}
	}
}

// Q-021 F-60, F-05, F-07 (D-19): a name with one of the six new hints and an
// older one gives what it gives with other words in the place of the new
// hint, as before Q-021. When that is a setting, it gives what it gives with
// other words in the place of the older hint. Only user_name and username
// win over a phone or an IP hint.
func TestAnOlderHintDecidesBesideANewOne(t *testing.T) {
	s, _ := newSweeper(t, pseudo.Realistic, "older hints decide")
	const value = "12 Scnry Street"
	give := func(words ...string) string {
		name := strings.Join(slices.DeleteFunc(words, func(w string) bool { return w == "" }), "_")
		got, _ := s.Value(value, name, 0)
		return got
	}
	// The words that take the place of a hint hold no hint and end alike.
	newer := map[string]string{
		"f_name": "q_name", "l_name": "q_name", "contact_no": "acme_no", "author_name": "writer_name", "user_name": "owner_name", "username": "owner",
	}
	older := map[string]string{
		"password": "acme", "email": "acme", "phone": "acme", "ip": "acme", "address": "acme", "birth_date": "acme",
		"full_name": "acme_name", "first_name": "acme_name", "last_name": "acme_name",
	}
	extra := []string{"", "show", "acme", "name", "type", "only"}
	for o, noOlder := range older {
		for n, noNewer := range newer {
			userWins := (n == "user_name" || n == "username") && (o == "phone" || o == "ip")
			for i := range len(extra) * len(extra) * len(extra) * 2 {
				a, b, c := extra[i/2%6], extra[i/12%6], extra[i/72]
				in := func(o, n string) string {
					if i%2 == 0 {
						return give(a, o, b, n, c)
					}
					return give(a, n, b, o, c)
				}
				want := in(o, noNewer)
				if want == value {
					want = in(noOlder, n)
				} else if userWins {
					want = give("username")
				}
				if got := in(o, n); got != want {
					t.Errorf("%q, %q in %q, %q, %q (order %d) gave %q, want %q", o, n, a, b, c, i%2, got, want)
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
