package anonymize_test

import (
	"fmt"
	"strings"
	"testing"
)

// M-010.AC-03, F-49: under latin1, a name that turns a JSON string with
// other accented text to \u escapes, while that string sits inside
// another JSON string, doubles the backslash of each escape it adds to
// the other text too; every value must still fit its column.
func TestTurnedJSONStringInsideJSONStringFitsColumn(t *testing.T) {
	checkNestedFit(t, "latin1", makeRows(func(i int) string {
		return fmt.Sprintf(`{"outer":"{\"data\":\"a:2:{s:9:\\\"full_name\\\";s:13:\\\"Rcnry Js %04d\\\";s:5:\\\"label\\\";s:12:\\\"éèêëàâ\\\";}\"}","pad":"%s"}`, i, strings.Repeat("p", i%40))
	}))
}
