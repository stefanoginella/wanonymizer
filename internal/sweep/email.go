package sweep

import (
	"regexp"
	"strings"
)

// emailPattern is an email address: a local part, an @, and a domain of
// labels ending in a top-level domain of letters.
const (
	emailPattern  = `[A-Za-z0-9._%+\-]+@` + domainPattern
	domainPattern = `(?:[A-Za-z0-9](?:[A-Za-z0-9\-]{0,61}[A-Za-z0-9])?\.)+[A-Za-z]{2,63}`
)

var (
	reEmail = regexp.MustCompile(emailPattern)
	// reDomain is a domain at the start of a text.
	reDomain = regexp.MustCompile(`^` + domainPattern)
	// reRetina is the domain that the name of a high-density image
	// gives after its @, such as photo@2x.png: no address. Only an image
	// type counts, so that an address at 10x.vc stays an address.
	reRetina = regexp.MustCompile(`^[0-9]+(?:\.[0-9]+)?x\.(?:png|jpe?g|gif|webp|avif|svg|bmp|ico|tiff?|heic)$`)
)

// reservedDomains are the domains of RFC 2606 whose addresses the sweep
// keeps (D-10), each with its subdomains.
var reservedDomains = [...]string{"example.com", "example.net", "example.org", "test", "example", "invalid", "localhost"}

// emailSpans returns the email addresses of part, at their offsets plus
// base, but those at a reserved domain (D-10).
func emailSpans(part string, base int) []span {
	return addressSpans(part, base, eachAddress)
}

// encodedEmailSpans is emailSpans for the addresses whose @ is
// percent-encoded (Q-020.AC-06).
func encodedEmailSpans(part string, base int) []span {
	return addressSpans(part, base, eachEncodedAddress)
}

// addressSpans returns the addresses that each finds in part, as
// emailSpans does.
func addressSpans(part string, base int, each func(string, func(s, e int, domain string))) []span {
	var out []span
	each(part, func(s, e int, domain string) {
		if !reservedDomain(domain) {
			out = append(out, span{start: base + s, end: base + e, kind: kindEmail})
		}
	})
	return out
}

// Addresses returns the start and end offsets of each email address in
// text, those at a reserved domain included: the addresses that the
// emails-in-text rule replaces (M-008 D-16), where the sweep keeps a
// reserved one (D-10). The name of a high-density image (photo@2x.png)
// is no address.
func Addresses(text string) [][2]int {
	var out [][2]int
	eachAddress(text, func(s, e int, _ string) {
		out = append(out, [2]int{s, e})
	})
	return out
}

// eachAddress calls f with the start and end offsets of each email
// address in text and its domain in lower case, in order; a local part
// keeps no leading dot, and the name of a high-density image is no
// address.
func eachAddress(text string, f func(s, e int, domain string)) {
	if !strings.Contains(text, "@") {
		return
	}
	for _, loc := range reEmail.FindAllStringIndex(text, -1) {
		s, e := loc[0], loc[1]
		for s < e && text[s] == '.' {
			s++
		}
		at := strings.IndexByte(text[s:e], '@')
		if at <= 0 {
			continue
		}
		domain := strings.ToLower(text[s+at+1 : e])
		if reRetina.MatchString(domain) {
			continue
		}
		f(s, e, domain)
	}
}

// eachEncodedAddress is eachAddress for the addresses whose @ is
// percent-encoded, as %40, or as %2540 in a link inside a link. A character
// of the local part can be encoded too (%2B for +), and a dot or a hyphen
// of the domain. The escape of any other character, such as %3D, is no part
// of the address. In jane@corp.it%40host.it the address is the one with the
// plain @, which eachAddress finds.
func eachEncodedAddress(text string, f func(s, e int, domain string)) {
	if !holdsEncodedAt(text) {
		return
	}
	local := -1    // the start of the local part that is read, -1 for none
	plain := false // the local part comes after the plain @ of an address
	for i := 0; i < len(text); {
		b, n := unescapedByte(text, i)
		start := i
		i += n
		switch {
		case isLocal(b):
			if local < 0 && b != '.' {
				local = start
			}
			continue
		case b != '@' || local < 0:
		case n == 1:
			local, plain = -1, true
			continue
		case plain && domainAt(text, local) > local:
			// The domain of jane@corp.it, and no name of its own.
		default:
			end := domainAt(text, i)
			domain := strings.ToLower(unescape(text[i:end]))
			if domain != "" && !reRetina.MatchString(domain) {
				i = end
				f(local, i, domain)
			}
		}
		local, plain = -1, false
	}
}

// domainAt returns the end of the domain that starts at text[i], its dots
// and hyphens maybe percent-encoded, and i for none.
func domainAt(text string, i int) int {
	var domain []byte
	at := i
	for at < len(text) {
		b, n := unescapedByte(text, at)
		if !isAlnum(rune(b)) && b != '.' && b != '-' {
			break
		}
		domain = append(domain, b)
		at += n
	}
	at = i
	for range len(reDomain.Find(domain)) {
		_, n := unescapedByte(text, at)
		at += n
	}
	return at
}

// unescapedByte returns the byte at v[i], decoded where a percent escape
// writes it, and the bytes that write it.
func unescapedByte(v string, i int) (b byte, n int) {
	if b, _, n = percentByte(v, i); n > 0 {
		return b, n
	}
	return v[i], 1
}

// unescape returns v with its percent escapes decoded.
func unescape(v string) string {
	if !strings.Contains(v, "%") {
		return v
	}
	out := make([]byte, 0, len(v))
	for i := 0; i < len(v); {
		b, n := unescapedByte(v, i)
		out = append(out, b)
		i += n
	}
	return string(out)
}

// isLocal reports whether b is a character of the local part of reEmail.
func isLocal(b byte) bool {
	return isAlnum(rune(b)) || strings.IndexByte("._%+-", b) >= 0
}

// holdsEncodedAt reports whether v can hold a percent-encoded @. It costs a
// value without one two searches at most.
func holdsEncodedAt(v string) bool {
	return strings.Contains(v, "%40") || strings.Contains(v, "2540") && strings.Contains(v, "%25")
}

// decodeAddress returns v, an address or a value that holds one, with its
// percent escapes decoded, and the text that writes its first @, such as
// %40. ok is false when v holds an @ as it is, or none.
func decodeAddress(v string) (addr, at string, ok bool) {
	if !holdsEncodedAt(v) || strings.Contains(v, "@") {
		return "", "", false
	}
	for i := 0; i < len(v); {
		b, n := unescapedByte(v, i)
		if b == '@' {
			return unescape(v), v[i : i+n], true
		}
		i += n
	}
	return "", "", false
}

// writeAt returns the replacement that draw gives in a number of characters
// (0 for no limit), with its @ written as at, in limit characters. It is
// empty when at leaves no room.
func writeAt(at string, limit int, draw func(limit int) string) string {
	if limit > 0 {
		if limit -= len(at) - len("@"); limit <= 0 {
			return ""
		}
	}
	return strings.Replace(draw(limit), "@", at, 1)
}

// reservedDomain reports whether a lower-case domain is a reserved one
// or a subdomain of one.
func reservedDomain(domain string) bool {
	for _, r := range reservedDomains {
		if domain == r || strings.HasSuffix(domain, "."+r) {
			return true
		}
	}
	return false
}
