package main

import "testing"

// Q-021.AC-02 (Q-021 F-07): a login under a name that holds a user name gets a new
// login, also when the name holds a phone or an IP hint too.
func TestAnonymizeReplacesALoginUnderAUserNameBesideAPhoneOrIPHint(t *testing.T) {
	names := []string{"billing_username", "phone_username", "phone_or_username", "tel_user_name", "ip_username"}
	const login = "scnry.mario"
	row := make([]string, len(names))
	for i := range row {
		row[i] = login
	}
	_, got := anonymizeFields(t, "", names, [][]string{row})
	for _, places := range got[0] {
		for _, p := range places {
			if !hintLogin["realistic"].MatchString(p.value) || p.value == login {
				t.Errorf("%s = %q: %q, want a new login", p.where, login, p.value)
			}
		}
	}
}
