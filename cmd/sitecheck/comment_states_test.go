package main

import (
	"regexp"
	"testing"
)

// The search for the planted values does not see the state of a comment, so
// a build that loses one still gives a good count.
//
// M-002.AC-03 (F-59)
func TestCommentsOfTheExportsHaveTheStatesOfTheSpec(t *testing.T) {
	for _, export := range exports {
		t.Run(export, func(t *testing.T) {
			emails := map[string]string{}
			for _, v := range readPlanted(t, coreSite, buildOf(export)) {
				emails[v.Name] = v.Value
			}
			text := readExport(t, export)
			for comment, want := range map[string]string{
				"approved": "1", "waiting": "0", "spam": "spam", "trash": "trash",
			} {
				// The state is the text cell after the karma, which is 0.
				state := regexp.MustCompile(`(?s)'` + regexp.QuoteMeta(emails["comment."+comment+".email"]) +
					`',.*?,\s*'?0'?,\s*'([^']*)'`)
				match := state.FindStringSubmatch(text)
				if match == nil {
					t.Errorf("the export has no row of the %s comment", comment)
				} else if match[1] != want {
					t.Errorf("the %s comment has the state %q, want %q", comment, match[1], want)
				}
			}
		})
	}
}
