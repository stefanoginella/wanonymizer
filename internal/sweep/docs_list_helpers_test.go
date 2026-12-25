package sweep_test

import (
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/testutil"
)

// checkDocsList fails when list, a word list of the sweep, holds an entry
// twice, or is not the one of the section of docs/sweep.md whose heading
// is heading.
func checkDocsList(t *testing.T, heading string, list []string) {
	t.Helper()
	page, err := os.ReadFile(filepath.Join("..", "..", "docs", "sweep.md"))
	if err != nil {
		t.Fatal(err)
	}
	entries := slices.Sorted(slices.Values(list))
	if len(slices.Compact(slices.Clone(entries))) != len(entries) {
		t.Errorf("the sweep's list of %q holds an entry twice: %q", heading, entries)
	}
	docs := slices.Sorted(slices.Values(testutil.DocsList(page, heading)))
	if slices.Equal(entries, docs) {
		return
	}
	without := func(a, b []string) []string {
		return slices.DeleteFunc(slices.Clone(a), func(v string) bool { return slices.Contains(b, v) })
	}
	t.Errorf("the section %q of docs/sweep.md has %d entries and the sweep %d; only in the docs: %q; only in the sweep: %q",
		heading, len(docs), len(entries), without(docs, entries), without(entries, docs))
}
