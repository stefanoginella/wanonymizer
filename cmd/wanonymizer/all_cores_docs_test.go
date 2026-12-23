package main

import (
	"regexp"
	"strings"
	"testing"
)

// reAllCores is a statement that the run uses all cores, such as "on all
// cores" or "all CPU cores".
var reAllCores = regexp.MustCompile(`(?i)\ball (?:CPU )?cores\b`)

// Q-013.AC-02 (supersedes M-009.AC-08; M-009 D-01): the speed section of
// docs/usage.md says that the run uses all cores, next to GOMAXPROCS,
// which limits them. The wording is not tested.
func TestTheSpeedDocsSayTheRunUsesAllCores(t *testing.T) {
	section := docSection(t, "speed", "docs", "usage.md")
	if len(section) == 0 {
		t.Fatal("docs/usage.md has no section whose heading says speed")
	}
	if !reAllCores.MatchString(strings.Join(section, "\n")) {
		t.Errorf("the speed section does not say that the run uses all cores (%s)", reAllCores)
	}
}
