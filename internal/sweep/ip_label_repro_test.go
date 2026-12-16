package sweep

import "testing"

// A public IPv6 right after a label and a colon is a public address
// (AC-02) and gets a span, as it does after "IP: ".
func TestIPv6AfterLabelColonIsFound(t *testing.T) {
	for _, v := range []string{
		"IP: 2606:4700::1111",
		"IP:2606:4700::1111",
		"IPv6:2606:4700::1111",
		"Client IP:2a00:1450:4001:82a::200e",
	} {
		spans := ipSpans(v, 0, v, "notes")
		if len(spans) != 1 {
			t.Errorf("ipSpans(%q) = %v, want one IP span", v, spans)
		}
	}
}
