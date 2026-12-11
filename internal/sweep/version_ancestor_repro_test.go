package sweep_test

import (
	"strings"
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/pseudo"
	"github.com/stefanoginella/wanonymizer/internal/sweep"
)

// A public IPv4 in a field named client inside a value under a name that
// holds version is a visitor address, not a version number (AC-02).
func TestSweepReplacesIPUnderVersionAncestor(t *testing.T) {
	s, _ := newSweeper(t, pseudo.Realistic, "repro")
	ctl, _ := s.Sweep("81.2.69.142", sweep.Field{Path: []string{"acme_info", "client"}})
	got, c := s.Sweep("81.2.69.142", sweep.Field{Path: []string{"acme_version_info", "client"}})
	t.Logf("control (acme_info/client): %q", ctl)
	if strings.Contains(got, "81.2.69.142") || c.IP != 1 {
		t.Errorf("under acme_version_info/client: %q, %+v; want 81.2.69.142 replaced", got, c)
	}
}
