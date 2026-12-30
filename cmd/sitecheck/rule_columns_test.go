package main

import (
	"maps"
	"slices"
	"testing"
)

// A value that also stands in a table of a later milestone keeps its open
// mark until then. So a rule that misses a column gives a red run only when
// the column holds a value that stands in no other table.
//
// M-002.AC-03, F-57
func TestEachColumnOfARuleHasAValueThatStandsInNoOtherTable(t *testing.T) {
	for _, table := range []string{"users", "links"} {
		t.Run(table, func(t *testing.T) {
			own := map[string]bool{} // by column
			for _, v := range readPlanted(t, coreSite, "mysql") {
				elsewhere := slices.ContainsFunc(v.Places, func(p place) bool { return p.Table != table })
				for _, p := range v.Places {
					if p.Table == table {
						own[p.Column] = own[p.Column] || !elsewhere
					}
				}
			}
			if len(own) == 0 {
				t.Fatalf("no planted value is in the table %s", table)
			}
			for _, column := range slices.Sorted(maps.Keys(own)) {
				if !own[column] {
					t.Errorf("each planted value of %s.%s is also in another table", table, column)
				}
			}
		})
	}
}
