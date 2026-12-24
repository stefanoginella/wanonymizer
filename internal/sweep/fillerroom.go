package sweep

import (
	"strings"

	"github.com/stefanoginella/wanonymizer/internal/pseudo"
)

const (
	// maxSlotLength is the most first characters of a filler that a
	// FillerRoom tells apart, whose 5 bits each fit a uint64; those of a
	// longer prefix then differ too.
	maxSlotLength = 12
	// roomDraws is how many draws of its own a value gets to find a free
	// slot, before the search gives it one.
	roomDraws = 8
)

// FillerRoom records which fillers one column has given, where a UNIQUE or
// PRIMARY KEY holds less of them than a whole filler: only the first
// characters of the column's values, or a column shorter than a filler
// (Q-016). Each column has its own, so that the fillers of one take no
// room from another. The first characters of a filler are its slot, a
// number in base 32, so a room of n characters has 32^n of them, and each
// original gets one of its own until none is free.
//
// It grows with the column's distinct fillers, by 50 to 75 bytes each,
// the spare room of its maps included, and holds no original value: a
// slot, and the first 8 bytes of the digest of the filler's original.
type FillerRoom struct {
	length int
	held   map[[8]byte]uint64 // the slot of each original
	taken  map[uint64]struct{}
	// next is where the search for a free slot goes on, once it began.
	// Slots are never given back, so every slot that it passed is taken,
	// and all the searches of a room pass each slot once.
	next     uint64
	searched bool
	// whole, not nil for the room of a prefix in a column shorter than a
	// filler, is the room of the whole column, for the originals that find
	// the prefix full.
	whole *FillerRoom
}

// NewFillerRoom returns the room of a column of limit characters (0 for
// none) whose shortest key prefix has prefix characters (0 when each key
// holds its values whole), or nil when a whole filler fits in both: the
// run's record of the fillers then keeps them apart.
func NewFillerRoom(prefix, limit int) *FillerRoom {
	short := func(n int) bool { return n > 0 && n < pseudo.DistinctLength }
	var r *FillerRoom
	if short(limit) {
		r = &FillerRoom{length: min(limit, maxSlotLength)}
	}
	if short(prefix) && (r == nil || prefix < limit) {
		r = &FillerRoom{length: min(prefix, maxSlotLength), whole: r}
	}
	return r
}

// filler returns the filler of the original that owner is the digest of:
// the first draw of it, draw(0), with the first characters of the slot
// that the original has or gets here. That slot is the one of draw(0),
// draw(1), and so on up to roomDraws, the first that is free, else the
// next free one from there on. Each comes from the run key, and never tells
// of the original more than its place in the dump. A filler that refused
// reports is no one's, and its slot is lost. ok is false when no slot is
// free, or when the last free ones are lost so.
func (r *FillerRoom) filler(owner [8]byte, draw func(n int) string, refused func(v string) bool) (v string, ok bool) {
	slot, has := r.held[owner]
	if !has && r.full() {
		return "", false
	}
	first := draw(0)
	if has {
		return r.at(slot, first), true
	}
	if r.held == nil {
		r.held = map[[8]byte]uint64{}
	}
	// Each pass begins with a look for a free slot, as the pass before it can
	// have lost the last one to a refused filler, and free needs one.
	for n := 0; !r.full(); n++ {
		switch {
		case n == 0:
			slot = r.slot(first)
		case n < roomDraws:
			slot = r.slot(draw(n))
		default:
			slot = r.free(slot)
		}
		if _, taken := r.taken[slot]; !taken {
			r.take(slot)
			if v := r.at(slot, first); !refused(v) {
				r.held[owner] = slot
				if r.whole != nil {
					r.whole.take(r.whole.slot(v))
				}
				return v, true
			}
		}
	}
	return "", false
}

// full reports whether no slot is free.
func (r *FillerRoom) full() bool {
	return uint64(len(r.taken)) == r.size()
}

// size returns the number of slots, 32 for each character.
func (r *FillerRoom) size() uint64 {
	return 1 << (5 * r.length)
}

// take takes slot.
func (r *FillerRoom) take(slot uint64) {
	if r.taken == nil {
		r.taken = map[uint64]struct{}{}
	}
	r.taken[slot] = struct{}{}
}

// free returns the next free slot of a room that is not full. The first
// search of the room starts at from.
func (r *FillerRoom) free(from uint64) uint64 {
	if !r.searched {
		r.next, r.searched = from, true
	}
	for {
		if _, taken := r.taken[r.next]; !taken {
			return r.next
		}
		r.next = (r.next + 1) % r.size()
	}
}

// slot returns the slot of the filler v.
func (r *FillerRoom) slot(v string) (slot uint64) {
	for i := range r.length {
		slot = slot<<5 | uint64(strings.IndexByte(pseudo.DistinctAlphabet, v[i])) //nolint:gosec // G115: v holds letters of the alphabet only
	}
	return slot
}

// at returns the filler v with the first characters of slot.
func (r *FillerRoom) at(slot uint64, v string) string {
	b := []byte(v)
	for i := r.length - 1; i >= 0; i-- {
		b[i] = pseudo.DistinctAlphabet[slot%32]
		slot /= 32
	}
	return string(b)
}
