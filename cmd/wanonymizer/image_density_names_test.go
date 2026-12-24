package main

import "testing"

// Q-018.AC-02 (Q-018 F-01): the file name of an attachment that holds a
// density mark stays in _wp_attached_file and _wp_attachment_metadata, also
// when other text of the name follows the mark.
func TestAnonymizeKeepsImageFileNamesWithTextAfterADensityMark(t *testing.T) {
	in := stopHeader + metaDDL("wp_postmeta", "meta_id", "post_id") + insert("wp_postmeta",
		"(1,7,'_wp_attached_file','2026/01/made-up@2x-min.png')",
		"(2,7,'_wp_attachment_metadata',"+sqlStr(imageMeta("2026/01/made-up@2x-min.png",
			imageSize("thumbnail", "made-up@2x-min-150x150.png")))+")")
	r, rep, _ := anonymizeDump(t, in)
	assertRowsKept(t, in, r.stdout, "wp_postmeta")
	assertNothingSwept(t, rep, "wp_postmeta")
}

// Q-018 F-03 (AC-02, D-03): a phone number before a density mark is
// replaced in _wp_attached_file and in post content, whose image paths hold
// the year and month folders.
func TestAnonymizeReplacesAPhoneNumberBeforeADensityMarkInADatedFolder(t *testing.T) {
	const phone = "201-555-0123"
	in := stopHeader +
		metaDDL("wp_postmeta", "meta_id", "post_id") + insert("wp_postmeta",
		"(1,7,'_wp_attached_file','2026/01/"+phone+"@2x-scaled.png')") +
		postsDDL + insert("wp_posts", postRow(1, sqlStr(
		`<img src="https://kcnry-site.test/wp-content/uploads/2026/01/`+phone+`@2x-300x300.png" />`), "'Kcnry title'"))
	r, _, _ := anonymizeDump(t, in)
	for _, table := range []string{"wp_postmeta", "wp_posts"} {
		for _, row := range rowCells(t, r.stdout, table) {
			for _, c := range row {
				assertNoValue(t, table, []byte(c.val), []string{phone})
			}
		}
	}
}
