package main

import (
	"fmt"
	"testing"
	"unicode/utf8"
)

// Q-021.AC-01, AC-02 (Q-021 F-14 and F-56; M-004 D-29): in a UNIQUE column
// under a name hint, the new hints and the older ones, no two originals
// get one new name, also when there are more originals than first names,
// and when the column is short.
func TestAnonymizeKeepsTheNamesOfAUniqueColumnDistinct(t *testing.T) {
	const n = 3000
	for _, style := range []string{"realistic", "synthetic"} {
		for _, col := range []string{"author_name", "f_name", "l_name", "username", "full_name", "first_name", "last_name"} {
			for _, limit := range []int{200, 16} {
				t.Run(fmt.Sprintf("%s/%s/%d", style, col, limit), func(t *testing.T) {
					rows := make([]string, n)
					for i := range rows {
						rows[i] = fmt.Sprintf("(%d,%s)", i+1, sqlStr(fmt.Sprintf("Scnry%d Person", i)))
					}
					in := stopHeader + ddl("wp_acme_people", []string{"`id` int NOT NULL", fmt.Sprintf("`%s` varchar(%d) NOT NULL", col, limit)},
						"UNIQUE KEY `person` (`"+col+"`)") + insert("wp_acme_people", rows...)
					r, _, _ := anonymizeDump(t, in, "--style", style)
					assertNoCanary(t, "stdout", r.stdout, sweptCanary)
					out := rowCells(t, r.stdout, "wp_acme_people")
					if len(out) != n {
						t.Fatalf("%d rows, want %d", len(out), n)
					}
					seen, dup := map[string]bool{}, 0
					for _, c := range out {
						v := c[1].val
						if seen[v] {
							dup++
						}
						seen[v] = true
						if v == "" || utf8.RuneCountInString(v) > limit {
							t.Fatalf("a name became %q, want 1 to %d characters", v, limit)
						}
					}
					if dup > 0 {
						t.Errorf("%d of %d values of a UNIQUE column repeat an earlier one", dup, n)
					}
				})
			}
		}
	}
}
