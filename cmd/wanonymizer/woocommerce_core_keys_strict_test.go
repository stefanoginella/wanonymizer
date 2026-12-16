package main

import (
	"bytes"
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/testutil"
)

// M-005 D-38 (Scope: kept as they are, every key that R-008 classes as
// neither personal nor secret): with --strict, which removes the rows of
// keys without a rule, WooCommerce core's own settings options and its
// user meta of no person stay, as they are.
func TestStrictKeepsWooCommerceCoreSettingsAndUserMeta(t *testing.T) {
	in := readTestdata(t, wooFixture+".sql")
	for _, add := range [][2]string{
		{"(1,'siteurl',", "(990,'woocommerce_custom_orders_table_enabled','yes','yes')," +
			"(991,'woocommerce_prices_include_tax','no','yes'),(992,'woocommerce_tax_round_at_subtotal','no','yes')," +
			"(993,'woocommerce_feature_product_block_editor_enabled','no','yes'),(1,'siteurl',"},
		{"(3034,23,'shipping_first_name',", "(3990,23,'_woocommerce_tracks_anon_id','woo:Rnpq1jVGq9lPZnD6bP2k4wQa')," +
			"(3991,23,'wc_admin_core_profiler_skipped','yes'),(3992,23,'woocommerce_admin_homepage_layout','two_columns')," +
			"(3993,23,'dismissed_paypal_migration_completed_notice','1'),(3034,23,'shipping_first_name',"},
	} {
		if bytes.Count(in, []byte(add[0])) != 1 {
			t.Fatalf("the fixture has no single %s", add[0])
		}
		in = bytes.Replace(in, []byte(add[0]), []byte(add[1]), 1)
	}
	r, _ := wooRun(t, in, testutil.Realistic, testutil.FileInput, "core keys strict", "--strict")
	mustExit(t, r, 0)
	opts := wooOptions(t, r.stdout)
	for name, want := range map[string]string{
		"woocommerce_custom_orders_table_enabled":          "yes",
		"woocommerce_prices_include_tax":                   "no",
		"woocommerce_tax_round_at_subtotal":                "no",
		"woocommerce_feature_product_block_editor_enabled": "no",
	} {
		if got, ok := opts[name]; !ok || got != want {
			t.Errorf("option %s is %q (present %v), want %q kept", name, got, ok, want)
		}
	}
	meta := wooMeta(t, r.stdout, "wp_usermeta")["23"]
	for key, want := range map[string]string{
		"_woocommerce_tracks_anon_id":                 "woo:Rnpq1jVGq9lPZnD6bP2k4wQa",
		"wc_admin_core_profiler_skipped":              "yes",
		"woocommerce_admin_homepage_layout":           "two_columns",
		"dismissed_paypal_migration_completed_notice": "1",
	} {
		if got, ok := meta[key]; !ok || got != want {
			t.Errorf("user meta %s is %q (present %v), want %q kept", key, got, ok, want)
		}
	}
}
