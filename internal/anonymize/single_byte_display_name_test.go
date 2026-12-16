package anonymize_test

import (
	"bytes"
	"fmt"
	"regexp"
	"strings"
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/anonymize"
	"github.com/stefanoginella/wanonymizer/internal/testutil"
)

// displayNameOut finds the display_name of the users row: its last
// value, which may hold an escaped apostrophe (O'Brien, M-010 D-06).
var displayNameOut = regexp.MustCompile(`,'((?:[^'\\]|\\.)*)'\);\n`)

// sqlEscape and sqlUnescape write and read the bytes of a SQL string
// literal with backslash escapes, as the dump writes them.
var (
	sqlEscape   = strings.NewReplacer(`\`, `\\`, `'`, `\'`)
	sqlUnescape = strings.NewReplacer(`\\`, `\`, `\'`, `'`)
)

// runDisplayName anonymizes one users row of a dump that declares
// charset, with the display_name own and the login and email of row,
// and returns the display_name of the output.
func runDisplayName(t *testing.T, charset, own string, row int) string {
	t.Helper()
	in := "SET NAMES " + charset + ";\n" + caseCreate("wp_users") +
		fmt.Sprintf("INSERT INTO `wp_users` VALUES (1,'bytes_login_%d','$P$hash','bytes-login','bytes.login.%d@corp.test',", row, row) +
		"'','2020-01-01 00:00:00','',0,'" + sqlEscape.Replace(own) + "');\n"
	var out, errb bytes.Buffer
	opts := anonymize.Options{Version: "test"}
	if err := anonymize.Run(opts, strings.NewReader(in), &out, &errb, testutil.SeededReader("single-byte display name")); err != nil {
		t.Fatalf("run failed: %v\nstderr:\n%s", err, errb.String())
	}
	m := displayNameOut.FindStringSubmatch(out.String())
	if m == nil {
		t.Fatalf("no users row in the output:\n%s", out.String())
	}
	return sqlUnescape.Replace(m[1])
}

// F-58, D-46: in a dump that declares a single-byte charset, the bytes
// of a display_name are that charset's characters, not UTF-8; an own
// display name whose bytes spell the draw with a letter of that charset
// gets another name. MySQL's latin1 is cp1252, so 0x8A is Š and 0x9A is
// š. Each case takes the first row, of 64, whose draw in its charset
// holds one of its letters: the names of the lists differ in their
// letters (M-010.AC-01).
func TestSingleByteDisplayNameIsReadInItsCharset(t *testing.T) {
	for _, c := range []struct {
		name, charset string
		letters       map[byte]byte // an ASCII letter and the byte of an accented form of it
	}{
		{"latin1", "latin1", map[byte]byte{'a': 0xE1, 'e': 0xE9, 'i': 0xED, 'o': 0xF3, 'u': 0xFA, 'y': 0xFD, 'n': 0xF1, 'c': 0xE7}},
		{"latin1 as cp1252", "latin1", map[byte]byte{'s': 0x9A, 'S': 0x8A, 'z': 0x9E, 'Z': 0x8E, 'Y': 0x9F}},
		{"latin2", "latin2", map[byte]byte{'l': 0xB3, 's': 0xB6, 'z': 0xBF, 'a': 0xB1}}, // ł ś ż ą, not letters in latin1
	} {
		t.Run(c.name, func(t *testing.T) {
			var draw string
			var own []byte
			row := 0
			for ; row < 64 && own == nil; row++ {
				draw = runDisplayName(t, c.charset, "Other Name", row)
				for i := 0; i < len(draw); i++ {
					if r, ok := c.letters[draw[i]]; ok {
						own = []byte(draw)
						own[i] = r
						break
					}
				}
			}
			if own == nil {
				t.Fatalf("no draw of 64 rows in %s has one of the letters", c.charset)
			}
			if got := runDisplayName(t, c.charset, string(own), row-1); got == draw {
				t.Errorf("own display name %q in %s got the equal draw %q back", own, c.charset, got)
			}
		})
	}
}
