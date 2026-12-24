package main

import "testing"

// assertRowsKept checks that each value of the tables is in out as it is
// in the input dump in.
func assertRowsKept(t *testing.T, in string, out []byte, tables ...string) {
	t.Helper()
	for _, table := range tables {
		want, got := rowCells(t, []byte(in), table), rowCells(t, out, table)
		if len(want) == 0 || len(got) != len(want) {
			t.Fatalf("%s: %d rows in the output, %d in the input", table, len(got), len(want))
		}
		for i, row := range want {
			if len(got[i]) != len(row) {
				t.Fatalf("%s row %d: %d values, want %d", table, i+1, len(got[i]), len(row))
			}
			for j, c := range row {
				if got[i][j].raw != c.raw {
					t.Errorf("%s row %d, value %d = %s, want it as it is: %s", table, i+1, j+1, got[i][j].raw, c.raw)
				}
			}
		}
	}
}

// assertNothingSwept checks that the report lists each of the tables and
// counts no changed value in any table, column, or key.
func assertNothingSwept(t *testing.T, rep jsonReport, tables ...string) {
	t.Helper()
	listed := map[string]bool{}
	check := func(table, what string, c jsonCounts) {
		listed[table] = true
		if c != (jsonCounts{}) {
			t.Errorf("the report counts %+v in %s%s, want nothing changed", c, table, what)
		}
	}
	for _, s := range rep.SweptTables {
		check(s.Name, "", s.ValuesChanged)
	}
	for _, s := range rep.SweptColumns {
		check(s.Table, "."+s.Column, s.ValuesChanged)
	}
	for _, k := range rep.KeyTables {
		check(k.Name, "", k.ValuesChanged)
	}
	for _, table := range tables {
		if !listed[table] {
			t.Errorf("the report does not list %s as swept", table)
		}
	}
}
