package main

import (
	"fmt"
	"strconv"
	"strings"
	"testing"
)

// Q-021.AC-06 (Q-021 F-28): spaces, tabs, and line ends before a cut
// serialized value do not count, so the value is emptied whole when it
// stands alone, and alone when it is a string inside a serialized or JSON
// value. Both reports count it.
func TestAnonymizeEmptiesACutSerializedValueAfterSpacesAndLineEnds(t *testing.T) {
	cuts := []string{
		`a:2:{s:4:"name";s:11:"Scnry Ma`,
		`O:8:"stdClass":1:{s:4:"name";s:11:"Scnry Ma`,
		`C:8:"KcnryBox":16:{s:9:"Scnry`,
		`s:20:"Scnry Mario`,
	}
	inArray := func(s string) string {
		return phpArr([]phpElem{{"cut", phpStr(s)}, {"after", phpStr("Kcnry after")}})
	}
	inJSON := func(s string) string { return `{"cut":` + strconv.Quote(s) + `,"after":"Kcnry after"}` }
	var values, rows []string
	for _, lead := range []string{" ", "\n", "\r\n", "\t", " \r\n\t "} {
		for _, c := range cuts {
			v := lead + c
			values = append(values, v)
			rows = append(rows, fmt.Sprintf("(%d,%s)", len(values), strings.Join([]string{sqlStr(v), sqlStr(inArray(v)), sqlStr(inJSON(v))}, ",")))
		}
	}
	r, rep, _ := anonymizeDump(t, stopHeader+ddl("wp_acme_cache", []string{
		"`id` int NOT NULL", "`payload` text NOT NULL", "`data` text NOT NULL", "`doc` text NOT NULL",
	})+insert("wp_acme_cache", rows...))
	assertNoCanary(t, "stdout", r.stdout, sweptCanary)

	got := rowCells(t, r.stdout, "wp_acme_cache")
	if len(got) != len(values) {
		t.Fatalf("wp_acme_cache: %d rows, want %d", len(got), len(values))
	}
	for i, v := range values {
		for j, want := range []string{"", inArray(""), inJSON("")} {
			if g := got[i][1+j].val; g != want {
				t.Errorf("value %d of the row of %q = %q, want %q", j+2, v, g, want)
			}
		}
	}
	assertUnreadableReports(t, r, rep,
		jsonUnreadable{Table: "wp_acme_cache", Column: "payload", Values: len(values)},
		jsonUnreadable{Table: "wp_acme_cache", Column: "data", Values: len(values)},
		jsonUnreadable{Table: "wp_acme_cache", Column: "doc", Values: len(values)})
}
