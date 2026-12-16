package scripts

import (
	"maps"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	"go.yaml.in/yaml/v4"
)

var (
	watchWorkflowPath = filepath.Join(root, ".github", "workflows", "upstream-watch.yml")
	// rePinnedAction is an action pinned by a full commit SHA.
	rePinnedAction = regexp.MustCompile(`^[\w.-]+/[\w./-]+@[0-9a-f]{40}$`)
	// reWeeklyCron is a cron schedule that runs once a week: a minute,
	// an hour, any day of the month, any month, and one day of the week.
	reWeeklyCron = regexp.MustCompile(`(?i)^\s*\d{1,2}\s+\d{1,2}\s+\*\s+\*\s+(?:[0-7]|sun|mon|tue|wed|thu|fri|sat)\s*$`)
	// reSecretUse is a reference to a secret of the repository.
	reSecretUse = regexp.MustCompile(`secrets\.(\w+)`)
)

// watchWorkflow is the part of a GitHub Actions workflow that the test
// reads.
type watchWorkflow struct {
	On          map[string]any         `yaml:"on"`
	Permissions any                    `yaml:"permissions"`
	Jobs        map[string]watchJobYML `yaml:"jobs"`
}

type watchJobYML struct {
	Permissions any            `yaml:"permissions"`
	Uses        string         `yaml:"uses"`
	Steps       []watchStepYML `yaml:"steps"`
}

type watchStepYML struct {
	Uses string `yaml:"uses"`
	Run  string `yaml:"run"`
}

// wantWatchPermissions are the only permissions of the upstream-watch
// workflow (I-001 D-19): reading the repository and writing issues.
var wantWatchPermissions = map[string]string{"contents": "read", "issues": "write"}

// permissionsOf returns a permissions block as a map, and false when it
// is not one (read-all, write-all).
func permissionsOf(v any) (map[string]string, bool) {
	m, ok := v.(map[string]any)
	if !ok {
		return nil, false
	}
	out := map[string]string{}
	for k, val := range m {
		s, ok := val.(string)
		if !ok {
			return nil, false
		}
		out[k] = s
	}
	return out, true
}

// M-009.AC-06 (I-001 D-19): .github/workflows/upstream-watch.yml runs on
// a weekly schedule and on manual start (workflow_dispatch) only; its
// permissions are exactly contents: read and issues: write, and no job
// asks for more; it uses no secret but GITHUB_TOKEN; every action it
// uses is pinned by a full commit SHA; and a step runs the decision
// program, scripts/upstreamwatch.
func TestUpstreamWatchWorkflowRunsWeeklyWithReadAndIssuesOnly(t *testing.T) {
	b, err := os.ReadFile(watchWorkflowPath) //nolint:gosec // G304: a file of the repository
	if err != nil {
		t.Fatalf("the upstream-watch workflow: %v", err)
	}
	var wf watchWorkflow
	if err := yaml.Unmarshal(b, &wf); err != nil {
		t.Fatalf("%s: %v", watchWorkflowPath, err)
	}

	triggers := slices.Sorted(maps.Keys(wf.On))
	if !slices.Equal(triggers, []string{"schedule", "workflow_dispatch"}) {
		t.Errorf("on: %q, want schedule and workflow_dispatch only", triggers)
	}
	crons, _ := wf.On["schedule"].([]any)
	if len(crons) == 0 {
		t.Errorf("on.schedule = %v, want a weekly cron", wf.On["schedule"])
	}
	for _, c := range crons {
		m, _ := c.(map[string]any)
		cron, _ := m["cron"].(string)
		if !reWeeklyCron.MatchString(cron) {
			t.Errorf("on.schedule cron %q, want one run a week (m h * * <weekday>)", cron)
		}
	}

	top, ok := permissionsOf(wf.Permissions)
	if !ok || !maps.Equal(top, wantWatchPermissions) {
		t.Errorf("permissions: %v, want exactly %v", wf.Permissions, wantWatchPermissions)
	}
	if len(wf.Jobs) == 0 {
		t.Fatal("the workflow has no job")
	}
	runsWatch := false
	for name, job := range wf.Jobs {
		if job.Permissions != nil {
			perms, ok := permissionsOf(job.Permissions)
			if !ok {
				t.Errorf("job %s: permissions %v, want a subset of %v", name, job.Permissions, wantWatchPermissions)
			}
			for k, v := range perms {
				if v != "none" && wantWatchPermissions[k] != v {
					t.Errorf("job %s: permission %s: %s, beyond %v", name, k, v, wantWatchPermissions)
				}
			}
		}
		uses := []string{job.Uses}
		for _, s := range job.Steps {
			uses = append(uses, s.Uses)
			runsWatch = runsWatch || strings.Contains(s.Run, "./scripts/upstreamwatch")
		}
		for _, u := range uses {
			if u != "" && !strings.HasPrefix(u, "./") && !rePinnedAction.MatchString(strings.TrimSpace(u)) {
				t.Errorf("job %s uses %q, want an action pinned by a full commit SHA", name, u)
			}
		}
	}
	if !runsWatch {
		t.Error("no step runs ./scripts/upstreamwatch, the program that decides on the issue")
	}
	for _, m := range reSecretUse.FindAllStringSubmatch(string(b), -1) {
		if m[1] != "GITHUB_TOKEN" {
			t.Errorf("the workflow uses the secret %s; want GITHUB_TOKEN only", m[1])
		}
	}
}
