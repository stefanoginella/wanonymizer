package pseudo_test

import (
	"strings"
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/pseudo"
	"github.com/stefanoginella/wanonymizer/internal/testutil"
)

// M-008.AC-02 (D-04; risk: a pack misses a column or a key, P×I 9): the
// file-url rule keeps a file upload's scheme, host, folders, and
// extension and draws a new file name, one per original file name in a
// run: Gravity Forms' URL, path, and file_name of one file share it,
// another file gets another, each file of a multiple upload's lines gets
// its own, and the value fits its column.
func TestFileURLGivesOneNewNamePerOriginalFileInItsFolder(t *testing.T) {
	g := newGenerator(t, "file-url", pseudo.Realistic)
	const (
		url  = "https://kcnry-forms.test/wp-content/uploads/gravity_forms/1-kcnryhash/2026/12/Rcnry-Ada-CV.pdf"
		path = "/var/www/html/wp-content/uploads/gravity_forms/1-kcnryhash/2026/12/Rcnry-Ada-CV.pdf"
		name = "Rcnry-Ada-CV.pdf"
	)
	draw := func(orig string, limit int) string {
		t.Helper()
		v, err := g.FileURL(orig, limit)
		if err != nil {
			t.Fatalf("FileURL(%q, %d): %v", orig, limit, err)
		}
		if why := testutil.FileRedrawError(orig, v); why != "" {
			t.Errorf("FileURL(%q) = %q: %s", orig, v, why)
		}
		return v
	}
	u, p, n := draw(url, 0), draw(path, 0), draw(name, 0)
	if testutil.FileName(u) != n || testutil.FileName(p) != n {
		t.Errorf("one file, three names: %q, %q, %q", testutil.FileName(u), testutil.FileName(p), n)
	}
	if other := draw("Rcnry-Bea-CV.pdf", 0); strings.EqualFold(other, n) {
		t.Errorf("two files share the new name %q", n)
	}
	lines, err := g.FileURL("https://h.test/up/rcnry-one.jpg\nhttps://h.test/up/rcnry-two.jpg", 0)
	if err != nil {
		t.Fatal(err)
	}
	one, two, _ := strings.Cut(lines, "\n")
	if testutil.FileRedrawError("https://h.test/up/rcnry-one.jpg", one) != "" ||
		testutil.FileRedrawError("https://h.test/up/rcnry-two.jpg", two) != "" || one == two {
		t.Errorf("the files of a multiple upload: %q", lines)
	}
	if v := draw(url, len(url)-10); len(v) > len(url)-10 {
		t.Errorf("FileURL(%q, %d) = %q: %d characters", url, len(url)-10, v, len(v))
	}
}
