package main

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/testutil"
)

// F-35, M-011.AC-04 (supersedes M-003.AC-07; M-004 D-03): from a FILE,
// whose first pass knows every user, the values of known users in the
// plugin table before wp_users get their replacements, and neither
// report holds a not-checked line on the values kept before their users
// table.
func TestAnonymizeReportSaysNothingOfUsersValuesKeptBeforeTheirTable(t *testing.T) {
	in := readTestdata(t, "sweep-known-users.sql")
	const phrase = "before its users table"
	reportFile := filepath.Join(t.TempDir(), "report.json")
	r := runDump(t, []string{"anonymize", "--report", reportFile}, in, testutil.SeededReader("one pass"))
	mustExit(t, r, 0)
	rep := decodeReport(t, readFile(t, reportFile))
	for _, l := range rep.NotChecked {
		if strings.Contains(l, phrase) {
			t.Errorf("a not_checked line says %q: %q", phrase, l)
		}
	}
	if strings.Contains(string(r.stderr), phrase) {
		t.Errorf("the text report says %q:\n%s", phrase, r.stderr)
	}
}
