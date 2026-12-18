package main

import (
	"bytes"
	"fmt"
	"testing"
)

// Uses dumpFile (cmd/wanonymizer/helpers_test.go), peakHeapRun
// (cmd/wanonymizer/memory_bound_repro_test.go) and heapLimit
// (cmd/wanonymizer/memory_test.go). Red at 6bca2b2: cityFirst=true peak 1719 MB.

const optionsCreate = "/*!40101 SET NAMES utf8mb4 */;\n" +
	"CREATE TABLE `wp_options` (\n" +
	"  `option_id` bigint unsigned NOT NULL AUTO_INCREMENT,\n" +
	"  `option_name` varchar(191) NOT NULL DEFAULT '',\n" +
	"  `option_value` longtext NOT NULL,\n" +
	"  `autoload` varchar(20) NOT NULL DEFAULT 'yes',\n" +
	"  PRIMARY KEY (`option_id`),\n" +
	"  UNIQUE KEY `option_name` (`option_name`)\n" +
	") ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;\n"

// optionsDump is one wp_options INSERT: the store city first (or the
// country first), then n plain option rows, the country last.
func optionsDump(n int, cityFirst bool) []byte {
	var b bytes.Buffer
	b.WriteString(optionsCreate)
	b.WriteString("INSERT INTO `wp_options` VALUES ")
	if cityFirst {
		b.WriteString("(1,'woocommerce_store_city','London','yes')")
	} else {
		b.WriteString("(1,'woocommerce_default_country','GB','yes')")
	}
	for i := range n {
		fmt.Fprintf(&b, ",(%d,'o%d','v','yes')", i+10, i)
	}
	if cityFirst {
		b.WriteString(",(2,'woocommerce_default_country','GB','yes')")
	} else {
		b.WriteString(",(2,'woocommerce_store_city','London','yes')")
	}
	b.WriteString(";\n")
	return b.Bytes()
}

// F-18 (risk: memory growth on a multi-GB dump): the output held while
// the options key set waits for its country is bounded by what it takes
// in memory (64 MiB), not by its raw bytes alone.
// Skipped under -short, and under the race detector, as the shop memory
// test: about 2 s without it, 26 s with it; make check runs it on its
// own without -race.
func TestOptionsHeldOutputStaysUnderTheHeapLimit(t *testing.T) {
	if testing.Short() {
		t.Skip("holds 400,000 option rows; runs without -short")
	}
	if raceEnabled {
		t.Skip("about 13 times slower under the race detector; runs without -race")
	}
	const n = 400000
	for _, cityFirst := range []bool{false, true} {
		in := optionsDump(n, cityFirst)
		r, peak := peakHeapRun(t, dumpFile(t, in))
		if r.code != 0 {
			t.Fatalf("exit %d: %s", r.code, r.stderr)
		}
		t.Logf("cityFirst=%v: input %d MB, peak heap %d MB, limit %d MB", cityFirst, len(in)>>20, peak>>20, heapLimit>>20)
		if peak >= heapLimit {
			t.Errorf("cityFirst=%v: peak heap %d MB on a %d MB input, want under %d MB", cityFirst, peak>>20, len(in)>>20, heapLimit>>20)
		}
	}
}
