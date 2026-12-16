package main

import (
	"strings"
	"testing"
)

// F-10, M-004.AC-05 (D-09): an unreadable value of a table whose columns
// are unknown (an INSERT without a column list and no CREATE TABLE
// before it) is emptied and counted under its position in the row, so
// that exactly one of key and column is set, in both reports.
func TestAnonymizeCountsAnUnreadableValueOfAnUnknownColumnByItsPosition(t *testing.T) {
	in := stopHeader + "INSERT INTO `wp_acme` VALUES (1,'a:1:{s:9:\"scnry\";}');\n"
	r, rep, _ := anonymizeDump(t, in)
	assertNoCanary(t, "stdout", r.stdout, sweptCanary)
	if len(rep.UnreadableValues) != 1 {
		t.Fatalf("unreadable_values = %+v, want 1 entry", rep.UnreadableValues)
	}
	u := rep.UnreadableValues[0]
	if u.Table != "wp_acme" || u.Key != "" || u.Column != "(value 2)" || u.Values != 1 {
		t.Errorf("unreadable_values = %+v, want wp_acme, column (value 2), 1 value", u)
	}
	if !strings.Contains(string(r.stderr), "unreadable values emptied in wp_acme, column (value 2): 1 value\n") {
		t.Errorf("the text report does not name the value's position; stderr:\n%s", r.stderr)
	}
}
