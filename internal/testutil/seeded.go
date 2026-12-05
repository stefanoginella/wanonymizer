// Package testutil holds the helpers that the golden-dump tests and the
// replacement tests share: a seeded random reader, the expected-template
// match of the golden dumps (M-002 D-12), and a scan of where a SQL text
// ends. It is test code: no shipped package imports it.
package testutil

import (
	"crypto/sha256"
	"encoding/binary"
	"io"
)

// SeededReader returns an endless reader whose bytes depend only on seed:
// SHA-256 of the seed's digest and a block counter. Tests pass it as the
// random reader of a run, so two runs with one seed get one run key and
// write the same bytes, while the shipped binary reads crypto/rand.
func SeededReader(seed string) io.Reader {
	return &seededReader{seed: sha256.Sum256([]byte(seed))}
}

type seededReader struct {
	seed    [32]byte
	counter uint64
	block   [32]byte
	rest    []byte
}

func (r *seededReader) Read(p []byte) (int, error) {
	n := 0
	for n < len(p) {
		if len(r.rest) == 0 {
			var in [40]byte
			copy(in[:], r.seed[:])
			binary.BigEndian.PutUint64(in[32:], r.counter)
			r.counter++
			r.block = sha256.Sum256(in[:])
			r.rest = r.block[:]
		}
		k := copy(p[n:], r.rest)
		r.rest = r.rest[k:]
		n += k
	}
	return n, nil
}
