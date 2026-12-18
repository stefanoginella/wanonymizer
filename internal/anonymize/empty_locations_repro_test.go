package anonymize_test

import (
	"strings"
	"testing"
)

// F-40, M-011.AC-04: an empty tax rate locations table (no INSERT, as
// mysqldump writes for an empty table) before the address, from a FILE:
// the report counts no address replaced before the rules and gives no
// FILE advice (D-02, D-44).
// Uses twoSitesQ (two_sites_rules_repro_test.go) and the shop_rules_test.go helpers.
func TestEmptyLocationsTableNotBeforeRules(t *testing.T) {
	emptyRateLocations := "CREATE TABLE wp_woocommerce_tax_rate_locations (location_id bigint, location_code varchar(200), tax_rate_id bigint, location_type varchar(40));\n"
	rules := twoSitesQ(rateRows("wp_", "(1,#GB#,##)")) + emptyRateLocations + twoSitesQ(zoneLocationRows("wp_", "(1,1,#GB#,#country#)"))
	addr := twoSitesQ(usermetaRows("wp_", "(1,1,#billing_postcode#,#SW1A 1AA#),(2,1,#billing_country#,#GB#)"))
	_, text, rep := shopRun(t, rules+addr)
	if n, ok := rep["addresses_replaced_before_rules"]; ok || strings.Contains(text, "Give the dump as a FILE so that they keep") {
		t.Errorf("addresses_replaced_before_rules %v, want no such key and no FILE advice:\n%s", n, text)
	}
}
