package main

import (
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/testutil"
)

// F-55, repro: a config key pattern that holds an always entry reaches the
// report through the override line of keysReplaced (M-006.AC-07).
func TestReproKeyPatternOverrideLeaksAlwaysEntry(t *testing.T) {
	dir := t.TempDir()
	cfg := writeFile(t, dir, "wanonymizer.yaml", []byte("format: 1\ntables:\n  - suffix: usermeta\n    keys:\n      rules:\n        \"zorblex-*\": remove\n"))
	writeFile(t, dir, "wanonymizer.local.yaml", []byte("format: 1\nalways:\n  - Zorblex\n"))
	r, rep := wooRun(t, readTestdata(t, configFixture), testutil.Realistic, testutil.FileInput, "repro", "--config", cfg)
	mustExit(t, r, 0)
	t.Logf("stderr:\n%s", r.stderr)
	assertNoListWord(t, "stderr", r.stderr, []string{"Zorblex"})
	assertNoListWord(t, "the --report JSON", rep, []string{"Zorblex"})
}
