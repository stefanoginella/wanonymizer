package main

import (
	"bufio"
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/anonymize"
	"github.com/stefanoginella/wanonymizer/internal/packs"
	"github.com/stefanoginella/wanonymizer/internal/testutil"
)

const (
	shopOrders    = 1000000 // the orders of wc_orders, each linked to its customer
	shopUsers     = 10000   // their customers
	shopAddresses = 1000    // the address rows, of the last orders
	shopRateRows  = 20000   // the postcode rows of the tax rates
	shopZoneRows  = 5000    // the postcode rows of the shipping zones
	// shopNote is the bytes of each order's customer note, so that the
	// orders hold about 335 MB: over the heap limit, so a run that held
	// them, or the whole file, could not stay under it.
	shopNote = 320
)

// shopMemoryPack adds to the core pack the tables of the memory test:
// order addresses whose names follow the order's customer (M-005 D-05)
// and whose postcodes keep the shop's rules, the orders with their
// customers (D-20), and the three tables of location rules (D-26).
const shopMemoryPack = `format: 1
tables:
  - suffix: wc_order_addresses
    match: [id, order_id, country]
    order: order_id
    address: [{country: country, postcode: postcode}]
    columns: {id: keep, order_id: keep, first_name: first-name, postcode: postcode, country: keep}
  - suffix: wc_orders
    match: [id, customer_id, customer_note]
    order: id
    customer: customer_id
    columns: {id: keep, customer_id: keep, customer_note: empty}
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

// writeShopDump writes a shop's dump in mysqldump order to path: the
// order addresses come before the orders that link them to their
// customers, before the location rules, and before the users and their
// account names, so the run needs its first pass over the FILE to read
// all of them (M-005 D-02, D-05).
func writeShopDump(t *testing.T, path string) {
	t.Helper()
	f, err := os.Create(path) //nolint:gosec // G304: a file in the test's own temporary folder
	if err != nil {
		t.Fatal(err)
	}
	w := bufio.NewWriter(f)
	p := func(format string, args ...any) {
		if _, err := fmt.Fprintf(w, format, args...); err != nil {
			t.Fatal(err)
		}
	}
	rows := func(table string, n int, row func(i int)) {
		p("INSERT INTO `%s` VALUES ", table)
		for i := 1; i <= n; i++ {
			if i > 1 {
				p(",")
			}
			row(i)
		}
		p(";\n")
	}
	p("%s", stopHeader)
	p("CREATE TABLE `wp_wc_order_addresses` (`id` bigint, `order_id` bigint, `first_name` text, `postcode` text, `country` text);\n")
	rows("wp_wc_order_addresses", shopAddresses, func(i int) {
		order := shopOrders - shopAddresses + i
		p("(%d,%d,'Rcnry-First-%d','SW1A 1AA','GB')", i, order, shopCustomer(order))
	})
	p("CREATE TABLE `wp_wc_orders` (`id` bigint, `customer_id` bigint, `customer_note` text);\n")
	rows("wp_wc_orders", shopOrders, func(i int) {
		p("(%d,%d,'%s')", i, shopCustomer(i), padTo(fmt.Sprintf("Rcnry note of order %d", i), shopNote))
	})
	p("CREATE TABLE `wp_woocommerce_shipping_zone_locations` (`location_id` bigint, `zone_id` bigint, " +
		"`location_code` varchar(200), `location_type` varchar(40));\n")
	rows("wp_woocommerce_shipping_zone_locations", shopZoneRows, func(i int) {
		p("(%d,%d,'%05d...%05d','postcode')", i, i, i*10, i*10+9)
	})
	p("CREATE TABLE `wp_woocommerce_tax_rate_locations` (`location_id` bigint, `location_code` varchar(200), " +
		"`tax_rate_id` bigint, `location_type` varchar(40));\n")
	rows("wp_woocommerce_tax_rate_locations", shopRateRows, func(i int) {
		code := fmt.Sprintf("ZZ%d*", i)
		if i == 1 {
			code = "SW1A1AA"
		}
		p("(%d,'%s',%d,'postcode')", i, code, i)
	})
	p("CREATE TABLE `wp_woocommerce_tax_rates` (`tax_rate_id` bigint, `tax_rate_country` varchar(2), " +
		"`tax_rate_state` varchar(200));\n")
	rows("wp_woocommerce_tax_rates", shopRateRows, func(i int) { p("(%d,'GB','')", i) })
	p("CREATE TABLE `wp_usermeta` (`umeta_id` bigint, `user_id` bigint, `meta_key` varchar(255), `meta_value` longtext);\n")
	rows("wp_usermeta", shopUsers, func(i int) { p("(%d,%d,'first_name','Rcnry-First-%d')", i, i, i) })
	p("%s", stopUsersTable)
	rows("wp_users", shopUsers, func(u int) {
		p("(%d,'rcnry_shop_%d','$P$Brcnry.shop.%d','rcnry-shop-%d','rcnry.shop.%d@mail.test','https://rcnry-shop-%d.test',"+
			"'2020-01-01 00:00:00','',0,'Rcnry Shop %d')", u, u, u, u, u, u, u)
	})
	p("-- Dump completed\n")
	if err := w.Flush(); err != nil {
		t.Fatal(err)
	}
	if err := f.Close(); err != nil {
		t.Fatal(err)
	}
}

// shopCustomer returns the user ID of the customer of an order.
func shopCustomer(order int) int { return (order-1)%shopUsers + 1 }

// shopPack returns the core pack with shopMemoryPack merged into it.
func shopPack(t *testing.T) *packs.Pack {
	t.Helper()
	core := readFile(t, filepath.Join("..", "..", "packs", "core.yaml"))
	p, err := packs.Load(core, []byte(shopMemoryPack))
	if err != nil {
		t.Fatal(err)
	}
	return p
}

// Risk: memory growth on a multi-GB dump (P×I 4; M-005 plan, Test
// design: memory risk): with GOMAXPROCS at 1 and at 16 or more, the first
// pass over a FILE of about 330 MB reads 45,000 rows of location rules
// and the customers of 1,000,000 orders, which come after the addresses
// that need them, and the run stays under the 256 MB heap limit at its
// peak; the addresses take their customers' new first names (D-05) and
// keep a postcode that a rate names exactly, counted in the report
// (D-12), so the run read the links and the rules.
// Skipped under -short, and under the race detector, as the swept-table
// test: about 80 s there on 16 cores, it pushed the -race run of this
// package past go test's 10-minute limit on the macOS CI runner; make
// check runs it on its own without -race.
func TestAnonymizeFirstPassReadsTheShopsRulesAndOrderLinksInBoundedMemory(t *testing.T) {
	if testing.Short() {
		t.Skip("streams 330 MB twice per run; runs without -short")
	}
	if raceEnabled {
		t.Skip("about 80 s under the race detector; runs without -race")
	}
	dir := t.TempDir()
	in := filepath.Join(dir, "shop.sql")
	writeShopDump(t, in)
	fi, err := os.Stat(in)
	if err != nil {
		t.Fatal(err)
	}
	if fi.Size() < firstPassMinBytes {
		t.Fatalf("the generated dump has %d MB, want at least %d MB", fi.Size()>>20, firstPassMinBytes>>20)
	}
	pack := shopPack(t)
	eachCoreCount(t, []int{1, manyCores()}, func(t *testing.T, _ int) {
		reportFile := filepath.Join(t.TempDir(), "report.json")
		outFile := filepath.Join(t.TempDir(), "out.sql")

		hp := startHeapPeak()
		var stderr bytes.Buffer
		err := anonymize.Run(anonymize.Options{Input: in, Output: outFile, Report: reportFile, Version: "test", Pack: pack},
			bytes.NewReader(nil), &bytes.Buffer{}, &stderr, testutil.SeededReader("shop memory"))
		peakHeap := hp.stop()
		if err != nil {
			t.Fatalf("run: %v; stderr:\n%s", err, stderr.Bytes())
		}
		t.Logf("the dump has %d MB; peak heap %d MB, limit %d MB", fi.Size()>>20, peakHeap>>20, heapLimit>>20)
		if peakHeap >= heapLimit {
			t.Errorf("peak heap %d MB, want under %d MB", peakHeap>>20, heapLimit>>20)
		}

		rep := decodeReport(t, readFile(t, reportFile))
		if got := derefInt(rep.AddressesKeptByRule); got != shopAddresses {
			t.Errorf("addresses_kept_by_rule %d, want the %d addresses at a postcode that a rate names", got, shopAddresses)
		}
		// Address 1 is of order 999,001: it takes the new first name of
		// that order's customer, as the customer's own first_name does.
		order := shopOrders - shopAddresses + 1
		user := shopCustomer(order)
		out := readFile(t, outFile)
		first := regexp.MustCompile(fmt.Sprintf(`\(%d,%d,'first_name','([^']*)'\)`, user, user)).FindSubmatch(out)
		if first == nil || string(first[1]) == fmt.Sprintf("Rcnry-First-%d", user) {
			t.Fatalf("the output has no new first_name of user %d", user)
		}
		if want := fmt.Sprintf("(1,%d,'%s','SW1A 1AA','GB')", order, first[1]); !bytes.Contains(out, []byte(want)) {
			t.Errorf("the output does not hold the address row %q", want)
		}
	})
}
