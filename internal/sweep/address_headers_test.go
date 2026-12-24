package sweep_test

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/pseudo"
	"github.com/stefanoginella/wanonymizer/internal/sweep"
	"github.com/stefanoginella/wanonymizer/internal/testutil"
)

// Q-019.AC-02 (risk: personal data stays in the output): the names of
// address headers of the sweep are those of docs/sweep.md, each once, and
// each stays under an IP hint. None has the 4 bytes of an IPv4 address,
// and none of 16 bytes is an address of 2000::/3, the public IPv6 range.
func TestTheAddressHeadersAreThoseOfTheDocsAndNoRawAddress(t *testing.T) {
	page, err := os.ReadFile(filepath.Join("..", "..", "docs", "sweep.md"))
	if err != nil {
		t.Fatal(err)
	}
	names := slices.Sorted(slices.Values(sweep.AddressHeaderNames()))
	listed := slices.Sorted(slices.Values(testutil.DocsList(page, "Names of address headers")))
	if !slices.Equal(names, listed) {
		t.Errorf("the address headers of docs/sweep.md %q differ from the sweep's %q", listed, names)
	}
	s, _ := newSweeper(t, pseudo.Realistic, "docs address headers")
	for i, n := range names {
		if i > 0 && names[i-1] == n {
			t.Errorf("the address header %q is listed twice", n)
		}
		if len(n) == 4 || len(n) == 16 && n[0]>>5 == 1 {
			t.Errorf("the address header %q has the bytes of a public IP address", n)
		}
		checkKept(t, s, ipHint, n)
	}
}

// Q-019.AC-02, edge: a header's name has no case, so each case form of it
// stays under an IP hint. A name of $_SERVER stays only as PHP writes it,
// and a name in a mix of the two forms, or with a letter outside ASCII
// whose lower case is an ASCII one, is replaced.
func TestSweepComparesOnlyAHeaderNameWithoutCaseUnderAnIPHint(t *testing.T) {
	s, gen := newSweeper(t, pseudo.Realistic, "address header case")
	for _, v := range []string{"x-real-ip", "X-REAL-IP", "x-Forwarded-FOR", "cf-connecting-ip"} {
		checkKept(t, s, ipHint, v)
	}
	for _, v := range []string{
		"remote_addr", "Remote_Addr", "Remote-Addr", "http_x_real_ip", "X_Real_IP", "HTTP-X-Real-IP", "HTTP_X-Real-IP",
		strings.Replace("X-Real-IP", "I", "\u0130", 1),
	} {
		checkReplaced(t, s, gen, ipHint, v)
	}
}
