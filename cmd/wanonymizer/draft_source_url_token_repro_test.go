package main

import (
	"strings"
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/testutil"
)

// draftTokenURLs are page URLs of a resumed draft whose resume token
// tok sits at the end of the query, before more parameters, and before
// a fragment; each keeps its scheme, host, and folders, with no query
// or fragment.
func draftTokenURLs(param, tok string) [][2]string {
	return [][2]string{
		{"https://site.test/contact/?" + param + "=" + tok, "https://site.test/contact/"},
		{"https://site.test/contact/?" + param + "=" + tok + "&utm_source=kcnry", "https://site.test/contact/"},
		{"https://site.test/contact/?" + param + "=" + tok + "#gf_1", "https://site.test/contact/"},
		{"https://site.test/?page_id=5&" + param + "=" + tok, "https://site.test/"},
	}
}

// M-008 F-46: Gravity Forms 3.2.3.1 saves a resumed draft through its
// Ajax handler with source_url = the Referer, the page with
// ?gf_token=<uuid>, also in the submission's partial_entry. The token
// must not stay, wherever it sits in the URL: the page URL keeps its
// folders with no query or fragment (file-url), and the uuid gets the
// hash rule (D-24).
func TestGravityFormsDraftSourceURLDropsTheResumeToken(t *testing.T) {
	const tok = "4b1d0c0ffee04a11b0a7d2a1f00dcafe"
	for _, c := range draftTokenURLs("gf_token", tok) {
		dump := formsDumpOf(t, [][2]string{
			{"wp_gf_draft_submissions", `('` + tok + `',NULL,1,'2026-11-30 09:00:00','192.0.2.10',` +
				`'` + c[0] + `','{\"submitted_values\":{},\"partial_entry\":{\"source_url\":\"` +
				strings.ReplaceAll(c[0], "/", `\\/`) + `\"}}')`},
		})
		r, _ := wooRun(t, dump, testutil.Realistic, testutil.FileInput, "f46 gf draft")
		mustExit(t, r, 0)
		row := wooRows(t, r.stdout, "wp_gf_draft_submissions")[0]
		if strings.Contains(string(r.stdout), tok) {
			t.Errorf("%s: the resume token %s is still in the output: %q", c[0], tok, row)
		}
		if row[5] != c[1] {
			t.Errorf("%s: draft source_url %q, want %q", c[0], row[5], c[1])
		}
		if got := jsonStrings(t, row[gfDraftSubmission])["partial_entry/source_url"]; got != c[1] {
			t.Errorf("%s: partial_entry source_url %q, want %q", c[0], got, c[1])
		}
	}
}

// M-008 F-46, Fluent Forms Pro: a draft's page URL holds its resume token
// (?fluent_state=, the base64 of the draft's hash), wherever it sits in
// the query: the page URL keeps its folders with no query or fragment.
func TestFluentDraftSourceURLDropsTheResumeToken(t *testing.T) {
	const st = "NGIxZDBjMGYtZmVlMC00YTExLWIwYTctZDJhMWYwMGRjYWZl"
	for _, c := range draftTokenURLs("fluent_state", st) {
		dump := formsDumpOf(t, [][2]string{
			{"wp_fluentform_draft_submissions", `(1,1,'4b1d0c0f-fee0-4a11-b0a7-d2a1f00dcafe','saved_state_data',1,0,` +
				`'{}','` + c[0] + `','Chrome','desktop','192.0.2.10','2026-11-30 09:00:00','2026-11-30 09:00:00')`},
		})
		r, _ := wooRun(t, dump, testutil.Realistic, testutil.FileInput, "f46 ff draft")
		mustExit(t, r, 0)
		row := wooRowByID(t, r.stdout, "wp_fluentform_draft_submissions", "1")
		if strings.Contains(string(r.stdout), st) {
			t.Errorf("%s: the fluent_state token is still in the output: %q", c[0], row)
		}
		if row[7] != c[1] {
			t.Errorf("%s: draft source_url %q, want %q", c[0], row[7], c[1])
		}
	}
}
