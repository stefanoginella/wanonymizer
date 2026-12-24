package sweep

import (
	"regexp"
	"strings"
)

// reEmail is an email address: a local part, an @, and a domain of
// labels ending in a top-level domain of letters.
var reEmail = regexp.MustCompile(`[A-Za-z0-9._%+\-]+@(?:[A-Za-z0-9](?:[A-Za-z0-9\-]{0,61}[A-Za-z0-9])?\.)+[A-Za-z]{2,63}`)

// reservedDomains are the domains of RFC 2606 whose addresses the sweep
// keeps (D-10), each with its subdomains.
var reservedDomains = [...]string{"example.com", "example.net", "example.org", "test", "example", "invalid", "localhost"}

// emailSpans returns the email addresses of part, at their offsets plus
// base, but those at a reserved domain (D-10).
func emailSpans(part string, base int) []span {
	var out []span
	eachAddress(part, false, func(s, e int, domain string) {
		if !reservedDomain(domain) {
			out = append(out, span{start: base + s, end: base + e, kind: kindEmail})
		}
	})
	return out
}

// Addresses returns the start and end offsets of each email address in
// text, those at a reserved domain included: the addresses that the
// emails-in-text rule replaces (M-008 D-16), where the sweep keeps a
// reserved one (D-10). The name of a high-density image (photo@2x.png,
// photo@2x-300x300.png) is no address.
func Addresses(text string) [][2]int {
	var out [][2]int
	eachAddress(text, false, func(s, e int, _ string) {
		out = append(out, [2]int{s, e})
	})
	return out
}

// eachAddress calls f with the start and end offsets of each email
// address in text and its domain in lower case, in order; a local part
// keeps no leading dot. The name of a high-density image is no address:
// with images, f gets these names, and no address.
func eachAddress(text string, images bool, f func(s, e int, domain string)) {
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
		if (e-s <= maxName && reDensity.MatchString(domain)) == images {
			f(s, e, domain)
		}
	}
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
