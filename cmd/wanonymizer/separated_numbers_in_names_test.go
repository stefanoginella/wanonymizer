package main_test

import (
	"strings"
	"testing"
)

// A phone number or an address often has separators other than dots. They are
// normal characters of a name, so the name is not rare as a whole.
//
// M-004.AC-07 (F-01)
func TestNumberWithSeparatorsInANameIsShownAsAStar(t *testing.T) {
	for _, c := range []struct{ reason, name, value, shown string }{
		{"phone number with hyphens", "acme_420-555-0142", "420-555-0142", "acme_*"},
		{"IPv4 address with underscores", "lock_203_0_113_61", "203_0_113_61", "lock_*"},
		{"IPv4 address with hyphens", "lock_203-0-113-61", "203-0-113-61", "lock_*"},
		{"hardware address with hyphens", "dev_00-00-5e-00-53-af", "00-00-5e-00-53-af", "dev_*"},
		{"hardware address with colons", "dev_00:00:5e:00:53:af", "00:00:5e:00:53:af", "dev_*"},
	} {
		t.Run(c.reason, func(t *testing.T) {
			dump := withUsers(createCore("usermeta", "wp_usermeta"), insertCore("usermeta", "wp_usermeta", meta(c.name, "a made-up value")),
				createCore("options", "wp_options"), insertCore("options", "wp_options", option(c.name, "a made-up value")))

			_, printed, report := anonymizeWithReport(t, dump)

			for _, line := range []string{"option " + c.shown + "\n", "usermeta key " + c.shown + " (1 row)\n"} {
				if want := "not changed, no rule: " + line; !strings.Contains(printed, want) {
					t.Errorf("the printed text has no line %q:\n%s", want, printed)
				}
			}
			if strings.Contains(printed, c.value) {
				t.Errorf("the printed text holds the %s", c.reason)
			}
			if strings.Contains(report, c.value) {
				t.Errorf("the report holds the %s", c.reason)
			}
		})
	}
}
