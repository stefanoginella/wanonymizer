package main

import (
	"strings"
	"testing"
)

// Q-013.AC-02 (supersedes Q-005.AC-02; B-038; constitution: the docs
// match the behavior): the Gravity Forms part of docs/forms.md, the
// section under its heading "Gravity Forms", names example.com, the
// domain of every replaced email that Gravity Forms 2.9.15 and later
// reject on the copy, and the filter gform_email_field_rejectable_values
// that turns the check off.
func TestTheGravityFormsDocsNameTheEmailCheckAndItsFilter(t *testing.T) {
	blocks, headings := mdBlocks(readDoc(t, "docs", "forms.md"))
	if n := strings.Count("\n"+strings.Join(headings, "\n")+"\n", "\nGravity Forms\n"); n != 1 {
		t.Fatalf("docs/forms.md has %d headings \"Gravity Forms\", want 1", n)
	}
	var part strings.Builder
	for _, b := range blocks {
		if b.section == "Gravity Forms" {
			part.WriteString(b.text + "\n")
		}
	}
	for _, name := range []string{"example.com", "gform_email_field_rejectable_values"} {
		if !strings.Contains(part.String(), name) {
			t.Errorf("the Gravity Forms part of docs/forms.md does not name %s", name)
		}
	}
}
