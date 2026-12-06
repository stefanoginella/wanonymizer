package pseudo

import (
	"encoding/binary"
	"net/netip"
	"strconv"
)

// The replacements of the sweep in a UNIQUE or PRIMARY KEY column (M-004
// D-29), where equal replacements of two originals fail the import: a
// distinct filler for a secret or an address part, and the IPv4
// addresses beyond the 768 of the documentation ranges. Phone numbers
// and IP addresses are drawn again by PhoneAgain and IPAgain.
const (
	kindDistinct = "distinct" // a filler of a UNIQUE column
	kindBenchIP  = "bench-ip" // an IPv4 address of 198.18.0.0/15
)

// distinctLength is the characters of a distinct filler: 80 bits of the
// HMAC, so that two originals share one by chance almost never.
const distinctLength = 16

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
	v := tagEncoding.EncodeToString(s[:])[:distinctLength]
	if limit > 0 && len(v) > limit {
		v = v[:limit]
	}
	return v
}

// benchNet is the non-routable benchmarking range of RFC 2544, from
// which a UNIQUE column takes its IPv4 addresses once the 768 of the
// documentation ranges are taken (M-004 D-29).
var benchNet = netip.MustParsePrefix("198.18.0.0/15")

// BenchIP returns the n-th draw of an IPv4 address of 198.18.0.0/15 for
// orig, from the HMAC of orig, 0x00, and n, or an error when it does
// not fit limit characters (zero is no limit).
func (g *Generator) BenchIP(orig string, limit, n int) (string, error) {
	s := g.sum(kindBenchIP, orig+"\x00"+strconv.Itoa(n))
	base := benchNet.Addr().As4()
	var a [4]byte
	binary.BigEndian.PutUint32(a[:], binary.BigEndian.Uint32(base[:])|binary.BigEndian.Uint32(s[8:12])%(1<<(32-benchNet.Bits())))
	v := netip.AddrFrom4(a).String()
	if limit > 0 && len(v) > limit {
		return "", tooShort("an ip column", limit)
	}
	return v, nil
}
