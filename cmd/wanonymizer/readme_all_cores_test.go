package main

import (
	"regexp"
	"strings"
	"testing"
)

// reAllCores is a statement that the run uses all cores, such as "on all
// cores" or "all CPU cores".
var reAllCores = regexp.MustCompile(`(?i)\ball (?:CPU )?cores\b`)

// M-009.AC-08 (D-01): the README's speed section says that the run uses
// all cores, next to GOMAXPROCS, which limits them. The wording is not
// tested.
func TestReadmeSpeedSectionSaysTheRunUsesAllCores(t *testing.T) {
	section := readmeSection(t, "speed")
	if len(section) == 0 {
		t.Fatal("README.md has no section whose heading says speed")
	}
	if !reAllCores.MatchString(strings.Join(section, "\n")) {
		t.Errorf("the speed section does not say that the run uses all cores (%s)", reAllCores)
	}
}
