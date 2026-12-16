package anonymize_test

import (
	"fmt"
	"strings"
	"testing"
)

// M-010.AC-03, F-48: two names in one serialized string inside a
// serialized value share the room of the outer s:, which sits at 99
// once the inner string is written again: what the first name takes
// is gone for the second, so that together they never give the outer
// s: a third digit, and the value fits its column.
func TestTwoNamesShareTheRoomOfTheirOuterString(t *testing.T) {
	row := func(i int) string {
		head := fmt.Sprintf(`a:3:{s:9:"full_name";s:13:"Rcnry Js %04d";s:8:"fullname";s:13:"Rcnry Js %04d";s:4:"note";`, i, i)
		l := 97 - len(head) - len(`s:0:"";`) - 1
		inner := head + fmt.Sprintf(`s:%d:"%s";}`, l, strings.Repeat("x", l))
		return fmt.Sprintf(`a:1:{s:4:"form";s:%d:"%s";}`, len(inner), inner)
	}
	if n := len(row(1)) - len(`a:1:{s:4:"form";s:97:"";}`); n != 97 {
		t.Fatalf("the inner string is %d bytes, want 97", n)
	}
	for _, charset := range []string{"latin1", "utf8mb4"} {
		t.Run(charset, func(t *testing.T) { checkNestedFit(t, charset, makeRows(row)) })
	}
}
