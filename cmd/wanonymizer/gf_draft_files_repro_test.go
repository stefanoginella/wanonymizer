package main

import (
	"bytes"
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/testutil"
)

// M-008 F-38: a Gravity Forms 3.2.3.1 draft's submission JSON holds a
// files member, {"input_N": [{uploaded_filename, temp_filename, id,
// hash}]} (forms_model.php:4299,
// class-gf-field-fileupload.php:1949-1954), whose uploaded_filename is
// the submitter's original file name. D-04: no name in a file name stays.
func TestF38GravityDraftFilesKeepsTheOriginalFileName(t *testing.T) {
	const form = `(1,'{\"title\":\"Kcnry\",\"id\":1,\"fields\":[{\"type\":\"fileupload\",\"id\":6,\"label\":\"CV\"}]}',NULL,'{}','{}')`
	const sub = `{\"submitted_values\":{\"6\":\"\"},\"partial_entry\":{\"id\":null,\"form_id\":1,\"6\":\"\"},` +
		`\"field_values\":\"\",\"page_number\":1,` +
		`\"files\":{\"input_6\":[{\"uploaded_filename\":\"Jane-Roe-passport.pdf\",` +
		`\"temp_filename\":\"kcnry5f2a_input_6_abcdefabcdefabcd_0a1b2c3d.pdf\",\"id\":\"0a1b2c3d\",\"hash\":\"kcnryhash\"}]},` +
		`\"gform_unique_id\":\"kcnry5f2a\"}`
	dump := formsDumpOf(t, [][2]string{
		{"wp_gf_form_meta", form},
		{"wp_gf_draft_submissions", `('rcnrydraft0000000000000000000001','rcnry.ada@mail.test',1,'2026-11-30 09:00:00','192.0.2.10','https://kcnry-forms.test/contact/','` + sub + `')`},
	})
	r, _ := wooRun(t, dump, testutil.Realistic, testutil.FileInput, "f38")
	mustExit(t, r, 0)
	i := bytes.Index(r.stdout, []byte("INSERT INTO `wp_gf_draft_submissions`"))
	if i < 0 {
		t.Fatal("no draft row in the output")
	}
	row := r.stdout[i:]
	row = row[:bytes.IndexByte(row, '\n')]
	t.Logf("draft row out: %s", row)
	if bytes.Contains(row, []byte("Jane-Roe-passport")) {
		t.Errorf("the draft's files member keeps the original file name Jane-Roe-passport.pdf (D-04)")
	}
}
