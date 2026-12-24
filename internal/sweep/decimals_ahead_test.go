package sweep

import (
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/pseudo"
	"github.com/stefanoginella/wanonymizer/internal/testutil"
)

// Q-018 F-09 (M-009 D-01): a decimal of the phone form with one point is
// matched ahead by the workers, so the sweep in input order matches no
// window of its own. Each window that is matched goes into the phone
// cache, so the sweep adds none to it. Another decimal is matched only
// under a phone hint, which the workers do not know, and not ahead.
func TestDecimalsThatNeedThePhoneMatcherAreMatchedAhead(t *testing.T) {
	for _, tc := range []struct{ value, name string }{
		{"333-1234567", "acme_note"}, // a control: no decimal
		{"333.1234567", "acme_note"},
		{"43.3625659,333.1234567", "acme_note"},
		{"333.1234567", "acme_phone"},
	} {
		t.Run(tc.name+" "+tc.value, func(t *testing.T) {
			gen, err := pseudo.New(testutil.SeededReader("decimals ahead"), pseudo.Realistic, pseudo.LocaleEN)
			if err != nil {
				t.Fatal(err)
			}
			s := New(gen)
			matched := func() int {
				n := 0
				for i := range s.phones.shards {
					n += len(s.phones.shards[i].slots)
				}
				return n
			}
			a := NewAhead()
			s.Detect(a, []byte(tc.value))
			s.UseAhead(a, nil)
			before := matched()
			if got, _ := s.Value(tc.value, tc.name, 0); got == tc.value {
				t.Fatalf("Value(%q, %q) stays, want it replaced", tc.value, tc.name)
			}
			if n := matched() - before; n != 0 {
				t.Errorf("the sweep of %q at %q matched %d phone windows itself, want 0: the workers match them", tc.value, tc.name, n)
			}
		})
	}
}
