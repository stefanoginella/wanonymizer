package main_test

import (
	"slices"
	"strings"
	"testing"
)

// imageData is the data of an image with a credit of two names, as WordPress
// stores it.
func imageData(credit, copyright, caption, title, alt string, keywords any) serialized {
	return php(
		"width", 1200, "height", 800, "file", "2026/12/beach.jpg", "filesize", 204800,
		"sizes", php("medium", php("file", "beach-300x200.jpg", "width", 300, "height", 200, "mime-type", "image/jpeg")),
		"image_meta", php(
			"aperture", "2.8", "credit", credit, "camera", "Canon EOS 5D", "caption", caption,
			"created_timestamp", "1793605200", "copyright", copyright, "title", title, "orientation", "1",
			"keywords", keywords, "alt", alt),
		"original_image", "beach-original.jpg")
}

// soundData is the data of an audio file with this text in each field that
// can hold a name, a text, or a web address.
func soundData(text string) serialized {
	pairs := []any{"dataformat", "mp3", "channels", 2, "encoder", "LAME3.100", "fileformat", "mp3", "mime_type", "audio/mpeg",
		"length_formatted", "2:11", "genre", "Folk", "year", "2026", "track_number", "4"}
	for _, field := range slices.Concat(mediaNames, mediaTexts, mediaAddresses) {
		switch {
		case text == "":
			pairs = append(pairs, field, "")
		case slices.Contains(mediaAddresses, field):
			pairs = append(pairs, field, "https://odehnal.test/"+field)
		default:
			pairs = append(pairs, field, text+" in "+field)
		}
	}
	return php(pairs...)
}

// postMetaOf returns the values in the table postmeta of an output, which must
// have this number of rows.
func postMetaOf(t *testing.T, text string, rows int) []string {
	t.Helper()
	for _, table := range tablesIn(t, text) {
		if coreTableOf(table.columns).name == "postmeta" {
			if len(table.rows) != rows {
				t.Fatalf("postmeta has %d rows in the output, want %d", len(table.rows), rows)
			}
			var values []string
			for _, row := range table.rows {
				values = append(values, row["meta_value"].value(t))
			}
			return values
		}
	}
	t.Fatal("the output has no table postmeta")
	return nil
}

// M-004.AC-01, M-004.AC-04
func TestOnlyTheTextsOfPeopleInTheDataOfAMediaFileBecomeEmpty(t *testing.T) {
	const quotes = "It's \"the\" {1}; s:3:\"end\";\\ \x00"
	cases := []struct {
		name           string
		before, wanted serialized
	}{
		{
			"image with accents and quotes",
			imageData("Zoë Nováková", "© 2026 小鳥遊", quotes, "Vlasta\nOdehnal 🌹", "Vlasta", phpTexts("harbour", "Vlasta Odehnal")),
			imageData("", "", "", "", "", phpTexts("", "")),
		},
		{
			"image with its keywords as one text",
			imageData("Vlasta Odehnal", "", "", "", "", "harbour, Vlasta Odehnal"),
			imageData("", "", "", "", "", ""),
		},
		{
			"image with people as lists",
			imageData("", "", "", "", "", php(0, phpTexts("Vlasta"), "more", php("name", "Odehnal", "age", 41))),
			imageData("", "", "", "", "", php(0, phpTexts(""), "more", php("name", "", "age", 41))),
		},
		{"image without a text", imageData("", "", "", "", "", php()), imageData("", "", "", "", "", php())},
		{"audio file", soundData("Vlasta Odehnal"), soundData("")},
		{
			"audio file with lyrics of an old site",
			php("fileformat", "mp3", "unsychronised_lyric", "Vlasta sings", "year", "2017"),
			php("fileformat", "mp3", "unsychronised_lyric", "", "year", "2017"),
		},
		{"audio file with two artists", php("artist", phpTexts("Vlasta", "Ottokar"), "year", "2026"), php("artist", phpTexts("", ""), "year", "2026")},
		{
			"file without a text of a person",
			php("width", 300, "height", 200, "file", "2026/12/plan.pdf", "sizes", php()),
			php("width", 300, "height", 200, "file", "2026/12/plan.pdf", "sizes", php()),
		},
	}
	var rows []rowOf
	for _, c := range cases {
		rows = append(rows, meta("_wp_attachment_metadata", string(c.before)))
	}

	copied, _ := anonymize(t, withUsers(createCore("postmeta", "wp_postmeta"), insertCore("postmeta", "wp_postmeta", rows...)))

	for i, got := range postMetaOf(t, copied, len(cases)) {
		if got != string(cases[i].wanted) {
			t.Errorf("%s: the new value is\n%q\nwant\n%q", cases[i].name, got, cases[i].wanted)
		}
	}
}

// Another dump of this kind is the latin1 export of the core site. Each byte
// of the UTF-8 text of WordPress is a character of the table, and mysqldump
// writes it with two or three bytes.
//
// M-004.AC-04
func TestLengthOfATextCountsTheBytesInALatin1Table(t *testing.T) {
	inDump := func(value serialized) string { // as a connection with utf8mb4 returns it
		var text strings.Builder
		for _, b := range []byte(value) {
			if special, ok := windows1252[b]; ok {
				text.WriteRune(special)
			} else {
				text.WriteRune(rune(b))
			}
		}
		return text.String()
	}
	before := php("title", "Zoë €", "image_meta", php("credit", "Zoë Nováková €", "camera", "Nikon ✓ é"))
	wanted := php("title", "", "image_meta", php("credit", "", "camera", "Nikon ✓ é"))
	widget := php(2, php("title", "Nové zprávy €", "url", "https://odehnal.test/žluť"))
	latin1 := strings.NewReplacer("CHARSET=utf8mb4", "CHARSET=latin1")
	dump := withUsers(
		latin1.Replace(createCore("postmeta", "wp_postmeta")), insertCore("postmeta", "wp_postmeta", meta("_wp_attachment_metadata", inDump(before))),
		latin1.Replace(createCore("options", "wp_options")), insertCore("options", "wp_options", option("widget_rss", inDump(widget))),
	)

	copied, _ := anonymize(t, dump)

	if got := postMetaOf(t, copied, 1)[0]; got != inDump(wanted) {
		t.Errorf("the new value is\n%q\nwant\n%q", got, inDump(wanted))
	}
	checkCore(t, dump, copied) // also the widget, in which the new address has another length
}

// The bytes that are other characters in the latin1 of MySQL than in that of
// Unicode, for the letters of this test.
var windows1252 = map[byte]rune{0x82: '‚', 0x93: '“', 0x9c: 'œ'}

// M-004.AC-01, M-004.AC-04
func TestOnlyTheWebAddressesOfTheRSSWidgetAreInvented(t *testing.T) {
	widget := func(first, second, link string) serialized {
		return php(
			2, php("title", "News of Bozena", "url", first, "link", link, "items", 10, "show_date", 1),
			3, php("title", "", "url", second, "items", 5),
			"_multiwidget", 1)
	}
	before := widget("https://odehnal.test/feed?token=abc", "https://kolar.test/feed", "https://odehnal.test/")
	dump := withUsers(createCore("options", "wp_options"), insertCore("options", "wp_options", option("widget_rss", string(before))))

	copied, _ := anonymize(t, dump)

	after := tablesIn(t, copied)[1].rows[0]["option_value"].value(t)
	leaves, err := leavesOf(after, false)
	if err != nil {
		t.Fatalf("the new value cannot be read: %v\n%q", err, after)
	}
	values := map[string]string{}
	for _, part := range leaves {
		values[part.path] = part.text
	}
	for _, path := range []string{"2.url", "3.url", "2.link"} {
		if !inventedAddress.MatchString(values[path]) {
			t.Errorf("%s = %q, want an address under example.com", path, values[path])
		}
	}
	if want := widget(values["2.url"], values["3.url"], values["2.link"]); after != string(want) {
		t.Errorf("the new value is\n%q\nwant\n%q", after, want)
	}
}
