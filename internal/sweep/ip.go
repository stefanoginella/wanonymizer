package sweep

import (
	"net/netip"
	"regexp"
	"slices"
	"strings"
)

var (
	// reIP4 is a dotted quad; ipSpans checks its bounds and value.
	reIP4 = regexp.MustCompile(`[0-9]{1,3}(?:\.[0-9]{1,3}){3}`)
	// reIP6 is a run of hex groups with two colons or more, with an
	// optional IPv4 tail; ipSpans parses it.
	reIP6 = regexp.MustCompile(`[0-9A-Fa-f]{0,4}(?::[0-9A-Fa-f]{0,4}){2,7}(?:\.[0-9]{1,3}){0,3}`)
)

// keptPrefixes are the ranges of the replacements, kept as they are so
// that a run on an output keeps its addresses: 240.0.0.0/4 (M-010 D-01,
// D-08), and the documentation ranges (RFC 5737, RFC 3849) of M-003
// D-07.
var keptPrefixes = [...]netip.Prefix{
	netip.MustParsePrefix("240.0.0.0/4"),
	netip.MustParsePrefix("192.0.2.0/24"),
	netip.MustParsePrefix("198.51.100.0/24"),
	netip.MustParsePrefix("203.0.113.0/24"),
	netip.MustParsePrefix("2001:db8::/32"),
}

// ipSpans returns the public IP addresses of part (D-07), a part of
// value at offset base, as addrSpans finds them.
func ipSpans(part string, base int, value, name string) []span {
	return addrSpans(part, base, value, name, public)
}

// addrSpans returns the IP addresses of part for which want reports
// true, a part of value at offset base: those in their plain form
// (plainSpans), and those that a host name holds with hyphens
// (hostSpans).
//
// One of each kind can share a number, as the 81 of
// 1-2-3-81.2.69.142.example.net, which is the last one of an address with
// hyphens and the first one of a plain address. The span of the plain
// address then holds the number, and the span of the other one its other
// numbers only (span.whole; Q-021 F-61).
func addrSpans(part string, base int, value, name string, want func(v string, four bool) bool) []span {
	plain, hosts := plainSpans(part, base, value, name, want), hostSpans(part, base, value, want)
	if len(hosts) == 0 {
		return plain
	}
	j := 0 // the first plain span that can share a number with the next one of hosts
	for i := range hosts {
		h := &hosts[i]
		for j < len(plain) && plain[j].end <= h.start {
			j++
		}
		whole := [2]int{h.start, h.end}
		for k := j; k < len(plain) && plain[k].start < whole[1]; k++ {
			p := &plain[k]
			h.whole, p.whole = whole, [2]int{p.start, p.end}
			if p.start <= whole[0] {
				h.start = p.end
			} else {
				h.end = p.start
			}
		}
	}
	out := append(plain, hosts...)
	slices.SortFunc(out, func(a, b span) int { return a.start - b.start })
	return out
}

// plainSpans returns the IP addresses of part, written with dots or
// colons, for which want reports true. An IPv4 address inside an IPv6
// one is part of it. A dotted quad after a letter or a digit (v1.2.3.4),
// after a product name and a slash (Chrome/131.0.0.0, as a user agent
// writes a version; see product), or with more dotted numbers around
// it, is no address; nor is any dotted quad under a name that holds the
// word version, which names a version number.
//
// An IPv6 candidate that starts right after a letter or a digit, as in
// IP:2606:4700::1111 where the candidate takes the label's colon or
// last letters, is tried again from the next byte.
func plainSpans(part string, base int, value, name string, want func(v string, four bool) bool) []span {
	var out []span
	if strings.Count(part, ":") >= 2 {
		for at := 0; at < len(part); {
			loc := reIP6.FindStringIndex(part[at:])
			if loc == nil {
				break
			}
			s, e := base+at+loc[0], base+at+loc[1]
			if e-s > 2 && value[e-1] == ':' && value[e-2] != ':' {
				e-- // a colon after the address, as in "from ::1: ..."
			}
			if !alnumAt(value, e) && want(value[s:e], false) && !alnumAt(value, s-1) {
				out = append(out, span{start: s, end: e, kind: kindIP})
				at = e - base
				continue
			}
			if alnumAt(value, s-1) || value[s] == ':' {
				at = s - base + 1 // a candidate glued to a label: try from the next byte
				continue
			}
			at += max(loc[1], 1)
		}
	}
	if strings.Count(part, ".") < 3 || isVersionName(name) {
		return out
	}
	six := len(out)
	j := 0 // the first IPv6 span that may overlap the next dotted quad
	for _, loc := range reIP4.FindAllStringIndex(part, -1) {
		s, e := base+loc[0], base+loc[1]
		for j < six && out[j].end <= s {
			j++
		}
		if j < six && out[j].start < e {
			continue
		}
		before := alnumAt(value, s-1) || s > 0 && value[s-1] == '.' || product(value, s)
		after := alnumAt(value, e) || e < len(value) && value[e] == '.' && digitAt(value, e+1)
		if !before && !after && want(value[s:e], true) {
			out = append(out, span{start: s, end: e, kind: kindIP})
		}
	}
	slices.SortFunc(out, func(a, b span) int { return a.start - b.start })
	return out
}

// public reports whether v is an IP address (IPv4 when four is true,
// else IPv6) that names a host on the internet: no loopback, private,
// link-local, multicast, or unspecified address, and none of
// keptPrefixes (D-07; M-010 D-08).
func public(v string, four bool) bool {
	a, ok := parseIP(v, four)
	if !ok || !a.IsGlobalUnicast() || a.IsPrivate() {
		return false
	}
	return !inKept(a)
}

// kept reports whether v is an IP address (IPv4 when four is true, else
// IPv6) of keptPrefixes.
func kept(v string, four bool) bool {
	a, ok := parseIP(v, four)
	return ok && inKept(a)
}

// parseIP returns v as an IP address of the family that four names,
// with an IPv4-mapped IPv6 address unmapped.
func parseIP(v string, four bool) (netip.Addr, bool) {
	a, err := netip.ParseAddr(v)
	if err != nil || a.Is4() != four {
		return netip.Addr{}, false
	}
	return a.Unmap(), true
}

// inKept reports whether a is an address of keptPrefixes.
func inKept(a netip.Addr) bool {
	for _, p := range keptPrefixes {
		if p.Contains(a) {
			return true
		}
	}
	return false
}

// product reports whether a slash at s-1 ends a product token of a
// user agent, as in Chrome/131.0.0.0: a run of ASCII letters, digits,
// - and _ with a letter in it, at the start of v or after a byte that
// is not . / : or @, so that a host or a path of a URL
// (https://ipinfo.io/81.2.69.143) is no product.
func product(v string, s int) bool {
	if s < 2 || v[s-1] != '/' {
		return false
	}
	i, letter := s-1, false
	for i > 0 && (alnumAt(v, i-1) || v[i-1] == '-' || v[i-1] == '_') {
		i--
		letter = letter || isLetter(v[i])
	}
	return letter && (i == 0 || !strings.ContainsRune("./:@", rune(v[i-1])))
}

// alnumAt reports whether v holds an ASCII letter or digit at i.
func alnumAt(v string, i int) bool {
	return i >= 0 && i < len(v) && (isLetter(v[i]) || isDigit(v[i]))
}

// digitAt reports whether v holds an ASCII digit at i.
func digitAt(v string, i int) bool {
	return i >= 0 && i < len(v) && isDigit(v[i])
}

// versionName returns the value's own name (ownName) when it holds the
// word version (db_version, dbVersion), or "". A name around it does not
// count, so that a client address under acme_version_info stays one.
func versionName(path []string) string {
	if name := ownName(path); isVersionName(name) {
		return name
	}
	return ""
}

// ownName returns the value's own name: the last name of path past the
// integer keys of the lists that hold it, or "".
func ownName(path []string) string {
	for _, name := range slices.Backward(path) {
		if name == "" || digitCount(name) != len(name) {
			return name
		}
	}
	return ""
}

// isVersionName reports whether name holds version or versions as a
// whole word (see words), so that conversion_log does not.
func isVersionName(name string) bool {
	return slices.ContainsFunc(words(name), func(w string) bool { return w == "version" || w == "versions" })
}
