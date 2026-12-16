package main

import (
	"bytes"
	"fmt"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/testutil"
)

// iplsShapes are the shapes in which getID3 (WordPress 7.1,
// module.tag.id3v2.php) gives involved_people_list, which WordPress
// copies to the top level of _wp_attachment_metadata: a string (an
// ID3v2.4 TIPL frame), and for an ID3v2.3 IPLS or ID3v2.2 IPL frame a
// list of strings (preg_split), a list of position/person arrays, and a
// list of one-element arrays (D-44).
var iplsShapes = []string{"string", "list", "pairs", "singles"}

// phpList is vals as PHP's serialize() writes a list: integer keys from
// 0.
func phpList(vals ...string) string {
	var b strings.Builder
	fmt.Fprintf(&b, "a:%d:{", len(vals))
	for i, v := range vals {
		fmt.Fprintf(&b, "i:%d;%s", i, v)
	}
	b.WriteString("}")
	return b.String()
}

// iplsStr is the n-th string of a row's involved people list: a canary
// with one of id3Tails after it, or the empty string that the run
// leaves (want).
func iplsStr(row string, n int, want bool) string {
	if want {
		return phpStr("")
	}
	return phpStr("Rcnry<ipls:" + row + ":" + strconv.Itoa(n) + ">" + id3Tails[n%len(id3Tails)])
}

// iplsValue is involved_people_list in one shape, with a canary in each
// name and position string; a position that getID3 leaves empty stays
// empty.
func iplsValue(row, shape string, want bool) string {
	s := func(n int) string { return iplsStr(row, n, want) }
	switch shape {
	case "string":
		return s(0)
	case "list":
		return phpList(s(0), s(1), s(2))
	case "pairs":
		return phpList(
			phpArr([]phpElem{{"position", s(0)}, {"person", s(1)}}),
			phpArr([]phpElem{{"position", s(2)}, {"person", s(3)}}),
			phpArr([]phpElem{{"position", phpStr("")}, {"person", s(4)}}))
	default: // singles
		return phpList(phpList(s(0)), phpList(s(1)), phpList(s(2)))
	}
}

// iplsMeta is the _wp_attachment_metadata of an MP3, as
// wp_read_audio_metadata writes it, with involved_people_list in one
// shape between its technical fields and the frame fields that stay.
func iplsMeta(row, shape string, want bool) string {
	artist := phpStr("Rcnry<ipls:" + row + ":artist>")
	if want {
		artist = phpStr("")
	}
	return phpArr([]phpElem{
		{"dataformat", phpStr("mp3")}, {"channels", "i:2;"}, {"sample_rate", "i:44100;"},
		{"bitrate", "i:320000;"}, {"lossless", "b:0;"}, {"compression_ratio", "d:0.22675736961451248;"},
		{"filesize", "i:5242880;"}, {"mime_type", phpStr("audio/mpeg")}, {"length", "i:131;"},
		{"length_formatted", phpStr("2:11")}, {"artist", artist},
		{"involved_people_list", iplsValue(row, shape, want)},
		{"year", phpStr("2026")}, {"genre", phpStr("Podcast")}, {"track_number", phpStr("3/12")},
		{"isrc", phpStr("USRC17607839")}, {"cover", "N;"},
	})
}

// iplsDump is a dump with one audio attachment's metadata per shape of
// involved_people_list, once serialized and once double-serialized;
// want gives it as the run must leave it.
func iplsDump(want bool) string {
	var b strings.Builder
	b.WriteString(stopHeader + fmt.Sprintf(postmetaSchema, "wp_postmeta") + "INSERT INTO `wp_postmeta` VALUES ")
	for i, shape := range iplsShapes {
		if i > 0 {
			b.WriteString(",")
		}
		fmt.Fprintf(&b, "(%d,%d,'_wp_attachment_metadata',%s),", 2*i+1, 40+i, sqlStr(iplsMeta("plain-"+shape, shape, want)))
		fmt.Fprintf(&b, "(%d,%d,'_wp_attachment_metadata',%s)", 2*i+2, 40+i, sqlStr(phpStr(iplsMeta("double-"+shape, shape, want))))
	}
	b.WriteString(";\n")
	return b.String()
}

// M-004.AC-01 (supersedes M-003.AC-04), M-003.AC-06 (D-44, uat F-87): in an MP3's
// _wp_attachment_metadata, involved_people_list in each shape that
// getID3 gives it (a string, a list of strings, position/person pairs,
// one-element arrays), serialized and double-serialized, has each of
// its name and position strings emptied in place: the list keeps its
// keys and elements, each s: length is the byte length of its string,
// every other field keeps its bytes, no value is counted as unreadable,
// and no canary is left on stdout, stderr, or in the report.
func TestAnonymizeEmptiesEachShapeOfTheInvolvedPeopleList(t *testing.T) {
	in := iplsDump(false)
	want := iplsDump(true)
	reportFile := filepath.Join(t.TempDir(), "report.json")
	r := runCLI(t, []string{"anonymize", "--report", reportFile}, strings.NewReader(in), testutil.SeededReader("ipls shapes"))
	mustExit(t, r, 0)
	got := string(r.stdout)
	for _, field := range []string{`s:6:\"length\";i:131;`, `s:7:\"bitrate\";i:320000;`, `s:4:\"isrc\";s:12:\"USRC17607839\";`} {
		if n := strings.Count(got, field); n != 2*len(iplsShapes) {
			t.Errorf("%s is in %d rows, want %d: the metadata is not kept around the list", field, n, 2*len(iplsShapes))
		}
	}
	for _, shape := range iplsShapes {
		list := sqlStr(`s:20:"involved_people_list";` + iplsValue("", shape, true))
		if !strings.Contains(got, list[1:len(list)-1]) {
			t.Errorf("shape %s: the plain row does not hold the list with its strings emptied in place", shape)
		}
	}
	if got != want {
		i := 0
		for i < len(got) && i < len(want) && got[i] == want[i] {
			i++
		}
		t.Errorf("output differs from the expected dump at byte %d:\ngot  %q\nwant %q",
			i, got[i:min(len(got), i+120)], want[i:min(len(want), i+120)])
	}
	data := readFile(t, reportFile)
	rep := decodeReport(t, data)
	if len(rep.UnreadableValues) != 0 {
		t.Errorf("unreadable_values = %+v, want none", rep.UnreadableValues)
	}
	if i := slices.IndexFunc(rep.KeyTables, func(k jsonKeyTable) bool { return k.Name == "wp_postmeta" }); i < 0 {
		t.Errorf("key_tables does not list wp_postmeta")
	} else if n := rep.KeyTables[i].RowsRewritten; n != 2*len(iplsShapes) {
		t.Errorf("wp_postmeta: rows_rewritten = %d, want %d", n, 2*len(iplsShapes))
	}
	if bytes.Contains(r.stderr, []byte("unreadable")) {
		t.Errorf("the text report counts unreadable values:\n%s", r.stderr)
	}
	assertNoCanary(t, "stdout", r.stdout, ruledCanary)
	assertNoCanary(t, "stderr", r.stderr, ruledCanary)
	assertNoCanary(t, "the --report file", data, ruledCanary)
}
