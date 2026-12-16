package main

import "testing"

// M-009.AC-06, edge: only a published release counts: a draft or a
// prerelease v2.2.0, newer than the base v2.1.0, opens no issue.
func TestUpstreamWatchIgnoresDraftAndPrereleaseReleases(t *testing.T) {
	for _, responses := range []string{"draft-release", "prerelease-release"} {
		t.Run(responses, func(t *testing.T) {
			code, stdout, stderr := runWatch(t, responses)
			if code != 0 {
				t.Fatalf("exit code %d, want 0; stderr:\n%s", code, stderr)
			}
			a := decodeAction(t, stdout)
			if a.Action != "none" {
				t.Fatalf("action %q, want none:\n%s", a.Action, stdout)
			}
		})
	}
}
