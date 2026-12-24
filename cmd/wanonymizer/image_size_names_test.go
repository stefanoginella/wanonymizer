package main

import (
	"strings"
	"testing"
)

// Q-018.AC-02: the name of an image size gives no hint to the image file
// names under it with --strict, and in the postmeta table of another
// prefix in a --prefix run, which has no rules.
func TestAnonymizeKeepsImageFileNamesUnderASizeNameInEachRun(t *testing.T) {
	size := imageSize(diviPhoneSize, "made-up-480x212.jpg")
	rows := []string{
		"(1,7,'_wp_attachment_metadata'," + sqlStr(imageMeta("2026/01/made-up.jpg", size)) + ")",
		"(2,7,'_wp_attachment_backup_sizes'," + sqlStr(phpArr([]phpElem{size})) + ")",
	}
	in := stopHeader +
		metaDDL("wp_postmeta", "meta_id", "post_id") + insert("wp_postmeta", rows...) +
		metaDDL("wp_2_postmeta", "meta_id", "post_id") + insert("wp_2_postmeta", rows...)
	r, _, _ := anonymizeDump(t, in, "--strict")
	assertRowsKept(t, in, r.stdout, "wp_postmeta", "wp_2_postmeta")
	r, _, _ = anonymizeDump(t, in, "--prefix", "wp_2_")
	assertRowsKept(t, in, r.stdout, "wp_postmeta", "wp_2_postmeta")
}

// Q-018.AC-02: only the name of an image size in the attachment data
// gives no hint, and only to an image file name: the same name in the
// value of a plugin, another field of the attachment data, and another
// string under the size keep the hint.
func TestAnonymizeKeepsTheHintOfOtherNamesNextToImageSizes(t *testing.T) {
	const digits = "2015550123"
	file := digits + "-480x212.jpg"
	size := phpElem{diviPhoneSize, phpArr([]phpElem{{"file", phpStr("made-up-480x212.jpg")}, {"note", phpStr(digits)}})}
	meta := phpArr([]phpElem{
		{"file", phpStr("2026/01/made-up.jpg")}, {"sizes", phpArr([]phpElem{size})},
		{"acme", phpArr([]phpElem{{"phone", phpArr([]phpElem{{"file", phpStr(file)}})}})},
	})
	plugin := phpArr([]phpElem{{"sizes", phpArr([]phpElem{imageSize(diviPhoneSize, file)})}})
	for _, args := range [][]string{nil, {"--prefix", "wp_2_"}} {
		in := stopHeader + metaDDL("wp_postmeta", "meta_id", "post_id") + insert("wp_postmeta",
			"(1,7,'_wp_attachment_metadata',"+sqlStr(meta)+")", "(2,7,'_acme_gallery',"+sqlStr(plugin)+")")
		r, _, _ := anonymizeDump(t, in, args...)
		assertNoValue(t, "stdout", r.stdout, []string{digits})
		if !strings.Contains(string(r.stdout), "made-up-480x212.jpg") {
			t.Errorf("with %q, the image file name under the size name changed", args)
		}
	}
}

// Q-018 F-05 (Q-018.AC-02): a phone number written with separators in an
// image file name under a size name with the hint word phone is still
// replaced, whatever stands between it and the pixel size.
func TestAnonymizeReplacesSeparatedPhonesUnderAHintedSizeName(t *testing.T) {
	for _, c := range []struct{ file, phone string }{
		{"333_1234567-480x212.jpg", "333_1234567"},
		{"201-555-0123-2026-480x212.jpg", "201-555-0123"},
		{"201-555-0123-1-a-480x212.jpg", "201-555-0123"},
		{"201-555-0123-480x212-c-default.jpg", "201-555-0123"},
		{"333-1234567_201-555-0123-1-480x212.jpg", "201-555-0123"},
		{"333-1234567_201-555-0123-1-480x212.jpg", "333-1234567"},
		{"201-555-0123-480x212.jpg", "201-555-0123"},
	} {
		t.Run(c.file+" "+c.phone, func(t *testing.T) {
			in := stopHeader + metaDDL("wp_postmeta", "meta_id", "post_id") + insert("wp_postmeta",
				"(1,7,'_wp_attachment_metadata',"+sqlStr(imageMeta("made-up.jpg", imageSize(diviPhoneSize, c.file)))+")")
			r, _, _ := anonymizeDump(t, in)
			leaves := map[string]string{}
			phpLeaves(mustPHP(t, diviPhoneSize, rowCells(t, r.stdout, "wp_postmeta")[0][3].val), "", leaves)
			got := leaves["sizes/"+diviPhoneSize+"/file"]
			if got == "" || strings.Contains(got, c.phone) {
				t.Errorf("%s became %q, want the phone number %s replaced", c.file, got, c.phone)
			}
		})
	}
}

// Q-018 F-22 (AC-02): a row of the attachment data says nothing of the
// next row: a row with a NULL key keeps the hint of its names. A size that
// is a string itself, not an array, keeps the hint of its name.
func TestAnonymizeKeepsTheHintOutsideTheDataOfAnImageSize(t *testing.T) {
	const digits = "2015550123"
	file := digits + "-480x212.jpg"
	sizes := phpArr([]phpElem{{"sizes", phpArr([]phpElem{imageSize(diviPhoneSize, file)})}})
	flat := phpArr([]phpElem{{"sizes", phpArr([]phpElem{{diviPhoneSize, phpStr(file)}})}})
	for name, rows := range map[string][]string{
		"NULL key":      {"(1,7,'_wp_attachment_metadata'," + sqlStr(imageMeta("2026/01/made-up.jpg")) + ")", "(2,7,NULL," + sqlStr(sizes) + ")"},
		"size a string": {"(1,7,'_wp_attachment_metadata'," + sqlStr(flat) + ")"},
	} {
		in := stopHeader + metaDDL("wp_postmeta", "meta_id", "post_id") + insert("wp_postmeta", rows...)
		r, _, _ := anonymizeDump(t, in, "--prefix", "wp_2_")
		if strings.Contains(string(r.stdout), digits) {
			t.Errorf("%s: %s stays, want the hint of the name %s", name, digits, diviPhoneSize)
		}
	}
}
