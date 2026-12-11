package main

import (
	"bytes"
	"fmt"
	"strings"
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/testutil"
)

// The top-level ID3 text fields of an audio or video attachment's
// _wp_attachment_metadata that the core pack empties: those of D-38,
// and the getID3 frame names that WordPress (wp_add_id3_tag_data)
// copies there too (D-41).
var (
	id3FieldsD38 = []string{"artist", "album", "title", "band", "composer", "comment", "lyrics",
		"publisher", "copyright", "encoded_by"}
	id3FieldsD41 = []string{"unsynchronised_lyric", "copyright_message", "file_owner", "original_artist",
		"lyricist", "original_lyricist", "conductor", "remixer", "involved_people_list",
		"musician_credits_list", "content_group_description", "subtitle", "text", "url_user",
		"url_artist", "url_file", "url_publisher", "url_source"}
)

// id3Tails are the bytes after a canary's marker: quotes, a serialized
// look-alike, a brace, a backslash, a line end, and multibyte UTF-8, so
// a wrong s: length or escape shows.
var id3Tails = []string{` "Zoë" O'Neil`, `; } a brace`, ` a \ backslash`, "\nline two", ` 日本`, ` s:9:"fake";`}

// postmetaSchema is the CREATE TABLE of a postmeta table of WordPress
// 7.1, with its name as %s.
const postmetaSchema = "CREATE TABLE `%s` (\n" +
	"  `meta_id` bigint unsigned NOT NULL AUTO_INCREMENT,\n" +
	"  `post_id` bigint unsigned NOT NULL DEFAULT '0',\n" +
	"  `meta_key` varchar(255) DEFAULT NULL,\n" +
	"  `meta_value` longtext,\n" +
	"  PRIMARY KEY (`meta_id`)\n" +
	") ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_520_ci;\n"

// phpElem is one key of a PHP array and its serialized value.
type phpElem struct {
	key string
	val string
}

// phpStr is s as PHP's serialize() writes a string: its byte length.
func phpStr(s string) string { return fmt.Sprintf("s:%d:\"%s\";", len(s), s) }

func phpArr(elems []phpElem) string {
	var b strings.Builder
	fmt.Fprintf(&b, "a:%d:{", len(elems))
	for _, e := range elems {
		b.WriteString(phpStr(e.key) + e.val)
	}
	b.WriteString("}")
	return b.String()
}

// sqlStr is s as a quoted SQL string, escaped as mysqldump writes it.
func sqlStr(s string) string {
	return "'" + strings.NewReplacer(`\`, `\\`, `'`, `\'`, `"`, `\"`, "\n", `\n`, "\r", `\r`).Replace(s) + "'"
}

// id3Marker is the canary marker of one row's field: distinct for each
// row and key, and no marker is the start of another.
func id3Marker(row, key string) string { return "rcnry<" + row + ":" + key + ">" }

// id3Elems are the ID3 text fields of one row: each holds its own
// canary, or the empty string that the run leaves (want).
func id3Elems(row string, keys []string, offset int, want bool) []phpElem {
	out := make([]phpElem, 0, len(keys))
	for i, k := range keys {
		v := ""
		if !want {
			v = "R" + id3Marker(row, k)[1:] + id3Tails[(offset+i)%len(id3Tails)]
		}
		out = append(out, phpElem{k, phpStr(v)})
	}
	return out
}

// audioMeta is the _wp_attachment_metadata of an MP3, as
// wp_read_audio_metadata writes it, with the ID3 fields between its
// technical fields.
func audioMeta(row string, want bool) string {
	elems := []phpElem{
		{"dataformat", phpStr("mp3")}, {"channels", "i:2;"}, {"sample_rate", "i:44100;"},
		{"bitrate", "i:320000;"}, {"channelmode", phpStr("joint stereo")}, {"bitrate_mode", phpStr("cbr")},
		{"codec", phpStr("LAME")}, {"encoder", phpStr("LAME3.100")}, {"lossless", "b:0;"},
		{"encoder_options", phpStr("CBR320")}, {"compression_ratio", "d:0.22675736961451248;"},
		{"fileformat", phpStr("mp3")}, {"filesize", "i:5242880;"}, {"mime_type", phpStr("audio/mpeg")},
		{"length", "i:131;"}, {"length_formatted", phpStr("2:11")},
	}
	elems = append(elems, id3Elems(row, id3FieldsD38, 0, want)...)
	elems = append(elems, phpElem{"year", phpStr("2026")}, phpElem{"genre", phpStr("Kcnry Genre")})
	elems = append(elems, id3Elems(row, id3FieldsD41, len(id3FieldsD38), want)...)
	elems = append(elems, phpElem{"track_number", phpStr("1")})
	return phpArr(elems)
}

// videoMeta is the _wp_attachment_metadata of an MP4, as
// wp_read_video_metadata writes it, with its nested audio array and the
// ID3 fields after them.
func videoMeta(row string, want bool) string {
	audio := phpArr([]phpElem{
		{"dataformat", phpStr("mp4")}, {"codec", phpStr("ISO/IEC 14496-3 AAC")}, {"sample_rate", "d:48000;"},
		{"channels", "i:2;"}, {"bits_per_sample", "i:16;"}, {"lossless", "b:0;"}, {"channelmode", phpStr("stereo")},
	})
	elems := []phpElem{
		{"filesize", "i:10485760;"}, {"mime_type", phpStr("video/mp4")}, {"length", "i:42;"},
		{"length_formatted", phpStr("0:42")}, {"width", "i:1920;"}, {"height", "i:1080;"},
		{"fileformat", phpStr("mp4")}, {"dataformat", phpStr("quicktime")}, {"audio", audio},
		{"created_timestamp", "i:1700000000;"},
	}
	elems = append(elems, id3Elems(row, id3FieldsD41, 0, want)...)
	elems = append(elems, id3Elems(row, id3FieldsD38, len(id3FieldsD41), want)...)
	return phpArr(elems)
}

// id3Rows are the rows of id3Dump whose metadata holds ID3 fields.
var id3Rows = []string{"plain", "double", "site2"}

// id3Dump is a dump with an audio attachment's metadata in wp_postmeta,
// once serialized and once double-serialized, and a video attachment's
// in the postmeta table of site 2 (wp_2_postmeta); want gives it as the
// run must leave it.
func id3Dump(want bool) string {
	return stopHeader +
		fmt.Sprintf(postmetaSchema, "wp_postmeta") +
		"INSERT INTO `wp_postmeta` VALUES (1,40,'_wp_attached_file','2026/12/kcnry-song.mp3')," +
		"(2,40,'_wp_attachment_metadata'," + sqlStr(audioMeta("plain", want)) + ")," +
		"(3,41,'_wp_attachment_metadata'," + sqlStr(phpStr(audioMeta("double", want))) + ");\n" +
		fmt.Sprintf(postmetaSchema, "wp_2_postmeta") +
		"INSERT INTO `wp_2_postmeta` VALUES (1,7,'_wp_attachment_metadata'," + sqlStr(videoMeta("site2", want)) + ");\n"
}

// M-004.AC-01 (supersedes M-003.AC-04) (D-38, D-41): in every postmeta table, the
// _wp_attachment_metadata of an audio or video attachment holds an
// empty string (s:0:"") in each top-level ID3 text field of D-38 and in
// each getID3 frame field of D-41, serialized and double-serialized; its
// technical fields, the nested audio array, and the order of its keys
// keep their bytes, each s: length is the byte length of its string, and
// no canary is left on stdout or stderr.
func TestAnonymizeEmptiesTheID3FrameFieldsOfAttachmentMetadata(t *testing.T) {
	in := id3Dump(false)
	want := id3Dump(true)
	for _, input := range []string{testutil.FileInput, testutil.StdinInput} {
		t.Run(input, func(t *testing.T) {
			args := []string{"anonymize"}
			var stdin []byte
			if input == testutil.FileInput {
				args = append(args, writeFile(t, t.TempDir(), "dump.sql", []byte(in)))
			} else {
				stdin = []byte(in)
			}
			r := runCLI(t, args, bytes.NewReader(stdin), testutil.SeededReader("id3 frames "+input))
			mustExit(t, r, 0)
			lower := bytes.ToLower(r.stdout)
			for _, row := range id3Rows {
				for _, keys := range [][]string{id3FieldsD38, id3FieldsD41} {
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
