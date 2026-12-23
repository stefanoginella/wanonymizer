package main

import (
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/testutil"
)

var (
	reMarkdownHeading = regexp.MustCompile(`^(#{1,6}) `)
	reListItem        = regexp.MustCompile(`^\s*(?:[-*+]|\d+\.)\s`)
	// reSpeedFigure is a speed figure, such as 14 MiB/s or 220 MB/s.
	reSpeedFigure = regexp.MustCompile(`\b\d+(?:\.\d+)?\s?(?:KiB|MiB|GiB|KB|MB|GB)/s\b`)
	// reCoreCount is a machine's core count, such as 16 cores or a
	// 16-core machine.
	reCoreCount   = regexp.MustCompile(`(?i)\b\d+[- ](?:cores?|CPUs?)\b`)
	reHeapFigure  = regexp.MustCompile(`\b256\s?Mi?B\b`)
	reCacheFigure = regexp.MustCompile(`\b64\s?Mi?B\b`)
	reGOMAXPROCS  = regexp.MustCompile(`\bGOMAXPROCS\b`)
)

// docSection returns the lines of the first section of the doc at path
// (from the root of the repository) whose heading holds word, without
// case, up to the next heading of its level or above; nil when there is
// none.
func docSection(t *testing.T, word string, path ...string) []string {
	t.Helper()
	var section []string
	level := 0
	for _, line := range strings.Split(readDoc(t, path...), "\n") {
		m := reMarkdownHeading.FindStringSubmatch(line)
		switch {
		case m != nil && level == 0 && strings.Contains(strings.ToLower(line), word):
			level = len(m[1])
		case m != nil && level > 0 && len(m[1]) <= level:
			return section
		case level > 0:
			section = append(section, line)
		}
	}
	return section
}

// markdownBlocks splits lines into blocks: each table row, each list
// item with its next lines, and each paragraph.
func markdownBlocks(lines []string) []string {
	var blocks, cur []string
	flush := func() {
		if len(cur) > 0 {
			blocks = append(blocks, strings.Join(cur, "\n"))
			cur = nil
		}
	}
	for _, l := range lines {
		switch {
		case strings.TrimSpace(l) == "":
			flush()
		case strings.HasPrefix(strings.TrimSpace(l), "|"):
			flush()
			blocks = append(blocks, l)
		case reListItem.MatchString(l):
			flush()
			cur = append(cur, l)
		default:
			cur = append(cur, l)
		}
	}
	flush()
	return blocks
}

// Q-013.AC-02 (supersedes M-009.AC-08; M-009 D-01, D-02, D-03): the
// speed section of docs/usage.md names GOMAXPROCS as what limits the
// cores that a run uses, states the 256 MB memory figure and the cache
// bound of about 64 MB, gives the machine's core count, and names each
// mix of the generator in a paragraph, list item, or table row with two
// speed figures, before and after M-009. The figures themselves come
// from the measurement of M-009.T-09; the wording is not tested.
func TestTheSpeedDocsGiveTheFiguresOfBothMixes(t *testing.T) {
	section := docSection(t, "speed", "docs", "usage.md")
	if len(section) == 0 {
		t.Fatal("docs/usage.md has no section whose heading says speed")
	}
	text := strings.Join(section, "\n")
	for _, c := range []struct {
		what string
		re   *regexp.Regexp
	}{
		{"GOMAXPROCS", reGOMAXPROCS},
		{"the 256 MB memory figure", reHeapFigure},
		{"the cache bound of 64 MB", reCacheFigure},
		{"the machine's core count", reCoreCount},
	} {
		if !c.re.MatchString(text) {
			t.Errorf("the speed section does not state %s (%s)", c.what, c.re)
		}
	}
	blocks := markdownBlocks(section)
	for _, mix := range []string{testutil.PhoneDenseMix, testutil.NoPluginMix} {
		if !slices.ContainsFunc(blocks, func(b string) bool {
			return slices.Contains(backtickSpans([]byte(b)), mix) && len(reSpeedFigure.FindAllString(b, -1)) >= 2
		}) {
			t.Errorf("no paragraph, list item, or table row of the speed section names the mix `%s` with two speed figures, before and after", mix)
		}
	}
}
