package anonymize_test

import (
	"strings"
	"testing"
)

func twoSitesQ(s string) string { return strings.ReplaceAll(s, "#", string(rune(39))) }

// F-19: a postcode of site wp_ that only site wp_2_ names exactly
// must not be kept by the rule of wp_2_ (D-27: two sites never mix rules).
// Uses shopRun, usermetaRows, rateRows, rateLocationRows, zoneLocationRows
// of internal/anonymize/shop_rules_test.go.
func TestTwoSitesDoNotMixPostcodeRules(t *testing.T) {
	own := twoSitesQ(usermetaRows("wp_", "(1,1,#billing_postcode#,#SW1A 1AA#),(2,1,#billing_country#,#GB#)") +
		rateRows("wp_", "(1,#GB#,##)") + rateLocationRows("wp_", "(1,#EC1A1BB#,1,#postcode#)") +
		zoneLocationRows("wp_", "(1,1,#GB#,#country#)"))
	other := twoSitesQ(rateRows("wp_2_", "(1,#GB#,##)") + rateLocationRows("wp_2_", "(1,#SW1A1AA#,1,#postcode#)"))
	orig := twoSitesQ("(1,1,#billing_postcode#,#SW1A 1AA#)")
	outOwn, _, repOwn := shopRun(t, own, true)
	t.Logf("control, one site: kept=%v, original stays=%v", repOwn["addresses_kept_by_rule"], strings.Contains(outOwn, orig))
	out, _, rep := shopRun(t, own+other, true)
	if strings.Contains(out, orig) {
		t.Errorf("the wp_ postcode was kept by the wp_2_ rate rule:\n%s", out)
	}
	if rep["addresses_kept_by_rule"] == 1.0 {
		t.Errorf("addresses_kept_by_rule 1, want 0: counted as kept by another site rule")
	}
}
