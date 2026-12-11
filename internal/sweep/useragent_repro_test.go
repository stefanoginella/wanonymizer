package sweep_test

import (
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/pseudo"
)

// F-14: a four-part version number inside text (a browser user agent)
// stays unchanged (M-004.AC-02).
func TestUserAgentVersionKept(t *testing.T) {
	s, _ := newSweeper(t, pseudo.Realistic, "f14")
	for _, v := range []string{
		"Chrome/131.0.0.0",
		"Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/131.0.0.0 Safari/537.36",
	} {
		if got, c := s.Value(v, "entry_value", 0); got != v {
			t.Errorf("%q: got %q, %+v; want it as it is", v, got, c)
		}
	}
}
