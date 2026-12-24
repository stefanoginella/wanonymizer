package sweep

import (
	"hash/maphash"
	"sync"
)

// The detection ahead of the sweep (M-009 D-01): the detectors are a
// pure function of a value and of whether its path names a version
// (detect), so workers can run them on values that the sweep has not
// reached yet, while everything with state (the generator, the issued
// replacements of UNIQUE columns, the email memo, the known users)
// stays with the one goroutine that sweeps in input order. That
// goroutine takes the spans from an Ahead instead of computing them,
// and computes those that no Ahead holds, so the output is the one of a
// sweep without workers, whatever their number or timing.

// aheadShards is the number of shards of an Ahead, so that workers
// rarely wait on one another's lock.
const aheadShards = 32

// Ahead holds the spans that the detectors find in a set of values, by
// value: those of a path that names no version. It is safe for
// concurrent use while it fills; the sweep reads it once it is full.
type Ahead struct {
	seed   maphash.Seed
	shards [aheadShards]aheadShard
}

type aheadShard struct {
	mu    sync.Mutex
	spans map[string][]span
	_     [64]byte // keeps the next shard's lock off this one's cache line
}

// NewAhead returns an empty Ahead.
func NewAhead() *Ahead {
	return &Ahead{seed: maphash.MakeSeed()}
}

// shard returns the shard of value.
func (a *Ahead) shard(value string) *aheadShard {
	return &a.shards[maphash.String(a.seed, value)%aheadShards]
}

// shardOf returns the shard of value, as shard does for its string:
// maphash hashes the same bytes alike as a slice and as a string.
func (a *Ahead) shardOf(value []byte) *aheadShard {
	return &a.shards[maphash.Bytes(a.seed, value)%aheadShards]
}

// get returns the spans of value, and false when a, or a nil a, does
// not hold them.
func (a *Ahead) get(value string) ([]span, bool) {
	if a == nil {
		return nil, false
	}
	sh := a.shard(value)
	sh.mu.Lock()
	sp, ok := sh.spans[value]
	sh.mu.Unlock()
	return sp, ok
}

// Detect runs the detectors on value as Sweep runs them on a value
// whose path names no version, and keeps what they find in a, unless a
// holds value already. An empty value and a date or time get nothing,
// as Sweep runs no detector on them without a hint. Plain decimals get
// nothing in a either, as Sweep reads them in its own way: the matches of
// decimalSpans go into the phone cache, from which Sweep takes them. It
// reads nothing of s but that cache, which is safe for concurrent use,
// so many goroutines may call it while another sweeps with s.
func (s *Sweeper) Detect(a *Ahead, value []byte) {
	if len(value) == 0 {
		return
	}
	sh := a.shardOf(value)
	sh.mu.Lock()
	_, ok := sh.spans[string(value)] // a look-up copies no bytes
	sh.mu.Unlock()
	if ok {
		return
	}
	v := string(value) // the key to store, and what detect reads
	if dateTime(v) {
		return
	}
	if _, plain := s.decimalSpans(v); plain {
		return
	}
	sp := detect(v, nil, s.phones)
	sp = sp[:len(sp):len(sp)] // shared by every sweep of v: an append copies
	sh.mu.Lock()
	if sh.spans == nil {
		sh.spans = map[string][]span{}
	}
	sh.spans[v] = sp
	sh.mu.Unlock()
}

// UseAhead makes s take the spans of a value from cur, or else from
// prev, when one holds them and the value's path names no version,
// instead of running the detectors on it; nil for none. The spans are
// those that the detectors would find, so the sweep's result is the same
// with them or without.
func (s *Sweeper) UseAhead(cur, prev *Ahead) {
	s.ahead = [2]*Ahead{cur, prev}
}

// detect returns the spans of value at path: from the Aheads in use when
// one holds them, else from the detectors.
func (s *Sweeper) detect(value string, path []string) []span {
	if (s.ahead[0] != nil || s.ahead[1] != nil) && versionName(path) == "" {
		for _, a := range s.ahead {
			if sp, ok := a.get(value); ok {
				return sp
			}
		}
	}
	return detect(value, path, s.phones)
}
