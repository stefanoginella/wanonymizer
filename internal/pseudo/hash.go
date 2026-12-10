package pseudo

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"strconv"
	"strings"
)

// The replacement of the hash rule (M-005 report D-29): a value that
// ends in a hash of an IP address or an email, such as a WooCommerce
// rate-limit key, store_api_request_<md5>, keeps what comes before the
// hash, and the hash becomes hex of the same length drawn from the run
// key.

// kindHash is the rule kind of a hash, in ASCII lower case.
const kindHash = "hash"

// minHash is the hex digits of the shortest hash, an MD5.
const minHash = 32

// TrailingHash returns where the hash of value starts: the value ends in
// a run of at least 32 hex digits, an MD5 (32) or a SHA-256 (64), or a
// longer run that holds one, and the hash is that whole run, so that no
// digit of it stays. It returns false for any other value.
func TrailingHash(value string) (int, bool) {
	i := len(value)
	for i > 0 && isHex(value[i-1]) {
		i--
	}
	return i, len(value)-i >= minHash
}

// Hash returns value with its trailing hash (TrailingHash) replaced by
// hex digits of the same length and case, from the HMAC of the run key
// and the hash in lower case, and false with value as it is when value
// ends in no hash. Equal hashes, compared without case, get equal
// digits in the run, also after other text, and different hashes get
// different digits, so that a value stays unique where its originals
// are: a value is the text before its hash, which ends in no hex digit,
// and its hash. The tables of the issued digits hold digests and draw
// numbers, about 40 bytes per distinct hash of the run. The error comes only
// when every draw is taken, which no run meets.
func (g *Generator) Hash(value string) (string, bool, error) {
	at, ok := TrailingHash(value)
	if !ok {
		return value, false, nil
	}
	orig := strings.ToLower(value[at:])
	owner := digestOf(g.sum(kindHash, orig))
	if n, seen := g.hashes[owner]; seen {
		return value[:at] + inCase(g.hashDraw(orig, int(n)), value[at:]), true, nil
	}
	for n := range maxDraws {
		v := g.hashDraw(orig, n)
		key := digestOf(sha256.Sum256([]byte(v)))
		if _, taken := g.hashOf[key]; taken {
			continue
		}
		g.hashOf[key] = struct{}{}
		g.hashes[owner] = uint8(n)
		return value[:at] + inCase(v, value[at:]), true, nil
	}
	return "", false, errors.New("pseudo: hash: no unique replacement left")
}

// hashDraw returns the n-th draw of lower-case hex digits as long as
// orig, a hash in lower case: the HMAC of kind || 0x00 || n || 0x00 ||
// block || 0x00 || orig for each 64 digits.
func (g *Generator) hashDraw(orig string, n int) string {
	var b strings.Builder
	b.Grow(len(orig) + 2*sha256.Size)
	for block := 0; b.Len() < len(orig); block++ {
		s := g.sum(kindHash, strconv.Itoa(n)+"\x00"+strconv.Itoa(block)+"\x00"+orig)
		b.WriteString(hex.EncodeToString(s[:]))
	}
	return b.String()[:len(orig)]
}

// inCase returns v, lower-case hex, in upper case when like holds an
// upper-case letter and no lower-case one, so that the hash keeps the
// alphabet of the original.
func inCase(v, like string) string {
	if strings.ContainsAny(like, "ABCDEF") && !strings.ContainsAny(like, "abcdef") {
		return strings.ToUpper(v)
	}
	return v
}

func isHex(c byte) bool {
	return '0' <= c && c <= '9' || 'a' <= c && c <= 'f' || 'A' <= c && c <= 'F'
}
