package main

import (
	"os"
	"path"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// reLinkTarget is the target of a Markdown link; reURLScheme starts the
// target of a link to another site.
var (
	reLinkTarget = regexp.MustCompile(`\]\(([^)\s]+)[^)]*\)`)
	reURLScheme  = regexp.MustCompile(`^[a-z][a-z0-9+.-]*:`)
)

// Q-013.AC-02 (was a part of the test of M-011.AC-05): each relative link
// of README.md and of every page of docs/ finds its file in the
// repository, and each link with an anchor finds its heading in the
// target file.
func TestEveryLinkOfTheDocsFindsItsFileAndHeading(t *testing.T) {
	root := filepath.Join("..", "..")
	pages, err := filepath.Glob(filepath.Join(root, "docs", "*.md"))
	if err != nil || len(pages) == 0 {
		t.Fatalf("found no page docs/*.md: %v", err)
	}
	docs := []string{"README.md"}
	for _, p := range pages {
		docs = append(docs, "docs/"+filepath.Base(p))
	}

	var files, anchors int
	for _, doc := range docs {
		blocks, _ := mdBlocks(readDoc(t, doc))
		for _, b := range blocks {
			if b.code {
				continue
			}
			for _, m := range reLinkTarget.FindAllStringSubmatch(b.text, -1) {
				if reURLScheme.MatchString(m[1]) {
					continue
				}
				name, anchor, hasAnchor := strings.Cut(m[1], "#")
				target := doc
				if name != "" {
					files++
					target = path.Join(path.Dir(doc), name)
				}
				if !filepath.IsLocal(filepath.FromSlash(target)) {
					t.Errorf("%s links to %s, which is outside the repository", doc, m[1])
					continue
				}
				if _, err := os.Stat(filepath.Join(root, filepath.FromSlash(target))); err != nil {
					t.Errorf("%s links to %s, which is no file: %v", doc, m[1], err)
					continue
				}
				if !hasAnchor {
					continue
				}
				anchors++
				_, headings := mdBlocks(readDoc(t, target))
				if !headingSlugs(headings)[anchor] {
					t.Errorf("%s links to %s, but no heading of %s makes #%s", doc, m[1], target, anchor)
				}
			}
		}
	}
	if files == 0 || anchors == 0 {
		t.Errorf("the docs hold %d links to a file and %d to a heading, want one of each at least", files, anchors)
	}
}
