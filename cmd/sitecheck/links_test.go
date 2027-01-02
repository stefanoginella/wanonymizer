//go:build sites

package main

import (
	"net/url"
	"strings"
	"testing"
)

// One run for all cases, because a run is expensive:
//
//   - The tool must keep the domain of the site. So a text with another host
//     for an image or a link of the site is a defect, also when that host is
//     unknown.
//   - WordPress makes the srcset of an image from the stored names of its
//     sizes. The text of the page and the image files stay right, so only an
//     address in srcset is wrong. No harmless value holds this name.
//   - The address of a page can hold a name. The output names the place of a
//     failing link, and never its address, also not with URL escapes.
//
// M-002.AC-07, M-002.AC-09 (F-05, F-17, F-23)
func TestWrongLinksAndImagesAreNamedWithoutTheirAddress(t *testing.T) {
	t.Parallel()
	const export = "mariadb-phpmyadmin"
	values := map[string]string{}
	for _, v := range readPlanted(t, coreSite, buildOf(export)) {
		values[v.Name] = v.Value
	}
	changed := editExport(t, export)
	for _, id := range []string{"15", "17"} {
		changed.change("posts", map[string]string{"ID": id}, "post_content", func(old string) string {
			return strings.ReplaceAll(old, "http://core-site.test/", "http://example.com/")
		})
	}
	changed.change("postmeta", map[string]string{"post_id": "11", "meta_key": "_wp_attachment_metadata"}, "meta_value",
		func(old string) string { return strings.Replace(old, "beach-300x300.jpg", "beach-300x301.jpg", 1) })
	private := "/agreement-with-" + values["post.private.slug"] + "/"
	escaped := "/notes-on-" + strings.ToLower(url.PathEscape(values["user.japan.last_name"])) + "/"
	changed.change("posts", map[string]string{"ID": "18"}, "post_content", func(old string) string {
		return strings.Replace(old, "The wheel turns again.",
			`<a href="`+private+`">One</a> and <a href="`+escaped+`">two</a>.`, 1)
	})

	r := checkSite(t, coreSite, export, changed.save()) // it also searches the values without escapes

	checkCode(t, r, 1)
	got := parseReport(t, "changed.sql", r)
	checkFailed(t, got, r, "expected changes", "links and images")
	checkLine(t, r, `^failed: links and images: posts 15: .*\bhost$`)
	checkLine(t, r, `^failed: links and images: posts 17: .*\bhost$`)
	checkLine(t, r, `^failed: links and images: img \d+ on the page 18 \(srcset\) has the status 404$`)
	links := 0
	for _, line := range got.detailsOf("failed") {
		if strings.Contains(line, ": a ") && strings.Contains(line, " on the page 18 (href) has the status 404") {
			links++
		}
	}
	if links != 2 {
		t.Errorf("%d links on the page 18 fail, want 2:\n%s", links, r.stdout)
	}
	output := strings.ToLower(r.stdout + r.stderr)
	for name, value := range values {
		if e := strings.ToLower(url.PathEscape(value)); e != strings.ToLower(value) && strings.Contains(output, e) {
			t.Errorf("the output holds the value of %s with URL escapes", name)
		}
	}
}
