package main

import (
	"fmt"
	"strings"
	"testing"
)

// diviPhoneSize is an image size name of Divi that holds a hint word.
const diviPhoneSize = "et-pb-image--responsive--phone"

// imageSize is one image size of the attachment data, as WordPress
// writes it, with the WebP copy that some plugins add under sources.
func imageSize(name, file string) phpElem {
	return phpElem{name, phpArr([]phpElem{
		{"file", phpStr(file)}, {"width", "i:480;"}, {"height", "i:212;"},
		{"mime-type", phpStr("image/jpeg")}, {"filesize", "i:20480;"},
		{"sources", phpArr([]phpElem{{"image/webp", phpArr([]phpElem{{"file", phpStr(file + ".webp")}, {"filesize", "i:10240;"}})}})},
	})}
}

// imageMeta is the _wp_attachment_metadata of an image with its sizes.
func imageMeta(file string, sizes ...phpElem) string {
	return phpArr([]phpElem{
		{"width", "i:2048;"}, {"height", "i:2048;"}, {"file", phpStr(file)}, {"sizes", phpArr(sizes)},
		{"image_meta", phpArr([]phpElem{{"credit", phpStr("")}, {"camera", phpStr("Kcnry Cam")}})},
	})
}

// Q-018.AC-02: the image file names of an attachment stay in
// _wp_attached_file, _wp_attachment_metadata, and
// _wp_attachment_backup_sizes, whose size names get -orig or a time: with
// a pixel size, with a density mark, and under the Divi size name that
// holds the hint word phone. They stay in post content, a plugin table,
// and a JSON value too, and the report counts nothing.
func TestAnonymizeKeepsImageFileNames(t *testing.T) {
	content := `<img src="https://kcnry-site.test/wp-content/uploads/2026/01/made_up_02-1024x1024.jpg" ` +
		`srcset="https://kcnry-site.test/wp-content/uploads/2026/01/made-up@2x-245x245.png 245w, ` +
		`https://kcnry-site.test/wp-content/uploads/2026/01/made_up_02-1024x1024.jpg?ver=2 1024w" />`
	in := stopHeader +
		metaDDL("wp_postmeta", "meta_id", "post_id") + insert("wp_postmeta",
		"(1,7,'_wp_attached_file','2026/01/made_up_02-1024x1024.jpg')",
		"(2,8,'_wp_attached_file','2026/01/made-up@0.5x2.png')",
		"(3,7,'_wp_attachment_metadata',"+sqlStr(imageMeta("2026/01/made_up_02-1024x1024.jpg",
			imageSize("large", "made_up_02-1024x1024.jpg"), imageSize("thumbnail", "made-up@2x-245x245.png"),
			imageSize(diviPhoneSize, "made-up-480x212.jpg")))+")",
		"(4,7,'_wp_attachment_backup_sizes',"+sqlStr(phpArr([]phpElem{
			imageSize("full-orig", "made_up_02-1024x1024.jpg"), imageSize("thumbnail-orig", "made-up@2x-245x245.png"),
			imageSize(diviPhoneSize+"-orig", "made-up-480x212.jpg"),
			imageSize(diviPhoneSize+"-1700000000000", "made-up-e1700000000000-480x212.jpg"),
		}))+")") +
		postsDDL + insert("wp_posts", postRow(1, sqlStr(content), "'Kcnry title'")) +
		ddl("wp_acme_slides", []string{"`id` int NOT NULL", "`image` varchar(200) NOT NULL", "`data` longtext NOT NULL"}) +
		insert("wp_acme_slides", "(1,'made_up_02-1024x1024.jpg',"+
			sqlStr(`{"image":"https:\/\/kcnry-site.test\/made_up_02-1024x1024.jpg","small":"made-up@2x-245x245.png"}`)+")")
	r, rep, _ := anonymizeDump(t, in)
	tables := []string{"wp_postmeta", "wp_posts", "wp_acme_slides"}
	assertRowsKept(t, in, r.stdout, tables...)
	assertNothingSwept(t, rep, tables...)
}

// Q-018.AC-02: an image file name stays under a size name that holds the
// hint word of another kind: an email, an address part, or a secret.
func TestAnonymizeKeepsImageFileNamesUnderASizeNameWithAHintWord(t *testing.T) {
	sizes := []string{"email-header", "city-tile", "pass-photo", diviPhoneSize}
	var elems []phpElem
	for _, s := range sizes {
		elems = append(elems, imageSize(s, "made-up-480x212.jpg"))
	}
	in := stopHeader + metaDDL("wp_postmeta", "meta_id", "post_id") + insert("wp_postmeta",
		"(1,7,'_wp_attachment_metadata',"+sqlStr(imageMeta("2026/01/made-up.jpg", elems...))+")",
		"(2,7,'_wp_attachment_backup_sizes',"+sqlStr(phpArr(elems))+")")
	r, _, _ := anonymizeDump(t, in)
	got := keyValues(t, r.stdout, "wp_postmeta", 2, 3)
	for key, prefix := range map[string]string{"_wp_attachment_metadata": "sizes/", "_wp_attachment_backup_sizes": ""} {
		leaves := map[string]string{}
		phpLeaves(mustPHP(t, key, got[key]), "", leaves)
		for _, s := range sizes {
			for path, want := range map[string]string{
				"/file": "made-up-480x212.jpg", "/sources/image/webp/file": "made-up-480x212.jpg.webp",
			} {
				if v := leaves[prefix+s+path]; v != want {
					t.Errorf("%s: %s = %q, want %q as it is", key, prefix+s+path, v, want)
				}
			}
		}
	}
}

// Q-018.AC-02 (D-03): a phone number and an email address in an image
// file name are replaced in _wp_attached_file, in the attachment data
// under a size name with a hint word, and in post content, next to image
// file names that stay.
func TestAnonymizeReplacesPhoneNumbersAndEmailsInImageFileNames(t *testing.T) {
	const phone, email = "201-555-0123", "jane@scnry-mail.it"
	sized := []string{"_made-up-480x212.jpg", "-480x212.jpg"}
	in := stopHeader +
		metaDDL("wp_postmeta", "meta_id", "post_id") + insert("wp_postmeta",
		"(1,7,'_wp_attached_file','333-1234567.jpg')",
		"(2,8,'_wp_attached_file','2026/01/"+email+".jpg')",
		"(3,9,'_wp_attachment_metadata',"+sqlStr(imageMeta(phone+".jpg",
			imageSize(diviPhoneSize, phone+sized[0]), imageSize(diviPhoneSize+"-2", phone+sized[1])))+")") +
		postsDDL + insert("wp_posts", postRow(1, "'See made_up_02-1024x1024.jpg, "+phone+".jpg, or call "+phone+".'", "'Kcnry title'"))
	r, rep, _ := anonymizeDump(t, in)
	assertNoValue(t, "stdout", r.stdout, []string{phone, email, "333-1234567"})

	rows := rowCells(t, r.stdout, "wp_postmeta")
	if len(rows) != 3 {
		t.Fatalf("%d rows of wp_postmeta, want 3", len(rows))
	}
	checkPhoneIn(t, "_wp_attached_file", rows[0][3].val, "333-1234567", ".jpg")
	leaves := map[string]string{}
	phpLeaves(mustPHP(t, "_wp_attachment_metadata", rows[2][3].val), "", leaves)
	checkPhoneIn(t, "file", leaves["file"], phone, ".jpg")
	checkPhoneIn(t, diviPhoneSize, leaves["sizes/"+diviPhoneSize+"/file"], phone, sized[0])
	checkPhoneIn(t, diviPhoneSize+"-2", leaves["sizes/"+diviPhoneSize+"-2/file"], phone, sized[1])

	posts := rowCells(t, r.stdout, "wp_posts")
	if len(posts) != 1 {
		t.Fatalf("%d rows of wp_posts, want 1", len(posts))
	}
	// The same number gets the same replacement, so the new one is read
	// from the end of the text.
	content := posts[0][4].val
	n := strings.TrimSuffix(content[max(0, len(content)-len(phone)-1):], ".")
	if why := samePhoneForm(n, phone); why != "" {
		t.Errorf("the phone number of the text became %q: %s", n, why)
	}
	if want := fmt.Sprintf("See made_up_02-1024x1024.jpg, %s.jpg, or call %s.", n, n); content != want {
		t.Errorf("post_content = %q, want %q", content, want)
	}
	k, _ := reportTable(rep.KeyTables, func(k jsonKeyTable) string { return k.Name }, "wp_postmeta")
	if k.ValuesChanged.Email != 1 || k.ValuesChanged.Phone != 2 {
		t.Errorf("the report counts %+v in wp_postmeta, want 1 email and 2 phone", k.ValuesChanged)
	}
}

// checkPhoneIn checks that got is a phone replacement of phone, then
// after.
func checkPhoneIn(t *testing.T, what, got, phone, after string) {
	t.Helper()
	if len(got) != len(phone)+len(after) || !strings.HasSuffix(got, after) {
		t.Errorf("%s = %q, want %q after the phone number as it is", what, got, after)
		return
	}
	if why := samePhoneForm(got[:len(phone)], phone); why != "" {
		t.Errorf("%s = %q: the phone number is %s, want a replacement", what, got, why)
	}
}
