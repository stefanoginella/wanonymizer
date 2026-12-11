package main

// The tests of the upstream-watch program (M-009.AC-06, I-001 D-19). It
// runs as
//
//	go run ./scripts/upstreamwatch -record internal/phonenumbers/UPSTREAM.md -api DIR
//
// with no network: the workflow saves the GitHub API responses in DIR
// first, and the program reads them there:
//
//   - DIR/pulls/<number>.json: GET /repos/nyaruka/phonenumbers/pulls/<number>,
//     for each carried pull request of the record;
//   - DIR/releases.json: GET /repos/nyaruka/phonenumbers/releases;
//   - DIR/issues.json: GET /repos/<this repository>/issues?state=open&labels=upstream-watch.
//
// Its entry point is run(args, stdout, stderr), which returns the exit
// code. On stdout it writes one JSON object, the action of the run:
//
//	{"action": "none"}
//	{"action": "open", "title": "...", "body": "..."}
//	{"action": "update", "issue": 41, "title": "...", "body": "..."}
//
// "update" edits the open issue with the label upstream-watch; the
// workflow then opens the issue, edits it, or does nothing. It exits 0
// with an action, 1 when the record or a response cannot be read (with
// no action on stdout), and 2 on a usage error.

import (
	"bytes"
	"encoding/json"
	"path/filepath"
	"regexp"
	"testing"
)

// watchAction is the JSON object that run writes on stdout.
type watchAction struct {
	Action string `json:"action"`
	Issue  int    `json:"issue"`
	Title  string `json:"title"`
	Body   string `json:"body"`
}

const (
	pull286 = "https://github.com/nyaruka/phonenumbers/pull/286"
	pull287 = "https://github.com/nyaruka/phonenumbers/pull/287"
)

var testRecord = filepath.Join("testdata", "UPSTREAM.md")

// runWatch runs the program on the record of testdata/ and the responses
// of testdata/<responses>/.
func runWatch(t *testing.T, responses string) (int, []byte, []byte) {
	t.Helper()
	var stdout, stderr bytes.Buffer
	code := run([]string{"-record", testRecord, "-api", filepath.Join("testdata", responses)}, &stdout, &stderr)
	return code, stdout.Bytes(), stderr.Bytes()
}

// decodeAction decodes the one JSON object of stdout, in the format of
// watchAction and no other key.
func decodeAction(t *testing.T, stdout []byte) watchAction {
	t.Helper()
	dec := json.NewDecoder(bytes.NewReader(stdout))
	dec.DisallowUnknownFields()
	var a watchAction
	if err := dec.Decode(&a); err != nil {
		t.Fatalf("stdout is not the action object: %v\n%s", err, stdout)
	}
	if dec.More() {
		t.Fatalf("stdout holds more than one action:\n%s", stdout)
	}
	return a
}

// M-009.AC-06 (I-001 D-19): the upstream-watch program opens one issue,
// naming what changed, when a carried pull request of the record changed
// its state (merged, or closed without merge) or upstream published a
// release newer than the record's base, also both at once; it updates
// the open issue with the label upstream-watch instead of opening a
// second one; and it opens none when nothing changed: the pull requests
// are as the record has them and no release is newer than v2.1.0.
func TestUpstreamWatchOpensOneIssueOnlyWhenUpstreamChanged(t *testing.T) {
	cases := []struct {
		responses string
		action    string
		issue     int
		names     []*regexp.Regexp // what the title or body names
	}{
		{"unchanged", "none", 0, nil},
		{"merged", "open", 0, []*regexp.Regexp{regexp.MustCompile(regexp.QuoteMeta(pull286)), regexp.MustCompile(`(?i)\bmerged\b`)}},
		{"closed", "open", 0, []*regexp.Regexp{regexp.MustCompile(regexp.QuoteMeta(pull287)), regexp.MustCompile(`(?i)\bclosed\b`)}},
		{"release", "open", 0, []*regexp.Regexp{regexp.MustCompile(`\bv2\.2\.0\b`)}},
		{"merged-and-release", "open", 0, []*regexp.Regexp{
			regexp.MustCompile(regexp.QuoteMeta(pull286)), regexp.MustCompile(`(?i)\bmerged\b`), regexp.MustCompile(`\bv2\.2\.0\b`),
		}},
		{"open-issue", "update", 41, []*regexp.Regexp{regexp.MustCompile(regexp.QuoteMeta(pull286)), regexp.MustCompile(`(?i)\bmerged\b`)}},
	}
	for _, c := range cases {
		t.Run(c.responses, func(t *testing.T) {
			code, stdout, stderr := runWatch(t, c.responses)
			if code != 0 {
				t.Fatalf("exit code %d, want 0; stderr:\n%s", code, stderr)
			}
			a := decodeAction(t, stdout)
			if a.Action != c.action || a.Issue != c.issue {
				t.Fatalf("action %q on issue %d, want %q on issue %d:\n%s", a.Action, a.Issue, c.action, c.issue, stdout)
			}
			if c.action == "none" {
				if a.Title != "" || a.Body != "" {
					t.Errorf("action none with title %q and body %q, want neither", a.Title, a.Body)
				}
				return
			}
			if a.Title == "" || a.Body == "" {
				t.Errorf("title %q, body %q; want both", a.Title, a.Body)
			}
			text := a.Title + "\n" + a.Body
			for _, re := range c.names {
				if !re.MatchString(text) {
					t.Errorf("the issue does not name %s:\n%s", re, text)
				}
			}
		})
	}
}

// M-009.AC-06, edge: when the response of a carried pull request is
// missing, the program cannot tell whether it changed: it exits 1 and
// writes no action, so the workflow fails instead of reporting that
// nothing changed.
func TestUpstreamWatchFailsWithoutTheResponseOfACarriedPullRequest(t *testing.T) {
	code, stdout, _ := runWatch(t, "missing-pull")
	if code != 1 {
		t.Errorf("exit code %d, want 1", code)
	}
	if len(bytes.TrimSpace(stdout)) != 0 {
		t.Errorf("stdout holds %q, want no action", stdout)
	}
}
