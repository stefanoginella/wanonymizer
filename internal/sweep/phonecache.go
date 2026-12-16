package sweep

import (
	"crypto/sha256"
	"encoding/binary"
	"math"
	"sync"
	"unsafe"
)

// The cache of phone-window matches (M-009 D-02): phoneSpans keeps the
// result of each window of phoneWindows, so that a text seen before
// (a post's revisions, a repeated form entry) costs a digest and a
// look-up instead of a run of the matcher.
//
// A key is the first 128 bits of the SHA-256 digest of what the result
// reads (phoneWindowKey), never the text. A collision of two keys would
// give one window the result of another, so the digest must make it
// negligible: at 10^7 windows the chance of any collision among 128-bit
// keys is about 10^14 / 2^129, below 10^-24; and SHA-256 resists inputs
// crafted to collide, where a fast non-cryptographic hash may not. Its
// cost, one or two blocks for most windows, is small next to a run of
// the matcher. The cache lives in memory only, belongs to one Sweeper,
// and dies with its run.
//
// The cache is bounded at phoneCacheBytes. Each shard caps its slots at
// phoneShardSlots, which caps its slot array and its index, and counts
// each stored list of matches at or above the size of its allocation
// (phoneHitBytes), evicting until its lists fit in their share. So on 64
// bits a shard holds at most 576 KiB of slots, 128 KiB of index, and
// 256 KiB of lists, about 60 MiB for the 64 shards. A shard that grows
// holds its old slots too until the copy ends, at most two thirds of its
// new ones. Entries are evicted by CLOCK: a hit sets the entry's
// reference bit, a new entry starts without it, and the hand clears set
// bits and evicts the first entry whose bit is clear, so a window hit
// since the hand last passed survives a pass of windows seen once.
//
// The cache is safe for concurrent use: it has phoneShards shards, each
// with its own lock, chosen by bits of the key, so that workers rarely
// wait on one another. A stored list is never written after it is
// stored, so a reader reads it after the lock is released.

const (
	// phoneCacheBytes bounds the memory of one run's cache (D-02).
	phoneCacheBytes = 64 << 20
	// phoneShards is the number of shards, a power of two.
	phoneShards = 64
	// phoneShardBytes is the share of one shard.
	phoneShardBytes = phoneCacheBytes / phoneShards
	// phoneSlotBytes is the size of one slot.
	phoneSlotBytes = int(unsafe.Sizeof(phoneSlot{}))
	// phoneShardSlots is the most slots of a shard: three quarters of its
	// share go to its slots and its index, at up to 16 bytes of index per
	// slot (the index has a power of two of entries, from 2 to 4 per slot),
	// and the rest to the lists of matches.
	phoneShardSlots = phoneShardBytes * 3 / 4 / (phoneSlotBytes + 16)
	// phoneShardHitBytes bounds the lists of matches of one shard.
	phoneShardHitBytes = phoneShardBytes / 4
	// phoneMaxHits is the most matches of a window that the cache keeps;
	// a window with more is matched again each time. At 12 bytes each,
	// a list of up to phoneMaxHits takes at most 192 bytes. Up to 256
	// bytes, every multiple of 16 is a size class of the Go allocator, so
	// a list's allocation, the smallest class at or above its size, is at
	// most its size rounded up to a multiple of 16, which phoneHitBytes
	// counts: at or above the allocation.
	phoneMaxHits = 16
)

// phoneKey is the key of a window: 128 bits of its SHA-256 digest.
type phoneKey [16]byte

// phoneHit is one match of a window, relative to the window's start.
type phoneHit struct {
	start, end uint32
	country    uint16
}

// phoneSlot is one entry of a shard.
type phoneSlot struct {
	key  phoneKey
	hits []phoneHit // never written after it is stored
	used bool
	ref  bool // the CLOCK reference bit
}

// phoneCache is the cache of one run; phoneSpans with a nil one keeps
// nothing.
type phoneCache struct {
	shards [phoneShards]phoneShard
}

// phoneShard is one shard: its slots, and an open-addressing index of
// them with linear probing, whose entries hold a slot's position plus 1
// (0 for none) and stay at a load of a half or less.
type phoneShard struct {
	mu       sync.Mutex
	slots    []phoneSlot
	index    []uint32
	hand     int // the CLOCK hand
	hitBytes int
	_        [128]byte // keeps the next shard's lock off this one's cache lines
}

// newPhoneCache returns an empty cache; its shards allocate as they fill.
func newPhoneCache() *phoneCache {
	return &phoneCache{}
}

// phoneWindowKey returns the key of window w of part, a part of value
// at offset base, from buf (which it reuses), and false when the window
// is too long for the offsets of a phoneHit.
//
// The result of a window in phoneSpans, relative to w.start, reads only:
//   - its text, part[w.start:w.end], which the matcher reads;
//   - from, last, and to relative to w.start, which phoneSpans compares
//     with the matches;
//   - the bytes of value that phoneKept reads through joined: for a
//     match at [s, e) of the text (so w.start <= s and e <= w.end), the
//     bytes at s-1 and s-2 and at e and e+1, all in [w.start-2, w.end+2)
//     relative to part; the key holds the bytes of value in [w.start-2,
//     w.start) and [w.end, w.end+2) around the text, each side with its
//     length, so that a byte past either end of value (which joined reads
//     as no byte) differs from any byte.
//
// The matcher's regions, leniency, and tries, and the filter's rules, are
// constants. So two windows with one key have one result relative to
// their starts, and the cache gives the result of an uncached run. Every
// field before the text has a fixed length or its own, so two different
// windows never give one byte string to the digest.
func phoneWindowKey(buf []byte, part string, base int, value string, w phoneWindow) (phoneKey, []byte, bool) {
	if int64(w.end-w.start) > math.MaxUint32 {
		return phoneKey{}, buf, false
	}
	a, z := base+w.start, base+w.end
	before := value[max(0, a-2):a]
	after := value[z:min(len(value), z+2)]
	buf = buf[:0]
	for _, n := range [...]int{w.from - w.start, w.last - w.start, w.to - w.start} {
		buf = binary.LittleEndian.AppendUint64(buf, uint64(n)) //nolint:gosec // G115: n is an offset in the window, not negative
	}
	buf = append(buf, byte(len(before))) //nolint:gosec // G115: 0 to 2
	buf = append(buf, before...)
	buf = append(buf, byte(len(after))) //nolint:gosec // G115: 0 to 2
	buf = append(buf, after...)
	buf = append(buf, part[w.start:w.end]...)
	sum := sha256.Sum256(buf)
	return phoneKey(sum[:16]), buf, true
}

// shard returns the shard of key, chosen by bits that home does not use.
func (c *phoneCache) shard(key phoneKey) *phoneShard {
	return &c.shards[key[15]%phoneShards]
}

// get returns the matches of the window of key, and whether the cache
// holds it.
func (c *phoneCache) get(key phoneKey) ([]phoneHit, bool) {
	sh := c.shard(key)
	sh.mu.Lock()
	defer sh.mu.Unlock()
	i, ok := sh.find(key)
	if !ok {
		return nil, false
	}
	sh.slots[i].ref = true
	return sh.slots[i].hits, true
}

// put stores the matches of the window of key, spans relative to at,
// unless the window has more than phoneMaxHits of them.
func (c *phoneCache) put(key phoneKey, spans []span, at int) {
	if len(spans) > phoneMaxHits {
		return
	}
	var hits []phoneHit
	if len(spans) > 0 {
		hits = make([]phoneHit, len(spans))
		for i, sp := range spans {
			hits[i] = phoneHit{
				start:   uint32(sp.start - at), //nolint:gosec // G115: within the window, at most math.MaxUint32 bytes (phoneWindowKey)
				end:     uint32(sp.end - at),   //nolint:gosec // G115: as start
				country: uint16(sp.country),    //nolint:gosec // G115: a calling code has at most 3 digits
			}
		}
	}
	sh := c.shard(key)
	sh.mu.Lock()
	defer sh.mu.Unlock()
	sh.put(key, hits)
}

// phoneHitBytes returns the bytes that a list of n matches takes, at or
// above the size of its allocation (phoneMaxHits).
func phoneHitBytes(n int) int {
	return (n*int(unsafe.Sizeof(phoneHit{})) + 15) &^ 15
}

// home returns the index position at which key's probe starts.
func (sh *phoneShard) home(key phoneKey) int {
	return int(binary.LittleEndian.Uint64(key[:8]) & uint64(len(sh.index)-1)) //nolint:gosec // G115: masked to the index length
}

// find returns the slot of key, and whether the shard holds it.
func (sh *phoneShard) find(key phoneKey) (int, bool) {
	if len(sh.index) == 0 {
		return 0, false
	}
	mask := len(sh.index) - 1
	for p := sh.home(key); sh.index[p] != 0; p = (p + 1) & mask {
		if i := int(sh.index[p]) - 1; sh.slots[i].key == key {
			return i, true
		}
	}
	return 0, false
}

// put stores hits under key, evicting what the bounds need.
func (sh *phoneShard) put(key phoneKey, hits []phoneHit) {
	if _, ok := sh.find(key); ok {
		return // another worker stored the same window first
	}
	var i int
	if len(sh.slots) < phoneShardSlots && sh.hitBytes+phoneHitBytes(len(hits)) <= phoneShardHitBytes {
		if len(sh.slots) == cap(sh.slots) {
			sh.grow()
		}
		i = len(sh.slots)
		sh.slots = sh.slots[:i+1]
	} else {
		i = sh.victim()
	}
	sh.slots[i] = phoneSlot{key: key, hits: hits, used: true}
	sh.hitBytes += phoneHitBytes(len(hits))
	sh.insert(key, i)
	for sh.hitBytes > phoneShardHitBytes {
		sh.evict(sh.victim())
	}
}

// grow doubles the slots' capacity, up to phoneShardSlots, and rebuilds
// the index at 2 to 4 entries per slot.
func (sh *phoneShard) grow() {
	n := min(phoneShardSlots, max(64, 2*cap(sh.slots)))
	slots := make([]phoneSlot, len(sh.slots), n)
	copy(slots, sh.slots)
	sh.slots = slots
	size := 2
	for size < 2*n {
		size *= 2
	}
	sh.index = make([]uint32, size)
	for i := range sh.slots {
		if sh.slots[i].used {
			sh.insert(sh.slots[i].key, i)
		}
	}
}

// insert adds slot i under key to the index.
func (sh *phoneShard) insert(key phoneKey, i int) {
	mask := len(sh.index) - 1
	p := sh.home(key)
	for sh.index[p] != 0 {
		p = (p + 1) & mask
	}
	sh.index[p] = uint32(i + 1) //nolint:gosec // G115: i < phoneShardSlots
}

// victim returns a free slot, evicting an entry by CLOCK if none is free.
func (sh *phoneShard) victim() int {
	for {
		i := sh.hand
		sh.hand = (sh.hand + 1) % len(sh.slots)
		s := &sh.slots[i]
		switch {
		case !s.used:
			return i
		case s.ref:
			s.ref = false
		default:
			sh.evict(i)
			return i
		}
	}
}

// evict removes the entry of slot i, if any, from the shard and its
// index, shifting the entries after it in their probe run back, so the
// index needs no tombstones.
func (sh *phoneShard) evict(i int) {
	s := &sh.slots[i]
	if !s.used {
		return
	}
	mask := len(sh.index) - 1
	p := sh.home(s.key)
	for int(sh.index[p]) != i+1 {
		p = (p + 1) & mask
	}
	for q := p; ; {
		q = (q + 1) & mask
		if sh.index[q] == 0 {
			break
		}
		h := sh.home(sh.slots[sh.index[q]-1].key)
		// The entry at q stays when its home lies cyclically in (p, q].
		if p <= q && p < h && h <= q || p > q && (p < h || h <= q) {
			continue
		}
		sh.index[p] = sh.index[q]
		p = q
	}
	sh.index[p] = 0
	sh.hitBytes -= phoneHitBytes(len(s.hits))
	*s = phoneSlot{}
}
