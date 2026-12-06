package sweep

import (
	"regexp"
	"strings"
)

var (
	// reEmail is an email address: a local part, an @, and a domain of
	// labels ending in a top-level domain of letters.
	reEmail = regexp.MustCompile(`[A-Za-z0-9._%+\-]+@(?:[A-Za-z0-9](?:[A-Za-z0-9\-]{0,61}[A-Za-z0-9])?\.)+[A-Za-z]{2,63}`)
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
	if !strings.Contains(part, "@") {
		return nil
	}
	var out []span
	for _, loc := range reEmail.FindAllStringIndex(part, -1) {
		s, e := loc[0], loc[1]
		for s < e && part[s] == '.' {
			s++
		}
		at := strings.IndexByte(part[s:e], '@')
		if at <= 0 {
			continue
		}
		domain := strings.ToLower(part[s+at+1 : e])
		if reservedDomain(domain) || reRetina.MatchString(domain) {
			continue
		}
		out = append(out, span{start: base + s, end: base + e, kind: kindEmail})
	}
	return out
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
