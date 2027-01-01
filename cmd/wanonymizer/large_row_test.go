package main_test

import (
	"regexp"
	"strings"
	"testing"
)

// A row of a table with rules is held in memory as a whole, because its key
// can stand behind its value. So it has a limit, and a row of a table without
// a rule has none. The sizes leave open if a MB is 1,000,000 bytes or more.
//
// M-004.AC-10
func TestRowOfMoreThan64MBStopsTheRunOnlyInATableWithRules(t *testing.T) {
	const below, above = 63_000_000, 68_200_000
	comment := func(size int) string {
		return createCore("comments", "wp_comments") + insertCore("comments", "wp_comments",
			rowOf{"comment_author": "Tor Kirsch", "comment_content": strings.Repeat("a", size)})
	}
	note := createNotes + "INSERT INTO `wp_notes` VALUES (1,'" + strings.Repeat("a", above) + "');\n"

	t.Run("below the limit", func(t *testing.T) {
		dump := withUsers(comment(below))

		copied, _ := anonymize(t, dump)

		if got := checkCore(t, dump, copied) - changedOfUsers; got != 1 {
			t.Errorf("the run changed %d values of the comment, want 1", got)
		}
	})
	t.Run("above the limit", func(t *testing.T) {
		folder := newFolder(t, map[string]string{"dump.sql": withUsers(comment(above))})
		before := filesIn(t, folder)

		r := wanonymizer(t, folder, "dump.sql", "-o", "copy.sql")

		if r.code != 1 || r.stdout != "" || !regexp.MustCompile(`^wanonymizer: dump\.sql: line \d+: [a-z ]+\n$`).MatchString(r.stderr) {
			t.Errorf("exit code = %d, stderr = %.200q, want 1 and one line with the reason", r.code, r.stderr)
		}
		checkFiles(t, folder, before)
	})
	t.Run("in a table without a rule", func(t *testing.T) {
		_, printed := anonymize(t, withUsers(note))

		checkText(t, printed, "changed: wp_users (2 rows)\nemptied, no rule: wp_notes (1 row removed)\n"+endWarning)
	})
}
