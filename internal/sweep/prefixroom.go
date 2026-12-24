package sweep

import "crypto/sha256"

// maxRoomPrefix is the longest prefix that a PrefixRoom records. A longer
// one holds a whole filler, of 16 characters at most, and the run's
// record of the fillers keeps these apart.
const maxRoomPrefix = 15

// PrefixRoom records which prefixes the fillers of one column take, where
// a UNIQUE or PRIMARY KEY holds only the first characters of the column's
// values (Q-016). Each column has its own, so that the fillers of one take
// no room from another. It grows with the column's distinct fillers, by 23
// bytes each and the map's spare room, and holds no original value: a
// prefix, and the first 8 bytes of the digest of the filler's original.
type PrefixRoom struct {
	length int
	taken  map[[maxRoomPrefix]byte][8]byte
}

// NewPrefixRoom returns the room of a column whose shortest key prefix
// has length characters, or nil when it needs none: length is 0, for no
// prefix, or the prefix holds a whole filler.
func NewPrefixRoom(length int) *PrefixRoom {
	if length <= 0 || length > maxRoomPrefix {
		return nil
	}
	return &PrefixRoom{length: length, taken: map[[maxRoomPrefix]byte][8]byte{}}
}

// free reports whether no other original than owner holds the prefix of
// the filler v.
func (r *PrefixRoom) free(v string, owner [sha256.Size]byte) bool {
	o, taken := r.taken[r.prefix(v)]
	return !taken || o == [8]byte(owner[:8])
}

// take records owner as the holder of the prefix of the filler v.
func (r *PrefixRoom) take(v string, owner [sha256.Size]byte) {
	r.taken[r.prefix(v)] = [8]byte(owner[:8])
}

// prefix returns the first characters of the filler v, all ASCII, that the
// key holds: the whole of a shorter one.
func (r *PrefixRoom) prefix(v string) (p [maxRoomPrefix]byte) {
	copy(p[:], v[:min(len(v), r.length)])
	return p
}
