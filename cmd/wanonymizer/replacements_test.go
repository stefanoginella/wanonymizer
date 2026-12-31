package main_test

import (
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
)

// The rows of the first users table of a dump, with their values by column.
func usersOf(t *testing.T, text string) []map[string]string {
	t.Helper()
	tables := usersIn(t, text)
	if len(tables) == 0 || len(tables[0].rows) == 0 {
		t.Fatal("the dump has no users")
	}
	var users []map[string]string
	for _, row := range tables[0].rows {
		values := map[string]string{}
		for column, c := range row {
			values[column] = c.value(t)
		}
		users = append(users, values)
	}
	return users
}

// The latin1 export has the UTF-8 bytes of its names in latin1 tables. The
// exact form of each kind of value is tested in internal/replace.
//
// M-003.AC-03
func TestReplacementsKeepTheFormOfTheOriginalInTheExports(t *testing.T) {
	const (
		word  = `[a-z]{6,}`
		name  = `[A-Z][a-z]{5,}`
		text  = `[A-Za-z][a-z]{5,}` // the original has no capital and no small letters
		email = `@example\.com`
		page  = `https://[a-z]{6,}\.example\.com/` + word
	)
	forms := []user{
		{word, word, word + email, page, name + " " + name},
		{
			word, word, word + `\.` + word + email, page + `\?` + word + "=" + word + "&amp;" + word + "=" + word,
			name + " " + name + "-[A-Z][A-Za-z']{5,}", // the apostrophe of O'Connor is a part of the word
		},
		{word, word, word + `\.` + word + `\.` + word + email, page, name + " " + name},
		{word + `-\d{4}`, word + `-\d{4}`, `[a-z]\.` + word + email, page, name + " " + word + " " + name},
		{
			word + `\.` + word + email, word + "-" + word + "-" + word + "-" + word, `[a-z]\.` + word + email, page,
			word + `\.` + word + "(@" + word + "-" + word + `\.` + word + "|" + email + ")",
		},
		{word, word, word + email, page, text + " " + text},
		{word + `-\d{4}`, word + `-\d{4}`, word + `\.[a-z]` + email, page, name + " " + name},
	}
	for _, path := range []string{export("mysql-mysqldump"), export("latin1-phpmyadmin")} {
		t.Run(filepath.Base(path), func(t *testing.T) {
			copied, _ := anonymize(t, readDump(t, path))

			got := usersOf(t, copied)
			if len(got) != len(forms) {
				t.Fatalf("the output has %d users, want %d", len(got), len(forms))
			}
			for i, f := range forms {
				for n, form := range []string{f.login, f.nicename, f.email, f.url, f.name} {
					value := got[i][replacedColumns[n]]
					if !regexp.MustCompile("^" + form + "$").MatchString(value) {
						t.Errorf("user %d, %s = %q, want the form %s", i+1, replacedColumns[n], value, form)
					}
				}
			}
		})
	}
}

// M-003.AC-03
func TestSameWordGetsTheSameInventedWordInAllFiveColumns(t *testing.T) {
	copied, _ := anonymize(t, dumpStart+createUsers("wp_users")+insertUsers("wp_users",
		user{"rose", "rose", "rose@povidlo.test", "https://povidlo.test/rose", "Rose Paris"}, ottokar)+dumpEnd)

	rose := usersOf(t, copied)[0]
	word := rose["user_login"]
	if first, _, _ := strings.Cut(rose["display_name"], " "); strings.ToLower(first) != word {
		t.Errorf("display_name = %q, want %q as the first word", rose["display_name"], word)
	}
	if rose["user_nicename"] != word {
		t.Errorf("user_nicename = %q, want %q", rose["user_nicename"], word)
	}
	if want := word + "@example.com"; rose["user_email"] != want {
		t.Errorf("user_email = %q, want %q", rose["user_email"], want)
	}
	if !strings.HasSuffix(rose["user_url"], ".example.com/"+word) {
		t.Errorf("user_url = %q, want the path /%s", rose["user_url"], word)
	}
}

// M-003.AC-04
func TestEmailsThatDifferOnlyInTheirDomainStayDifferent(t *testing.T) {
	copied, _ := anonymize(t, dumpStart+createUsers("wp_users")+insertUsers("wp_users",
		user{"anna", "anna", "info@a.test", "https://a.test/info", "Anna"},
		user{"bela", "bela", "info@b.test", "https://b.test/info", "Bela"})+dumpEnd)

	users := usersOf(t, copied)
	for _, column := range []string{"user_email", "user_url"} {
		if a, b := users[0][column], users[1][column]; strings.EqualFold(a, b) {
			t.Errorf("%s = %q and %q, want two different values", column, a, b)
		}
	}
}

// M-003.AC-04
func TestNamesThatDifferOnlyInLetterCaseGetTheSameWord(t *testing.T) {
	copied, _ := anonymize(t, dumpStart+createUsers("wp_users")+insertUsers("wp_users",
		user{"rose", "rose", "rose@a.test", "", "Rose"},
		user{"rose2", "rose2", "rose2@a.test", "", "ROSE"})+dumpEnd)

	users := usersOf(t, copied)
	if got, want := users[1]["display_name"], strings.ToUpper(users[0]["display_name"]); got != want {
		t.Errorf("ROSE became %q, want %q as Rose became %q", got, want, users[0]["display_name"])
	}
}

// So many short words give the same invented word more than once, so the
// program must tell them apart. The second table has the same users in the
// other order: a replacement cannot depend on the values before it.
//
// M-003.AC-04
func TestDifferentValuesStayDifferentAndTheSameValueGetsTheSameReplacement(t *testing.T) {
	const number = 20_000
	var users []user
	for i := range number {
		users = append(users, madeUpUser(i))
	}
	dump := dumpStart + createUsers("wp_users") + insertUsers("wp_users", users...)
	slices.Reverse(users)
	dump += createUsers("wp_users_old") + insertUsers("wp_users_old", users...) + dumpEnd

	copied, _ := anonymize(t, dump)

	tables := usersIn(t, copied)
	if got, want := describe(tables), []string{"wp_users (20000 rows)", "wp_users_old (20000 rows)"}; !slices.Equal(got, want) {
		t.Fatalf("the output has the users tables %q, want %q", got, want)
	}
	for _, column := range replacedColumns {
		first := map[string]int{}
		for i, row := range tables[0].rows {
			value := row[column].value(t)
			if other, ok := first[strings.ToLower(value)]; ok {
				t.Fatalf("%s: the users %d and %d both got %q", column, other+1, i+1, value)
			}
			first[strings.ToLower(value)] = i
			if again := tables[1].rows[number-1-i][column].value(t); again != value {
				t.Fatalf("%s: the value of user %d became %q and %q", column, i+1, value, again)
			}
		}
	}
}

// M-003.AC-05
func TestTwoRunsGiveEachUserOtherReplacements(t *testing.T) {
	dump := readDump(t, export("mysql-mysqldump"))

	first, _ := anonymize(t, dump)
	second, _ := anonymize(t, dump)

	other := usersOf(t, second)
	for i, user := range usersOf(t, first) {
		if !slices.ContainsFunc(replacedColumns, func(column string) bool { return user[column] != other[i][column] }) {
			t.Errorf("user %d got the same five replacements in both runs", i+1)
		}
	}
}
