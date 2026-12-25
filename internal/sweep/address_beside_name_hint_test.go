package sweep_test

import (
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/pseudo"
)

// Q-021 F-05: an address part under a name that also holds one of the six
// new hints, and a lead word or a flag end, is emptied as before Q-021. A
// name with an older hint, and one with no address part, keep the rule that
// such a word makes them a setting.
func TestAddressHintOutranksLeadWordsBesideANewNameHint(t *testing.T) {
	s, _ := newSweeper(t, pseudo.Realistic, "address beside new hints")
	for _, c := range []struct{ name, value string }{
		{"default_username_address", "Via Scnry 5, Roma"},
		{"username_city_only", "Scnry Roma"},
		{"show_author_name_street", "Via Scnry 7"},
		{"default_contact_no_address", "Via Scnry 8"},
	} {
		if got, cnt := s.Value(c.value, c.name, 0); got != "" {
			t.Errorf("%s = %q gave %q, %+v; want it emptied", c.name, c.value, got, cnt)
		}
	}
	for _, name := range []string{
		"show_first_name_address", "hide_email_address", "default_phone_username_address",
		"hide_username", "username_address_label", "show_username_address_field",
	} {
		if got, cnt := s.Value("Kcnry setting", name, 0); got != "Kcnry setting" {
			t.Errorf("%s gave %q, %+v; want the setting as it is", name, got, cnt)
		}
	}
}
