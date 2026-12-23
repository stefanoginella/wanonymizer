package main

import (
	"path/filepath"
	"strings"
	"testing"
)

// M-011.AC-05, Q-013.AC-02 (Q-013 F-10): docs/input.md, which holds the
// full text on the input, passes the check of the README, and no page of
// docs/ names stdin in a sentence that does not refuse it, or pipes an
// unpacked dump into anonymize.
func TestNoPageOfTheDocsOffersStdinOrAPipeAsInput(t *testing.T) {
	input, _ := mdBlocks(readDoc(t, "docs", "input.md"))
	checkInputDocs(t, "docs/input.md", input)

	pages, err := filepath.Glob(filepath.Join("..", "..", "docs", "*.md"))
	if err != nil || len(pages) == 0 {
		t.Fatalf("found no page docs/*.md: %v", err)
	}
	for _, p := range pages {
		name := filepath.Base(p)
		blocks, _ := mdBlocks(readDoc(t, "docs", name))
		for _, s := range sentences(blocks) {
			if strings.Contains(s, "stdin") && !reRefusal.MatchString(s) {
				t.Errorf("docs/%s names stdin in a sentence that does not refuse it: %q", name, s)
			}
		}
		for _, b := range blocks {
			if !b.code {
				continue
			}
			for _, line := range strings.Split(b.text, "\n") {
				if i := reUnpack.FindStringIndex(line); i != nil && rePipeToAnonymize.MatchString(line[i[1]:]) {
					t.Errorf("docs/%s pipes an unpacked dump into anonymize: %q", name, line)
				}
			}
		}
	}
}
