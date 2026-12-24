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
	authoredPosts = 1000000 // shop_order posts, none of them a form entry
	authoredUsers = 10000   // their authors
	// authoredSlack is the most heap that posts which are no form entry
	// may add over the same posts by no user.
	authoredSlack = 16 << 20
)

// writeAuthoredPostsDump writes to path a dump in mysqldump order of
// 1,000,000 shop_order posts (WooCommerce orders in legacy storage), each
// by one of 10,000 users when authored, else by no user (post_author 0),
// then the users. No post is a Ninja Forms submission or a Flamingo
// message.
func writeAuthoredPostsDump(t *testing.T, path string, authored bool) {
	t.Helper()
	golden := readTestdata(t, formsFixture+".sql")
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
	p("%s%s\n", stopHeader, createTableOf(t, golden, "wp_posts"))
	const perInsert = 10000
	for i := 1; i <= authoredPosts; i++ {
		if i%perInsert == 1 {
			p("INSERT INTO `wp_posts` VALUES ")
		} else {
			p(",")
		}
		author := 0
		if authored {
			author = (i-1)%authoredUsers + 1
		}
		p("(%d,%d,'2024-01-01 10:00:00','2024-01-01 10:00:00','','Order','','wc-completed','closed','closed','',"+
			"'order-%d','','','2024-01-01 10:00:00','2024-01-01 10:00:00','',0,'https://shop.test/?post_type=shop_order&p=%d',"+
			"0,'shop_order','',1)", i, author, i, i)
		if i%perInsert == 0 || i == authoredPosts {
			p(";\n")
		}
	}
	p("%s", stopUsersTable)
	p("INSERT INTO `wp_users` VALUES ")
	for u := 1; u <= authoredUsers; u++ {
		if u > 1 {
			p(",")
		}
		p("(%d,'shop_%d','','shop-%d','shop.%d@mail.test','','2020-01-01 00:00:00','',0,'Shop %d')", u, u, u, u, u)
	}
	p(";\n-- Dump completed\n")
	if err := w.Flush(); err != nil {
		t.Fatal(err)
	}
	if err := f.Close(); err != nil {
		t.Fatal(err)
	}
}

// M-008 F-05 (a reproduction; risk: memory growth on a multi-GB dump,
// P×I 4): with GOMAXPROCS at 1 and at 16 or more, a FILE of 1,000,000
// shop_order posts by 10,000 users, none of them a form entry, runs with
// the built-in packs at a peak heap within 16 MB of the same posts by no
// user (post_author 0): the Ninja Forms and Flamingo submitter blocks
// hold the submitters of their own posts only, so memory does not grow
// with the posts of other types. Skipped under -short, and under the
// race detector, as the other first-pass memory tests.
func TestAnonymizePostsThatAreNoFormEntryHoldNoSubmitter(t *testing.T) {
	if testing.Short() {
		t.Skip("streams two dumps of about 200 MB twice per run; runs without -short")
	}
	if raceEnabled {
		t.Skip("runs without -race")
	}
	pack, err := packs.Builtin()
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	guests, authors := filepath.Join(dir, "guests.sql"), filepath.Join(dir, "authors.sql")
	writeAuthoredPostsDump(t, guests, false)
	writeAuthoredPostsDump(t, authors, true)
	peak := func(t *testing.T, in string) uint64 {
		t.Helper()
		hp := startHeapPeak()
		var stderr bytes.Buffer
		err := anonymize.Run(anonymize.Options{Input: in, Output: filepath.Join(t.TempDir(), "out.sql"), Version: "test", Pack: pack},
			bytes.NewReader(nil), &bytes.Buffer{}, &stderr, testutil.SeededReader("authored posts"))
		peakHeap := hp.stop()
		if err != nil {
			t.Fatalf("run on %s: %v; stderr:\n%s", filepath.Base(in), err, stderr.Bytes())
		}
		return peakHeap
	}
	eachCoreCount(t, []int{1, manyCores()}, func(t *testing.T, _ int) {
		g, a := peak(t, guests), peak(t, authors)
		t.Logf("peak heap %d MB with post_author 0, %d MB with authors; limit %d MB", g>>20, a>>20, heapLimit>>20)
		if a > g+authoredSlack {
			t.Errorf("peak heap %d MB with authors, want within %d MB of the %d MB with post_author 0: "+
				"posts that are no form entry hold memory", a>>20, authoredSlack>>20, g>>20)
		}
	})
}
