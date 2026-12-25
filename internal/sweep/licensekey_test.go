package sweep_test

import (
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/pseudo"
	"github.com/stefanoginella/wanonymizer/internal/sweep"
)

// Q-020.AC-04 (D-02), edges: where a license name and the name key count,
// with a list, an integer key, an index, and hints of other kinds around
// them.
func TestSweepReadsALicenseNameAndAKeyInItsGroup(t *testing.T) {
	s, _ := newSweeper(t, pseudo.Realistic, "license names")
	const key = "Scnry-7f3a9c2e"
	for _, c := range []struct {
		path        []string
		value, want string
	}{
		{[]string{"ACME_LICENSE"}, key, ""},
		{[]string{"acme_license_2"}, key, ""},
		{[]string{"acme_license", "0"}, key, ""},
		{[]string{"acme_license", "plan"}, key, key},
		{[]string{"email_license"}, key, ""},
		{[]string{"acme_phone_book", "license"}, key, ""},
		{[]string{"acme_secret", "license"}, "valid", ""},
		{[]string{"license", "backup_codes"}, "valid", ""},
		{[]string{"acme_settings_2", "KEY"}, key, ""},
		{[]string{"acme_licences", "0", "key"}, key, ""},
		{[]string{"acme_settings", "key", "0"}, key, ""},
		{[]string{"acme_settings", "acme_key"}, key, key},
		{[]string{"acme_settings", "", "key"}, key, key},
		{[]string{"key"}, key, key},
	} {
		want := sweep.Counts{}
		if c.want != c.value {
			want.NameHint = 1
		}
		if got, n := s.Sweep(c.value, sweep.Field{Path: c.path}); got != c.want || n != want {
			t.Errorf("%q = %q: %q, %+v; want %q, %+v", c.path, c.value, got, n, c.want, want)
		}
	}
}

// Q-020.AC-04 (D-05), edges: which values have the form of a key.
func TestSweepReadsTheFormOfAKeyUnderALicenseName(t *testing.T) {
	s, _ := newSweeper(t, pseudo.Realistic, "key forms")
	for _, c := range []struct {
		value string
		empty bool
	}{
		{"scnry7f3a9c2e51d8b604\n", true},
		{"7391-4820-5518-0264", true}, // no letter, but no number either
		{"//ScnryQ7f3a9c2e51d8b604/+A=", true},
		{"scnry:ab/cd+efgh", true},
		{"12345678901234567890123456789e12", true},
		{"-12345678901234.25", false},
		{"1.7986751990001E+18", false},
		{"2026-12-31T23:59:59.000Z", false},
		{"2026-12-31_23:59:59", false},
		{"20261231T235959Z", false},
		{"31-Dec-2026", false},
		{"//kcnry-shop.it/license/7f3a9c2e", false},
		{"www.kcnry-shop.it/license/7f3a9c2e", false},
		{"https%3A%2F%2Fkcnry-shop.it%2F7f3a9c2e", false},
		{"kcnry7f3a9c2e\tkcnry51d8b604", false},
	} {
		want, counts := c.value, sweep.Counts{}
		if c.empty {
			want, counts.NameHint = "", 1
		}
		if got, n := s.Sweep(c.value, sweep.Field{Path: []string{"acme_license"}}); got != want || n != counts {
			t.Errorf("%q: %q, %+v; want %q, %+v", c.value, got, n, want, counts)
		}
	}
}
