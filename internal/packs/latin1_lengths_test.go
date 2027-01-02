package packs_test

import (
	"regexp"
	"strings"
	"testing"
)

// The dump does not say if WordPress reads a latin1 table as latin1 or as
// UTF-8. So a length in a value can count characters or bytes.
//
// M-004.AC-04 (F-12)
func TestLengthsInALatin1TableCountInTheWayThatFits(t *testing.T) {
	// Each text with é ends at two places: after 26 characters, and after 26
	// bytes. Only with characters, the list has an element 2.
	both := `a:2:{i:0;s:26:"` + strings.Repeat("é", 13) + `";i:1;s:15:"b";i:2;s:3:"xyz";}`
	long := strings.Repeat("é", 120)
	cases := []struct {
		name, field, valueType, value, want string
		notReadable                         int
	}{
		{"characters", "b", "longtext", `a:2:{s:1:"a";s:3:"Zoë";s:1:"b";s:2:"éé";}`, `a:2:{s:1:"a";s:3:"Zoë";s:1:"b";s:0:"";}`, 0},
		{"bytes", "b", "longtext", `a:2:{s:1:"a";s:4:"Zoë";s:1:"b";s:4:"éé";}`, `a:2:{s:1:"a";s:4:"Zoë";s:1:"b";s:0:"";}`, 0},
		{"bytes in a value that is serialized two times", "b", "longtext", `s:25:"a:1:{s:1:"b";s:4:"a é";}";`, `s:21:"a:1:{s:1:"b";s:0:"";}";`, 0},
		{"neither", "b", "longtext", `a:2:{s:1:"a";s:3:"Zoë";s:1:"b";s:4:"éé";}`, "", 1},
		{"both, with different new values", "2", "longtext", both, "", 1},
		{"both, with the same value", "3", "longtext", both, both, 0},
		// The column has room for 255 characters, which are more bytes in the dump.
		{"bytes in a short column", "b", "tinytext", `a:2:{s:1:"a";s:240:"` + long + `";s:1:"b";s:1:"x";}`,
			`a:2:{s:1:"a";s:240:"` + long + `";s:1:"b";s:0:"";}`, 0},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			text := strings.Replace(settings(c.valueType, "'data','"+c.value+"'"), "\n);", "\n) CHARSET=latin1;", 1)

			copied, tables, err := apply(t, settingsPack(`data: {serialized: {"`+c.field+`": empty}}`), text, same)

			if err != nil {
				t.Fatal(err)
			}
			checkRows(t, copied, regexp.QuoteMeta("('data','"+c.want+"')"))
			if got := tables[0].Keys[0].NotReadable; got != c.notReadable {
				t.Errorf("%d values were not readable, want %d", got, c.notReadable)
			}
		})
	}
}
