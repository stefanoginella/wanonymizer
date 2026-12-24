package main

import (
	"fmt"
	"io"
	"strings"
	"testing"
)

// Q-016 F-21: the key columns that the ALTER TABLE statements of a dump name
// do not fill the memory: one statement names at most 4,096, and a dump that
// repeats such a statement 150 times stays in bounded memory, also when each
// table has a row, whose values need the key.
func TestKeyColumnsOfManyAlterTablesStayInBoundedMemory(t *testing.T) {
	if testing.Short() {
		t.Skip("a memory test: runs without -short")
	}
	const statements, columns, limit = 150, 4096, 64 << 20
	list := func(format string) string {
		names := make([]string, columns)
		for i := range names {
			names[i] = fmt.Sprintf(format, i)
		}
		return strings.Join(names, ",")
	}
	const drop = "DROP TABLE IF EXISTS t;\n"
	unique := "ALTER TABLE t ADD UNIQUE (" + list("c%d") + ");\n"
	wide := drop + "CREATE TABLE t (" + list("c%d int") + ");\n" + unique
	narrow := drop + "CREATE TABLE t (a int);\n" + unique
	for _, c := range []struct {
		name, first string
		part        func(i int) string
	}{
		{"names that dropped tables do not have", "", func(int) string { return narrow }},
		{"new names on one table", "CREATE TABLE t (a int);\n", func(i int) string {
			return "ALTER TABLE t ADD UNIQUE (" + list(fmt.Sprintf("c%d_%%d", i)) + ");\n"
		}},
		{"real columns of dropped tables", "", func(int) string { return wide }},
		{"real columns of dropped tables with a row", "", func(int) string { return wide + "INSERT INTO t (c0) VALUES (1);\n" }},
	} {
		t.Run(c.name, func(t *testing.T) {
			parts := []io.Reader{strings.NewReader(c.first)}
			for i := range statements {
				parts = append(parts, strings.NewReader(c.part(i)))
			}
			r, peak := peakHeapRun(t, readerFile(t, io.MultiReader(parts...)))
			if r.code != 0 {
				t.Fatalf("exit code %d; stderr:\n%s", r.code, r.stderr)
			}
			t.Logf("peak heap %d MB", peak>>20)
			if peak > limit {
				t.Errorf("peak heap %d MB, want at most %d MB", peak>>20, limit>>20)
			}
		})
	}
}
