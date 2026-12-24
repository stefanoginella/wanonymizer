package main

import (
	"bufio"
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/anonymize"
	"github.com/stefanoginella/wanonymizer/internal/packs"
	"github.com/stefanoginella/wanonymizer/internal/testutil"
)

const (
	legacyOrders    = 1000000 // legacy orders, each with its postmeta
	legacyCustomers = 10000   // the distinct billing emails
	legacyKeyBytes  = 220     // padding of each order's _order_key
)

// legacySlack is the most heap that legacy orders' billing emails, a
// key ruled email, may add over the same emails under a key with no rule.
const legacySlack = 16 << 20

// writeLegacyOrdersDump writes to path a dump of 1,000,000 legacy
// orders' postmeta, each with its billing email under emailKey and an
// order key, then their 10,000 customers.
func writeLegacyOrdersDump(t *testing.T, path, emailKey string) {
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
	p("%s", stopHeader)
	p("CREATE TABLE `wp_postmeta` (`meta_id` bigint, `post_id` bigint, `meta_key` varchar(255), `meta_value` longtext);\n")
	id := 0
	row := func(post int, key, value string) {
		id++
		p("(%d,%d,'%s','%s')", id, post, key, value)
	}
	const perInsert = 10000
	for o := 1; o <= legacyOrders; o++ {
		if o%perInsert == 1 {
			p("INSERT INTO `wp_postmeta` VALUES ")
		} else {
			p(",")
		}
		c := (o-1)%legacyCustomers + 1
		row(o, emailKey, fmt.Sprintf("rcnry.legacy.%d@mail.test", c))
		p(",")
		row(o, "_order_key", padTo(fmt.Sprintf("wc_order_rcnry%d", o), legacyKeyBytes))
		if o%perInsert == 0 || o == legacyOrders {
			p(";\n")
		}
	}
	p("%s", stopUsersTable)
	p("INSERT INTO `wp_users` VALUES ")
	for u := 1; u <= legacyCustomers; u++ {
		if u > 1 {
			p(",")
		}
		p("(%d,'rcnry_legacy_%d','$P$Brcnry.%d','rcnry-legacy-%d','rcnry.legacy.%d@mail.test','',"+
			"'2020-01-01 00:00:00','',0,'Rcnry Legacy %d')", u, u, u, u, u, u)
	}
	p(";\n-- Dump completed\n")
	if err := w.Flush(); err != nil {
		t.Fatal(err)
	}
	if err := f.Close(); err != nil {
		t.Fatal(err)
	}
}

// M-008 F-34 (a reproduction; risk: memory growth on a multi-GB dump,
// P×I 4): with GOMAXPROCS at 1 and at 16 or more, a FILE of 1,000,000
// legacy orders' postmeta, none of them a form entry, runs with the
// built-in packs under the 256 MB ceiling and within 16 MB of the same
// emails under a key with no rule: the form packs keep no email per
// post meta set, so memory does not grow with the orders. Skipped under
// -short, and under the race detector, as the other first-pass memory
// tests.
func TestLegacyOrdersFirstPassStaysInBoundedMemory(t *testing.T) {
	if testing.Short() {
		t.Skip("streams two dumps of about 300 MB twice per run; runs without -short")
	}
	if raceEnabled {
		t.Skip("runs without -race")
	}
	dir := t.TempDir()
	ruled, unruled := filepath.Join(dir, "legacy.sql"), filepath.Join(dir, "control.sql")
	writeLegacyOrdersDump(t, ruled, "_billing_email")
	writeLegacyOrdersDump(t, unruled, "_kcnry_billing_mail")
	fi, err := os.Stat(ruled)
	if err != nil {
		t.Fatal(err)
	}
	pack, err := packs.Builtin()
	if err != nil {
		t.Fatal(err)
	}
	peak := func(t *testing.T, in string) uint64 {
		t.Helper()
		hp := startHeapPeak()
		var stderr bytes.Buffer
		err := anonymize.Run(anonymize.Options{Input: in, Output: filepath.Join(t.TempDir(), "out.sql"),
			Report: filepath.Join(t.TempDir(), "report.json"), Version: "test", Pack: pack},
			bytes.NewReader(nil), &bytes.Buffer{}, &stderr, testutil.SeededReader("legacy memory"))
		peakHeap := hp.stop()
		if err != nil {
			t.Fatalf("run on %s: %v; stderr:\n%s", filepath.Base(in), err, stderr.Bytes())
		}
		return peakHeap
	}
	eachCoreCount(t, []int{1, manyCores()}, func(t *testing.T, _ int) {
		c, l := peak(t, unruled), peak(t, ruled)
		t.Logf("the dump has %d MB; peak heap %d MB, %d MB with no rule on the email key; limit %d MB",
			fi.Size()>>20, l>>20, c>>20, heapLimit>>20)
		if l >= heapLimit {
			t.Errorf("peak heap %d MB, want under %d MB", l>>20, heapLimit>>20)
		}
		if l > c+legacySlack {
			t.Errorf("peak heap %d MB, want within %d MB of the %d MB with no rule on the email key: "+
				"the legacy orders hold memory", l>>20, legacySlack>>20, c>>20)
		}
	})
}
