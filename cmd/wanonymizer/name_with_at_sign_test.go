package main_test

import (
	"regexp"
	"testing"
)

// Only a display name that is an email as a whole becomes an address.
//
// M-003.AC-03 (F-05)
func TestDisplayNameThatIsNoEmailStaysANameWithItsAtSign(t *testing.T) {
	const word = `[A-Z][a-z]{5,}`
	for name, form := range map[string]string{
		"Rose @ Paris":      word + " @ " + word,
		"Rose@Paris Lind":   word + "@" + word + " " + word,
		"Rose@Paris@Vienna": word + "@" + word + "@" + word,
	} {
		t.Run(name, func(t *testing.T) {
			copied, _ := anonymize(t, dumpStart+createUsers("wp_users")+
				insertUsers("wp_users", user{"rose", "rose", "rose@povidlo.test", "", name})+dumpEnd)

			if got := usersOf(t, copied)[0]["display_name"]; !regexp.MustCompile("^" + form + "$").MatchString(got) {
				t.Errorf("%q became %q, want the form %s", name, got, form)
			}
		})
	}
}
