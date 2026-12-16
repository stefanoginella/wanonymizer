package anonymize_test

import (
	"strconv"
	"strings"
	"testing"
)

// elementsPack rules a serialized list of addresses, one per element
// under *, and the shop's tax rates (M-005 D-22, D-25).
const elementsPack = `format: 1
tables:
  - suffix: stores
    match: [id, places]
    columns:
      id: keep
      places:
        serialized:
          '*.country': keep
          '*.postcode': postcode
        address:
          - country: '*.country'
            postcode: '*.postcode'
  - suffix: woocommerce_tax_rates
    match: [tax_rate_id, tax_rate_country, tax_rate_state]
    locations: {role: tax-rate, id: tax_rate_id, country: tax_rate_country, state: tax_rate_state}
  - suffix: woocommerce_tax_rate_locations
    match: [tax_rate_id, location_code, location_type]
    locations: {role: tax-rate-location, id: tax_rate_id, code: location_code, type: location_type}
  - suffix: woocommerce_shipping_zone_locations
    match: [zone_id, location_code, location_type]
    locations: {role: zone-location, id: zone_id, code: location_code, type: location_type}
`

// F-26 (M-005 D-22): the fields of an address under * are those of one
// list element, never of the next one. The first element holds a GB
// postcode that a GB rate names exactly and no country; the second a
// country, GB, and a postcode. The first element's address has no
// country, so the GB rate does not fit it, and its postcode is drawn
// again rather than kept with the second element's country.
func TestAnAddressUnderAStarIsOneElementsFields(t *testing.T) {
	s := func(v string) string { return `s:` + strconv.Itoa(len(v)) + `:\"` + v + `\";` }
	places := `a:2:{i:0;a:1:{` + s("postcode") + s("SW1A 1AA") + `}i:1;a:2:{` + s("country") + s("GB") +
		s("postcode") + s("EC1A 1BB") + `}}`
	dump := "CREATE TABLE `wp_stores` (`id` bigint, `places` longtext);\n" +
		"INSERT INTO `wp_stores` VALUES (1,'" + places + "');\n" +
		rateRows("wp_", "(1,'GB','')") + rateLocationRows("wp_", "(1,'SW1A1AA',1,'postcode')") +
		zoneLocationRows("wp_", "(1,1,'GB','country')")
	out, _, rep := packRun(t, elementsPack, dump, true)
	if strings.Contains(out, "SW1A 1AA") {
		t.Errorf("the first element's postcode was kept by the GB rate, with the second element's country:\n%s", out)
	}
	if rep["addresses_kept_by_rule"] != 0.0 {
		t.Errorf("addresses_kept_by_rule %v, want 0", rep["addresses_kept_by_rule"])
	}
}
