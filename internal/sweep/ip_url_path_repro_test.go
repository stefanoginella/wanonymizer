package sweep

import "testing"

// A public IPv4 in a URL path after a host and a slash is a public
// address (AC-02), not a user agent's version, and gets a span.
func TestIPv4InURLPathIsFound(t *testing.T) {
	for _, v := range []string{
		"https://ipinfo.io/81.2.69.143",
		"lookup: https://ipinfo.io/81.2.69.143/json",
		"https://whois.example.com/8.8.8.8",
	} {
		spans := ipSpans(v, 0, v, "notes")
		if len(spans) != 1 {
			t.Errorf("ipSpans(%q) = %v, want one IP span", v, spans)
		}
	}
}
