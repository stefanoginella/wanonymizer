package scripts

import (
	"fmt"
	"maps"
	"os"
	"regexp"
	"slices"
	"strings"
	"testing"

	"go.yaml.in/yaml/v4"
)

// guardWorkflowYML is the part of ci.yml that lets a job or a step pass
// when it fails.
type guardWorkflowYML struct {
	Jobs map[string]guardJobYML `yaml:"jobs"`
}

type guardJobYML struct {
	ContinueOnError any            `yaml:"continue-on-error"`
	Steps           []guardStepYML `yaml:"steps"`
}

type guardStepYML struct {
	ContinueOnError any `yaml:"continue-on-error"`
}

// reSwallow is a shell command that turns a failed command into a
// success: || true, || :, || exit 0, ; true, set +e (alone or with other
// flags), or set +o errexit.
var reSwallow = regexp.MustCompile(`(?m)\|\|\s*(?:true\b|:(?:$|[\s;)&|])|exit\s+0\b)|;\s*true\b|\bset\s+\+[a-zA-Z]*e|\bset\s+\+o\s+errexit\b`)

// continuesOnError reports whether a continue-on-error value can let a
// failure pass: any value but false (an expression too).
func continuesOnError(v any) bool {
	switch x := v.(type) {
	case nil:
		return false
	case bool:
		return x
	case string:
		return strings.TrimSpace(x) != "false"
	}
	return true
}

// importStep is a step that runs the import tests of Q-003 with the
// container variable set: a job ID and the step's index.
type importStep struct {
	job  string
	step int
}

// importSteps returns the steps of wf that run the import tests with
// importContainerEnv set (the steps that TestQ003CIRunsTheImportTests…
// looks for).
func importSteps(t *testing.T, wf ciWorkflowYML) []importStep {
	t.Helper()
	var out []importStep
	for _, id := range slices.Sorted(maps.Keys(wf.Jobs)) {
		job := wf.Jobs[id]
		for i, step := range job.Steps {
			if slices.ContainsFunc(goTestLines(step.Run), func(line string) bool {
				return runsImportTests(t, line) && importContainerOf(job, step, line) != ""
			}) {
				out = append(out, importStep{id, i})
			}
		}
	}
	return out
}

// importGuardFaults returns each way in which a failed import can pass
// in the steps that run the import tests and in their jobs.
func importGuardFaults(t *testing.T, wf ciWorkflowYML, g guardWorkflowYML, steps []importStep) []string {
	t.Helper()
	var faults []string
	for _, s := range steps {
		gj := g.Jobs[s.job]
		if continuesOnError(gj.ContinueOnError) {
			faults = append(faults, fmt.Sprintf("job %s sets continue-on-error: %v", s.job, gj.ContinueOnError))
		}
		if s.step < len(gj.Steps) && continuesOnError(gj.Steps[s.step].ContinueOnError) {
			faults = append(faults, fmt.Sprintf("job %s, step %d sets continue-on-error: %v",
				s.job, s.step+1, gj.Steps[s.step].ContinueOnError))
		}
		run := strings.ReplaceAll(wf.Jobs[s.job].Steps[s.step].Run, "\\\n", " ")
		if m := reSwallow.FindString(run); m != "" {
			faults = append(faults, fmt.Sprintf("job %s, step %d: its command swallows a failure with %q", s.job, s.step+1, m))
		}
	}
	return faults
}

// Q-003.AC-03 (F-08): a failed import fails the run. Neither the job of
// .github/workflows/ci.yml that runs the import tests nor that step sets
// continue-on-error, and the step's command swallows no failure (|| true,
// || :, || exit 0, ; true, set +e, set +o errexit). The check itself is
// shown to fail on each of these, written into the workflow's own import
// job and step.
func TestQ003TheImportJobNeitherContinuesOnErrorNorSwallowsAFailedImport(t *testing.T) {
	b, err := os.ReadFile(ciWorkflowPath)
	if err != nil {
		t.Fatalf("the CI workflow: %v", err)
	}
	parse := func(t *testing.T) (ciWorkflowYML, guardWorkflowYML, []importStep) {
		t.Helper()
		var wf ciWorkflowYML
		var g guardWorkflowYML
		if err := yaml.Unmarshal(b, &wf); err != nil {
			t.Fatalf("%s: %v", ciWorkflowPath, err)
		}
		if err := yaml.Unmarshal(b, &g); err != nil {
			t.Fatalf("%s: %v", ciWorkflowPath, err)
		}
		steps := importSteps(t, wf)
		if len(steps) == 0 {
			t.Fatalf("no step of %s runs go test with %s and %s on cmd/wanonymizer",
				ciWorkflowPath, importContainerEnv, strings.Join(importTests, " and "))
		}
		return wf, g, steps
	}

	wf, g, steps := parse(t)
	for _, f := range importGuardFaults(t, wf, g, steps) {
		t.Errorf("%s: a failed import would not fail the run: %s", ciWorkflowPath, f)
	}

	appendRun := func(tail string) func(ciWorkflowYML, guardWorkflowYML, importStep) {
		return func(wf ciWorkflowYML, _ guardWorkflowYML, s importStep) {
			wf.Jobs[s.job].Steps[s.step].Run = strings.TrimRight(wf.Jobs[s.job].Steps[s.step].Run, "\n") + tail + "\n"
		}
	}
	for _, m := range []struct {
		name   string
		mutate func(ciWorkflowYML, guardWorkflowYML, importStep)
	}{
		{"continue-on-error: true on the job", func(_ ciWorkflowYML, g guardWorkflowYML, s importStep) {
			j := g.Jobs[s.job]
			j.ContinueOnError = true
			g.Jobs[s.job] = j
		}},
		{"continue-on-error: an expression on the step", func(_ ciWorkflowYML, g guardWorkflowYML, s importStep) {
			g.Jobs[s.job].Steps[s.step].ContinueOnError = "${{ github.event_name == 'push' }}"
		}},
		{"|| true", appendRun(" || true")},
		{"|| :", appendRun(" || :")},
		{"; true", appendRun("; true")},
		{"set +e", func(wf ciWorkflowYML, _ guardWorkflowYML, s importStep) {
			wf.Jobs[s.job].Steps[s.step].Run = "set +e\n" + wf.Jobs[s.job].Steps[s.step].Run
		}},
	} {
		t.Run("the check fails on "+m.name, func(t *testing.T) {
			wf, g, steps := parse(t)
			m.mutate(wf, g, steps[0])
			if faults := importGuardFaults(t, wf, g, steps); len(faults) == 0 {
				t.Errorf("the check passes the import step with %s", m.name)
			}
		})
	}
}
