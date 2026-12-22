package main

import (
	"bytes"
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/testutil"
)

// M-008 F-29: a Ninja Forms field setting (a placeholder) and a repeater
// fields setting that hold a real-domain email keep their bytes (AC-03),
// and the value and meta_value copies stay equal.
func TestF29NinjaFieldMetaKeepsBytes(t *testing.T) {
	in := readTestdata(t, formsFixture+".sql")
	old := insertOf(t, in, "wp_nf3_field_meta")
	repl := bytes.ReplaceAll(old, []byte("kcnry@example.test"), []byte("jane.roe@acme.io"))
	repl = bytes.ReplaceAll(repl, []byte(`s:5:\"label\";s:10:\"Child name\"`), []byte(`s:5:\"label\";s:12:\"jane@acme.io\"`))
	if bytes.Equal(old, repl) {
		t.Fatal("no change to the fixture")
	}
	in = bytes.Replace(in, old, repl, 1)
	r, _ := wooRun(t, in, testutil.Realistic, testutil.FileInput, "f29")
	mustExit(t, r, 0)
	rowsIn, rowsOut := wooRows(t, in, "wp_nf3_field_meta"), wooRows(t, r.stdout, "wp_nf3_field_meta")
	for i, row := range rowsOut {
		t.Logf("row %s key %s: value %q meta_value %q", row[0], row[2], row[3], row[5])
		if row[3] != rowsIn[i][3] || row[5] != rowsIn[i][5] {
			t.Errorf("row %s %s: value %q / meta_value %q became %q / %q, want every byte kept (AC-03)", row[0], row[2], rowsIn[i][3], rowsIn[i][5], row[3], row[5])
		}
		if row[3] != row[5] {
			t.Errorf("row %s %s: value %q and meta_value %q differ", row[0], row[2], row[3], row[5])
		}
	}
}
