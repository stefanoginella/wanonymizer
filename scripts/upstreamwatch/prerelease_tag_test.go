package main

import (
	"bytes"
	"testing"
)

// M-009.AC-06, edge: a GitHub prerelease v2.2.0 has the git tag v2.2.0,
// which the weekly workflow writes into tags.json; a tag whose release
// is a prerelease does not count, so the watch opens no issue for it.
func TestUpstreamWatchIgnoresAPrereleaseWithItsTag(t *testing.T) {
	releases := `[{"tag_name": "v2.2.0", "draft": false, "prerelease": true},` + publishedRelease("v2.1.0") + `]`
	tags := "[" + gitTag("v2.2.0") + "," + gitTag("v2.1.0") + "]"
	var stdout, stderr bytes.Buffer
	code := run([]string{"-record", testRecord, "-api", apiWithReleasesAndTags(t, releases, tags)}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("exit code %d, want 0; stderr:\n%s", code, stderr.String())
	}
	a := decodeAction(t, stdout.Bytes())
	if a.Action != "none" {
		t.Fatalf("action %q, want none:\n%s", a.Action, stdout.String())
	}
}
