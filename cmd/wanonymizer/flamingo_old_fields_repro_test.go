package main

import (
	"fmt"
	"strings"
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/testutil"
)

// M-008 F-41 repro: a Flamingo message saved by an older Flamingo holds
// its posted values in _fields (R-011: an old dump may hold values, which
// Flamingo 2.7.0 reads as a fallback). The values must not survive.
func TestF41FlamingoOldFieldsValuesAreReplaced(t *testing.T) {
	in := string(readTestdata(t, formsFixture+".sql"))
	for _, c := range []struct{ what, name, msg string }{
		{"distinct values", "Zelda Quillfeather", "Please ring me at Elm Cottage, Thornbury"},
		{"the _field_ values", "Rcnry-Ada Rcnry-Lovelace", "Rcnry: my parcel went to the wrong door"},
	} {
		t.Run(c.what, func(t *testing.T) {
			ser := fmt.Sprintf("a:2:{s:9:\\\"your-name\\\";s:%d:\\\"%s\\\";s:12:\\\"your-message\\\";s:%d:\\\"%s\\\";}", len(c.name), c.name, len(c.msg), c.msg)
			head := ",310,'_fields','"
			start := strings.Index(in, head)
			if start < 0 {
				t.Fatal("no _fields row")
			}
			start += len(head)
			end := start + strings.Index(in[start:], "')")
			dump := in[:start] + ser + in[end:]
			r, _ := wooRun(t, []byte(dump), testutil.Realistic, testutil.FileInput, "f41")
			mustExit(t, r, 0)
			got := wooMeta(t, r.stdout, "wp_postmeta")["310"]["_fields"]
			t.Logf("_fields out: %s", got)
			for _, v := range []string{c.name, c.msg} {
				if strings.Contains(got, v) {
					t.Errorf("_fields still holds the original %q: %s", v, got)
				}
			}
		})
	}
}
