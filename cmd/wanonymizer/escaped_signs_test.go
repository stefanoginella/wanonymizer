package main_test

import (
	"strings"
	"testing"
	"unicode"
)

// A quote at the edge of a word, and a backslash, are signs, so they stay in
// the replacement. Without its escape, a quote ends the text too early, and a
// database drops the backslash.
//
// M-003.AC-01, M-003.AC-03 (F-13)
func TestQuoteAndBackslashInAReplacementAreEscaped(t *testing.T) {
	cases := []struct {
		sign   string
		user   user
		column string
		signs  string // the cell in the output without its letters
	}{
		{"quote", user{"cleo", "cleo", "cleo@povidlo.test", "", "Vlasta 'Cleo' Odehnal"}, "display_name", `' \'\' '`},
		{"backslash", user{`back\slash`, "back", "back@povidlo.test", "", "Vlasta"}, "user_login", `'\\'`},
	}
	for _, c := range cases {
		t.Run(c.sign, func(t *testing.T) {
			dump := dumpStart + createUsers("wp_users") + insertUsers("wp_users", c.user, ottokar) + dumpEnd

			copied, _ := anonymize(t, dump)

			checkUsers(t, dump, copied, "wp_users (2 rows)")
			raw := usersIn(t, copied)[0].rows[0][c.column].raw
			signs := strings.Map(func(r rune) rune {
				if unicode.IsLetter(r) {
					return -1
				}
				return r
			}, raw)
			if signs != c.signs {
				t.Errorf("%s = %s, want the signs %s", c.column, raw, c.signs)
			}
		})
	}
}
