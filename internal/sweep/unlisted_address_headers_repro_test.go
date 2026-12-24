package sweep_test

import (
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/pseudo"
	"github.com/stefanoginella/wanonymizer/internal/sweep"
)

// Q-019 F-01 (Q-019.AC-02): the name of a server variable or a request
// header that carries the visitor's address stays as it is under an IP
// hint, also when it is not one of the most common names: Patchstack and
// Solid Security store the first key of $_SERVER that holds the address.
func TestSweepKeepsLessCommonAddressHeaderNamesUnderAnIPHint(t *testing.T) {
	s, _ := newSweeper(t, pseudo.Realistic, "less common address headers")
	paths := [][]string{
		{"patchstack_firewall_ip_header"},
		{"itsec-storage", "security-check-pro", "ip_header", "name"},
	}
	for _, v := range []string{
		"HTTP_X_REAL_IP", // the control: a name on the list
		"HTTP_X_ORIGINAL_FORWARDED_FOR", "HTTP_FLY_CLIENT_IP", "HTTP_X_VERCEL_FORWARDED_FOR",
		"HTTP_X_AZURE_SOCKETIP", "HTTP_DO_CONNECTING_IP", "HTTP_X_SP_FORWARDED_IP",
		"SUCURI_RIP",
	} {
		for _, path := range paths {
			if got, c := s.Sweep(v, sweep.Field{Path: path}); got != v || c != (sweep.Counts{}) {
				t.Errorf("%q at %v: %q, %+v; want it as it is, nothing counted", v, path, got, c)
			}
		}
	}
}
