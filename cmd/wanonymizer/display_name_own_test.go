package main

import (
	"bytes"
	"fmt"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/testutil"
)

// The string values of a users row of stopUsersTable and of the tables
// of usersTableDDL, in column order.
const (
	litLogin    = 0 // user_login
	litNicename = 2 // user_nicename
	litEmail    = 3 // user_email
	litURL      = 4 // user_url
	litDisplay  = 7 // display_name
	litCount    = 8 // the string values of one row
)

// reRealisticName is the realistic display name of D-04: First Last,
// with no tag.
var reRealisticName = regexp.MustCompile(`^[A-Z][a-z]+ [A-Z][a-z]+$`)

// ownNameRow is one row of the dump of the display_name test: its
// original login and email, which seed the realistic name.
type ownNameRow struct {
	id           int
	login, email string
}

var ownNameRows = []ownNameRow{
	{7101, "rcnry_own_ada", "rcnry.own.ada@mail.test"},
	{7102, "rcnry_own_ben", "rcnry.own.ben@mail.test"},
	{7103, "rcnry_own_cleo", "rcnry.own.cleo@mail.test"},
	{7104, "rcnry_own_dan", "rcnry.own.dan@mail.test"},
	{7105, "rcnry_own_eve", "rcnry.own.eve@mail.test"},
	{7106, "rcnry_own_fay", "rcnry.own.fay@mail.test"},
	{7107, "rcnry_own_gus", "rcnry.own.gus@mail.test"},
	{7108, "rcnry_own_hal", "rcnry.own.hal@mail.test"},
}

// ownNameDump returns a dump of wp_users with one INSERT per row of
// ownNameRows, each with the display name of names.
func ownNameDump(names []string) []byte {
	var b strings.Builder
	b.WriteString(stopHeader + stopUsersTable)
	for i, r := range ownNameRows {
		fmt.Fprintf(&b, "INSERT INTO `wp_users` VALUES (%d,'%s','$P$Brcnry.own.pass','rcnry-own-nice-%d',"+
			"'%s','https://rcnry-own-%d.test','2019-03-04 05:06:07','',0,'%s');\n",
			r.id, r.login, r.id, r.email, r.id, names[i])
	}
	return []byte(b.String())
}

// usersRowStrings returns the string values of each row of table in a
// dump that writes one INSERT per row on its own line, in row order.
// The values are plain: none of the rows holds a backslash or a quote.
func usersRowStrings(t *testing.T, dump []byte, table string) [][]string {
	t.Helper()
	prefix := []byte("INSERT INTO `" + table + "` VALUES (")
	var rows [][]string
	for line := range bytes.Lines(dump) {
		if !bytes.HasPrefix(line, prefix) {
			continue
		}
		var vals []string
		for _, m := range reStringLiteral.FindAllSubmatch(line, -1) {
			if bytes.ContainsRune(m[1], '\\') {
				t.Fatalf("a row of %s holds an escape: %q", table, line)
			}
			vals = append(vals, string(m[1]))
		}
		if len(vals) != litCount {
			t.Fatalf("a row of %s holds %d string values, want %d: %q", table, len(vals), litCount, line)
		}
		rows = append(rows, vals)
	}
	return rows
}

// M-004.AC-01 (supersedes M-003.AC-08) (M-002 D-30): a realistic display_name is never the row's own
// original. Run 1 gives each row a name; run 2, with the same seed and
// the same logins and emails (which seed the name), has each row's
// original display_name set to that name, so a run without the redraw
// writes the original back. Each run-2 name differs from its row's
// original and keeps the realistic form, and the report's not-checked
// lines name display_name for the chance match with another row's
// original.
func TestAnonymizeRealisticDisplayNameIsNeverTheRowsOwnOriginal(t *testing.T) {
	canaryNames := make([]string, len(ownNameRows))
	for i := range canaryNames {
		canaryNames[i] = fmt.Sprintf("Rcnry Own Display %d", i+1)
	}
	for _, seed := range []string{"own name 1", "own name 2", "own name 3"} {
		t.Run(seed, func(t *testing.T) {
			dir := t.TempDir()

			first := runCLI(t, []string{"anonymize", writeFile(t, dir, "run1.sql", ownNameDump(canaryNames))},
				nil, testutil.SeededReader(seed))
			mustExit(t, first, 0)
			rows1 := usersRowStrings(t, first.stdout, "wp_users")
			if len(rows1) != len(ownNameRows) {
				t.Fatalf("run 1 wrote %d rows of wp_users, want %d", len(rows1), len(ownNameRows))
			}
			originals := make([]string, len(rows1))
			for i, r := range rows1 {
				if !reRealisticName.MatchString(r[litDisplay]) {
					t.Fatalf("run 1, row %d: display_name %q is not First Last", ownNameRows[i].id, r[litDisplay])
				}
				originals[i] = r[litDisplay]
			}

			reportFile := filepath.Join(dir, "report.json")
			second := runCLI(t, []string{"anonymize", "--report", reportFile,
				writeFile(t, dir, "run2.sql", ownNameDump(originals))}, nil, testutil.SeededReader(seed))
			mustExit(t, second, 0)
			rows2 := usersRowStrings(t, second.stdout, "wp_users")
			if len(rows2) != len(ownNameRows) {
				t.Fatalf("run 2 wrote %d rows of wp_users, want %d", len(rows2), len(ownNameRows))
			}
			for i, r := range rows2 {
				got := r[litDisplay]
				if got == originals[i] {
					t.Errorf("row %d: display_name %q is the row's own original", ownNameRows[i].id, got)
				}
				if !reRealisticName.MatchString(got) {
					t.Errorf("row %d: display_name %q is not First Last", ownNameRows[i].id, got)
				}
			}

			rep := decodeReport(t, readFile(t, reportFile))
			named := 0
			for _, line := range rep.NotChecked {
				if word("display_name").MatchString(line) {
					named++
				}
			}
			if named == 0 {
				t.Errorf("no not_checked line names display_name: %q", rep.NotChecked)
			}
		})
	}
}
