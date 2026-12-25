package testutil

import (
	"regexp"
	"strings"
)

var (
	reDocHeading = regexp.MustCompile(`^(#{1,6}) +(.*?) *$`)
	reCodeSpan   = regexp.MustCompile("`([^`\n]+)`")
)

// DocsList returns the entries of a word list of a Markdown page: each
// code span, in order, of the section whose heading is heading, compared
// without case, its subsections included. It returns nil when the page
// has no such section, or when the section has no code span.
func DocsList(page []byte, heading string) []string {
	var out []string
	level := 0 // the section's, 0 outside of it
	for _, line := range strings.Split(string(page), "\n") {
		if m := reDocHeading.FindStringSubmatch(line); m != nil {
			switch {
			case level == 0 && strings.EqualFold(m[2], heading):
				level = len(m[1])
				continue
			case level > 0 && len(m[1]) <= level:
				return out
			}
		}
		if level == 0 {
			continue
		}
		for _, m := range reCodeSpan.FindAllStringSubmatch(line, -1) {
			out = append(out, m[1])
		}
	}
	return out
}

// The headings of the sections of docs/sweep.md that hold a word list of
// the sweep (Q-019).
const (
	SettingWordsHeading  = "Setting words"                       // Q-019.AC-01
	FieldSettingsHeading = "Settings of a form field definition" // Q-019.AC-03
	CommonWordsHeading   = "Common words"                        // Q-019.AC-05
)
