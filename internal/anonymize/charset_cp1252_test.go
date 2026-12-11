package anonymize

import (
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/dump"
)

// M-010.AC-03 (risk: a rewritten value breaks the dump: a charset): a
// letter that MySQL's latin1 holds in the bytes 0x80 to 0x9F, where
// cp1252 differs from ISO 8859-1, is written as its cp1252 byte.
func TestNameInLatin1WritesTheCP1252HighBytes(t *testing.T) {
	for _, c := range []struct {
		name, want string
	}{
		{"Œ", "\x8c"},
		{"œ", "\x9c"},
		{"Š", "\x8a"},
		{"Ž", "\x8e"},
		{"Ÿ", "\x9f"},
		{"€", "\x80"},
		{"Cœur", "C\x9cur"},
	} {
		if got := nameIn(c.name, dump.CharsetLatin1, 0); got != c.want {
			t.Errorf("nameIn(%q, latin1) = %q, want %q", c.name, got, c.want)
		}
	}
}
