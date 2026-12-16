package main

import (
	"slices"
	"strings"
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/testutil"
)

// textBlock returns the lines of the text report under the line that
// starts with header, up to the next line that does not start with a
// space, and false when no line starts with header.
func textBlock(stderr []byte, header string) ([]string, bool) {
	lines := strings.Split(string(stderr), "\n")
	at := slices.IndexFunc(lines, func(l string) bool { return strings.HasPrefix(l, header) })
	if at < 0 {
		return nil, false
	}
	block := []string{lines[at]}
	for _, l := range lines[at+1:] {
		if !strings.HasPrefix(l, " ") {
			break
		}
		block = append(block, l)
	}
	return block, true
}

// M-006.AC-01 (review finding F-15): the text report of a run with the
// fixture's config names the config-ruled core tables as their rules
// leave them: wp_users with the plugin column acme_phone replaced, and
// the tables of keys wp_options, wp_postmeta, and wp_acme_postmeta with
// the config's keys ruled (rewritten or removed), none of them among the
// keys without a rule, on a FILE and on stdin.
func TestTheTextReportNamesTheConfigRuledTables(t *testing.T) {
	for _, input := range []string{testutil.FileInput, testutil.StdinInput} {
		t.Run(input, func(t *testing.T) {
			r, _ := wooRun(t, readTestdata(t, configFixture), testutil.Realistic, input, "text report", "--config", fixtureConfig)
			mustExit(t, r, 0)
			users, ok := textBlock(r.stderr, "users table wp_users:")
			if !ok || !slices.ContainsFunc(users, func(l string) bool {
				rest, ok := strings.CutPrefix(l, "  replaced: ")
				return ok && slices.Contains(strings.Split(rest, ", "), "acme_phone")
			}) {
				t.Errorf("the text report does not name acme_phone of wp_users as replaced: %q", users)
			}
			for _, c := range []struct {
				table, counts string
				keys          []string
			}{
				{"wp_options", "1 removed by a rule", []string{"acme_settings", "blogdescription"}},
				{"wp_postmeta", "0 swept without a rule", []string{"_acme_contact"}},
				{"wp_acme_postmeta", "1 rewritten", []string{"_wp_old_slug"}},
			} {
				block, ok := textBlock(r.stderr, "table of keys "+c.table+":")
				if !ok {
					t.Errorf("the text report names no table of keys %s:\n%s", c.table, r.stderr)
					continue
				}
				if !strings.Contains(block[0], c.counts) {
					t.Errorf("%s: %q, want %s", c.table, block[0], c.counts)
				}
				for _, k := range c.keys {
					if slices.ContainsFunc(block[1:], func(l string) bool { return strings.HasPrefix(strings.TrimSpace(l), k+":") }) {
						t.Errorf("%s: the config's key %s is listed among the keys without a rule: %q", c.table, k, block)
					}
				}
			}
		})
	}
}
