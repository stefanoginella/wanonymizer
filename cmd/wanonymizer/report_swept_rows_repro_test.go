package main

import (
	"bytes"
	"fmt"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/testutil"
)

// M-004 F-04 repro: a kept column of a ruled table (post_content,
// post_title, post_excerpt) is swept in every row (D-01), so
// swept_columns lists it with the rows swept (AC-07), the same whether
// the rows come in one INSERT or in two.
func TestReportCountsSweptKeptColumnRowsAcrossInserts(t *testing.T) {
	bq := string(rune(96))
	fx := readTestdata(t, "wp-single-7.1.sql")
	start := bytes.Index(fx, []byte("CREATE TABLE "+bq+"wp_posts"+bq))
	if start < 0 {
		t.Fatal("no CREATE TABLE wp_posts in the fixture")
	}
	end := bytes.Index(fx[start:], []byte(";\n"))
	create := string(fx[start : start+end+2])
	row := func(id int, content string) string {
		return strings.ReplaceAll(fmt.Sprintf("(%d,1,~2026-11-01 09:00:00~,~2026-11-01 09:00:00~,~%s~,~Title %d~,~Excerpt %d~,~publish~,~open~,~open~,~~,~post-%d~,~~,~~,~2026-11-01 09:00:00~,~2026-11-01 09:00:00~,~~,0,~https://site.example/?p=%d~,0,~post~,~~,0)", id, content, id, id, id, id), "~", string(rune(39)))
	}
	ins := "INSERT INTO " + bq + "wp_posts" + bq + " VALUES "
	r1, r2, r3 := row(1, "Plain content one"), row(2, "Plain content two"), row(3, "Write to jane.doe@acme-mail.it today")
	for _, c := range []struct{ name, dump string }{
		{"one INSERT", create + ins + r1 + "," + r2 + "," + r3 + ";\n"},
		{"two INSERTs", create + ins + r1 + "," + r2 + ";\n" + ins + r3 + ";\n"},
	} {
		t.Run(c.name, func(t *testing.T) {
			dir := t.TempDir()
			rf := filepath.Join(dir, "r.json")
			r := runCLI(t, []string{"anonymize", "--report", rf, writeFile(t, dir, "in.sql", []byte(c.dump))}, nil, testutil.SeededReader("f04"))
			mustExit(t, r, 0)
			rep := decodeReport(t, readFile(t, rf))
			i := slices.IndexFunc(rep.RuledTables, func(u jsonUsersTable) bool { return u.Name == "wp_posts" })
			if i < 0 {
				t.Fatalf("ruled_tables does not list wp_posts")
			}
			t.Logf("ruled table wp_posts: rows %d, kept %q", rep.RuledTables[i].Rows, rep.RuledTables[i].Kept)
			for _, l := range strings.Split(string(r.stderr), "\n") {
				if strings.Contains(l, "wp_posts") || strings.Contains(l, "swept column") {
					t.Logf("text: %s", l)
				}
			}
			for _, col := range []string{"post_content", "post_title", "post_excerpt"} {
				j := slices.IndexFunc(rep.SweptColumns, func(s jsonSweptColumn) bool { return s.Table == "wp_posts" && s.Column == col })
				if j < 0 {
					t.Errorf("swept_columns does not list wp_posts.%s (swept in all 3 rows)", col)
					continue
				}
				if got := rep.SweptColumns[j].Rows; got != 3 {
					t.Errorf("swept_columns wp_posts.%s: rows = %d, want 3 (values_changed %+v)", col, got, rep.SweptColumns[j].ValuesChanged)
				}
			}
		})
	}
}
