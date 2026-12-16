package main

import (
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/testutil"
)

// F-18, M-002.AC-02: in the synthetic style, whose values hold only
// the tag, two runs on one dump, under two run keys, give every login,
// slug, email, URL, and display name another tag: the tags come from
// the run key, never from the original alone.
func TestSyntheticReplacementsDifferAcrossRuns(t *testing.T) {
	in := readTestdata(t, "mysqldump-8.4.sql")
	want := readTestdata(t, "mysqldump-8.4.want.sql")
	file := writeFile(t, t.TempDir(), "dump.sql", in)

	var runs [2]testutil.Replacements
	for i, seed := range []string{"synthetic run 1", "synthetic run 2"} {
		r := runCLI(t, []string{"anonymize", "--style", "synthetic", file}, nil, testutil.SeededReader(seed))
		mustExit(t, r, 0)
		runs[i] = testutil.MatchGolden(t, want, r.stdout, testutil.Synthetic)
	}
	a, b := runs[0], runs[1]
	if len(a) == 0 || len(a) != len(b) {
		t.Fatalf("runs hold %d and %d replaced values", len(a), len(b))
	}
	for i := range a {
		if a[i].Kind == testutil.KindPass {
			continue // one fixed value (D-10)
		}
		if a[i].Value == b[i].Value {
			t.Errorf("template line %d: %s %q is the same under two run keys", a[i].Line, a[i].Kind, a[i].Value)
		}
	}
}
