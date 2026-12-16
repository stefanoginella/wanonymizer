package main

import (
	"strings"
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/testutil"
)

// F-46: Gravity Forms 3.2.3.1 saves a resumed draft through its Ajax
// handler with source_url = the Referer, the page with ?gf_token=<uuid>.
// The token must not stay: the hash rule gives the uuid and the URL's
// token one new token (D-24).
func TestF46GravityFormsDraftSourceURLTakesTheNewToken(t *testing.T) {
	const tok = "4b1d0c0ffee04a11b0a7d2a1f00dcafe"
	dump := formsDumpOf(t, [][2]string{
		{"wp_gf_draft_submissions", `('` + tok + `',NULL,1,'2026-11-30 09:00:00','192.0.2.10',` +
			`'https://site.test/contact/?gf_token=` + tok + `','{\"submitted_values\":{},\"partial_entry\":{}}')`},
	})
	r, _ := wooRun(t, dump, testutil.Realistic, testutil.FileInput, "f46 gf draft")
	mustExit(t, r, 0)
	row := wooRows(t, r.stdout, "wp_gf_draft_submissions")[0]
	if strings.Contains(string(r.stdout), tok) {
		t.Errorf("the resume token %s is still in the output: %q", tok, row)
	}
	if want := "https://site.test/contact/?gf_token=" + row[0]; row[5] != want {
		t.Errorf("draft source_url %q, want %q: the page of the draft's new token", row[5], want)
	}
}
