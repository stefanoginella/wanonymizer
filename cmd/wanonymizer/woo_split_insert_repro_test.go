package main

import (
	"bytes"
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/testutil"
)

// F-20: an order's _billing_postcode in one INSERT of wp_postmeta and its
// _billing_country in the next (mysqldump splits extended INSERTs at
// net_buffer_length): the postcode D02 X285 that a rule names must stay,
// as it does when both keys are in one INSERT, and both copies of the
// order must agree (AC-04, AC-02).
func TestWooCommerceSplitInsertKeepsRuledPostcode(t *testing.T) {
	in := readTestdata(t, wooFixture+".sql")
	from := []byte("),(1133,104,'_billing_country','IE')")
	to := []byte(");\nINSERT INTO `wp_postmeta` VALUES (1133,104,'_billing_country','IE')")
	if bytes.Count(in, from) != 1 {
		t.Fatalf("fixture split point not found once")
	}
	split := bytes.Replace(in, from, to, 1)
	for name, dump := range map[string][]byte{"whole": in, "split": split} {
		r, _ := wooRun(t, dump, testutil.Realistic, testutil.FileInput, "woo split")
		mustExit(t, r, 0)
		out := wooAddresses(t, r.stdout)
		legacy, hpos := out["legacy 104 billing"], out["hpos 104 billing"]
		t.Logf("%s: legacy %+v hpos %+v", name, legacy, hpos)
		if legacy.Postcode != "D02 X285" {
			t.Errorf("%s: legacy 104 billing postcode %q, want %q kept by its rule", name, legacy.Postcode, "D02 X285")
		}
		if legacy.Postcode != hpos.Postcode {
			t.Errorf("%s: legacy postcode %q differs from HPOS %q", name, legacy.Postcode, hpos.Postcode)
		}
	}
}
