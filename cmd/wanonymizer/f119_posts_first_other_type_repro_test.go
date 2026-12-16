package main

import (
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/testutil"
)

// F-119, D-32 and D-25: from a FILE, and on stdin where wp_posts comes
// before wp_postmeta, a _field_ key of a post that wp_posts holds as a
// page is a post known to be of another type: it keeps its bytes, as
// from a FILE in mysqldump order (postmeta first).
func TestF119PostsFirstOtherTypeFieldKept(t *testing.T) {
	const d = "\x272026-12-01 10:00:00\x27"
	nf := [2]string{"wp_nf3_fields", "(7,\x27Text\x27,\x27text_7\x27,\x27textbox\x27,1," + d + "," + d + ",\x27Text\x27,\x27text_7\x27,0,0,\x27\x27,\x27above\x27,0)"}
	posts := [2]string{"wp_posts", formPostRow("300", "wpcf7_contact_form") + "," + formPostRow("51", "page") + "," + formPostRow("52", "page")}
	meta := [2]string{"wp_postmeta", "(1,300,\x27_form\x27,\x27[text* your-name]\x27),(2,51,\x27_field_color\x27,\x27kcnry blue\x27),(3,52,\x27_field_7\x27,\x27kcnry seven\x27)"}
	for _, c := range []struct {
		name   string
		input  string
		tables [][2]string
	}{
		{"postmeta first", testutil.FileInput, [][2]string{nf, meta, posts}},
		{"posts first", testutil.FileInput, [][2]string{nf, posts, meta}},
		{"posts first on stdin", testutil.StdinInput, [][2]string{nf, posts, meta}},
	} {
		r, _ := wooRun(t, formsDumpOf(t, c.tables), testutil.Realistic, c.input, "f119 "+c.name)
		mustExit(t, r, 0)
		m := wooMeta(t, r.stdout, "wp_postmeta")
		if v := m["51"]["_field_color"]; v != "kcnry blue" {
			t.Errorf("%s: page 51 _field_color: %q, want kept", c.name, v)
		}
		if v := m["52"]["_field_7"]; v != "kcnry seven" {
			t.Errorf("%s: page 52 _field_7: %q, want kept", c.name, v)
		}
	}
}
