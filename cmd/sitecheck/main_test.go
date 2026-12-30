package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"
)

// The site folder of the milestone, and two small made-up ones.
var (
	coreSite  = filepath.Join("..", "..", "testsites", "core")
	formsSite = filepath.Join("testdata", "forms")
	marksSite = filepath.Join("testdata", "marks")
)

// A planted is one entry of planted.json or secrets-<build>.json.
type planted struct {
	Name    string  `json:"name"`
	Value   string  `json:"value"`
	Product string  `json:"product"`
	Kind    string  `json:"kind"`
	Open    string  `json:"open,omitempty"`
	Places  []place `json:"places"`
}

// A harmless is one entry of harmless.json.
type harmless struct {
	Name  string `json:"name"`
	Value string `json:"value"`
	Place place  `json:"place"`
}

type place struct {
	Table  string            `json:"table"`
	Column string            `json:"column"`
	Where  map[string]string `json:"where"`
}

// A result is what a run of a program left behind.
type result struct {
	stdout, stderr string
	code           int
}

// A report is the output of sitecheck for one export: the four numbers as
// they are printed, and the lines after them.
type report struct {
	found, stay, open, failed string
	details                   []string
}

// programFolder outlives each single test, so all tests share one build.
var programFolder string

func TestMain(m *testing.M) {
	var err error
	if programFolder, err = os.MkdirTemp("", "sitecheck"); err != nil {
		panic(err)
	}
	code := m.Run()
	if err := os.RemoveAll(programFolder); err != nil {
		panic(err)
	}
	os.Exit(code)
}

var buildProgram = sync.OnceValues(func() (string, error) {
	program := filepath.Join(programFolder, "sitecheck")
	out, err := exec.Command("go", "build", "-o", program, ".").CombinedOutput()
	if err != nil {
		return "", fmt.Errorf("go build: %w\n%s", err, out)
	}
	return program, nil
})

// sitecheck runs the built program and returns what it left behind.
func sitecheck(t *testing.T, args ...string) result {
	t.Helper()
	program, err := buildProgram()
	if err != nil {
		t.Fatal(err)
	}
	return run(t, exec.Command(program, args...))
}

// run starts the command and stops it after ten minutes, so that a run
// that waits for ever fails its own test only.
func run(t *testing.T, cmd *exec.Cmd) result {
	t.Helper()
	ctx, cancel := context.WithTimeout(t.Context(), 10*time.Minute)
	defer cancel()
	limited := exec.CommandContext(ctx, cmd.Path, cmd.Args[1:]...)
	limited.Dir, limited.Env = cmd.Dir, cmd.Env
	limited.WaitDelay = 10 * time.Second
	var stdout, stderr bytes.Buffer
	limited.Stdout, limited.Stderr = &stdout, &stderr
	if err := limited.Run(); err != nil {
		if exit := (*exec.ExitError)(nil); !errors.As(err, &exit) {
			t.Fatalf("%s did not run: %v", cmd, err)
		}
	}
	if ctx.Err() != nil {
		t.Fatalf("%s did not end: %v\n%s%s", cmd, ctx.Err(), &stdout, &stderr)
	}
	return result{stdout.String(), stderr.String(), limited.ProcessState.ExitCode()}
}

// parseReport reads the output for one export. The five first lines have a
// fixed form; the details can come in any order.
func parseReport(t *testing.T, export string, r result) report {
	t.Helper()
	reports := parseReports(t, r)
	if len(reports) != 1 || !strings.HasPrefix(r.stdout, export+"\n") {
		t.Fatalf("stdout is not the report of %s:\n%s\nstderr:\n%s", export, r.stdout, r.stderr)
	}
	return reports[export]
}

// exportLine is the first line of a report: a file name alone.
var exportLine = regexp.MustCompile(`^[\w.-]+\.sql(\.gz)?$`)

// parseReports reads the output for several exports, by file name.
func parseReports(t *testing.T, r result) map[string]report {
	t.Helper()
	labels := []string{
		"planted values found in the unchanged export: ",
		"planted values that stay: ",
		"open values that stay: ",
		"failed checks: ",
	}
	reports := map[string]report{}
	lines := strings.Split(strings.TrimSuffix(r.stdout, "\n"), "\n")
	name := ""
	for i := 0; i < len(lines); i++ {
		if !exportLine.MatchString(lines[i]) {
			if name != "" {
				current := reports[name]
				current.details = append(current.details, lines[i])
				reports[name] = current
			}
			continue
		}
		name = lines[i]
		var numbers [4]string
		for n, label := range labels {
			i++
			if i == len(lines) || !strings.HasPrefix(lines[i], label) {
				t.Fatalf("the report of %s has no line %q in its place:\n%s\nstderr:\n%s",
					name, label, r.stdout, r.stderr)
			}
			numbers[n] = strings.TrimPrefix(lines[i], label)
		}
		reports[name] = report{numbers[0], numbers[1], numbers[2], numbers[3], nil}
	}
	return reports
}

// detailsOf returns the details of these kinds, sorted.
func (r report) detailsOf(kinds ...string) []string {
	var found []string
	for _, line := range r.details {
		for _, kind := range kinds {
			if strings.HasPrefix(line, kind+": ") {
				found = append(found, line)
			}
		}
	}
	slices.Sort(found)
	return found
}

// checkPlanted compares the first count of a report, and all lines about
// single values.
func checkPlanted(t *testing.T, got report, found, stay, open string, details ...string) {
	t.Helper()
	if got.found != found {
		t.Errorf("planted values found in the unchanged export: %s, want %s", got.found, found)
	}
	if got.stay != stay {
		t.Errorf("planted values that stay: %s, want %s", got.stay, stay)
	}
	if got.open != open {
		t.Errorf("open values that stay: %s, want %s", got.open, open)
	}
	slices.Sort(details)
	if lines := got.detailsOf("stays", "open", "open mark can be removed"); !slices.Equal(lines, details) {
		t.Errorf("details about values = %q, want %q", lines, details)
	}
}

func checkCode(t *testing.T, r result, want int) {
	t.Helper()
	if r.code != want {
		t.Errorf("exit code = %d, want %d\nstdout:\n%s\nstderr:\n%s", r.code, want, r.stdout, r.stderr)
	}
}

var zeroCount = regexp.MustCompile(`(?m): 0( of \d+)?$`)

// checkNothingIsZero fails when the output shows a zero for a number that
// the run could not know.
func checkNothingIsZero(t *testing.T, r result) {
	t.Helper()
	if zeros := zeroCount.FindAllString(r.stdout, -1); zeros != nil {
		t.Errorf("the output shows a zero for something not measured:\n%s", r.stdout)
	}
}

// checkHidesValues fails when the output holds a unique value of the lists.
func checkHidesValues(t *testing.T, values []planted, r result) {
	t.Helper()
	for _, v := range values {
		if v.Kind == "unique" && strings.Contains(r.stdout+r.stderr, v.Value) {
			t.Errorf("the output holds the value of %s", v.Name)
		}
	}
}

// readPlanted reads the planted list of a site and the secrets of a build.
func readPlanted(t *testing.T, site, build string) []planted {
	t.Helper()
	var values []planted
	for _, name := range []string{"planted.json", "secrets-" + build + ".json"} {
		var list struct {
			Values []planted `json:"values"`
		}
		readJSON(t, filepath.Join(site, name), &list)
		if len(list.Values) == 0 {
			t.Fatalf("%s holds no value", name)
		}
		values = append(values, list.Values...)
	}
	return values
}

func readJSON(t *testing.T, path string, into any) {
	t.Helper()
	if err := json.Unmarshal([]byte(readFile(t, path)), into); err != nil {
		t.Fatalf("%s: %v", path, err)
	}
}

func readFile(t *testing.T, path string) string {
	t.Helper()
	content, err := os.ReadFile(path) //nolint:gosec // a path that the test itself names
	if err != nil {
		t.Fatal(err)
	}
	return string(content)
}

// writeFile writes a file into a new folder and returns its path.
func writeFile(t *testing.T, name, content string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), name)
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}
