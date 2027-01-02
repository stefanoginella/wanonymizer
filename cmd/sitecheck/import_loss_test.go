//go:build sites

package main

import (
	"strings"
	"testing"
)

// One export for each database server. The first line of the other two
// command-line exports of MariaDB already turns off the shell commands.
var oneExportPerServer = []string{"mysql-mysqldump", "mariadb-adminer"}

// The exports turn the strict SQL mode off. Then the server stores only a
// part of a value that does not fit, and gives a warning and no error. The
// text of the warning can repeat the value, so it is not in the output.
//
// M-002.AC-09 (F-04)
func TestValueThatTheServerCutsIsAFailedImport(t *testing.T) {
	const longLogin = "made-up-login-"
	for _, export := range oneExportPerServer {
		t.Run(export, func(t *testing.T) {
			t.Parallel()
			changed := editExport(t, export)
			// The column holds 60 characters.
			changed.change("users", map[string]string{"ID": "6"}, "user_login",
				func(string) string { return strings.Repeat(longLogin, 5) })
			// The first byte of a character with two bytes, without the second.
			changed.change("comments", map[string]string{"comment_ID": "2"}, "comment_content",
				func(old string) string { return old[:10] + "\xC3" + old[10:] })
			// The largest number of this column is 2147483647.
			changed.change("comments", map[string]string{"comment_ID": "3"}, "comment_karma",
				func(string) string { return "99999999999" })
			// A NULL in a column that takes none, among other rows.
			agent := changed.find("comments", map[string]string{"comment_ID": "4"})[0].cells["comment_agent"]
			changed.text = changed.text[:agent.start] + "NULL" + changed.text[agent.end:]

			r := checkSite(t, coreSite, export, changed.save())

			checkFailed(t, parseReport(t, "changed.sql", r).besides("expected changes"), r, "import")
			checkLine(t, r, `^failed: import: .*\bcolumn user_login\b.*\b1265$`)
			checkLine(t, r, `^failed: import: .*\bcolumn comment_content\b.*\b1366$`)
			checkLine(t, r, `^failed: import: .*\bcolumn comment_karma\b.*\b1264$`)
			checkLine(t, r, `^failed: import: .*\bcolumn comment_agent\b.*\b1048$`)
			if r.code == 0 {
				t.Error("exit code = 0, want another one")
			}
			if strings.Contains(r.stdout+r.stderr, "xC3") || strings.Contains(r.stdout+r.stderr, longLogin) {
				t.Errorf("the output repeats a part of a value:\n%s%s", r.stdout, r.stderr)
			}
		})
	}
}

// Both clients have commands of their own, and one of them runs a program.
// Here, that program ends the client, so nothing would be measured.
//
// M-002.AC-09 (F-36)
func TestShellCommandInAnExportDoesNotRun(t *testing.T) {
	for _, export := range oneExportPerServer {
		t.Run(export, func(t *testing.T) {
			t.Parallel()
			changed := editExport(t, export)
			changed.text += "\n\\! kill -9 $PPID\n"

			r := checkSite(t, coreSite, export, changed.save())

			checkFailed(t, parseReport(t, "changed.sql", r), r, "import")
			checkLine(t, r, `^failed: import: .*\bline \d+$`)
		})
	}
}
