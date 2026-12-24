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
