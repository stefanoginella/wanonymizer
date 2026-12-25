package sweep_test

import (
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/sweep"
)

// Q-020 (review, Low): docs/sweep.md lists each name that the sweep reads
// at the end of a name, each word that counts when it is joined to
// another, its exceptions, and the header names, and none more. Each list
// is the code spans between two texts of the page.
func TestTheSecretNamesAreTheListsThatTheDocsName(t *testing.T) {
	doc, err := os.ReadFile(filepath.Join("..", "..", "docs", "sweep.md"))
	if err != nil {
		t.Fatal(err)
	}
	page := strings.Join(strings.Fields(string(doc)), " ")
	code := sweep.SecretNames()
	for _, c := range []struct {
		list, from, to string
		names          []string
	}{
		{"names at the end", "empties the value when the name ends with one of these names:", "A name is split into words", code.AtEnd},
		{"joined words", "ends with one of these words is emptied too:", "These words and names keep", code.Joined},
		{"exceptions", "names keep their values, because they end in such a word but hold no secret:", "The word `key` does not count", code.JoinedKept},
		{"header names", "The header of an HTTP request that holds its password or token has one of these names:", "The sweep reads", code.Headers},
	} {
		_, rest, found := strings.Cut(page, c.from)
		text, _, ends := strings.Cut(rest, c.to)
		if !found || !ends {
			t.Errorf("%s: docs/sweep.md has no text between %q and %q", c.list, c.from, c.to)
			continue
		}
		var listed []string
		for _, m := range regexp.MustCompile("`([^`]+)`").FindAllStringSubmatch(text, -1) {
			listed = append(listed, strings.ToLower(m[1]))
		}
		slices.Sort(listed)
		if want := slices.Sorted(slices.Values(c.names)); len(want) == 0 || !slices.Equal(listed, want) {
			t.Errorf("%s: docs/sweep.md lists %q, the sweep reads %q", c.list, listed, want)
		}
	}
}
