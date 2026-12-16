package main

import (
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/testutil"
)

// fulfillmentTables are WooCommerce 11.3.1's fulfillment tables
// (FulfillmentsController.php), with one fulfillment of order 101.
const fulfillmentTables = "CREATE TABLE `wp_wc_order_fulfillments` (\n" +
	"  `fulfillment_id` bigint unsigned NOT NULL AUTO_INCREMENT,\n" +
	"  `entity_type` varchar(255) NOT NULL,\n" +
	"  `entity_id` bigint unsigned NOT NULL,\n" +
	"  `status` varchar(255) NOT NULL,\n" +
	"  `is_fulfilled` tinyint(1) NOT NULL DEFAULT '0',\n" +
	"  `date_updated` datetime NOT NULL,\n" +
	"  `date_deleted` datetime DEFAULT NULL,\n" +
	"  PRIMARY KEY (`fulfillment_id`)\n" +
	") ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;\n" +
	"INSERT INTO `wp_wc_order_fulfillments` VALUES (1,'WC_Order',101,'fulfilled',1,'2026-11-03 10:00:00',NULL);\n" +
	"CREATE TABLE `wp_wc_order_fulfillment_meta` (\n" +
	"  `meta_id` bigint unsigned NOT NULL AUTO_INCREMENT,\n" +
	"  `fulfillment_id` bigint unsigned NOT NULL,\n" +
	"  `meta_key` varchar(255) DEFAULT NULL,\n" +
	"  `meta_value` longtext,\n" +
	"  `date_updated` datetime NOT NULL,\n" +
	"  `date_deleted` datetime DEFAULT NULL,\n" +
	"  PRIMARY KEY (`meta_id`)\n" +
	") ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;\n" +
	"INSERT INTO `wp_wc_order_fulfillment_meta` VALUES " +
	"(1,1,'_tracking_number','1Z999AA1rcnry0001','2026-11-03 10:00:00',NULL)," +
	"(2,1,'_tracking_url','https://track.example.test/?n=1Z999AA1rcnry0001','2026-11-03 10:00:00',NULL)," +
	"(3,1,'_fulfillment_status','fulfilled','2026-11-03 10:00:00',NULL);\n"

// M-005 D-39 (Scope: tracking numbers lead to a delivery address): a
// fulfillment's tracking number and tracking URL are emptied, its status
// and the fulfillment row stay, also with --strict, which keeps what the
// pack rules.
func TestFulfillmentTrackingIsEmptiedAndTheRestStays(t *testing.T) {
	in := append(readTestdata(t, wooFixture+".sql"), fulfillmentTables...)
	for _, extra := range [][]string{nil, {"--strict"}} {
		r, _ := wooRun(t, in, testutil.Realistic, testutil.FileInput, "fulfillments", extra...)
		mustExit(t, r, 0)
		meta := wooMeta(t, r.stdout, "wp_wc_order_fulfillment_meta")["1"]
		want := map[string]string{"_tracking_number": "", "_tracking_url": "", "_fulfillment_status": "fulfilled"}
		for _, k := range sortedKeys(want) {
			if v, ok := meta[k]; !ok || v != want[k] {
				t.Errorf("%v: fulfillment meta %s is %q (present %v), want %q", extra, k, v, ok, want[k])
			}
		}
		if row := wooRowByID(t, r.stdout, "wp_wc_order_fulfillments", "1"); row[2] != "101" || row[3] != "fulfilled" {
			t.Errorf("%v: fulfillment row %q, want it kept", extra, row)
		}
	}
}
