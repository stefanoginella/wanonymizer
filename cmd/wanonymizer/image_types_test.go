package main

import "testing"

// Q-018 F-04 (Q-018.AC-02): an image file name stays whatever its image
// type is: .jpe, .jfif, and .heif too, with a pixel size, with a density
// mark, and under a size name that holds a hint word.
func TestAnonymizeKeepsImageFileNamesOfEachType(t *testing.T) {
	for _, ext := range []string{".jpg", ".heic", ".jpe", ".jfif", ".heif"} {
		t.Run(ext, func(t *testing.T) {
			in := stopHeader + metaDDL("wp_postmeta", "meta_id", "post_id") + insert("wp_postmeta",
				"(1,7,'_wp_attached_file','2026/01/made_up_02-1024x1024"+ext+"')",
				"(2,8,'_wp_attached_file','2026/01/logo@2x-245x245"+ext+"')",
				"(3,7,'_wp_attachment_metadata',"+sqlStr(imageMeta("2026/01/made-up"+ext,
					imageSize(diviPhoneSize, "made-up-480x212"+ext)))+")")
			r, _, _ := anonymizeDump(t, in)
			assertRowsKept(t, in, r.stdout, "wp_postmeta")
		})
	}
}

// Q-018 F-04 (Q-018.AC-02): an image file name with a space stays under a
// size name that holds a hint word.
func TestAnonymizeKeepsAnImageFileNameWithASpaceUnderASizeName(t *testing.T) {
	in := stopHeader + metaDDL("wp_postmeta", "meta_id", "post_id") + insert("wp_postmeta",
		"(1,7,'_wp_attachment_metadata',"+sqlStr(imageMeta("2026/01/made up.jpg",
			imageSize(diviPhoneSize, "made up-480x212.jpg")))+")")
	r, _, _ := anonymizeDump(t, in)
	assertRowsKept(t, in, r.stdout, "wp_postmeta")
}
