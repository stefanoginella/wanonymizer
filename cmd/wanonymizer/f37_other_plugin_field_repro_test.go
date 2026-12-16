package main

import (
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/testutil"
)

// F-37: a _field_<letters> postmeta key of another plugin, in a dump with
// no Contact Form 7 _form, keeps its bytes and is not counted, as it is
// when the dump holds a _form whose tags do not name it.
func TestF37OtherPluginFieldKeyWithNoCF7Form(t *testing.T) {
	for _, c := range []struct {
		name string
		rows string
	}{
		{"with a cf7 _form", "(1,300,\x27_form\x27,\x27[text* your-name]\x27),(2,50,\x27_field_color\x27,\x27kcnry blue\x27)"},
		{"with no cf7 _form", "(2,50,\x27_field_color\x27,\x27kcnry blue\x27)"},
	} {
		dump := formsDumpOf(t, [][2]string{{"wp_postmeta", c.rows}})
		r, raw := wooRun(t, dump, testutil.Realistic, testutil.FileInput, "f37 "+c.name)
		mustExit(t, r, 0)
		if v := wooMeta(t, r.stdout, "wp_postmeta")["50"]["_field_color"]; v != "kcnry blue" {
			t.Errorf("%s: _field_color: %q, want kept \"kcnry blue\"", c.name, v)
		}
		rep := decodeReport(t, raw)
		if rep.FormValuesWithoutType != nil && *rep.FormValuesWithoutType != 0 {
			t.Errorf("%s: form_values_without_type %d, want 0", c.name, *rep.FormValuesWithoutType)
		}
	}
}
