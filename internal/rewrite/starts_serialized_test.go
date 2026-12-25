package rewrite_test

import (
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/rewrite"
)

// Q-021.AC-06 (D-07, Q-021 F-53): the start of a serialized value needs a
// number, so a text such as a::{ or s::"note is not one, and the sweep does
// not empty it.
func TestTheStartOfASerializedValueNeedsItsNumber(t *testing.T) {
	for v, want := range map[string]bool{
		`a:5:{`: true, `O:8:"`: true, `C:8:"`: true, "\r\n s:12:\"note": true, `N;`: true, `d:1.2.3;`: true,
		`a::{`: false, `s::"note`: false, `O::"note"`: false, `a:5{`: false, `a:x:{`: false, `b:1:{`: false,
	} {
		if got := rewrite.MaybeSerialized([]byte(v)); got != want {
			t.Errorf("MaybeSerialized(%q) = %v, want %v", v, got, want)
		}
	}
}
