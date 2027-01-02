package main_test

import (
	"strings"
	"testing"
)

// The output is complete, and it stays. So the user must see what it still
// holds, also when there is no report file.
//
// M-004.AC-06, M-004.AC-08 (F-15)
func TestReportThatFailsAtTheEndStillPrintsTheTextWithItsWarnings(t *testing.T) {
	dump := strings.TrimSuffix(withUsers(createCore("options", "wp_options"),
		insertCore("options", "wp_options", option("acme_color", "blue"))), dumpEnd)
	folder := newFolder(t, map[string]string{"dump.sql": dump})

	r := wanonymizer(t, folder, "dump.sql", "-o", "copy.sql", "--report", "missing/report.json")

	checkResult(t, r, result{"", "changed: wp_users (2 rows)\n" +
		"kept by its rules: wp_options (1 row)\n" +
		"not changed, no rule: option acme_color\n" +
		cutWarning + endWarning +
		"check: 1 option\n" +
		"wanonymizer: missing/report.json: no such file or directory\n", 1})
}
