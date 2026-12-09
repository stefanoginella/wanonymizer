package anonymize_test

import (
	"encoding/json"
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"testing"
)

// serialFullName finds the full_name string of a serialized array of
// one element and its text.
var serialFullName = regexp.MustCompile(`s:9:"full_name";s:(\d+):"(.*)";}$`)

// serialName returns the full_name of the serialized string in the data
// property of the JSON payload p.
func serialName(t *testing.T, p string) string {
	t.Helper()
	var v map[string]string
	if err := json.Unmarshal([]byte(p), &v); err != nil {
		t.Fatalf("payload %q is no JSON object of strings: %v", p, err)
	}
	m := serialFullName.FindStringSubmatch(v["data"])
	if m == nil {
		t.Fatalf("no full_name in %q", v["data"])
	}
	return m[2]
}

// M-010.AC-03, F-47, D-24: a name in a serialized string inside a JSON
// string is cut only as D-23 says, so that its s: keeps its digits and
// the value fits its column: never to the width of its \u-escaped form
// in the serialized string, which no JSON escapes itself. In a column
// 12 characters wider than each row, the full name (as a column wide
// enough for each uncut name gives it) is kept wherever it fits.
func TestSerializedNameInJSONStringIsNotCutWhenItFits(t *testing.T) {
	const leaf = 13 // the characters of each original full_name
	for _, cs := range []string{"latin1", "utf8mb4"} {
		t.Run(cs, func(t *testing.T) {
			rows := makeRows(func(i int) string {
				return fmt.Sprintf(`{"first_name":"Rc","data":"a:1:{s:9:\"full_name\";s:13:\"Rcnry Js %04d\";}"}`, i)
			})
			rowLen := written(cs, rows[0])
			wide, _ := runNested(t, "wp_forms_archive", cs, append(rows[:len(rows):len(rows)], strings.Repeat("x", 300)))
			narrow, limit := runNested(t, "wp_forms_entries", cs, append(rows[:len(rows):len(rows)], strings.Repeat("x", rowLen+12)))
			if limit != rowLen+12 {
				t.Fatalf("limit %d, want %d", limit, rowLen+12)
			}
			cutFit := 0
			for i := range rows {
				full, cut := serialName(t, wide[i]), serialName(t, narrow[i])
				if cut == full {
					continue // the value fit as it was: no fit pass
				}
				// The fit pass gives each name in the length of its leaf.
				if r := []rune(full); len(r) > leaf {
					full = strings.TrimRight(string(r[:leaf]), " ")
				}
				if cut == full {
					continue
				}
				if !strings.HasPrefix(full, cut) {
					t.Fatalf("row %d: %q is no start of %q", i+1, cut, full)
				}
				// The narrow payload with the full name in place of the
				// cut one, as written: under latin1 each accented letter
				// of the name a \u escape of 6 characters.
				w := written(cs, narrow[i]) + len([]rune(full)) - len([]rune(cut))
				if cs == "latin1" {
					w = written(cs, narrow[i]) + escapedWidth(full) - escapedWidth(cut)
				}
				w += len(strconv.Itoa(len(full))) - len(strconv.Itoa(len(cut)))
				if w <= limit {
					cutFit++
					if cutFit <= 5 {
						t.Logf("row %d: %q cut to %q; payload %d of %d, the full name gives %d: %s", i+1, full, cut, written(cs, narrow[i]), limit, w, narrow[i])
					}
				}
			}
			if cutFit > 0 {
				t.Errorf("%d of %d names cut although the full name fits its s: and varchar(%d)", cutFit, len(rows), limit)
			}
		})
	}
}
