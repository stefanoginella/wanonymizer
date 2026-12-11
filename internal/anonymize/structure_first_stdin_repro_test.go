package anonymize_test

import (
	"strings"
	"testing"
)

// F-10 (M-005 D-02, AC-07): a dump that writes every CREATE TABLE before
// any row, on stdin. The tables of the shop's rules are created before
// the address, but their rows come after it, so the address is drawn as
// if the shop had no rule, counted as replaced before the rules, and the
// report advises a FILE; from a FILE, the first pass read the rule that
// names its postcode, which stays.
func TestStructureFirstStdinCountsBeforeRules(t *testing.T) {
	dump := "CREATE TABLE wp_woocommerce_tax_rates (tax_rate_id bigint, tax_rate_country varchar(2), tax_rate_state varchar(200));\n" +
		"CREATE TABLE wp_woocommerce_tax_rate_locations (location_id bigint, location_code varchar(200), tax_rate_id bigint, location_type varchar(40));\n" +
		"CREATE TABLE wp_woocommerce_shipping_zone_locations (location_id bigint, zone_id bigint, location_code varchar(200), location_type varchar(40));\n" +
		"CREATE TABLE wp_usermeta (umeta_id bigint, user_id bigint, meta_key varchar(255), meta_value longtext);\n" +
		"INSERT INTO wp_usermeta VALUES (1,1,'billing_postcode','CB1 2AB'),(2,1,'billing_country','GB');\n" +
		"INSERT INTO wp_woocommerce_tax_rates VALUES (1,'GB','');\n" +
		"INSERT INTO wp_woocommerce_tax_rate_locations VALUES (1,'CB12AB',1,'postcode');\n" +
		"INSERT INTO wp_woocommerce_shipping_zone_locations VALUES (1,1,'GB','country');\n"
	fout, _, frep := shopRun(t, dump, true)
	if !strings.Contains(fout, "'CB1 2AB'") || frep["addresses_kept_by_rule"] != 1.0 {
		t.Errorf("FILE: the postcode that a rate names was not kept and counted (kept %v):\n%s", frep["addresses_kept_by_rule"], fout)
	}
	out, text, rep := shopRun(t, dump, false)
	if strings.Contains(out, "'CB1 2AB'") {
		t.Errorf("stdin: the postcode read before the rules' rows was kept:\n%s", out)
	}
	if rep["addresses_replaced_before_rules"] != 1.0 || !strings.Contains(text, "Give the dump as a FILE") {
		t.Errorf("stdin: addresses_replaced_before_rules %v, want 1 and the advice to give a FILE:\n%s",
			rep["addresses_replaced_before_rules"], text)
	}
}
