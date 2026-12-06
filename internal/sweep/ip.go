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

// docPrefixes are the documentation ranges (RFC 5737, RFC 3849): the
// replacements of M-003 D-07, kept as they are.
var docPrefixes = [...]netip.Prefix{
	netip.MustParsePrefix("192.0.2.0/24"),
	netip.MustParsePrefix("198.51.100.0/24"),
	netip.MustParsePrefix("203.0.113.0/24"),
	netip.MustParsePrefix("2001:db8::/32"),
}

// ipSpans returns the public IP addresses of part (D-07), a part of
// value at offset base. An IPv4 address inside an IPv6 one is part of
// it. A dotted quad after a letter or a digit (v1.2.3.4), or with more
// dotted numbers around it, is no address; nor is any dotted quad when
// version is true: under a name that holds version, which names a
// version number.
func ipSpans(part string, base int, value string, version bool) []span {
	var out []span
	if strings.Count(part, ":") >= 2 {
		for _, loc := range reIP6.FindAllStringIndex(part, -1) {
			s, e := base+loc[0], base+loc[1]
			if e-s > 2 && value[e-1] == ':' && value[e-2] != ':' {
				e-- // a colon after the address, as in "from ::1: ..."
			}
			if !alnumAt(value, s-1) && !alnumAt(value, e) && public(value[s:e], false) {
				out = append(out, span{start: s, end: e, kind: kindIP})
			}
		}
	}
	if strings.Count(part, ".") < 3 || version {
		return out
	}
	six := len(out)
	for _, loc := range reIP4.FindAllStringIndex(part, -1) {
		s, e := base+loc[0], base+loc[1]
		if slices.ContainsFunc(out[:six], func(sp span) bool { return s < sp.end && sp.start < e }) {
			continue
		}
		before := alnumAt(value, s-1) || s > 0 && value[s-1] == '.'
		after := alnumAt(value, e) || e < len(value) && value[e] == '.' && digitAt(value, e+1)
		if !before && !after && public(value[s:e], true) {
			out = append(out, span{start: s, end: e, kind: kindIP})
		}
	}
	slices.SortFunc(out, func(a, b span) int { return a.start - b.start })
	return out
}

// public reports whether v is an IP address (IPv4 when four is true,
// else IPv6) that names a host on the internet: no loopback, private,
// link-local, multicast, unspecified, or documentation address (D-07).
func public(v string, four bool) bool {
	a, err := netip.ParseAddr(v)
	if err != nil || a.Is4() != four {
		return false
	}
	a = a.Unmap()
	if !a.IsGlobalUnicast() || a.IsPrivate() {
		return false
	}
	for _, p := range docPrefixes {
		if p.Contains(a) {
			return false
		}
	}
	return true
}

// alnumAt reports whether v holds an ASCII letter or digit at i.
func alnumAt(v string, i int) bool {
	return i >= 0 && i < len(v) && (isLetter(v[i]) || isDigit(v[i]))
}

// digitAt reports whether v holds an ASCII digit at i.
func digitAt(v string, i int) bool {
	return i >= 0 && i < len(v) && isDigit(v[i])
}

// versionPath reports whether a name of path holds version.
func versionPath(path []string) bool {
	for _, name := range path {
		if strings.Contains(strings.ToLower(name), "version") {
			return true
		}
	}
	return false
}
