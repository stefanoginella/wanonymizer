package main_test

import (
	"regexp"
	"strings"
	"testing"
)

// Two of the five values have the same text, but the other three write the
// same word with other signs around it.
//
// M-003.AC-03 (F-06)
func TestSingleLetterNextToADigitGetsTheSameLetterInAllFiveColumns(t *testing.T) {
	copied, _ := anonymize(t, dumpStart+createUsers("wp_users")+insertUsers("wp_users",
		user{"team-b2", "team-b2", "team.b2@a.test", "https://a.test/b2", "Team B 2"}, ottokar)+dumpEnd)

	team := usersOf(t, copied)[0]
	single := regexp.MustCompile("[^A-Za-z]([A-Za-z]) ?[0-9]")
	letterOf := func(column string) string {
		t.Helper()
		found := single.FindStringSubmatch(team[column])
		if found == nil {
			t.Fatalf("%s = %q has no single letter before a digit", column, team[column])
		}
		return strings.ToLower(found[1])
	}
	want := letterOf("user_login")
	for _, column := range replacedColumns {
		if got := letterOf(column); got != want {
			t.Errorf("%s = %q has the letter %q for b, want %q as in the login %q", column, team[column], got, want, team["user_login"])
		}
	}
}
