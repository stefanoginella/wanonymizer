package main

import (
	"strings"
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/testutil"
)

// M-007.AC-01 (F-48; risk: an original in a report, P×I 6): the text
// and JSON reports of the extensions fixture, in each style, hold no
// kept canary either: a value that a rule keeps, such as an intent ID
// inside a key name (_stripe_unexpected_charge_flagged_pi_…), stays in
// the output but never reaches a report.
func TestExtensionsReportsHoldNoKeptCanary(t *testing.T) {
	in := readTestdata(t, extFixture+".sql")
	for _, style := range wooStyles {
		t.Run(style, func(t *testing.T) {
			r, rep := wooRun(t, in, style, testutil.FileInput, "ext kept canary "+style)
			mustExit(t, r, 0)
			if !strings.Contains(strings.ToLower(string(r.stdout)), keptCanary) {
				t.Fatal("the output holds no kept canary: the fixture has none to look for")
			}
			assertNoCanary(t, "stderr", r.stderr, keptCanary)
			assertNoCanary(t, "the --report JSON", rep, keptCanary)
		})
	}
}

// M-007.AC-06 edges (F-14): the line on kept gateway IDs and dates comes
// after any row that an extension pack rules, not only after a table of
// its own: an option of a table that core declares and an extension
// pack names (the Stripe settings), a row that such a pack removes (a
// Stripe cache), and a post that meets a when block that it writes (a
// subscription). A WooCommerce order post alone does not print it.
func TestTheKeptIDsLineFollowsAnExtensionKeyOrWhenRowAlone(t *testing.T) {
	woo := readTestdata(t, wooFixture+".sql")
	options := func(rows string) []byte {
		return []byte("SET NAMES utf8mb4;\n" + createTableOf(t, woo, "wp_options") +
			"INSERT INTO `wp_options` VALUES " + rows + ";\n")
	}
	post := func(postType string) []byte {
		return []byte("SET NAMES utf8mb4;\n" + createTableOf(t, woo, "wp_posts") +
			"INSERT INTO `wp_posts` VALUES (110,1,'2026-11-01 09:00:00','2026-11-01 09:00:00','','Order','note'," +
			"'wc-active','closed','closed','wc_order_key110','order-110','','','2026-11-01 09:00:00'," +
			"'2026-11-01 09:00:00','',101,'https://shop.test/?p=110',0,'" + postType + "','',0);\n")
	}
	for _, c := range []struct {
		name string
		dump []byte
		want int
	}{
		{"the Stripe settings option", options(`(1,'woocommerce_stripe_settings','a:1:{s:7:\"enabled\";s:3:\"yes\";}','yes')`), 1},
		{"a removed Stripe cache option", options(`(1,'wcstripe_cache_live_account_data','a:1:{s:3:\"ttl\";i:3600;}','off')`), 1},
		{"a subscription post", post("shop_subscription"), 1},
		{"a WooCommerce order post", post("shop_order"), 0},
	} {
		t.Run(c.name, func(t *testing.T) {
			r, raw := wooRun(t, c.dump, testutil.Realistic, testutil.FileInput, "kept ids "+c.name)
			mustExit(t, r, 0)
			n := 0
			for _, l := range decodeReport(t, raw).NotChecked {
				if isKeptIDsLine(l) {
					n++
				}
			}
			text := 0
			for _, l := range strings.Split(string(r.stderr), "\n") {
				if s, ok := strings.CutPrefix(l, "  - "); ok && isKeptIDsLine(s) {
					text++
				}
			}
			if n != c.want || text != c.want {
				t.Errorf("the JSON report holds %d lines on kept gateway IDs and dates and the text report %d, want %d",
					n, text, c.want)
			}
		})
	}
}
