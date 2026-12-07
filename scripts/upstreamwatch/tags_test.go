package main

// Upstream publishes its v2 versions as git tags only (record D-08), so
// a new release can reach the watch only through DIR/tags.json, the
// response of GET /repos/nyaruka/phonenumbers/tags.

import (
	"bytes"
	"os"
	"path/filepath"
	"regexp"
	"testing"
)

// apiWithReleasesAndTags writes a response folder with both carried pull
// requests open, as the test record has them, no open issue, and the
// given releases and tags responses.
func apiWithReleasesAndTags(t *testing.T, releases, tags string) string {
	t.Helper()
	dir := t.TempDir()
	if err := os.MkdirAll(filepath.Join(dir, "pulls"), 0o750); err != nil {
		t.Fatal(err)
	}
	files := map[string]string{
		filepath.Join("pulls", "286.json"): `{"number": 286, "state": "open", "merged": false}`,
		filepath.Join("pulls", "287.json"): `{"number": 287, "state": "open", "merged": false}`,
		"releases.json":                    releases,
		"tags.json":                        tags,
		"issues.json":                      "[]",
	}
	for name, body := range files {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(body), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

// publishedRelease is a GitHub release that is neither a draft nor a
// prerelease.
func publishedRelease(tag string) string {
	return `{"tag_name": "` + tag + `", "draft": false, "prerelease": false}`
}

// gitTag is one tag of the tags response.
func gitTag(name string) string {
	return `{"name": "` + name + `"}`
}

// M-009.AC-06, edge: a version newer than the base v2.1.0 that upstream
// published only as a tag opens an issue that names it, also when it is
// newer than the newest release; a prerelease tag opens none.
func TestUpstreamWatchSeesAReleasePublishedOnlyAsATag(t *testing.T) {
	cases := []struct {
		name, releases, tags, action string
		names                        *regexp.Regexp
	}{
		{
			"v2.2.0 only as a tag",
			"[" + publishedRelease("v2.1.0") + "," + publishedRelease("v1.8.1") + "]",
			"[" + gitTag("v2.2.0") + "," + gitTag("v2.1.0") + "]",
			"open", regexp.MustCompile(`\bv2\.2\.0\b`),
		},
		{
			"a tag newer than the newest release",
			"[" + publishedRelease("v2.2.0") + "," + publishedRelease("v2.1.0") + "]",
			"[" + gitTag("v2.3.0") + "," + gitTag("v2.2.0") + "]",
			"open", regexp.MustCompile(`\bv2\.3\.0\b`),
		},
		{
			"a prerelease tag does not count",
			"[" + publishedRelease("v2.1.0") + "]",
			"[" + gitTag("v2.2.0-rc.1") + "," + gitTag("v2.1.0") + "]",
			"none", nil,
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			var stdout, stderr bytes.Buffer
			code := run([]string{"-record", testRecord, "-api", apiWithReleasesAndTags(t, c.releases, c.tags)}, &stdout, &stderr)
			if code != 0 {
				t.Fatalf("exit code %d, want 0; stderr:\n%s", code, stderr.String())
			}
			a := decodeAction(t, stdout.Bytes())
			if a.Action != c.action {
				t.Fatalf("action %q, want %q:\n%s", a.Action, c.action, stdout.String())
			}
			if c.names != nil && !c.names.MatchString(a.Title+"\n"+a.Body) {
				t.Errorf("the issue does not name %s:\n%s\n%s", c.names, a.Title, a.Body)
			}
		})
	}
}
