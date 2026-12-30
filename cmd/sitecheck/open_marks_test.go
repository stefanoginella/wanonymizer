package main

import (
	"path/filepath"
	"testing"
)

const (
	openPhone = "open: user.anna.phone (usermeta.meta_value), until M-005"
	openName  = "open: comment.ben.name (comments.comment_author), until M-004"
	openHash  = "open: secret.pass.anna (users.user_pass), until M-003"
)

// The marks site has the common word "info" as a login. With -only planted
// it is no part of the count, although each dump holds it.
//
// M-002.AC-06
func TestValueWithAnOpenMarkIsCountedApartAndGivesNoFailedRun(t *testing.T) {
	cases := []struct {
		name       string
		changed    string
		stay, open string
		details    []string
		code       int
	}{
		{
			"only open values stay", "only-open-stay.sql",
			"0", "3", []string{openPhone, openName, openHash}, 0,
		},
		{
			"a value without a mark stays too", "unchanged.sql",
			"1", "3", []string{"stays: user.anna.email (users.user_email)", openPhone, openName, openHash}, 1,
		},
		{
			"an open value is gone", "open-phone-is-gone.sql",
			"0", "2", []string{openName, openHash, "open mark can be removed: user.anna.phone"}, 0,
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			r := sitecheck(t, "-only", "planted", "-build", "mysql", marksSite,
				filepath.Join(marksSite, "unchanged.sql"), filepath.Join(marksSite, c.changed))

			checkPlanted(t, parseReport(t, c.changed, r), "4 of 4", c.stay, c.open, c.details...)
			checkCode(t, r, c.code)
			checkHidesValues(t, readPlanted(t, marksSite, "mysql"), r)
		})
	}
}
