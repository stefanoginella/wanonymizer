package main

import (
	"path/filepath"
	"slices"
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/testutil"
)

// A column's class in the report reflects every rule that can apply to
// it, the when blocks included: privacy-request posts replace
// post_title and empty post_content (D-10), so the report does not call
// them kept. Since M-008.AC-06 (D-19) the form packs' blocks replace inside
// post_content too (WPForms form posts, Contact Form 7 forms, Flamingo
// messages), and a rule that replaces comes before one that empties, so
// post_content is replaced.
func TestReportClassesAColumnByItsWhenRulesToo(t *testing.T) {
	dir := t.TempDir()
	rep := filepath.Join(dir, "r.json")
	r := runCLI(t, []string{"anonymize", "--report", rep, writeFile(t, dir, "in.sql", readTestdata(t, "wp-single-7.1.sql"))},
		nil, testutil.SeededReader("when class"))
	mustExit(t, r, 0)
	got := decodeReport(t, readFile(t, rep))
	i := slices.IndexFunc(got.RuledTables, func(u jsonUsersTable) bool { return u.Name == "wp_posts" })
	if i < 0 {
		t.Fatalf("ruled_tables does not list wp_posts")
	}
	posts := got.RuledTables[i]
	for col, class := range map[string][]string{
		"post_title": posts.Replaced, "post_password": posts.Replaced, "post_content": posts.Replaced,
	} {
		if !slices.Contains(class, col) {
			t.Errorf("wp_posts: %s is not in its class: replaced %q, emptied %q, kept %q",
				col, posts.Replaced, posts.Emptied, posts.Kept)
		}
	}
	if slices.Contains(posts.Kept, "post_title") || slices.Contains(posts.Kept, "post_content") {
		t.Errorf("wp_posts: kept %q holds a column that a when block changes", posts.Kept)
	}
}
