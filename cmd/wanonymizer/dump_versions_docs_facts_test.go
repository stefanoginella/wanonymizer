package main

import (
	"regexp"
	"slices"
	"strings"
	"testing"
)

// docSentences returns the sentences of the doc at path (from the root
// of the repository), those of each list item on their own. The ... of a
// statement form, as in `PARTITION BY ... */`, ends no sentence.
func docSentences(t *testing.T, path ...string) []string {
	t.Helper()
	doc := strings.ReplaceAll(readDoc(t, path...), "...", "…")
	var blocks []mdBlock
	for _, b := range markdownBlocks(strings.Split(doc, "\n")) {
		blocks = append(blocks, mdBlock{text: b})
	}
	return sentences(blocks)
}

// Q-013.AC-02 (supersedes Q-012.AC-04; constitution: the docs match the
// behavior): one sentence of docs/input.md states each fact, and does not
// deny it: the tool reads the dumps of the named versions, only the
// partition rule passes inside a CREATE TABLE, and a table partitioned by
// a text column that the run changes may not import. The words of a fact
// spread over a paragraph can also say its opposite.
func TestTheInputDocsStateEachDumpVersionFactInOneSentence(t *testing.T) {
	all := docSentences(t, "docs", "input.md")
	denied := regexp.MustCompile(`(?i)\b(not|never|cannot|stops?|fails?|refuses?|refused)\b`)
	for _, f := range []struct {
		what  string
		says  []*regexp.Regexp
		never *regexp.Regexp // words of the opposite
	}{
		{"the tool reads the dumps of MySQL 5.7, 8.0, 8.4, and 9.x and MariaDB 10.6, 10.11, 11.4, and 11.8", []*regexp.Regexp{
			regexp.MustCompile(`(?i)\breads dumps\b`),
			regexp.MustCompile(`\bMySQL 5\.7, 8\.0, 8\.4, and 9\.x\b`),
			regexp.MustCompile(`\bMariaDB 10\.6, 10\.11, 11\.4, and 11\.8\b`),
		}, denied},
		{"only the partition rule passes inside a CREATE TABLE", []*regexp.Regexp{
			regexp.MustCompile("(?i)\\binside a `CREATE TABLE`"),
			regexp.MustCompile(`(?i)\b(only|except)\b[^,;:]*\bpartition rule\b`),
			regexp.MustCompile(`(?i)\b(passes|is fine|is allowed)\b`),
			regexp.MustCompile(`/\*!50100 PARTITION BY\b`),
			regexp.MustCompile(`/\*!50500 PARTITION BY\b`),
		}, denied},
		{"a table partitioned by a text column that the run changes may not import", []*regexp.Regexp{
			regexp.MustCompile(`(?i)\bpartitioned by a text column\b`),
			regexp.MustCompile(`(?i)\bthe run (changes|replaces)\b`),
			regexp.MustCompile(`(?i)\b(may|might|can) (not|fail to) import\b`),
		}, regexp.MustCompile(`(?i)\b(always|never)\b`)},
	} {
		if !slices.ContainsFunc(all, func(s string) bool { return holdsAll(s, f.says...) && !f.never.MatchString(s) }) {
			t.Errorf("no sentence of docs/input.md says that %s", f.what)
		}
	}
}
