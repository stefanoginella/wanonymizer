package main

import (
	"slices"
	"strings"
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/testutil"
)

// F-54, M-006.AC-05: with an always list in effect, the run rewrites the
// strings of the statements without rows (F-11), so the report's line on
// them says that their strings were matched against the always list, not
// that they were kept as they are.
func TestReproStatementsLineSaysTheAlwaysListReadThem(t *testing.T) {
	r, rep := wooRun(t, readTestdata(t, configFixture), testutil.Realistic, testutil.FileInput, "statements line",
		"--config", fixtureConfig)
	mustExit(t, r, 0)
	j := decodeReport(t, rep)
	i := slices.IndexFunc(j.NotChecked, func(l string) bool { return strings.HasPrefix(l, "Statements without rows") })
	if i < 0 {
		t.Fatalf("not_checked has no line on the statements without rows: %q", j.NotChecked)
	}
	if line := j.NotChecked[i]; strings.Contains(line, "kept as they are") || !strings.Contains(line, "always list") {
		t.Errorf("the statements line %q says they were kept as they are, not matched against the always list", line)
	}
}
