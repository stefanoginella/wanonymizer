package pseudo

import "strconv"

// The replacements of the sweep in a UNIQUE or PRIMARY KEY column (M-004
// D-29), where equal replacements of two originals fail the import: a
// distinct filler for a secret or an address part. Phone numbers and IP
// addresses are drawn again by PhoneAgain and IPAgain, IPv4 ones inside
// 240.0.0.0/4 (M-010 D-01).
const kindDistinct = "distinct" // a filler of a UNIQUE column

const (
	// DistinctLength is the characters of a distinct filler: 80 bits of the
	// HMAC, so that two originals share one by chance almost never.
	DistinctLength = 16
	// DistinctAlphabet is the 32 characters of a distinct filler, of 5 bits
	// each.
	DistinctAlphabet = "abcdefghijklmnopqrstuvwxyz234567"
)

// Distinct returns the n-th draw of a filler for orig in a UNIQUE
// column (M-004 D-29): lowercase base32 of the HMAC of orig, 0x00, and
// n, cut to limit characters (zero is no limit). It holds no byte that
// depends on orig but through the HMAC. An empty orig gives an empty
// value.
func (g *Generator) Distinct(orig string, limit, n int) string {
	if orig == "" {
		return ""
	}
	s := g.sum(kindDistinct, orig+"\x00"+strconv.Itoa(n))
	v := tagEncoding.EncodeToString(s[:])[:DistinctLength]
	if limit > 0 && len(v) > limit {
		v = v[:limit]
	}
	return v
}
