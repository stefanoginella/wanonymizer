package main

import (
	"regexp"
	"slices"
	"strings"
	"testing"
)

// reProduct is a database product as docs/input.md names it.
var reProduct = regexp.MustCompile(`\b(MySQL|MariaDB)\b`)

// versionsOf returns the text that follows each naming of product in s,
// up to the next product: where its versions are.
func versionsOf(s, product string) string {
	var b strings.Builder
	at := reProduct.FindAllStringIndex(s, -1)
	for i, m := range at {
		if s[m[0]:m[1]] != product {
			continue
		}
		end := len(s)
		if i+1 < len(at) {
			end = at[i+1][0]
		}
		b.WriteString(s[m[1]:end] + "\n")
	}
	return b.String()
}

// holdsAll reports whether each of res matches s.
func holdsAll(s string, res ...*regexp.Regexp) bool {
	return !slices.ContainsFunc(res, func(re *regexp.Regexp) bool { return !re.MatchString(s) })
}

// Q-013.AC-02 (supersedes Q-012.AC-04; constitution: the docs match the
// behavior): the place of docs/input.md that says which dumps the tool
// reads names MySQL 5.7 and 8.0 and MariaDB 10.6 and 10.11 beside the
// newer versions.
func TestTheInputDocsNameTheOlderVersionsWhoseDumpsTheToolReads(t *testing.T) {
	blocks, _ := mdBlocks(readDoc(t, "docs", "input.md"))
	reads := regexp.MustCompile(`(?i)\breads?\b`)
	dumps := regexp.MustCompile(`(?i)\bdumps?\b`)
	named := slices.ContainsFunc(blocks, func(b mdBlock) bool {
		if b.code || !holdsAll(b.text, reads, dumps) {
			return false
		}
		for product, versions := range map[string][]string{
			"MySQL":   {"5.7", "8.0", "8.4", "9.x"},
			"MariaDB": {"10.6", "10.11", "11.4", "11.8"},
		} {
			text := versionsOf(b.text, product)
			for _, v := range versions {
				if !word(v).MatchString(text) {
					return false
				}
			}
		}
		return true
	})
	if !named {
		t.Error("no part of docs/input.md that says which dumps the tool reads names MySQL 5.7, 8.0, 8.4, and 9.x and MariaDB 10.6, 10.11, 11.4, and 11.8")
	}
}

// Q-013.AC-02 (supersedes Q-012.AC-04; Q-012 D-01): docs/input.md says
// that the partition rule is the conditional comment that passes inside a
// CREATE TABLE, and that a table partitioned by a text column that the
// run changes may not import.
func TestTheInputDocsNameThePartitionRuleAndItsLimit(t *testing.T) {
	var parts []string
	for _, b := range markdownBlocks(strings.Split(readDoc(t, "docs", "input.md"), "\n")) {
		parts = append(parts, strings.Join(strings.Fields(b), " "))
	}
	for _, c := range []struct {
		what  string
		facts []*regexp.Regexp
	}{
		{"names the partition rule as the one conditional comment that passes inside a CREATE TABLE", []*regexp.Regexp{
			regexp.MustCompile(`(?i)\bconditional comment`),
			regexp.MustCompile("`CREATE TABLE`"),
			regexp.MustCompile(`\bPARTITION BY\b`),
			regexp.MustCompile(`(?i)\b(fine|pass|passes|allowed|accepted|except|exception|only)\b`),
		}},
		{"says that a table partitioned by a text column that the run changes may not import", []*regexp.Regexp{
			regexp.MustCompile(`(?i)\bpartition`),
			regexp.MustCompile(`(?i)\btext\b`),
			regexp.MustCompile(`(?i)\bcolumns?\b`),
			regexp.MustCompile(`(?i)\b(chang|replac|rewrit)`),
			regexp.MustCompile(`(?i)\bimport`),
			regexp.MustCompile(`(?i)\b(not|fails?|refuses?|errors?|stops?)\b`),
		}},
	} {
		if !slices.ContainsFunc(parts, func(p string) bool { return holdsAll(p, c.facts...) }) {
			t.Errorf("no paragraph, list item, or table row of docs/input.md %s", c.what)
		}
	}
}
