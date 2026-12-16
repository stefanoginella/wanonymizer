package main

import (
	"strings"
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/testutil"
)

// Review finding F-85 (M-006 D-23): on stdin, a config table that takes
// the built-in users table whole still gives the sweep the users of its
// rows, for the tables that come after it in the dump.
func stdinReproSQL(s string) string {
	return strings.NewReplacer("~", "\x60", "^", "\x27").Replace(s)
}

func stdinReproTakenUsersDump() []byte {
	return []byte(stopHeader + stopUsersTable + stdinReproSQL(
		"INSERT INTO ~wp_users~ VALUES (1,^jdoe^,^xpass^,^jdoe^,^jdoe@mail.test^,^^,^2019-03-04 05:06:07^,^^,0,^Jane Doe^);\n"+
			"CREATE TABLE ~wp_acme_log~ (\n  ~id~ int NOT NULL,\n  ~actor~ varchar(60) NOT NULL,\n  ~note~ varchar(250) NOT NULL,\n  PRIMARY KEY (~id~)\n) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;\n"+
			"INSERT INTO ~wp_acme_log~ VALUES (1,^jdoe^,^Jane Doe^);\n"))
}

func stdinReproLeaks(t *testing.T, out []byte, table string) []string {
	t.Helper()
	var leaks []string
	for _, row := range wooRows(t, out, table) {
		for _, c := range row {
			if c == "jdoe" || c == "Jane Doe" {
				leaks = append(leaks, c)
			}
		}
	}
	return leaks
}

func TestStdinATakenUsersTableStillGivesTheSweepItsKnownUsers(t *testing.T) {
	in := stdinReproTakenUsersDump()
	dir := t.TempDir()
	empty := writeFile(t, dir, "empty.yaml", []byte("format: 1\ntables:\n  - suffix: users\n    action: empty\n"))
	sweep := writeFile(t, dir, "sweep.yaml", []byte("format: 1\ntables:\n  - suffix: users\n    action: sweep\n"))
	for _, c := range []struct {
		name  string
		args  []string
		table string
	}{
		{"no config, wp_acme_log", nil, "wp_acme_log"},
		{"no config, wp_users", nil, "wp_users"},
		{"users empty, wp_acme_log", []string{"--config", empty}, "wp_acme_log"},
		{"users sweep, wp_acme_log", []string{"--config", sweep}, "wp_acme_log"},
		{"users sweep, wp_users", []string{"--config", sweep}, "wp_users"},
		{"users sweep --strict, wp_users", []string{"--config", sweep, "--strict"}, "wp_users"},
	} {
		t.Run(c.name, func(t *testing.T) {
			r, _ := wooRun(t, in, testutil.Realistic, testutil.StdinInput, "taken users", c.args...)
			mustExit(t, r, 0)
			t.Logf("%s rows: %q", c.table, wooRows(t, r.stdout, c.table))
			if leaks := stdinReproLeaks(t, r.stdout, c.table); len(leaks) > 0 {
				t.Errorf("%s keeps the known user values %q", c.table, leaks)
			}
		})
	}
}

func TestStdinAUsersTableTakenBySuffixStillGivesItsKnownUsers(t *testing.T) {
	in := stdinReproTakenUsersDump()
	cfg := writeFile(t, t.TempDir(), "suffix.yaml", []byte("format: 1\ntables:\n  - suffix: wp_users\n    match: [user_activation_key]\n    columns:\n      user_activation_key: keep\n"))
	for _, table := range []string{"wp_users", "wp_acme_log"} {
		t.Run(table, func(t *testing.T) {
			r, _ := wooRun(t, in, testutil.Realistic, testutil.StdinInput, "taken users", "--config", cfg)
			mustExit(t, r, 0)
			t.Logf("%s rows: %q", table, wooRows(t, r.stdout, table))
			if leaks := stdinReproLeaks(t, r.stdout, table); len(leaks) > 0 {
				t.Errorf("%s keeps the known user values %q", table, leaks)
			}
		})
	}
}
