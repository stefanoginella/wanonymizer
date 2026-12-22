package sweep_test

import (
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/pseudo"
	"github.com/stefanoginella/wanonymizer/internal/sweep"
)

// M-004 F-29: AC-02 keeps hex digests inside longer text; a provider word
// before a SHA-1 digest must not make it a token.
func TestF29SweepKeepsAHexDigestAfterAProviderWord(t *testing.T) {
	s, _ := newSweeper(t, pseudo.Realistic, "f29")
	for _, text := range []string{
		"Bitly link checksum (sha1, access log): da39a3ee5e6b4b0d3255bfef95601890afd80709",
		"amplitude event key hash d41d8cd98f00b204e9800998ecf8427e",
	} {
		if got, c := s.Value(text, "", 0); got != text || c != (sweep.Counts{}) {
			t.Errorf("Value(%q) = %q, %+v; want it as it is", text, got, c)
		}
	}
}
