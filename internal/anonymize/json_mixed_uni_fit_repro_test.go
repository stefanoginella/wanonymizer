package anonymize_test

import (
	"fmt"
	"testing"
)

// M-010.AC-03, F-51: a JSON string that holds a raw é next to a \u
// escape of a character from U+0080 is written again whole with \u
// escapes when a name changes in it, so its untouched é takes 6
// characters; every value must still fit its column, under utf8mb4 and
// latin1.
func TestNameInMixedStyleJSONStringFitsColumn(t *testing.T) {
	row := func(i int) string {
		return fmt.Sprintf(`{"data":"a:2:{s:9:\"full_name\";s:9:\"Rcnry%04d\";s:4:\"note\";s:5:\"é\u2028\";}"}`, i)
	}
	for _, charset := range []string{"utf8mb4", "latin1"} {
		t.Run(charset, func(t *testing.T) { checkNestedFit(t, charset, makeRows(row)) })
	}
}
