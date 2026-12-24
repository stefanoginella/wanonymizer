package main

import (
	"fmt"
	"io"
	"strings"
	"testing"
)

// Q-016 F-07: the columns of a table that a later DROP TABLE or USE takes
// out of the run's reach do not stay in memory to the end of the run,
// also when the table has a key: a dump that makes one table of 4,096
// columns 100 times stays in bounded memory.
func TestColumnsOfTablesOutOfReachStayInBoundedMemory(t *testing.T) {
	if testing.Short() {
		t.Skip("a memory test: runs without -short")
	}
	const tables, columns, limit = 100, 4096, 64 << 20
	var cols strings.Builder
	for i := range columns {
		fmt.Fprintf(&cols, "c%d int,", i)
	}
	create := "CREATE TABLE t (" + cols.String() + "PRIMARY KEY (c0));\n"
	for _, c := range []struct {
		name   string
		before func(i int) string
	}{
		{"dropped", func(int) string { return "DROP TABLE IF EXISTS t;\n" }},
		{"in another database", func(i int) string { return fmt.Sprintf("USE d%d;\n", i) }},
	} {
		t.Run(c.name, func(t *testing.T) {
			var parts []io.Reader
			for i := range tables {
				parts = append(parts, strings.NewReader(c.before(i)), strings.NewReader(create))
			}
			r, peak := peakHeapRun(t, readerFile(t, io.MultiReader(parts...)))
			if r.code != 0 {
				t.Fatalf("exit code %d; stderr:\n%s", r.code, r.stderr)
			}
			if peak > limit {
				t.Errorf("peak heap %d MB, want at most %d MB", peak>>20, limit>>20)
			}
		})
	}
}
