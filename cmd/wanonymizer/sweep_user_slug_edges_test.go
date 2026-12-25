package main

import (
	"strings"
	"testing"
)

// slugTable is a table without a rule with one row per value, in a
// column of the given type.
func slugTable(typ string, values ...string) string {
	rows := make([]string, len(values))
	for i, v := range values {
		rows[i] = "(" + sqlStr(v) + ")"
	}
	return ddl("wp_acme_profiles", []string{"`profile` " + typ + " NOT NULL"}) + insert("wp_acme_profiles", rows...)
}

// Q-021.AC-03: a value that is the slug of one user and the login or the
// display name of another user gets the new login or the new display
// name, whichever row comes first; a value that is the slug and the
// login of one user gets the new login.
func TestAnonymizeGivesALoginOrADisplayNamePriorityOverAnEqualSlug(t *testing.T) {
	users := []sweptUser{
		{"rcnry_one", "rcnry-two", "rcnry.one@mail.test", "Rcnry One"},
		{"rcnry-two", "rcnry-two-b", "rcnry.two@mail.test", "Rcnry Two"},
		{"rcnry_three", "rcnry-four", "rcnry.three@mail.test", "Rcnry Three"},
		{"rcnry_four", "rcnry-four-b", "rcnry.four@mail.test", "Rcnry-Four"},
		{"rcnry-five", "rcnry-five", "rcnry.five@mail.test", "Rcnry Five"},
		{"rcnry_six", "rcnry-five", "rcnry.six@mail.test", "Rcnry Six"},
	}
	in := stopHeader + stopUsersTable + usersInsert(users...) + slugTable("varchar(200)", "rcnry-two", "rcnry-four", "rcnry-five")
	r, _, _ := anonymizeDump(t, in)
	got := newUsers(t, r.stdout, users...)
	rows := rowCells(t, r.stdout, "wp_acme_profiles")
	want := []string{got[1].login, got[3].name, got[4].login}
	if len(rows) != len(want) {
		t.Fatalf("%d rows, want %d", len(rows), len(want))
	}
	for i, w := range want {
		if rows[i][0].val != w {
			t.Errorf("row %d = %q, want %q", i+1, rows[i][0].val, w)
		}
	}
}

// Q-021.AC-03: in a column that is too short for the new slug, the value
// holds the start of the new slug and its whole tag.
func TestAnonymizeCutsANewSlugBeforeItsTag(t *testing.T) {
	short := sweptUser{"rcnry_ada", "rcnry-ada", "rcnry.ada@mail.test", "Rcnry Ada Lovelace"}
	in := stopHeader + stopUsersTable + usersInsert(short) + slugTable("varchar(9)", short.nicename)
	r, _, _ := anonymizeDump(t, in)
	slug := newUsers(t, r.stdout, short)[0].nicename
	if len(slug) <= 9 {
		t.Fatalf("the new slug %q fits the column, so nothing is cut", slug)
	}
	tag := slug[strings.LastIndexByte(slug, '-'):]
	got := rowCells(t, r.stdout, "wp_acme_profiles")[0][0].val
	name, ok := strings.CutSuffix(got, tag)
	if !ok || name == "" || !strings.HasPrefix(slug, name) || len(got) > 9 {
		t.Errorf("profile = %q, want the start of the new slug %q and its tag %q in 9 characters", got, slug, tag)
	}
}

// Q-021.AC-03: when a project config keeps or empties user_nicename, no
// user gets a new slug, so a swept value equal to the old slug stays.
func TestAnonymizeKeepsASlugThatNoUserGetsANewOneFor(t *testing.T) {
	in := stopHeader + stopUsersTable + usersInsert(sweptAda) + slugTable("varchar(200)", sweptAda.nicename)
	for rule, want := range map[string]string{"keep": sweptAda.nicename, "empty": ""} {
		t.Run(rule, func(t *testing.T) {
			cfg := writeFile(t, t.TempDir(), "slug.yaml", []byte("format: 1\ntables:\n  - suffix: users\n    columns:\n      user_nicename: "+rule+"\n"))
			r, _, _ := anonymizeDump(t, in, "--config", cfg)
			if got := rowCells(t, r.stdout, "wp_users")[0][colNice].val; got != want {
				t.Fatalf("user_nicename = %q, want %q by the config's rule", got, want)
			}
			if got := rowCells(t, r.stdout, "wp_acme_profiles")[0][0].val; got != sweptAda.nicename {
				t.Errorf("profile = %q, want %q as it is", got, sweptAda.nicename)
			}
		})
	}
}
