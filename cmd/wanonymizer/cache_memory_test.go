package main

import (
	"bytes"
	"fmt"
	"strconv"
	"testing"
)

const (
	// cacheTexts are the distinct texts of the cache test, each with two
	// phone numbers that no other text holds: 1,000,000 distinct phone
	// windows, so that their matches fill a cache bounded at about 64 MB
	// (M-009 D-02) past its bound at about 64 bytes or more per window.
	cacheTexts = 500000
	// cacheBlock is how many texts come before they come again: each
	// block of texts is written twice in a row, so each text is repeated
	// while its windows can still be in the cache.
	cacheBlock = 1000
	// cachePadBytes are the bytes of words without digits after each
	// text, so that the INSERT is larger than the heap limit.
	cachePadBytes = 220
)

// cacheTextOf returns the text of row id of wp_acme_messages: the rows
// of each block of 2*cacheBlock hold its cacheBlock texts twice.
func cacheTextOf(id int) int {
	r := id - 1
	return r/(2*cacheBlock)*cacheBlock + r%cacheBlock
}

// cachePhoneIT and cachePhoneGB are the two phone numbers of the text of
// row id.
func cachePhoneIT(b []byte, id int) []byte {
	k := cacheTextOf(id)
	return fmt.Appendf(b, "+39 312 %03d %04d", k/10000%1000, k%10000)
}

func cachePhoneGB(b []byte, id int) []byte {
	k := cacheTextOf(id)
	return fmt.Appendf(b, "+44 20 7%03d %04d", k/10000%1000, k%10000)
}

const cacheInsert = "INSERT INTO `wp_acme_messages` VALUES "

// M-009.AC-04 (D-02; risk: memory grows without limit, P×I 4): with
// GOMAXPROCS at 1 and at 16 or more, a swept plugin table of 500,000
// distinct texts, each written twice and each with two phone numbers
// that no other text holds, so that the matches of their 1,000,000
// distinct phone windows would fill the cache of phone matches past its
// bound of about 64 MB, streams through run as a FILE, an INSERT larger
// than 256 MB, with the heap under 256 MB at its peak; the report counts
// every row with a phone changed in each, and no row of the output holds
// one of its original phone numbers.
// Skipped under -short, and under the race detector, as the swept-table
// test.
func TestAnonymizeSweepsRepeatedTextsPastTheCacheBoundInBoundedMemory(t *testing.T) {
	if testing.Short() {
		t.Skip("streams about 300 MB of swept rows per run; runs without -short")
	}
	if raceEnabled {
		t.Skip("the sweep is about 20 times slower under the race detector; runs without -race")
	}
	eachCoreCount(t, []int{1, manyCores()}, func(t *testing.T, _ int) {
		gen := newCacheDumpGenerator()
		out := &sweptRowsWriter{insert: cacheInsert, phones: []func([]byte, int) []byte{cachePhoneIT, cachePhoneGB}}
		runSweptInBoundedMemory(t, gen, out, "cache memory", jsonCounts{Phone: 1})
	})
}

// newCacheDumpGenerator returns the generator of wp_acme_messages:
// 2*cacheTexts rows, each a text of cacheTextOf with its two phone
// numbers and cachePadBytes of words.
func newCacheDumpGenerator() *sweptDumpGenerator {
	pad := bytes.Repeat([]byte(" kcnry words"), cachePadBytes/12)
	return &sweptDumpGenerator{
		table:   "wp_acme_messages",
		maxRows: 2 * cacheTexts,
		pending: []byte("/*!40101 SET NAMES utf8mb4 */;\n" +
			"CREATE TABLE `wp_acme_messages` (\n  `id` bigint unsigned NOT NULL,\n  `body` text NOT NULL,\n" +
			"  PRIMARY KEY (`id`)\n) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;\n" + cacheInsert),
		end: sweptEnd,
		row: func(b []byte, id int) []byte {
			b = append(b, '(')
			b = strconv.AppendInt(b, int64(id), 10)
			b = append(b, ",'Kcnry message "...)
			b = strconv.AppendInt(b, int64(cacheTextOf(id)), 10)
			b = append(b, ": call "...)
			b = cachePhoneIT(b, id)
			b = append(b, " or "...)
			b = cachePhoneGB(b, id)
			b = append(b, " after six."...)
			b = append(b, pad...)
			return append(b, "')"...)
		},
	}
}
