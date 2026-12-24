package packs_test

import (
	"strings"
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/packs"
)

// validPack is a pack that Load accepts; each case of the strict-decode
// test changes one line of it.
const validPack = `format: 1
tables:
  - suffix: users
    match: [user_login, user_email]
    columns:
      ID: keep
      user_login: login
      user_email: email
`

// M-002 D-05, risk "a pack misses a column": a mistyped key or rule name
// fails the load instead of leaving a column without its rule.
func TestLoadRejectsAnUnknownKeyOrRule(t *testing.T) {
	if _, err := packs.Load([]byte(validPack)); err != nil {
		t.Fatalf("Load of the valid pack: %v", err)
	}
	for _, c := range []struct {
		name, old, new, word string // word: what the error names
	}{
		{"unknown top-level key", "format: 1\n", "format: 1\nversion: 2\n", "version"},
		{"unknown table key", "    columns:\n", "    colums:\n", "colums"},
		{"unknown rule", "user_email: email", "user_email: scramble", "scramble"},
		{"empty rule", "user_email: email", "user_email:", "user_email"},
		{"match column without a rule", "[user_login, user_email]", "[user_login, user_mail]", "user_mail"},
		{"column named twice in another case", "      ID: keep\n", "      ID: keep\n      id: empty\n", "id"},
	} {
		t.Run(c.name, func(t *testing.T) {
			data := strings.Replace(validPack, c.old, c.new, 1)
			if data == validPack {
				t.Fatalf("the case does not change the pack")
			}
			_, err := packs.Load([]byte(data))
			if err == nil {
				t.Fatalf("Load accepted the pack:\n%s", data)
			}
			if !strings.Contains(err.Error(), c.word) {
				t.Errorf("Load error %q does not name %q", err, c.word)
			}
		})
	}
}

var coreUsersColumns = []string{
	"ID", "user_login", "user_pass", "user_nicename", "user_email", "user_url",
	"user_registered", "user_activation_key", "user_status", "display_name",
}

// M-002 D-07, risk "a pack misses a column": the core pack finds a users
// table by its name and its core columns, only of the --prefix when one
// is given, and tells a users-named table whose columns the dump does
// not give apart from a table that is not a users table.
func TestCoreMatchesTheUsersTable(t *testing.T) {
	core, err := packs.Core()
	if err != nil {
		t.Fatalf("Core: %v", err)
	}
	multisite := append(append([]string(nil), coreUsersColumns...), "spam", "deleted", "acme_flags")
	for _, c := range []struct {
		name, table, prefix string
		columns             []string
		want                packs.Match
	}{
		{"core users table", "wp_users", "", coreUsersColumns, packs.Matched},
		{"multisite users table with a plugin column", "wp_users", "", multisite, packs.Matched},
		{"another install's prefix", "blog_users", "", coreUsersColumns, packs.Matched},
		{"users-named table without the core columns", "wp_acme_users", "", []string{"id", "label", "owner_email"}, packs.NoRule},
		{"users table without one core column", "wp_users", "", coreUsersColumns[1:], packs.NoRule},
		{"core columns in a table not named users", "wp_accounts", "", coreUsersColumns, packs.NoRule},
		{"columns unknown", "wp_users", "", nil, packs.ColumnsUnknown},
		{"--prefix: its own table", "wp2_users", "wp2_", coreUsersColumns, packs.Matched},
		{"--prefix: another prefix's table", "wp_users", "wp2_", coreUsersColumns, packs.NoRule},
		{"--prefix: a longer prefix ending in it", "xwp_users", "wp_", coreUsersColumns, packs.NoRule},
		{"--prefix: its own table, columns unknown", "wp2_users", "wp2_", nil, packs.ColumnsUnknown},
		{"--prefix: another prefix's table, columns unknown (D-26)", "wp_users", "wp2_", nil, packs.ColumnsUnknown},
	} {
		t.Run(c.name, func(t *testing.T) {
			table, got := core.Match(c.table, c.prefix, c.columns)
			if got != c.want {
				t.Fatalf("Match(%q, %q) = %d, want %d", c.table, c.prefix, got, c.want)
			}
			if (table != nil) != (got != packs.NoRule) {
				t.Errorf("Match(%q, %q) returned table %v with result %d", c.table, c.prefix, table, got)
			}
		})
	}
}

// Risk "a pack misses a column": MySQL column names have no case, so a
// column that the dump spells in another case keeps its rule instead of
// passing through as not checked.
func TestRuleFindsAColumnInAnyCase(t *testing.T) {
	core, err := packs.Core()
	if err != nil {
		t.Fatalf("Core: %v", err)
	}
	users, m := core.Match("WP_USERS", "wp_", []string{"Id", "USER_LOGIN", "User_Pass", "user_nicename",
		"USER_EMAIL", "user_url", "user_registered", "user_activation_key", "user_status", "Display_Name"})
	if m != packs.Matched {
		t.Fatalf("Match(WP_USERS) = %d, want Matched", m)
	}
	for column, want := range map[string]packs.Rule{
		"USER_LOGIN": packs.Login, "User_Email": packs.Email, "USER_PASS": packs.Password, "Display_Name": packs.DisplayName,
	} {
		if got, ok := users.Rule(column); !ok || got != want {
			t.Errorf("Rule(%q) = %q, %v; want %q", column, got, ok, want)
		}
	}
}
