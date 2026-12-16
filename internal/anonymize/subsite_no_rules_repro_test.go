package anonymize_test

import (
	"strings"
	"testing"
)

// F-39: a subsite (wp_2_) with no location rows of its own must not match the
// main site's (wp_) rules (report D-27: two sites never mix rules).
// Uses rateRows, rateLocationRows, zoneLocationRows, usermetaRows, shopRun
// of internal/anonymize/shop_rules_test.go.
func TestSubsiteWithoutRulesDoesNotTakeMainSiteRules(t *testing.T) {
	q := func(s string) string { return strings.ReplaceAll(s, "#", string(rune(39))) }
	main := q(rateRows("wp_", "(1,#GB#,##)") + rateLocationRows("wp_", "(1,#SW1A1AA#,1,#postcode#)") +
		zoneLocationRows("wp_", "(1,1,#GB#,#country#)"))
	sub := q(usermetaRows("wp_2_", "(1,1,#billing_postcode#,#SW1A 1AA#),(2,1,#billing_country#,#GB#)"))
	orig := q("(1,1,#billing_postcode#,#SW1A 1AA#)")
	for _, file := range []bool{true, false} {
		out, _, rep := shopRun(t, main+sub, file)
		if strings.Contains(out, orig) {
			t.Errorf("file=%v: the wp_2_ postcode was kept by the wp_ rate rule", file)
		}
		if rep["addresses_kept_by_rule"] == 1.0 {
			t.Errorf("file=%v: addresses_kept_by_rule 1, want 0: counted as kept by another site's rule", file)
		}
	}
}
