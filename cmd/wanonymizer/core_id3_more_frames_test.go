package main

import (
	"bytes"
	"fmt"
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/testutil"
)

// id3FieldsD42 are the other getID3 frame names that WordPress
// (wp_add_id3_tag_data) copies to the top level of an attachment's
// _wp_attachment_metadata and that hold a name, free text, or a URL
// (D-42).
var id3FieldsD42 = []string{"performer_sort_order", "album_artist_sort_order", "composer_sort_order",
	"title_sort_order", "album_sort_order", "original_album", "set_subtitle",
	"internet_radio_station_owner", "produced_notice", "terms_of_use", "url_station", "url_payment",
	"commercial_information", "original_filename"}

// audioMetaD42 is the _wp_attachment_metadata of an MP3, as
// wp_read_audio_metadata writes it, with a D-42 field as its first and
// as its last key, the others between its technical fields, and the
// fields of D-38 and D-41 beside them.
func audioMetaD42(row string, want bool) string {
	n38, n41 := len(id3FieldsD38), len(id3FieldsD41)
	elems := id3Elems(row, id3FieldsD42[:1], 0, want)
	elems = append(elems,
		phpElem{"dataformat", phpStr("mp3")}, phpElem{"channels", "i:2;"}, phpElem{"sample_rate", "i:44100;"},
		phpElem{"bitrate", "i:320000;"}, phpElem{"channelmode", phpStr("joint stereo")},
		phpElem{"bitrate_mode", phpStr("cbr")}, phpElem{"codec", phpStr("LAME")},
		phpElem{"encoder", phpStr("LAME3.100")}, phpElem{"lossless", "b:0;"},
		phpElem{"encoder_options", phpStr("CBR320")}, phpElem{"compression_ratio", "d:0.22675736961451248;"},
		phpElem{"fileformat", phpStr("mp3")}, phpElem{"filesize", "i:5242880;"},
		phpElem{"mime_type", phpStr("audio/mpeg")}, phpElem{"length", "i:131;"},
		phpElem{"length_formatted", phpStr("2:11")})
	elems = append(elems, id3Elems(row, id3FieldsD38, 1, want)...)
	elems = append(elems, phpElem{"year", phpStr("2026")}, phpElem{"genre", phpStr("Kcnry Genre")})
	elems = append(elems, id3Elems(row, id3FieldsD41, 1+n38, want)...)
	elems = append(elems, id3Elems(row, id3FieldsD42[1:len(id3FieldsD42)-1], 1+n38+n41, want)...)
	elems = append(elems, phpElem{"track_number", phpStr("1")})
	elems = append(elems, id3Elems(row, id3FieldsD42[len(id3FieldsD42)-1:], 2, want)...)
	return phpArr(elems)
}

// videoMetaD42 is the _wp_attachment_metadata of an MP4, as
// wp_read_video_metadata writes it, with D-42 fields before and after
// its nested audio array, and the fields of D-38 and D-41 after them.
func videoMetaD42(row string, want bool) string {
	half := len(id3FieldsD42) / 2
	audio := phpArr([]phpElem{
		{"dataformat", phpStr("mp4")}, {"codec", phpStr("ISO/IEC 14496-3 AAC")}, {"sample_rate", "d:48000;"},
		{"channels", "i:2;"}, {"bits_per_sample", "i:16;"}, {"lossless", "b:0;"}, {"channelmode", phpStr("stereo")},
	})
	elems := []phpElem{
		{"filesize", "i:10485760;"}, {"mime_type", phpStr("video/mp4")}, {"length", "i:42;"},
		{"length_formatted", phpStr("0:42")}, {"width", "i:1920;"}, {"height", "i:1080;"},
		{"fileformat", phpStr("mp4")},
	}
	elems = append(elems, id3Elems(row, id3FieldsD42[:half], 3, want)...)
	elems = append(elems, phpElem{"dataformat", phpStr("quicktime")}, phpElem{"audio", audio})
	elems = append(elems, id3Elems(row, id3FieldsD42[half:], 3+half, want)...)
	elems = append(elems, phpElem{"created_timestamp", "i:1700000000;"})
	elems = append(elems, id3Elems(row, id3FieldsD41, 4, want)...)
	elems = append(elems, id3Elems(row, id3FieldsD38, 5, want)...)
	return phpArr(elems)
}

// id3MoreDump is a dump with an audio attachment's metadata in
// wp_postmeta, once serialized and once double-serialized, and a video
// attachment's in the postmeta table of site 2 (wp_2_postmeta), each
// with a canary in every D-38, D-41, and D-42 field; want gives it as
// the run must leave it.
func id3MoreDump(want bool) string {
	return stopHeader +
		fmt.Sprintf(postmetaSchema, "wp_postmeta") +
		"INSERT INTO `wp_postmeta` VALUES (1,40,'_wp_attached_file','2026/12/kcnry-song.mp3')," +
		"(2,40,'_wp_attachment_metadata'," + sqlStr(audioMetaD42("plain", want)) + ")," +
		"(3,41,'_wp_attachment_metadata'," + sqlStr(phpStr(audioMetaD42("double", want))) + ");\n" +
		fmt.Sprintf(postmetaSchema, "wp_2_postmeta") +
		"INSERT INTO `wp_2_postmeta` VALUES (1,7,'_wp_attachment_metadata'," + sqlStr(videoMetaD42("site2", want)) + ");\n"
}

// M-004.AC-01 (supersedes M-003.AC-04) (D-42): in every postmeta table, the
// _wp_attachment_metadata of an audio or video attachment holds an
// empty string (s:0:"") in each of the other getID3 frame fields of
// D-42, first, last, and between the others, serialized and
// double-serialized; the fields of D-38 and D-41 stay emptied, the
// technical fields, the nested audio array, and the order of the keys
// keep their bytes, each s: length is the byte length of its string,
// and no canary is left on stdout or stderr.
func TestAnonymizeEmptiesTheOtherID3FrameFieldsOfAttachmentMetadata(t *testing.T) {
	in := id3MoreDump(false)
	want := id3MoreDump(true)
	for _, input := range []string{testutil.FileInput, testutil.StdinInput} {
		t.Run(input, func(t *testing.T) {
			args := []string{"anonymize"}
			var stdin []byte
			if input == testutil.FileInput {
				args = append(args, writeFile(t, t.TempDir(), "dump.sql", []byte(in)))
			} else {
				stdin = []byte(in)
			}
			r := runCLI(t, args, bytes.NewReader(stdin), testutil.SeededReader("id3 more frames "+input))
			mustExit(t, r, 0)
			lower := bytes.ToLower(r.stdout)
			for _, row := range id3Rows {
				for _, keys := range [][]string{id3FieldsD42, id3FieldsD41, id3FieldsD38} {
					for _, k := range keys {
						if bytes.Contains(lower, []byte(id3Marker(row, k))) {
							t.Errorf("row %s: the field %s keeps its value, want s:0:\"\"", row, k)
						}
					}
				}
			}
			if got := string(r.stdout); got != want {
				i := 0
				for i < len(got) && i < len(want) && got[i] == want[i] {
					i++
				}
				t.Errorf("output differs from the expected dump at byte %d:\ngot  %q\nwant %q",
					i, got[i:min(len(got), i+120)], want[i:min(len(want), i+120)])
			}
			assertNoCanary(t, "stdout", r.stdout, ruledCanary)
			assertNoCanary(t, "stderr", r.stderr, ruledCanary)
		})
	}
}
