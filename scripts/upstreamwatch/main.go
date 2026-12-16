// Command upstreamwatch decides whether the upstream of the phonenumbers
// copy changed since its record, internal/phonenumbers/UPSTREAM.md, and
// what the upstream-watch workflow does about it (I-001 D-19). Run it as
//
//	go run ./scripts/upstreamwatch -record FILE -api DIR
//
// FILE is the record, in the line format of upstreamRecord in
// scripts/phonenumbers_copy_test.go. DIR holds the GitHub API responses,
// saved by the workflow beforehand, so the program opens no connection:
//
//   - DIR/pulls/<number>.json: GET /repos/nyaruka/phonenumbers/pulls/<number>,
//     for each carried pull request of the record;
//   - DIR/releases.json: GET /repos/nyaruka/phonenumbers/releases;
//   - DIR/tags.json, when it exists: GET /repos/nyaruka/phonenumbers/tags;
//   - DIR/issues.json: GET /repos/<this repository>/issues?state=open&labels=upstream-watch.
//
// Upstream changed when a carried pull request is no longer in the state
// that the record has (open, merged, or closed without merge), or when
// upstream published a release newer than the record's base. A release
// is a GitHub release that is neither a draft nor a prerelease, or a
// tag: upstream publishes its v2 versions as tags only, which the Go
// module proxy serves, with no GitHub release. Only a tag of the form
// vMAJOR.MINOR.PATCH counts (a prerelease tag such as v2.2.0-rc.1 does
// not), and only when it has no GitHub release or a published one: a
// tag whose release is a draft or a prerelease does not count. Versions
// are compared by semantic version.
//
// On stdout it writes one JSON object, the action of the run:
//
//	{"action": "none"}
//	{"action": "open", "title": "...", "body": "..."}
//	{"action": "update", "issue": 41, "title": "...", "body": "..."}
//
// none when nothing changed; open for a new issue; update to edit the
// open issue with the label upstream-watch (the oldest one, when there
// are several). The issue names what changed. Its text holds no free
// text of the responses: the pull requests are named by the record's
// own URL and title, their state by one of three fixed words, and a
// release by a tag that matches vMAJOR.MINOR.PATCH, so an upstream title
// or release name cannot inject Markdown or HTML into the issue.
//
// It exits 0 with an action, 1 when the record or a response cannot be
// read (with no action on stdout), and 2 on a usage error.
package main

import (
	"bufio"
	"bytes"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
)

const (
	exitOK    = 0
	exitFail  = 1
	exitUsage = 2
)

const usage = `Usage: go run ./scripts/upstreamwatch -record FILE -api DIR

Compares the upstream of the phonenumbers copy with its record and
writes the action of the upstream-watch workflow as JSON on stdout.

Flags:
  -record FILE  the record, internal/phonenumbers/UPSTREAM.md
  -api DIR      the saved GitHub API responses: pulls/<number>.json,
                releases.json, tags.json (optional), and issues.json
  -h            print this help
`

const (
	// upstreamRepo is the repository of the upstream module.
	upstreamRepo = "nyaruka/phonenumbers"
	// upstreamPullBase is the URL of a carried pull request without its
	// number.
	upstreamPullBase = "https://github.com/" + upstreamRepo + "/pull/"
	// upstreamTagBase is the URL of a release without its tag.
	upstreamTagBase = "https://github.com/" + upstreamRepo + "/releases/tag/"
	// watchLabel is the label of the issue that the workflow keeps.
	watchLabel = "upstream-watch"
)

// The states of a carried pull request, as the record writes them.
const (
	stateOpen   = "open"
	stateMerged = "merged"
	stateClosed = "closed"
)

var (
	reTag    = regexp.MustCompile(`^v(0|[1-9]\d*)\.(0|[1-9]\d*)\.(0|[1-9]\d*)$`)
	rePull   = regexp.MustCompile(`^` + regexp.QuoteMeta(upstreamPullBase) + `([1-9]\d*)$`)
	reCommit = regexp.MustCompile(`^[0-9a-f]{40}$`)
)

// action is the JSON object that run writes on stdout.
type action struct {
	Action string `json:"action"`
	Issue  int    `json:"issue,omitempty"`
	Title  string `json:"title,omitempty"`
	Body   string `json:"body,omitempty"`
}

// record is the part of the record that the program compares: the base
// and the carried pull requests (changes of ours have no upstream state).
type record struct {
	base  version
	pulls []carriedPull
}

type carriedPull struct {
	number int
	url    string
	state  string // open, merged, or closed
	title  string
}

// version is a release tag vMAJOR.MINOR.PATCH.
type version struct {
	tag   string
	parts [3]int
}

func (v version) newerThan(w version) bool {
	for i := range v.parts {
		if v.parts[i] != w.parts[i] {
			return v.parts[i] > w.parts[i]
		}
	}
	return false
}

// parseVersion reads a tag vMAJOR.MINOR.PATCH; ok is false for any other
// text.
func parseVersion(tag string) (version, bool) {
	m := reTag.FindStringSubmatch(tag)
	if m == nil {
		return version{}, false
	}
	v := version{tag: tag}
	for i := range v.parts {
		n, err := strconv.Atoi(m[i+1])
		if err != nil {
			return version{}, false
		}
		v.parts[i] = n
	}
	return v, true
}

// pullChange is a carried pull request whose state differs from the
// record's.
type pullChange struct {
	pull carriedPull
	now  string
}

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

// run runs the program with args and returns its exit code.
func run(args []string, stdout, stderr io.Writer) int {
	flags := flag.NewFlagSet("upstreamwatch", flag.ContinueOnError)
	flags.SetOutput(io.Discard)
	recordPath := flags.String("record", "", "")
	apiDir := flags.String("api", "", "")
	usageErr := func(format string, a ...any) int {
		_, _ = fmt.Fprintf(stderr, "upstreamwatch: "+format+"\n\n%s", append(a, usage)...)
		return exitUsage
	}
	if err := flags.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			_, _ = io.WriteString(stdout, usage)
			return exitOK
		}
		return usageErr("%v", err)
	}
	if flags.NArg() > 0 {
		return usageErr("unexpected argument %q", flags.Arg(0))
	}
	if *recordPath == "" || *apiDir == "" {
		return usageErr("-record and -api are both needed")
	}

	a, err := decide(*recordPath, *apiDir)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "upstreamwatch: %v\n", err)
		return exitFail
	}
	out, err := json.Marshal(a)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "upstreamwatch: %v\n", err)
		return exitFail
	}
	if _, err := stdout.Write(append(out, '\n')); err != nil {
		_, _ = fmt.Fprintf(stderr, "upstreamwatch: stdout: %v\n", err)
		return exitFail
	}
	return exitOK
}

// decide reads the record and the responses and returns the action.
func decide(recordPath, apiDir string) (action, error) {
	rec, err := readRecord(recordPath)
	if err != nil {
		return action{}, err
	}
	var changed []pullChange
	for _, p := range rec.pulls {
		now, err := readPullState(filepath.Join(apiDir, "pulls", strconv.Itoa(p.number)+".json"), p.number)
		if err != nil {
			return action{}, err
		}
		if now != p.state {
			changed = append(changed, pullChange{pull: p, now: now})
		}
	}
	newest, published, err := readNewestRelease(filepath.Join(apiDir, "releases.json"))
	if err != nil {
		return action{}, err
	}
	tag, err := readNewestTag(filepath.Join(apiDir, "tags.json"), published)
	if err != nil {
		return action{}, err
	}
	if tag != nil && (newest == nil || tag.newerThan(*newest)) {
		newest = tag
	}
	release := newest != nil && newest.newerThan(rec.base)
	issue, err := readOpenIssue(filepath.Join(apiDir, "issues.json"))
	if err != nil {
		return action{}, err
	}

	if len(changed) == 0 && !release {
		return action{Action: "none"}, nil
	}
	a := action{Action: "open", Title: issueTitle(changed, newest, release)}
	a.Body = issueBody(filepath.ToSlash(recordPath), rec.base, changed, newest, release)
	if issue > 0 {
		a.Action = "update"
		a.Issue = issue
	}
	return a, nil
}

// readRecord reads the record lines of the record file: exactly one
// base line, and the change lines of the carried pull requests.
func readRecord(path string) (record, error) {
	b, err := os.ReadFile(path) //nolint:gosec // G304: the record file that the caller names
	if err != nil {
		return record{}, err
	}
	var rec record
	bases := 0
	sc := bufio.NewScanner(bytes.NewReader(b))
	for n := 1; sc.Scan(); n++ {
		line := sc.Text()
		if v, ok := strings.CutPrefix(line, "base: "); ok {
			bases++
			base, ok := parseVersion(v)
			if !ok {
				return record{}, fmt.Errorf("%s:%d: base %q, want a release tag such as v2.1.0", path, n, v)
			}
			rec.base = base
			continue
		}
		v, ok := strings.CutPrefix(line, "change: ")
		if !ok {
			continue
		}
		f := strings.SplitN(v, " ", 4)
		if len(f) != 4 || strings.TrimSpace(f[3]) == "" || !reCommit.MatchString(f[2]) {
			return record{}, fmt.Errorf("%s:%d: want change: <ref> <state> <commit> <title>", path, n)
		}
		ref, state, title := f[0], f[1], f[3]
		if ref == "ours" {
			if state != "-" {
				return record{}, fmt.Errorf("%s:%d: state %q of a change of ours, want -", path, n, state)
			}
			continue
		}
		m := rePull.FindStringSubmatch(ref)
		if m == nil {
			return record{}, fmt.Errorf("%s:%d: ref %q, want %s<number> or ours", path, n, ref, upstreamPullBase)
		}
		if state != stateOpen && state != stateMerged && state != stateClosed {
			return record{}, fmt.Errorf("%s:%d: state %q, want open, merged, or closed", path, n, state)
		}
		number, err := strconv.Atoi(m[1])
		if err != nil {
			return record{}, fmt.Errorf("%s:%d: ref %q: %w", path, n, ref, err)
		}
		rec.pulls = append(rec.pulls, carriedPull{number: number, url: ref, state: state, title: title})
	}
	if err := sc.Err(); err != nil {
		return record{}, fmt.Errorf("%s: %w", path, err)
	}
	if bases != 1 {
		return record{}, fmt.Errorf("%s: %d base lines, want 1", path, bases)
	}
	return rec, nil
}

// readJSON decodes the JSON file at path into v.
func readJSON(path string, v any) error {
	b, err := os.ReadFile(path) //nolint:gosec // G304: a response file in the folder that the caller names
	if err != nil {
		return err
	}
	if err := json.Unmarshal(b, v); err != nil {
		return fmt.Errorf("%s: %w", path, err)
	}
	return nil
}

// readPullState returns the state of pull request number in the response
// at path: open, merged, or closed (closed without merge).
func readPullState(path string, number int) (string, error) {
	var pr struct {
		Number int    `json:"number"`
		State  string `json:"state"`
		Merged *bool  `json:"merged"`
	}
	if err := readJSON(path, &pr); err != nil {
		return "", err
	}
	if pr.Number != number {
		return "", fmt.Errorf("%s: pull request %d, want %d", path, pr.Number, number)
	}
	if pr.Merged == nil {
		return "", fmt.Errorf("%s: no merged field", path)
	}
	switch {
	case *pr.Merged:
		return stateMerged, nil
	case pr.State == "closed":
		return stateClosed, nil
	case pr.State == "open":
		return stateOpen, nil
	}
	return "", fmt.Errorf("%s: state %q, want open or closed", path, pr.State)
}

// readNewestRelease returns the newest release of the response at path
// that is neither a draft nor a prerelease and has a tag
// vMAJOR.MINOR.PATCH, or nil when there is none, and the tag of each
// release of the response: true when the tag has a published release,
// false when its releases are only drafts or prereleases.
func readNewestRelease(path string) (*version, map[string]bool, error) {
	var releases []struct {
		TagName    string `json:"tag_name"`
		Draft      bool   `json:"draft"`
		Prerelease bool   `json:"prerelease"`
	}
	if err := readJSON(path, &releases); err != nil {
		return nil, nil, err
	}
	published := map[string]bool{}
	var newest *version
	for _, r := range releases {
		if r.Draft || r.Prerelease {
			if _, ok := published[r.TagName]; !ok {
				published[r.TagName] = false
			}
			continue
		}
		published[r.TagName] = true
		v, ok := parseVersion(r.TagName)
		if !ok {
			continue
		}
		if newest == nil || v.newerThan(*newest) {
			newest = &v
		}
	}
	return newest, published, nil
}

// readNewestTag returns the newest tag vMAJOR.MINOR.PATCH of the
// response at path that has no release in published or a published one
// (true), or nil when there is none or no file at path.
func readNewestTag(path string, published map[string]bool) (*version, error) {
	var tags []struct {
		Name string `json:"name"`
	}
	if err := readJSON(path, &tags); err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return nil, nil
		}
		return nil, err
	}
	var newest *version
	for _, t := range tags {
		if p, ok := published[t.Name]; ok && !p {
			continue // a draft or a prerelease
		}
		v, ok := parseVersion(t.Name)
		if ok && (newest == nil || v.newerThan(*newest)) {
			newest = &v
		}
	}
	return newest, nil
}

// readOpenIssue returns the number of the oldest open issue with the
// label upstream-watch in the response at path, or 0 when there is none.
// Pull requests, which the issues API lists too, do not count.
func readOpenIssue(path string) (int, error) {
	var issues []struct {
		Number      int             `json:"number"`
		State       string          `json:"state"`
		PullRequest json.RawMessage `json:"pull_request"`
		Labels      []struct {
			Name string `json:"name"`
		} `json:"labels"`
	}
	if err := readJSON(path, &issues); err != nil {
		return 0, err
	}
	oldest := 0
	for _, is := range issues {
		if is.State != "open" || is.PullRequest != nil || is.Number <= 0 {
			continue
		}
		for _, l := range is.Labels {
			if l.Name == watchLabel && (oldest == 0 || is.Number < oldest) {
				oldest = is.Number
			}
		}
	}
	return oldest, nil
}

// stateText is how the issue writes a state of a pull request.
var stateText = map[string]string{
	stateOpen:   "open",
	stateMerged: "merged",
	stateClosed: "closed without merge",
}

// issueTitle names what changed in one line.
func issueTitle(changed []pullChange, newest *version, release bool) string {
	var parts []string
	for _, c := range changed {
		parts = append(parts, fmt.Sprintf("%s#%d now %s", upstreamRepo, c.pull.number, stateText[c.now]))
	}
	if release {
		parts = append(parts, "release "+newest.tag)
	}
	return "Upstream phonenumbers changed: " + strings.Join(parts, ", ")
}

// issueBody names each change, with its link, and what to do about it.
func issueBody(recordPath string, base version, changed []pullChange, newest *version, release bool) string {
	var b strings.Builder
	fmt.Fprintf(&b, "The upstream-watch workflow found that %s changed since %s recorded it (base %s).\n",
		upstreamRepo, recordPath, base.tag)
	if len(changed) > 0 {
		b.WriteString("\nCarried pull requests whose state changed:\n\n")
		for _, c := range changed {
			fmt.Fprintf(&b, "- %s (%s): now %s; the record has it %s.\n",
				c.pull.url, c.pull.title, stateText[c.now], stateText[c.pull.state])
		}
	}
	if release {
		fmt.Fprintf(&b, "\nRelease: %s, newer than the base %s: %s%s\n",
			newest.tag, base.tag, upstreamTagBase, newest.tag)
	}
	fmt.Fprintf(&b, "\nNext: bring internal/phonenumbers up to date with these changes, and record "+
		"the new state of each pull request and the new base in %s. While this issue is open, "+
		"the weekly run updates it instead of opening another.\n", recordPath)
	return b.String()
}
