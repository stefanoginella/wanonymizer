package main

import (
	"fmt"
	"strconv"
	"strings"
	"testing"
)

// Q-021.AC-06 (Q-021 F-59, D-10, D-17; M-004 D-29): two serialized or JSON
// values in a UNIQUE column that differ only in a cut serialized string
// inside them stay distinct, so that the output imports. This is so in a
// field that a rule keeps too, and in a column with no room for a whole
// filler, where the value is swept twice. Each cut string is gone and
// counts once. With no UNIQUE key, it is empty.
func TestAnonymizeKeepsValuesWithACutStringDistinctInAUniqueColumn(t *testing.T) {
	cfg := writeFile(t, t.TempDir(), "wanonymizer.yaml", []byte(`format: 1
tables:
  - suffix: acme_u
    match: [kept_log]
    columns:
      kept_log:
        serialized:
          x: keep
`))
	serialized := func(cut string) string { return phpArr([]phpElem{{"x", phpStr(cut)}}) }
	for name, wrap := range map[string]func(string) string{
		"JSON":       func(cut string) string { return `{"x":` + strconv.Quote(cut) + `}` },
		"serialized": serialized,
		"kept_log":   serialized,
	} {
		for form, cuts := range map[string][2]string{
			"cut in a string": {"a:2:{i:0;s:4:\"Cnr", "a:3:{i:0;s:4:\"Cnr"},
			"cut after ;":     {"a:2:{i:0;", "a:3:{i:0;"},
		} {
			for _, unique := range []bool{true, false} {
				t.Run(fmt.Sprintf("%s, %s, unique %v", name, form, unique), func(t *testing.T) {
					col, a, b := "k", wrap(cuts[0]), wrap(cuts[1])
					var args, keys []string
					if name == "kept_log" {
						col, args = name, []string{"--config", cfg}
					}
					if unique {
						keys = []string{"UNIQUE KEY `k` (`" + col + "`)"}
					}
					in := stopHeader + ddl("wp_acme_u", []string{"`id` int NOT NULL", fmt.Sprintf("`%s` varchar(%d) NOT NULL", col, len(a))}, keys...) +
						insert("wp_acme_u", "(1,"+sqlStr(a)+")", "(2,"+sqlStr(b)+")")
					r, rep, _ := anonymizeDump(t, in, args...)
					assertUnreadableReports(t, r, rep, jsonUnreadable{Table: "wp_acme_u", Column: col, Values: 2})
					rows := rowCells(t, r.stdout, "wp_acme_u")
					x, y := rows[0][1].val, rows[1][1].val
					if !unique {
						if x != wrap("") || y != wrap("") {
							t.Errorf("the rows hold %q and %q, want %q", x, y, wrap(""))
						}
						return
					}
					if x == y || x == wrap("") || y == wrap("") {
						t.Errorf("the rows of the UNIQUE column hold %q and %q, want two distinct fillers", x, y)
					}
					for _, v := range []string{x, y} {
						if strings.Contains(v, "i:0;") || strings.Contains(v, "Cnr") || len(v) > len(a) {
							t.Errorf("%q holds text of the cut string, or is longer than %d characters", v, len(a))
						}
					}
				})
			}
		}
	}
}
