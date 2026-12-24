package sweep_test

import (
	"strings"
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/pseudo"
	"github.com/stefanoginella/wanonymizer/internal/sweep"
)

// Q-019.AC-02 (risk: personal data stays in the output): the names of
// address headers of the sweep are those of docs/sweep.md, each once, and
// each stays under an IP hint. None has the 4 bytes of an IPv4 address,
// and none of 16 bytes is an address of 2000::/3, the public IPv6 range.
func TestTheAddressHeadersAreThoseOfTheDocsAndNoRawAddress(t *testing.T) {
	names := sweep.AddressHeaderNames()
	checkDocsList(t, "Names of address headers", names)
	s, _ := newSweeper(t, pseudo.Realistic, "docs address headers")
	for _, n := range names {
		if len(n) == 4 || len(n) == 16 && n[0]>>5 == 1 {
			t.Errorf("the address header %q has the bytes of a public IP address", n)
		}
		checkKept(t, s, ipHint, n)
	}
}

// Q-019.AC-02 (D-18): under an IP hint, a name of $_SERVER stays when it
// has the form of a request header's there: HTTP_, a capital letter, and
// then only capital letters, digits, and _. One in which a detector finds a
// phone number, and each other form, is replaced, and so is the name under
// an email hint.
func TestSweepKeepsEachRequestHeaderNameOfPHPUnderAnIPHint(t *testing.T) {
	s, gen := newSweeper(t, pseudo.Realistic, "request header names of PHP")
	for _, v := range []string{"HTTP_X_REAL_IP", "HTTP_X_ACME_IP2", "HTTP_X"} {
		checkKept(t, s, ipHint, v)
		checkReplaced(t, s, gen, emailHint, v)
	}
	for _, v := range []string{
		"HTTP_X_00393471234567", "HTTP_", "HTTP_1X", "HTTP__X", "HTTP_X_Real", "HTTP_X IP", "HTTP_X.IP", "HTTP_X\u00c0",
		"HTTPS_X_IP", "X_HTTP_IP", "HTTP_X_IP\n", "SERVER_ADDR",
	} {
		checkReplaced(t, s, gen, ipHint, v)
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
