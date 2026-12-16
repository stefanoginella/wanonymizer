package main

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"testing"
)

// F-08, M-004.AC-01 (D-01 as D-21's withdrawal reads it): inside a
// value that rules rewrite field by field, _wp_attachment_metadata, the
// fields that no rule names are swept after the rewrite: an email in a
// plugin's field and in an unnamed field of image_meta is replaced, an
// email-hinted field gets the hint's replacement, and the ruled fields
// keep their rules (image_meta.credit emptied); every other field
// stays, and the not-checked lines no longer say that such fields were
// kept without a sweep.
func TestAnonymizeSweepsTheFieldsThatNoRuleNamesInARewrittenValue(t *testing.T) {
	meta := phpArr([]phpElem{
		{"file", phpStr("2026/11/kcnry-photo.jpg")},
		{"image_meta", phpArr([]phpElem{
			{"credit", phpStr("Scnry Photographer")},
			{"camera", phpStr("shot by scnry.cam@scnry-mail.it")},
		})},
		{"acme_uploader_email", phpStr("Scnry Uploader")},
		{"acme_note", phpStr("from scnry.up@scnry-mail.it")},
	})
	in := stopHeader + metaDDL("wp_postmeta", "meta_id", "post_id") +
		insert("wp_postmeta", fmt.Sprintf("(1,7,'_wp_attachment_metadata',%s)", sqlStr(meta)))
	r, rep, _ := anonymizeDump(t, in)
	assertNoCanary(t, "stdout", r.stdout, sweptCanary)

	rows := rowCells(t, r.stdout, "wp_postmeta")
	if len(rows) != 1 {
		t.Fatalf("wp_postmeta: %d rows, want 1", len(rows))
	}
	got := rows[0][3].val
	email := `[a-z0-9.-]+@example\.com`
	for key, want := range map[string]string{
		"file":                `2026/11/kcnry-photo\.jpg`,
		"credit":              ``,
		"camera":              `shot by ` + email,
		"acme_uploader_email": email,
		"acme_note":           `from ` + email,
	} {
		m := regexp.MustCompile(fmt.Sprintf(`s:%d:"%s";s:(\d+):"(%s)";`, len(key), key, want)).FindStringSubmatch(got)
		if m == nil || m[1] != strconv.Itoa(len(m[2])) {
			t.Errorf("field %s is not %q with its s: length in %q", key, want, got)
		}
	}
	for _, l := range rep.NotChecked {
		if strings.Contains(l, "field by field") {
			t.Errorf("a not_checked line says the fields of a rewritten value were not swept: %q", l)
		}
	}
}
