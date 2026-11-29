package anonymize_test

import (
	"bytes"
	"regexp"
	"strings"
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/anonymize"
	"github.com/stefanoginella/wanonymizer/internal/testutil"
)

// displayNameOut finds the display_name of the users row: its last value.
var displayNameOut = regexp.MustCompile(`,'([^']*)'\);\n`)

// runDisplayName anonymizes one users row of a dump that declares
// charset, with the display_name own, and returns the display_name of
// the output.
func runDisplayName(t *testing.T, charset, own string) string {
	t.Helper()
	in := "SET NAMES " + charset + ";\n" + caseCreate("wp_users") +
		"INSERT INTO `wp_users` VALUES (1,'bytes_login','$P$hash','bytes-login','bytes.login@corp.test'," +
		"'','2020-01-01 00:00:00','',0,'" + own + "');\n"
	var out, errb bytes.Buffer
	opts := anonymize.Options{Version: "test"}
	if err := anonymize.Run(opts, strings.NewReader(in), &out, &errb, testutil.SeededReader("single-byte display name")); err != nil {
		t.Fatalf("run failed: %v\nstderr:\n%s", err, errb.String())
	}
	m := displayNameOut.FindStringSubmatch(out.String())
	if m == nil {
		t.Fatalf("no users row in the output:\n%s", out.String())
	}
	return m[1]
}

// F-58, D-46: in a dump that declares a single-byte charset, the bytes
// of a display_name are that charset's characters, not UTF-8; an own
// display name whose bytes spell the draw with a letter of that charset
// gets another name. MySQL's latin1 is cp1252, so 0x8A is Š and 0x9A is
// š.
func TestSingleByteDisplayNameIsReadInItsCharset(t *testing.T) {
	draw := runDisplayName(t, "latin1", "Other Name")
	for _, c := range []struct {
		name, charset string
		letters       map[byte]byte // an ASCII letter and the byte of an accented form of it
	}{
		{"latin1", "latin1", map[byte]byte{'a': 0xE1, 'e': 0xE9, 'i': 0xED, 'o': 0xF3, 'u': 0xFA, 'y': 0xFD, 'n': 0xF1, 'c': 0xE7}},
		{"latin1 as cp1252", "latin1", map[byte]byte{'s': 0x9A, 'S': 0x8A, 'z': 0x9E, 'Z': 0x8E, 'Y': 0x9F}},
		{"latin2", "latin2", map[byte]byte{'l': 0xB3, 's': 0xB6, 'z': 0xBF, 'a': 0xB1}}, // ł ś ż ą, not letters in latin1
	} {
		t.Run(c.name, func(t *testing.T) {
			own := []byte(draw)
			changed := false
			for i, b := range own {
				if r, ok := c.letters[b]; ok {
					own[i], changed = r, true
					break
				}
			}
			if !changed {
				t.Fatalf("draw %q has none of the letters", draw)
			}
			if got := runDisplayName(t, c.charset, string(own)); got == draw {
				t.Errorf("own display name %q in %s got the equal draw %q back", own, c.charset, got)
			}
		})
	}
}
