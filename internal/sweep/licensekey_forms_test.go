package sweep_test

import (
	"strings"
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/pseudo"
)

// Q-020 F-27, F-39: which dates, numbers, links, and paths under a license
// name are no key, and which keys look like one of them.
func TestSweepTellsAKeyFromADateALinkAndAPath(t *testing.T) {
	var emptied, kept []hintedField
	for _, v := range []string{
		"/ScnryQ7f3a9c2e/51d8b604+A=", "scnry7f3a.9c2e/51d8", "ScnryQ7f3a.Ab/9c2e51d8", "Scnry-Dec-31-2026",
	} {
		emptied = append(emptied, hintedField{[]string{"acme_license"}, v})
	}
	for _, v := range []string{
		// Dates with the name of a month, and dates with a time.
		"Dec-31-2026", "2026-Dec-31", "31-Dec-2026", "December-31-2026", "31.december.2026",
		"2026/12/31-23:59", "2026-12-31,23:59:59", "31.12.2026_23:59:59", "2026/12/31T23:59:59", "23:59:59.000000Z",
		"1,234,567,890.12", "éèêëàâ1", // 7 characters in 13 bytes
		// Links and paths.
		"kcnry-shop.it/license/7f3a9c2e", "kcnry-shop.it:8443/7f3a9c2e", `https:\/\/kcnry-shop.it\/7f3a9c2e`, `kcnry-shop.it\/7f3a9c2e`,
		"https%253A%252F%252Fkcnry-shop.it%252F7f3a9c2e", "kcnry-shop.it%2F7f3a9c2e", "/my-account/licenses/page2", `\/my-account\/page_2\/`,
	} {
		kept = append(kept, hintedField{[]string{"acme_license"}, v})
	}
	checkHintedFields(t, emptied, kept)
}

// Q-020 (review, Low): an email address under a license name is no key: it
// gets its replacement.
func TestSweepReplacesAnEmailUnderALicenseName(t *testing.T) {
	s, gen := newSweeper(t, pseudo.Realistic, "license emails")
	want := emailRule(t, gen, "scnry.jane77@mail.it")
	for in, want := range map[string]string{
		"scnry.jane77@mail.it": want, "scnry.jane77%40mail.it": strings.Replace(want, "@", "%40", 1),
	} {
		if got, n := s.Value(in, "acme_license", 0); got != want || n.Email != 1 {
			t.Errorf("%q: %q, %+v; want %q, one email", in, got, n, want)
		}
	}
}
