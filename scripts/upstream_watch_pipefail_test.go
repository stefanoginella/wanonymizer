package scripts

import (
	"os"
	"strings"
	"testing"

	"go.yaml.in/yaml/v4"
)

// shellDefaults is the defaults.run.shell of a workflow or a job.
type shellDefaults struct {
	Run struct {
		Shell string `yaml:"shell"`
	} `yaml:"run"`
}

// pipefailWorkflow is the part of a workflow that sets the shell of its
// run steps.
type pipefailWorkflow struct {
	Defaults shellDefaults `yaml:"defaults"`
	Jobs     map[string]struct {
		Defaults shellDefaults `yaml:"defaults"`
		Steps    []struct {
			Name  string `yaml:"name"`
			Run   string `yaml:"run"`
			Shell string `yaml:"shell"`
		} `yaml:"steps"`
	} `yaml:"jobs"`
}

// failsOnAPipe reports whether a step shell stops on a failed command in
// a pipe: GitHub runs the shell "bash" as bash -eo pipefail, and the
// default with no shell set as bash -e, without pipefail.
func failsOnAPipe(shell string) bool {
	shell = strings.TrimSpace(shell)
	return shell == "bash" || strings.Contains(shell, "pipefail")
}

// M-009.AC-06: every run step of the upstream-watch workflow fails when
// a command in a pipe fails, so a failed fetch of the releases or the
// tags fails the run instead of reporting no new release.
func TestUpstreamWatchWorkflowFailsOnAFailedCommandInAPipe(t *testing.T) {
	b, err := os.ReadFile(watchWorkflowPath) //nolint:gosec // G304: a file of the repository
	if err != nil {
		t.Fatalf("the upstream-watch workflow: %v", err)
	}
	var wf pipefailWorkflow
	if err := yaml.Unmarshal(b, &wf); err != nil {
		t.Fatalf("%s: %v", watchWorkflowPath, err)
	}
	steps := 0
	for name, job := range wf.Jobs {
		for i, s := range job.Steps {
			if s.Run == "" {
				continue
			}
			steps++
			shell := s.Shell
			if shell == "" {
				shell = job.Defaults.Run.Shell
			}
			if shell == "" {
				shell = wf.Defaults.Run.Shell
			}
			if !failsOnAPipe(shell) {
				t.Errorf("job %s, step %d %q: shell %q, want bash (bash -eo pipefail)", name, i+1, s.Name, shell)
			}
		}
	}
	if steps == 0 {
		t.Fatal("the workflow has no run step")
	}
}
