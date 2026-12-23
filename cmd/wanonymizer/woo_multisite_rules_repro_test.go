package main

import (
	"bytes"
	"strings"
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/testutil"
)

// M-005 F-08 repro, M-011.AC-04: a multisite dump in mysqldump order, where
// site 2 (wp_2_) runs WooCommerce with its own rules, written before the
// main site's tables. From a FILE, the first pass reads the main site's
// rule tables before its 34 addresses: they keep the postcodes and
// cities that its rules name, as in the fixture alone, and the report
// counts no address replaced before the rules.
func TestMainSiteAddressesFollowTheirRulesAfterAnotherSitesTables(t *testing.T) {
	in := readTestdata(t, wooFixture+".sql")
	site2 := strings.Join([]string{
		"CREATE TABLE `wp_2_woocommerce_shipping_zone_locations` (",
		"  `location_id` bigint unsigned NOT NULL AUTO_INCREMENT,",
		"  `zone_id` bigint unsigned NOT NULL,",
		"  `location_code` varchar(200) NOT NULL,",
		"  `location_type` varchar(40) NOT NULL,",
		"  PRIMARY KEY (`location_id`)",
		") ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;",
		"INSERT INTO `wp_2_woocommerce_shipping_zone_locations` VALUES (1,1,'FR','country');",
		"CREATE TABLE `wp_2_woocommerce_tax_rate_locations` (",
		"  `location_id` bigint unsigned NOT NULL AUTO_INCREMENT,",
		"  `location_code` varchar(200) NOT NULL,",
		"  `tax_rate_id` bigint unsigned NOT NULL,",
		"  `location_type` varchar(40) NOT NULL,",
		"  PRIMARY KEY (`location_id`)",
		") ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;",
		"INSERT INTO `wp_2_woocommerce_tax_rate_locations` VALUES (1,'75001',1,'postcode');",
		"CREATE TABLE `wp_2_woocommerce_tax_rates` (",
		"  `tax_rate_id` bigint unsigned NOT NULL AUTO_INCREMENT,",
		"  `tax_rate_country` varchar(2) NOT NULL DEFAULT '',",
		"  `tax_rate_state` varchar(200) NOT NULL DEFAULT '',",
		"  `tax_rate` varchar(8) NOT NULL DEFAULT '',",
		"  `tax_rate_name` varchar(200) NOT NULL DEFAULT '',",
		"  `tax_rate_priority` bigint unsigned NOT NULL,",
		"  `tax_rate_compound` int NOT NULL DEFAULT '0',",
		"  `tax_rate_shipping` int NOT NULL DEFAULT '1',",
		"  `tax_rate_order` bigint unsigned NOT NULL,",
		"  `tax_rate_class` varchar(200) NOT NULL DEFAULT '',",
		"  PRIMARY KEY (`tax_rate_id`)",
		") ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;",
		"INSERT INTO `wp_2_woocommerce_tax_rates` VALUES (1,'FR','','20.0000','TVA',1,0,1,0,'');",
		"",
	}, "\n")
	first := bytes.Index(in, []byte("--\n-- Table structure for table"))
	if first < 0 {
		t.Fatal("no table in the fixture")
	}
	dump := append(append(append([]byte{}, in[:first]...), site2...), in[first:]...)

	r, raw := wooRun(t, dump, testutil.Realistic, testutil.FileInput, "f08")
	mustExit(t, r, 0)
	rep := decodeReport(t, raw)
	if got := derefInt(rep.AddressesKeptByRule); got != len(wooKeptAddresses) {
		t.Errorf("addresses_kept_by_rule = %d, want the main site's %d", got, len(wooKeptAddresses))
	}
	if rep.AddressesReplacedBeforeRules != nil {
		t.Errorf("addresses_replaced_before_rules = %d, want no such key", *rep.AddressesReplacedBeforeRules)
	}
	if lines := reportLines(r.stderr, "addresses replaced before"); len(lines) > 0 {
		t.Errorf("the text report counts addresses replaced before the rules: %q", lines)
	}
}
