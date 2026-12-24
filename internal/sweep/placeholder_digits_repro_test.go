package sweep_test

import (
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/pseudo"
)

// Q-019 F-13, F-14, and F-16 (Q-019.AC-01, D-20; risk: personal data stays
// in the output): a value in braces with a point between two digits, or
// with more than 5 digits, is no placeholder, so it is replaced under an
// email or IP hint: an IP address under a name with the word version or
// behind a letter, a phone number, a hash, and a GUID. No detector finds
// any of them.
func TestSweepReplacesAnAddressANumberOrAHashInBraces(t *testing.T) {
	s, gen := newSweeper(t, pseudo.Realistic, "digits in braces")
	versionIP := hintedName{"IP", "acme_ip_version", ipHint.check}
	for _, h := range []hintedName{emailHint, ipHint, versionIP} {
		for _, v := range []string{
			"{ip:93.184.216.34}", "{v93.184.216.34}", "{{v93.184.216.34}}", "{v1.2}",
			"{tel:3471234567}", "{p393471234567}", "{a123456}", "{{a1b2c3d4e5f6}}",
			"{f4dcc3b5aa765d61d8327deb882cf995}", "{A1B2C3D4-E5F6-4890-ABCD-EF1234567890}",
		} {
			checkReplaced(t, s, gen, h, v)
		}
		for _, v := range []string{"{a12345}", "{{field.1:2-3_4.b5}}", "{address.1.city}"} {
			checkKept(t, s, h, v)
		}
	}
}
