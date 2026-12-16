package main

import (
	"slices"
	"strings"
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/testutil"
)

// Repro: a config when block on users whose tests no core block has
// keeps core-ruled columns in the rows it matches; the replaced core
// rules must be named in config_overrides (M-006 D-02, AC-04), and a
// kept column must not be reported as replaced.
func TestReproConfigWhenBlockOverrideIsReported(t *testing.T) {
	in := readTestdata(t, configFixture)
	cfg := writeFile(t, t.TempDir(), "wanonymizer.yaml", []byte(strings.Join([]string{
		"format: 1",
		"tables:",
		"  - suffix: users",
		"    when:",
		"      - column: user_status",
		"        value: \"0\"",
		"        columns:",
		"          user_email: keep",
		"          user_login: keep",
		"          display_name: keep",
		"",
	}, "\n")))
	r, rep := wooRun(t, in, testutil.Realistic, testutil.FileInput, "when override", "--config", cfg)
	mustExit(t, r, 0)
	users := wooRows(t, r.stdout, "wp_users")
	t.Logf("wp_users rows out: %q", users)
	j := decodeReport(t, rep)
	t.Logf("config_overrides: %+v", j.ConfigOverrides)
	u, _ := reportTable(j.UsersTables, func(u jsonUsersTable) string { return u.Name }, "wp_users")
	t.Logf("JSON users table wp_users: %+v", u)
	t.Logf("text report:\n%s", r.stderr)
	names := map[int]string{1: "user_login", 4: "user_email", 9: "display_name"}
	originals := []map[int]string{
		{1: "rcnry_admin", 4: "rcnry.admin@mail.test", 9: "Rcnry Admin Display"},
		{1: "rcnry_help", 4: "help@acme-shop.it", 9: "Helpdesk Team"},
	}
	if len(users) != 2 {
		t.Fatalf("wp_users has %d rows, want 2", len(users))
	}
	for i, row := range originals {
		for col, orig := range row {
			if users[i][col] != orig {
				continue
			}
			t.Logf("row %d keeps the original %s", i+1, names[col])
			if !slices.ContainsFunc(j.ConfigOverrides, func(o jsonConfigOverride) bool {
				return o.Suffix == "users" && strings.Contains(o.What, names[col])
			}) {
				t.Errorf("row %d: %s kept by the config when block, but config_overrides %+v names no replaced users rule for it", i+1, names[col], j.ConfigOverrides)
			}
			if slices.Contains(u.Replaced, names[col]) {
				t.Errorf("row %d: %s kept as the original, but the JSON report lists it as replaced: %q", i+1, names[col], u.Replaced)
			}
		}
	}
}
