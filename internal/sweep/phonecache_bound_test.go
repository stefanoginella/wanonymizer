package sweep

import (
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"slices"
	"strings"
	"testing"
)

// M-010.AC-06 (supersedes M-009.AC-01), the cache past its bound (D-02; risk: the cache finds other
// numbers than the matcher, P×I 6): CLOCK eviction, the growth of a
// shard, and the eviction of lists past phoneShardHitBytes never give a
// key the hits of another, and phoneSpans with a cache past its bound
// gives what it gives with none.

// boundKey returns test key i of shard shard: the digest of i, as the
// keys of phoneWindowKey are digests, so that keys share homes and
// probe runs in the index.
func boundKey(i, shard int) phoneKey {
	sum := sha256.Sum256(binary.LittleEndian.AppendUint64(nil, uint64(i))) //nolint:gosec // G115: i is not negative
	k := phoneKey(sum[:16])
	k[15] = byte(shard) //nolint:gosec // G115: a shard below phoneShards
	return k
}

// boundSpans returns the n spans that key i stores, at offsets of i.
func boundSpans(i, n int) []span {
	spans := make([]span, n)
	for j := range spans {
		spans[j] = span{start: i + 2*j, end: i + 2*j + 1, kind: kindPhone, country: 39}
	}
	return spans
}

// checkBoundHits fails unless hits are the hits that boundSpans(i, n)
// stores.
func checkBoundHits(t *testing.T, i, n int, hits []phoneHit) {
	t.Helper()
	if len(hits) != n {
		t.Fatalf("key %d: %d hits, want %d", i, len(hits), n)
	}
	for j, h := range hits {
		if int(h.start) != i+2*j || int(h.end) != i+2*j+1 || h.country != 39 {
			t.Fatalf("key %d: hit %d is %+v, want [%d, %d) of +39", i, j, h, i+2*j, i+2*j+1)
		}
	}
}

// checkShard fails unless the shard stays within its bounds and its index
// finds each entry it holds at that entry's slot.
func checkShard(t *testing.T, sh *phoneShard) {
	t.Helper()
	if len(sh.slots) > phoneShardSlots || sh.hitBytes > phoneShardHitBytes {
		t.Fatalf("shard holds %d slots and %d bytes of lists, bounds %d and %d", len(sh.slots), sh.hitBytes, phoneShardSlots, phoneShardHitBytes)
	}
	bytes := 0
	for i, s := range sh.slots {
		if !s.used {
			continue
		}
		bytes += phoneHitBytes(len(s.hits))
		if j, ok := sh.find(s.key); !ok || j != i {
			t.Fatalf("the index finds the entry of slot %d at %d, %v", i, j, ok)
		}
	}
	if bytes != sh.hitBytes {
		t.Fatalf("the lists of the shard take %d bytes, it counts %d", bytes, sh.hitBytes)
	}
}

// Past the bound of its slots, each key still gets the hits stored under
// it, and the keys that the shard still holds give theirs.
func TestPhoneCachePastItsSlotBoundGivesEachKeyItsOwnHits(t *testing.T) {
	c := newPhoneCache()
	const keys = 2 * phoneShardSlots
	for i := range keys {
		c.put(boundKey(i, 0), boundSpans(i%1000, 1), 0)
		hits, ok := c.get(boundKey(i, 0))
		if !ok {
			t.Fatalf("after %d puts (bound %d slots): the cache lost the last key", i+1, phoneShardSlots)
		}
		checkBoundHits(t, i%1000, 1, hits)
	}
	checkShard(t, &c.shards[0])
	held := 0
	for i := range keys {
		if hits, ok := c.get(boundKey(i, 0)); ok {
			held++
			checkBoundHits(t, i%1000, 1, hits)
		}
	}
	if held != phoneShardSlots {
		t.Errorf("the shard holds %d keys, want its bound %d", held, phoneShardSlots)
	}
}

// Lists of 16 hits after lists of one push a shard past
// phoneShardHitBytes: put evicts entries until the lists fit, and each
// key that the shard holds gives its own hits.
func TestPhoneCachePastItsListBoundGivesEachKeyItsOwnHits(t *testing.T) {
	c := newPhoneCache()
	sh := &c.shards[0]
	sizes := map[int]int{}
	for i := 0; i < 6*phoneShardHitBytes/phoneHitBytes(phoneMaxHits); i++ {
		n := 1
		if i%3 != 0 {
			n = phoneMaxHits
		}
		sizes[i] = n
		c.put(boundKey(i, 0), boundSpans(i%1000, n), 0)
		// The eviction past the bound of the lists may take the new
		// entry too, when the hand finds no other entry unreferenced.
		if hits, ok := c.get(boundKey(i, 0)); ok {
			checkBoundHits(t, i%1000, n, hits)
		}
		if sh.hitBytes > phoneShardHitBytes {
			t.Fatalf("after %d puts: the lists take %d bytes, bound %d", i+1, sh.hitBytes, phoneShardHitBytes)
		}
	}
	checkShard(t, sh)
	held := 0
	for i, n := range sizes {
		if hits, ok := c.get(boundKey(i, 0)); ok {
			held++
			checkBoundHits(t, i%1000, n, hits)
		}
	}
	if held == 0 || held == len(sizes) {
		t.Errorf("the shard holds %d of %d keys, want some: the test does not reach its bound", held, len(sizes))
	}
}

// boundTexts returns texts that hold the same phone numbers at different
// offsets and next to different bytes, so that a window's text recurs in
// many places with many contexts.
func boundTexts() []string {
	phones := []string{
		"+39 312 345 6789", "(201) 555-0123", "+44 20 7946 0018", "+49 30 1234567",
		"0612 345 678", "+33 1 23 45 67 89", "201-555-0123 ext. 45", "+1 201 555 0123",
	}
	around := []string{" ", "a.", "5.", "-", "\n", "x", "#", "-8.8.8.8 "}
	var out []string
	for i := range 240 {
		var b strings.Builder
		b.WriteString(strings.Repeat("word ", i%7))
		b.WriteString(strings.Repeat("z", i%5))
		for j := range 1 + i%3 {
			b.WriteString(around[(i+j)%len(around)])
			b.WriteString(phones[(i*3+j)%len(phones)])
			b.WriteString(around[(i+2*j+1)%len(around)])
			fmt.Fprintf(&b, "on 2026-11-%02d at 10:%02d, order %d ", 1+i%28, i%60, 1000+i)
		}
		out = append(out, b.String())
	}
	return out
}

// boundFill is how many keys fillBoundCache puts into each shard: a third
// of them with lists of phoneMaxHits, the rest of one hit, take a quarter
// more than phoneShardHitBytes.
var boundFill = 3 * phoneShardHitBytes / (phoneHitBytes(phoneMaxHits) + 2*phoneHitBytes(1)) * 5 / 4

// fillBoundCache puts boundFill entries into each shard of c, keys from
// first on, so that every shard passes the bound of its lists and
// evicts.
func fillBoundCache(c *phoneCache, first int) {
	for shard := range phoneShards {
		for i := first; i < first+boundFill; i++ {
			n := 1
			if i%3 == 0 {
				n = phoneMaxHits
			}
			c.put(boundKey(i, shard), boundSpans(i%1000, n), 0)
		}
	}
}

// phoneSpans with a cache past its bound gives each text, as a whole
// value and as a part of a longer one, the spans that it gives with no
// cache: on texts seen for the first time, seen again, and seen again
// after the cache evicted them.
func TestPhoneSpansPastTheCacheBoundGivesTheUncachedResult(t *testing.T) {
	texts := boundTexts()
	type input struct{ part, value string }
	var inputs []input
	for i, text := range texts {
		inputs = append(inputs, input{text, text})
		// The same text as a part of a value, after other bytes.
		inputs = append(inputs, input{text, strings.Repeat("q", 1+i%9) + text})
	}
	want := make([][]span, len(inputs))
	phones := 0
	for i, in := range inputs {
		base := len(in.value) - len(in.part)
		want[i] = phoneSpans(in.part, base, in.value, nil)
		phones += len(want[i])
	}
	if phones < len(inputs)/2 {
		t.Fatalf("the %d inputs hold %d phone numbers, want %d or more", len(inputs), phones, len(inputs)/2)
	}

	c := newPhoneCache()
	pass := func(name string) {
		for i, in := range inputs {
			base := len(in.value) - len(in.part)
			if got := phoneSpans(in.part, base, in.value, c); !slices.Equal(got, want[i]) {
				t.Fatalf("%s: phoneSpans(%q at %d) = %v with the cache, %v without", name, in.part, base, got, want[i])
			}
		}
	}
	fillBoundCache(c, 0)
	for i := range c.shards {
		if sh := &c.shards[i]; sh.hitBytes+phoneHitBytes(phoneMaxHits) <= phoneShardHitBytes {
			t.Fatalf("shard %d holds %d bytes of lists, not at its bound %d", i, sh.hitBytes, phoneShardHitBytes)
		}
	}
	pass("first sight, the cache at its bound")
	pass("second sight")
	fillBoundCache(c, boundFill)
	pass("after a pass of other entries")
	fillBoundCache(c, 2*boundFill)
	fillBoundCache(c, 3*boundFill)
	pass("after the cache evicted them")
	pass("seen again")
	for i := range c.shards {
		checkShard(t, &c.shards[i])
	}
}
