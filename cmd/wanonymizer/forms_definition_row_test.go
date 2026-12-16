package main

import (
	"strings"
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/testutil"
)

// M-008 F-29 (AC-03): the row of a definitions key is kept byte for
// byte in every column: a Ninja Forms repeater's fields setting, whose
// row holds the value twice (value and meta_value), keeps both copies
// equal to the input, a real-domain address in a child's label too.
func TestADefinitionRowKeepsEveryColumn(t *testing.T) {
	const ser = `a:1:{s:4:\"15.1\";a:3:{s:2:\"id\";s:4:\"15.1\";s:4:\"type\";s:7:\"textbox\";s:5:\"label\";s:16:\"jane.roe@acme.io\";}}`
	dump := formsDumpOf(t, [][2]string{{"wp_nf3_field_meta", "(1,15,'fields','" + ser + "','fields','" + ser + "')"}})
	r, _ := wooRun(t, dump, testutil.Realistic, testutil.FileInput, "forms definition row")
	mustExit(t, r, 0)
	in, out := wooRows(t, dump, "wp_nf3_field_meta")[0], wooRows(t, r.stdout, "wp_nf3_field_meta")[0]
	if strings.Join(in, "\x00") != strings.Join(out, "\x00") {
		t.Errorf("nf3_field_meta fields row: %q became %q, want every column kept", in, out)
	}
}
