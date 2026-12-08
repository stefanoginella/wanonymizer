package dump_test

import (
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/dump"
)

// M-010 D-03: a row value with a _charset introducer is read in the
// introducer's charset, whatever the connection's; one without, in the
// connection's.
func TestTokenCharsetIsTheIntroducers(t *testing.T) {
	for _, c := range []struct {
		raw        string
		conn, want dump.Charset
	}{
		{"_utf8mb4'Zoé'", dump.CharsetLatin1, dump.CharsetUTF8},
		{"_utf8mb3'Zoé'", dump.CharsetOther, dump.CharsetUTF8},
		{"_utf8 'Zoé'", dump.CharsetLatin1, dump.CharsetUTF8},
		{"_latin1'Zo\xe9'", dump.CharsetUTF8, dump.CharsetLatin1},
		{"_binary'Zoe'", dump.CharsetUTF8, dump.CharsetOther},
		{"_binary'Zoe'", dump.CharsetLatin1, dump.CharsetOther},
		{"'Zoé'", dump.CharsetUTF8, dump.CharsetUTF8},
		{"'Zo\xe9'", dump.CharsetLatin1, dump.CharsetLatin1},
		{"'Zoe'", dump.CharsetOther, dump.CharsetOther},
	} {
		tok := dump.Token{Type: dump.TokString, Raw: []byte(c.raw)}
		if got := tok.Charset(c.conn); got != c.want {
			t.Errorf("Token(%q).Charset(%v) = %v, want %v", c.raw, c.conn, got, c.want)
		}
	}
}
