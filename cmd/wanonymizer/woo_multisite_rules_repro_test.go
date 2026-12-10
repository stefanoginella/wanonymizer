package main

import (
	"bytes"
	"strings"
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/testutil"
)

// F-08 repro: a multisite dump on stdin in mysqldump order, where site 2
// (wp_2_) runs WooCommerce with its own rules, written before the main
// site's tables. The main site's 34 addresses are read before the main
// site's rule tables, so they are drawn before their own rules: the
// report must count them as replaced before the rules and advise a FILE.
func TestReproF08MultisiteRulesBeforeMainSite(t *testing.T) {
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

	r, raw := wooRun(t, dump, testutil.Realistic, testutil.StdinInput, "f08")
	mustExit(t, r, 0)
	rep := decodeReport(t, raw)
	got := derefInt(rep.AddressesReplacedBeforeRules)
	t.Logf("addresses_replaced_before_rules = %d", got)
	if got != 34 {
		t.Errorf("addresses_replaced_before_rules = %d, want 34: the main site's addresses come before its own rules", got)
	}
	if lines := reportLines(r.stderr, "addresses replaced before the tax and shipping rules were read: 34;",
		"Give the dump as a FILE so that they keep the tax rates and shipping zones that they match."); len(lines) != 1 {
		t.Errorf("no line of the text report counts the 34 addresses before the rules and advises a FILE:\n%s", r.stderr)
	}
}
