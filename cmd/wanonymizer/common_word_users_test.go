package main

import (
	"fmt"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/pseudo"
	"github.com/stefanoginella/wanonymizer/internal/testutil"
)

// userRow is a row of stopUsersTable.
func userRow(id int, login, email, url, display string) string {
	return fmt.Sprintf("(%d,%s,'$P$Brcnry.pass','rcnry-nice-%d',%s,%s,'2020-01-02 03:04:05','',0,%s)",
		id, sqlStr(login), id, sqlStr(email), sqlStr(url), sqlStr(display))
}

// The columns of stopUsersTable that a known user's values come from.
var userColumns = map[string]int{"login": 1, "email": 4, "url": 5, "display name": 9}

// Q-019.AC-05 (D-04, D-08): a value equal, in any case, to a login or a
// display name that is a common word stays as it is in a field that names
// no user, and gets the new login or name of that user in a field whose
// name holds the word user, login, or author: as a column, a key, a
// serialized field, a JSON property, and a list under such a name. The
// field is the nearest name that is no list index, so a field of its own
// under such a name does not name a user. A login and a display name that
// are no common word, and the email and the URL of each user, get the new
// value in every field.
func TestAnonymizeReplacesACommonWordThatIsALoginOnlyInAUserField(t *testing.T) {
	users := stopUsersTable + insert("wp_users",
		userRow(1, "info", "shop@scnry-mail.it", "https://scnry-shop.it", "Rcnry Owner"),
		userRow(2, "rcnry.mario", "mario@scnry-mail.it", "", "Marketing"),
		userRow(3, "scnry_jane", "jane@scnry-mail.it", "https://scnry-jane.it", "Scnry Jane"))
	type known struct {
		value  string
		user   int // the row of the user
		column string
		common bool
	}
	knowns := []known{
		{"info", 0, "login", true}, {"INFO", 0, "login", true}, {"marketing", 1, "display name", true}, {"Marketing", 1, "display name", true},
		{"scnry_jane", 2, "login", false}, {"Scnry_Jane", 2, "login", false}, {"scnry jane", 2, "display name", false},
		{"shop@scnry-mail.it", 0, "email", false}, {"https://scnry-shop.it", 0, "url", false},
		{"jane@scnry-mail.it", 2, "email", false}, {"https://scnry-jane.it", 2, "url", false},
	}
	fields := []struct {
		name     string
		ofPerson bool
	}{
		{"log_type", false}, {"topic", false},
		{"user", true}, {"acme_login", true}, {"post_author", true}, {"createdByUser", true},
	}
	var values []namedValue
	for _, f := range fields {
		for _, k := range knowns {
			values = append(values, namedValue{f.name, k.value})
		}
	}
	out, own, under := inEveryPlace(t, users, values)
	assertNoCanary(t, "stdout", out, sweptCanary)
	rows := rowCells(t, out, "wp_users")
	if len(rows) != 3 {
		t.Fatalf("wp_users: %d rows, want 3", len(rows))
	}
	check := func(v namedValue, k known, kept bool, places map[string]string) {
		want := rows[k.user][userColumns[k.column]].val
		if want == "" || strings.EqualFold(want, k.value) {
			t.Fatalf("the users rules gave the %s %q the value %q", k.column, k.value, want)
		}
		if kept {
			want = v.value
		}
		for place, got := range places {
			if got != want {
				t.Errorf("%s = %q, a user's %s, in %s: %q, want %q", v.name, v.value, k.column, place, got, want)
			}
		}
	}
	for i, v := range values {
		f, k := fields[i/len(knowns)], knowns[i%len(knowns)]
		check(v, k, k.common && !f.ofPerson, own[i])
		check(v, k, k.common, under[i]) // acme_note, under the field
	}
}

// commonWords returns the common words of docs/sweep.md.
func commonWords(t *testing.T) []string {
	t.Helper()
	return testutil.DocsList(readFile(t, filepath.Join("..", "..", "docs", "sweep.md")), testutil.CommonWordsHeading)
}

// Q-019.AC-05 (D-04): the common words of docs/sweep.md are about 500, each
// once and in lower case, with the ones that the AC and the decision
// name, and none is a given name or a surname of a shipped name list,
// compared without case and accents.
func TestTheCommonWordsAreAboutFiveHundredAndHoldNoNameOfTheLists(t *testing.T) {
	words := commonWords(t)
	if len(words) < 450 || len(words) > 550 {
		t.Errorf("the section %q of docs/sweep.md lists %d words, want about 500", testutil.CommonWordsHeading, len(words))
	}
	for _, w := range []string{
		"info", "marketing", "link", "customer", "social", "contabilita", "stampa", "studio", "tecnico", "cookie",
	} {
		if !slices.Contains(words, w) {
			t.Errorf("the common words do not hold %q", w)
		}
	}
	names := map[string]string{}
	for _, l := range testutil.Locales {
		for _, n := range append(pseudo.GivenNames(pseudo.Locale(l)), pseudo.Surnames(pseudo.Locale(l))...) {
			names[testutil.LoginForm(n)] = n + " (" + l + ")"
		}
	}
	seen := map[string]bool{}
	for _, w := range words {
		if seen[w] || w != strings.ToLower(w) {
			t.Errorf("the common word %q is listed twice or not in lower case", w)
		}
		seen[w] = true
		if n, ok := names[testutil.LoginForm(w)]; ok {
			t.Errorf("the common word %q is the name %s", w, n)
		}
	}
}

// Q-019.AC-05 (D-04): each common word of docs/sweep.md, as the login of a
// user and as the display name of a user, stays as it is in a field that
// names no user, in lower and in upper case, and gets the new value of
// that user in a field that names one.
func TestAnonymizeKeepsEachCommonWordOutsideOfUserFields(t *testing.T) {
	words := commonWords(t)
	if len(words) == 0 {
		t.Fatalf("docs/sweep.md has no list of words in a section %q", testutil.CommonWordsHeading)
	}
	for _, column := range []string{"login", "display name"} {
		t.Run(column, func(t *testing.T) {
			var users, events []string
			for i, w := range words {
				login, display := w, fmt.Sprintf("Rcnry Display %d", i)
				if column == "display name" {
					login, display = fmt.Sprintf("rcnry_login_%d", i), w
				}
				users = append(users, userRow(i+1, login, fmt.Sprintf("rcnry.%d@scnry-mail.it", i), "", display))
				events = append(events, fmt.Sprintf("(%d,%s,%s,%s)", i+1, sqlStr(w), sqlStr(strings.ToUpper(w)), sqlStr(w)))
			}
			r, _, _ := anonymizeDump(t, stopHeader+stopUsersTable+insert("wp_users", users...)+
				ddl("wp_acme_events", []string{
					"`id` int NOT NULL", "`topic` varchar(200) NOT NULL", "`kind` varchar(200) NOT NULL", "`author` varchar(200) NOT NULL",
				})+insert("wp_acme_events", events...))
			got, people := rowCells(t, r.stdout, "wp_acme_events"), rowCells(t, r.stdout, "wp_users")
			if len(got) != len(words) || len(people) != len(words) {
				t.Fatalf("%d events and %d users in the output, want %d each", len(got), len(people), len(words))
			}
			for i, w := range words {
				if got[i][1].val != w || got[i][2].val != strings.ToUpper(w) {
					t.Errorf("topic = %q, kind = %q for the common word %q, want both as they are", got[i][1].val, got[i][2].val, w)
				}
				if want := people[i][userColumns[column]].val; got[i][3].val != want || want == w {
					t.Errorf("author = %q for the common word %q, want the user's new %s %q", got[i][3].val, w, column, want)
				}
			}
		})
	}
}
