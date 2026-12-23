package anonymize

import "testing"

// F-124: braced text with an @ is never a merge tag, so a Gravity Forms
// field tag whose label holds one gets a name in a sender name, as
// docs/forms.md and docs/packs.md say; a label without an @ stays a tag.
func TestMergeTagsAtInLabel(t *testing.T) {
	for _, c := range []struct {
		s    string
		tags int
	}{
		{"{Email @ work:2}", 0},
		{"{E@mail:2}", 0},
		{"{Email:2:value}", 1},
		{"{Phone: Mobile:3}", 1},
	} {
		if got := len(mergeTags(c.s)); got != c.tags {
			t.Errorf("mergeTags(%q): %d tags, want %d", c.s, got, c.tags)
		}
	}
}
