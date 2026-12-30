package main

import (
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"
)

// That the check ends in time is read from GitHub, on the pull request.
//
// M-002.AC-12
func TestGitHubRunsMakeSitesAsItsOwnCheckByTheSameRule(t *testing.T) {
	workflow := readFile(t, filepath.Join("..", "..", ".github", "workflows", "ci.yml"))
	_, text, _ := strings.Cut(workflow, "\njobs:\n")
	jobs := map[string]string{}
	starts := regexp.MustCompile(`(?m)^  [\w-]+:$`).FindAllStringIndex(text, -1)
	for i, start := range starts {
		end := len(text)
		if i+1 < len(starts) {
			end = starts[i+1][0]
		}
		job := text[start[0]:end]
		jobs[setting(job, "name")] = job
	}

	sites, ok := jobs["test sites"]
	if !ok {
		t.Fatal("ci.yml has no job with the name: test sites")
	}
	if !regexp.MustCompile(`(?m)\bmake (?:[\w-]+ )*sites(?: |$)`).MatchString(sites) {
		t.Errorf("the job does not call make sites:\n%s", sites)
	}
	if minutes, err := strconv.Atoi(setting(sites, "timeout-minutes")); err != nil || minutes < 1 || minutes > 20 {
		t.Errorf("timeout-minutes = %q, want at most 20", setting(sites, "timeout-minutes"))
	}
	other, ok := jobs["make check (Linux)"]
	if !ok || setting(other, "needs") == "" || setting(other, "if") == "" {
		t.Fatal("ci.yml has no job make check (Linux) with a rule to compare with")
	}
	for _, key := range []string{"needs", "if"} {
		if got, want := setting(sites, key), setting(other, key); got != want {
			t.Errorf("%s = %q, want %q as in the other jobs", key, got, want)
		}
	}
}

// setting returns the value of a key of the job itself, not of its steps.
func setting(job, key string) string {
	match := regexp.MustCompile(`(?m)^    ` + key + `: *(.*?) *$`).FindStringSubmatch(job)
	if match == nil {
		return ""
	}
	return match[1]
}
