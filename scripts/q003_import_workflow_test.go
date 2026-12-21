package scripts

import (
	"encoding/json"
	"fmt"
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
	ciWorkflowPath = filepath.Join(root, ".github", "workflows", "ci.yml")
	// importTests are the import tests of Q-003 in cmd/wanonymizer: the
	// golden fixtures and their outputs (AC-02), and the --strict output
	// of a key column with no rule (AC-01).
	importTests = []string{
		"TestQ003EachGoldenFixtureAndItsOutputsImportIntoMariaDB",
		"TestQ003StrictGivesAKeyColumnWithNoRuleADistinctFillerAndTheOutputImports",
	}
	// reMariaDB118 is the MariaDB 11.8 image, from Docker Hub or ECR
	// Public's copy of the Docker official images, pinned by digest
	// (Q-003 D-01).
	reMariaDB118 = regexp.MustCompile(`^(?:public\.ecr\.aws/docker/library/|docker\.io/library/)?mariadb:11\.8(?:\.\d+)?(?:-[\w.]+)?@sha256:[0-9a-f]{64}$`)
	// reGateJobs is a JSON list of job IDs in the gate's step.
	reGateJobs = regexp.MustCompile(`jobs='(\[[^']*\])'`)
	// reRunFlag is the -run flag of a go test command and its pattern.
	reRunFlag = regexp.MustCompile(`(?:^|\s)--?run(?:=|\s+)('[^']*'|"[^"]*"|\S+)`)
	// reServiceID is a job's service container ID expression.
	reServiceID = regexp.MustCompile(`^\$\{\{\s*job\.services\.([\w-]+)\.id\s*\}\}$`)
)

// importContainerEnv is the variable that names the MariaDB container of
// the import tests (cmd/wanonymizer, Q-003 D-02).
const importContainerEnv = "WANONYMIZER_IMPORT_CONTAINER"

// ciWorkflowYML is the part of ci.yml that the test reads.
type ciWorkflowYML struct {
	Jobs map[string]ciJobYML `yaml:"jobs"`
}

type ciJobYML struct {
	Name     string                  `yaml:"name"`
	Needs    any                     `yaml:"needs"`
	If       any                     `yaml:"if"`
	RunsOn   any                     `yaml:"runs-on"`
	Env      map[string]any          `yaml:"env"`
	Services map[string]ciServiceYML `yaml:"services"`
	Steps    []ciStepYML             `yaml:"steps"`
}

type ciServiceYML struct {
	Image string `yaml:"image"`
}

type ciStepYML struct {
	Run string         `yaml:"run"`
	Env map[string]any `yaml:"env"`
}

// needsOf returns a job's needs as a list.
func needsOf(v any) []string {
	switch n := v.(type) {
	case string:
		return []string{n}
	case []any:
		var out []string
		for _, x := range n {
			out = append(out, fmt.Sprint(x))
		}
		return out
	}
	return nil
}

// oneSpace returns s with each run of white space as one space, trimmed.
func oneSpace(s string) string { return strings.Join(strings.Fields(s), " ") }

// goTestLines returns the go test command lines of a step's script, each
// with its backslash line continuations joined.
func goTestLines(run string) []string {
	var out []string
	for line := range strings.SplitSeq(strings.ReplaceAll(run, "\\\n", " "), "\n") {
		if strings.Contains(line, "go test") {
			out = append(out, line)
		}
	}
	return out
}

// runsImportTests reports whether a go test command line runs every test
// of importTests: it tests ./cmd/wanonymizer or ./..., and its -run
// pattern, if it has one, matches each name as go test matches a
// top-level test.
func runsImportTests(t *testing.T, line string) bool {
	t.Helper()
	if !strings.Contains(line, "./cmd/wanonymizer") && !strings.Contains(line, "./...") {
		return false
	}
	m := reRunFlag.FindStringSubmatch(line)
	if m == nil {
		return true
	}
	pattern := strings.Trim(m[1], `'"`)
	top := strings.SplitN(pattern, "/", 2)[0]
	re, err := regexp.Compile(top)
	if err != nil {
		t.Errorf("go test -run %q: %v", pattern, err)
		return false
	}
	for _, name := range importTests {
		if !re.MatchString(name) {
			return false
		}
	}
	return true
}

// importContainerOf returns the value of importContainerEnv for a go
// test line of a step in a job: set on the line itself, on the step, or
// on the job; "" when none sets it.
func importContainerOf(job ciJobYML, step ciStepYML, line string) string {
	re := regexp.MustCompile(`(?:^|\s)` + importContainerEnv + `=('[^']*'|"[^"]*"|\S+)\s`)
	if m := re.FindStringSubmatch(line); m != nil {
		return strings.Trim(m[1], `'"`)
	}
	for _, env := range []map[string]any{step.Env, job.Env} {
		if v, ok := env[importContainerEnv]; ok {
			return fmt.Sprint(v)
		}
	}
	return ""
}

// startsMariaDB118 reports how a job starts the container that container
// names, from the MariaDB 11.8 image pinned by digest: a docker run step
// before the step at index before with --name container, or a service
// whose ID the variable takes. It returns "" when the job does not.
func startsMariaDB118(job ciJobYML, container string, before int) string {
	if m := reServiceID.FindStringSubmatch(container); m != nil {
		if s, ok := job.Services[m[1]]; ok && reMariaDB118.MatchString(strings.TrimSpace(s.Image)) {
			return "service " + m[1]
		}
		return ""
	}
	for i, step := range job.Steps[:before] {
		run := strings.ReplaceAll(step.Run, "\\\n", " ")
		if !strings.Contains(run, "docker run") {
			continue
		}
		// The name as written, or the variable where the step's or the
		// job's env sets it to the same name.
		names := []string{container}
		for _, env := range []map[string]any{step.Env, job.Env} {
			if v, ok := env[importContainerEnv]; ok {
				if fmt.Sprint(v) == container {
					names = append(names, "$"+importContainerEnv, "${"+importContainerEnv+"}")
				}
				break
			}
		}
		fields := strings.Fields(run)
		named, pinned := false, false
		for j, f := range fields {
			f = strings.Trim(f, `'"`)
			for _, n := range names {
				named = named || f == "--name="+n || (f == "--name" && j+1 < len(fields) && strings.Trim(fields[j+1], `'"`) == n)
			}
			pinned = pinned || reMariaDB118.MatchString(f)
		}
		if named && pinned {
			return fmt.Sprintf("step %d", i+1)
		}
	}
	return ""
}

// Q-003.AC-03 (D-01, D-02): .github/workflows/ci.yml has a job that
// starts MariaDB 11.8 from an image pinned by digest, names that
// container in WANONYMIZER_IMPORT_CONTAINER, and runs go test on
// cmd/wanonymizer with both import tests of Q-003 (AC-01, AC-02); it runs
// on Linux, where Docker is, and on each pull request and push that runs
// the full checks: it needs the changes job and has the if: of the other
// full-check jobs (check-race), so the Markdown-only path skips it; and
// the gate make check (Linux) needs it and counts it among the Linux
// jobs that must pass, so a failed import fails the run.
func TestQ003CIRunsTheImportTestsAndAFailedImportFailsTheGate(t *testing.T) {
	for _, name := range importTests {
		files, err := filepath.Glob(filepath.Join(root, "cmd", "wanonymizer", "*_test.go"))
		if err != nil {
			t.Fatal(err)
		}
		defined := slices.ContainsFunc(files, func(f string) bool {
			b, err := os.ReadFile(f) //nolint:gosec // G304: a file of the repository
			return err == nil && strings.Contains(string(b), "func "+name+"(t *testing.T)")
		})
		if !defined {
			t.Fatalf("cmd/wanonymizer defines no test %s", name)
		}
	}

	b, err := os.ReadFile(ciWorkflowPath) //nolint:gosec // G304: a file of the repository
	if err != nil {
		t.Fatalf("the CI workflow: %v", err)
	}
	var wf ciWorkflowYML
	if err := yaml.Unmarshal(b, &wf); err != nil {
		t.Fatalf("%s: %v", ciWorkflowPath, err)
	}

	importJob := ""
	for _, id := range slices.Sorted(maps.Keys(wf.Jobs)) {
		job := wf.Jobs[id]
		for i, step := range job.Steps {
			for _, line := range goTestLines(step.Run) {
				if !runsImportTests(t, line) {
					continue
				}
				container := importContainerOf(job, step, line)
				if container == "" {
					// The import tests skip there (D-02).
					continue
				}
				if startsMariaDB118(job, container, i) == "" {
					t.Errorf("job %s, step %d: %s=%s names no container that the job starts from mariadb:11.8 pinned by digest",
						id, i+1, importContainerEnv, container)
					continue
				}
				importJob = id
			}
		}
	}
	if importJob == "" {
		t.Fatalf("no job of %s starts MariaDB 11.8 and runs go test with %s and %s on cmd/wanonymizer",
			ciWorkflowPath, importContainerEnv, strings.Join(importTests, " and "))
	}

	job := wf.Jobs[importJob]
	if runsOn := fmt.Sprint(job.RunsOn); !strings.HasPrefix(runsOn, "ubuntu-") {
		t.Errorf("job %s runs on %q, want a Linux runner (ubuntu-*), which has Docker", importJob, runsOn)
	}
	if !slices.Contains(needsOf(job.Needs), "changes") {
		t.Errorf("job %s needs %v, want the changes job", importJob, needsOf(job.Needs))
	}
	race, ok := wf.Jobs["check-race"]
	if !ok {
		t.Fatal("ci.yml has no check-race job, the full-check job whose if: the import job takes")
	}
	if got, want := oneSpace(fmt.Sprint(job.If)), oneSpace(fmt.Sprint(race.If)); got != want {
		t.Errorf("job %s has if: %q, want the if: of the full-check jobs %q", importJob, got, want)
	}

	gateID := ""
	for id, j := range wf.Jobs {
		if j.Name == "make check (Linux)" {
			gateID = id
		}
	}
	if gateID == "" {
		t.Fatal("ci.yml has no job named make check (Linux), the gate")
	}
	gate := wf.Jobs[gateID]
	if !slices.Contains(needsOf(gate.Needs), importJob) {
		t.Errorf("the gate %s needs %v, want the import job %s among them", gateID, needsOf(gate.Needs), importJob)
	}
	counted := false
	for _, step := range gate.Steps {
		for _, m := range reGateJobs.FindAllStringSubmatch(step.Run, -1) {
			var jobs []string
			if err := json.Unmarshal([]byte(m[1]), &jobs); err != nil {
				t.Errorf("the gate's jobs list %s: %v", m[1], err)
				continue
			}
			if slices.Contains(jobs, "check-race") && slices.Contains(jobs, importJob) {
				counted = true
			}
		}
	}
	if !counted {
		t.Errorf("the gate %s does not count the import job %s in its list of Linux jobs that must pass (the one with check-race)",
			gateID, importJob)
	}
}
