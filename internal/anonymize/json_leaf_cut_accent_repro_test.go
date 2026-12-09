package anonymize_test

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"
	"unicode/utf8"
)

// escapedWidth returns the characters of name in a JSON string written
// with \u for each character from U+0080: 6 for each of those, 12 for
// one that takes a UTF-16 pair, and 1 for each other one, as names hold
// no character that JSON escapes otherwise.
func escapedWidth(name string) int {
	n := 0
	for _, r := range name {
		switch {
		case r > 0xFFFF:
			n += 12
		case r >= utf8.RuneSelf:
			n += 6
		default:
			n++
		}
	}
	return n
}

// longestEscapedStart returns the longest start of name, cut between
// whole characters and never with a space at its end, that a JSON
// string written with \u escapes holds in limit characters.
func longestEscapedStart(name string, limit int) string {
	for name != "" && escapedWidth(name) > limit {
		_, n := utf8.DecodeLastRuneInString(name)
		name = strings.TrimRight(name[:len(name)-n], " ")
	}
	return name
}

// fullNames returns the full_name property of each JSON payload.
func fullNames(t *testing.T, payloads []string) []string {
	t.Helper()
	names := make([]string, len(payloads))
	for i, p := range payloads {
		var v map[string]string
		if err := json.Unmarshal([]byte(p), &v); err != nil {
			t.Fatalf("payload %q is no JSON object of strings: %v", p, err)
		}
		names[i] = v["full_name"]
	}
	return names
}

// M-010.AC-03, F-46, D-24: under latin1, a name whose \u-escaped form
// does not fit its JSON leaf in a value too long for its column is cut
// between whole characters to the longest start whose escaped form
// fits, accents kept (Angélique Lah in 13 characters: Angéliqu), never
// in its ASCII form. The same originals in a column wide enough give
// the uncut names, as one seed draws the same name for the same
// original.
func TestJSONLeafNameCutKeepsItsAccents(t *testing.T) {
	const leaf = 13 // the characters of each original full_name
	rows := makeRows(func(i int) string { return fmt.Sprintf(`{"full_name":"Rcnry Js %04d"}`, i) })
	// One row longer than the others makes the column wide enough for
	// each uncut name.
	wide, _ := runNested(t, "wp_forms_archive", "latin1", append(rows[:len(rows):len(rows)], strings.Repeat("x", 200)))
	narrow, _ := runNested(t, "wp_forms_entries", "latin1", rows)
	full, cut := fullNames(t, wide[:len(rows)]), fullNames(t, narrow)
	accented := 0
	for i := range rows {
		want := longestEscapedStart(full[i], leaf)
		if utf8.RuneCountInString(want) != len(want) {
			accented++
		}
		if cut[i] != want {
			t.Errorf("row %d: full_name %q, want %q, the longest start of %q whose \\u form fits %d characters", i+1, cut[i], want, full[i], leaf)
		}
	}
	if accented == 0 {
		t.Fatalf("no expected name keeps an accent: the rows test no cut of one")
	}
}
