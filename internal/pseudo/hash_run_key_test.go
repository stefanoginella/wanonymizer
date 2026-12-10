package pseudo_test

import (
	"crypto/md5" //nolint:gosec // G501: the plain hash that an output must not be
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/pseudo"
)

// Risk "a replacement value can be reversed or confirmed by a guess"
// (testing.md), constitution Irreversible: the hash rule redraws the
// same hashes into other digits under two run keys, so its digits come
// from the key, not from the hash alone; and no drawn hash is the MD5 or
// the SHA-256 of its input, whole or of its hash. (Red on an unkeyed
// sha256 mutant of internal/pseudo/hash.go.)
func TestHashChangesWithTheRunKey(t *testing.T) {
	plain := func(s string) []string {
		m, s2 := md5.Sum([]byte(s)), sha256.Sum256([]byte(s)) //nolint:gosec // G401: see the import
		return []string{hex.EncodeToString(m[:]), hex.EncodeToString(s2[:])}
	}
	draw := func(seed string) []string {
		g := newGenerator(t, seed, pseudo.Realistic)
		var out []string
		for i := range 20 {
			for _, orig := range []string{fmt.Sprintf("store_api_request_%032x", i), fmt.Sprintf("signup_ip_%064x", i)} {
				v, ok, err := g.Hash(orig)
				if err != nil || !ok {
					t.Fatalf("Hash: %v, %v", ok, err)
				}
				prefix := orig[:strings.LastIndexByte(orig, '_')+1]
				drawn, old := strings.TrimPrefix(v, prefix), strings.TrimPrefix(orig, prefix)
				if slices.Contains(append(plain(orig), plain(old)...), drawn) || drawn == old {
					t.Errorf("Hash(%q) = %q: its hash is the original or a plain hash of it", orig, v)
				}
				out = append(out, v)
			}
		}
		return out
	}
	if a, b := draw("pseudo run key a"), draw("pseudo run key b"); slices.Equal(a, b) {
		t.Errorf("two run keys give the same hashes %q", a)
	}
}
