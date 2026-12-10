package pseudo_test

import (
	"fmt"
	"regexp"
	"strings"
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/pseudo"
)

// M-005.AC-02 (report D-29; risks: a pack misses data, and a UNIQUE
// column such as wc_rate_limits.rate_limit_key fails the import): the
// hash rule redraws every hex digit of a trailing run of 32 or more, in
// the same length and case, keeps the text before it, and keeps any
// other value; one hash gets one value after any text, and distinct
// hashes after one text get distinct values.
func TestHashRedrawsEveryDigitOfATrailingHashAndKeepsDistinctKeysDistinct(t *testing.T) {
	g := newGenerator(t, "m005 hash", pseudo.Realistic)
	md5 := "70f9add596561e9e62a198c34fb2a76c"
	sha := "2d459f9e8eb3f880e28a2b04c5749f4802511d3ecb07d83472ce9af6c7a60ebf"
	for _, c := range []struct {
		value, keep string // keep: the text before the hash, or the whole value when it has none
		hashed      bool
	}{
		{"store_api_request_" + md5, "store_api_request_", true},
		{"stock_notifications_signup_ip_" + sha, "stock_notifications_signup_ip_", true},
		{md5, "", true},
		{"key_" + strings.ToUpper(md5), "key_", true},
		{"bucket_" + "a1b2c3d4" + md5, "bucket_", true}, // a 40-digit run: no digit of it stays
		{"store_api_request_23", "store_api_request_23", false},
		{"short_" + md5[:31], "short_" + md5[:31], false},
		{md5 + "_x", md5 + "_x", false},
	} {
		got, ok, err := g.Hash(c.value)
		if err != nil || ok != c.hashed {
			t.Errorf("Hash(%q) = %q, %v, %v; want hashed %v", c.value, got, ok, err, c.hashed)
			continue
		}
		if !c.hashed {
			if got != c.value {
				t.Errorf("Hash(%q) = %q, want it kept", c.value, got)
			}
			continue
		}
		hash := c.value[len(c.keep):]
		alphabet := regexp.MustCompile(`^[0-9a-f]+$`)
		if hash == strings.ToUpper(hash) {
			alphabet = regexp.MustCompile(`^[0-9A-F]+$`)
		}
		rest, kept := strings.CutPrefix(got, c.keep)
		if !kept || len(rest) != len(hash) || !alphabet.MatchString(rest) {
			t.Errorf("Hash(%q) = %q, want %q and %d hex digits in the original's case", c.value, got, c.keep, len(hash))
		}
		for i := 0; i+8 <= len(hash); i += 8 {
			if strings.Contains(strings.ToLower(rest), strings.ToLower(hash[i:i+8])) {
				t.Errorf("Hash(%q) = %q still holds %q of the hash", c.value, got, hash[i:i+8])
			}
		}
	}

	a, _, _ := g.Hash("store_api_request_" + md5)
	b, _, _ := g.Hash("other_" + md5)
	if strings.TrimPrefix(a, "store_api_request_") != strings.TrimPrefix(b, "other_") {
		t.Errorf("one hash after two texts got %q and %q, want one value", a, b)
	}
	const n = 20000
	seen := make(map[string]string, n)
	for i := range n {
		orig := fmt.Sprintf("store_api_request_%032x", i)
		v, _, err := g.Hash(orig)
		if err != nil {
			t.Fatalf("Hash(%q): %v", orig, err)
		}
		if prev, dup := seen[v]; dup {
			t.Fatalf("Hash(%q) = Hash(%q) = %q, want distinct keys", orig, prev, v)
		}
		seen[v] = orig
	}
}
