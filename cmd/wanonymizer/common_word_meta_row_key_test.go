package main

import (
	"fmt"
	"strings"
	"testing"
)

// Q-019.AC-05 (F-02): in a key and value table without a rule, a login that
// is a common word gets the new login of its user in a row whose key names
// a user, and stays as it is in a row whose key names none.
func TestAnonymizeReplacesACommonWordUnderAUserKeyOfATableWithoutARule(t *testing.T) {
	meta := func(table string) string {
		return metaDDL(table, "meta_id", "post_id") + insert(table,
			"(1,5,'post_author','marketing')", "(2,5,'user_login','marketing')",
			"(3,5,'acme_topic','marketing')", "(4,5,'user_login','scnry_jane')")
	}
	user := func(id int, login string) string {
		return fmt.Sprintf("(%d,'%s','$P$Brcnry.pass','rcnry-nice-%d','rcnry.%d@scnry-mail.it','','2020-01-02 03:04:05','',0,'Rcnry Display %d')",
			id, login, id, id, id)
	}
	users := stopUsersTable + insert("wp_users", user(1, "marketing"), user(2, "scnry_jane"))
	for _, c := range []struct {
		name, table string
		args        []string
	}{
		{"table of a plugin", "wp_acme_meta", nil},
		{"postmeta of another prefix", "wp2_postmeta", []string{"--prefix", "wp_"}},
	} {
		t.Run(c.name, func(t *testing.T) {
			r, _, _ := anonymizeDump(t, stopHeader+users+meta(c.table), c.args...)
			people, rows := rowCells(t, r.stdout, "wp_users"), rowCells(t, r.stdout, c.table)
			if len(people) != 2 || len(rows) != 4 {
				t.Fatalf("%d users and %d rows, want 2 and 4", len(people), len(rows))
			}
			login, jane := people[0][colLogin].val, people[1][colLogin].val
			if strings.EqualFold(login, "marketing") {
				t.Fatalf("the users rules kept the login")
			}
			for i, want := range []string{login, login, "marketing", jane} {
				if got := rows[i][3].val; got != want {
					t.Errorf("row %d, key %s: %q, want %q", i+1, rows[i][2].val, got, want)
				}
			}
		})
	}
}

// Q-019.AC-05 (D-08, D-21): in each pair of columns that docs/sweep.md
// names, the key of the row names the value as a column does: a string of a
// list in a user_login row gets the new login too, and one under a name of
// its own follows that name. Another column of the row does not follow the
// key.
func TestAnonymizeReadsTheRowKeyOfACommonWordInEachPairOfKeyAndValue(t *testing.T) {
	const word = "marketing"
	users := stopUsersTable + insert("wp_users", userRow(1, word, "rcnry.1@scnry-mail.it", "", "Rcnry Display"))
	list, named := []any{word}, tree{{"kind", word}, {"acme_user", word}}
	in := stopHeader + users
	pairs := [][2]string{{"meta_key", "meta_value"}, {"option_name", "option_value"}, {"key", "value"}, {"name", "value"}, {"Meta_Key", "Meta_Value"}}
	table := func(i int) string { return fmt.Sprintf("wp_acme_pairs%d", i) }
	for i, p := range pairs {
		in += ddl(table(i), []string{"`id` int NOT NULL", "`" + p[0] + "` varchar(191)", "`" + p[1] + "` longtext", "`note` varchar(191)"}) +
			insert(table(i),
				fmt.Sprintf("(1,'user_login','%s','%s')", word, word), fmt.Sprintf("(2,NULL,'%s','%s')", word, word),
				fmt.Sprintf("(3,'user_login',%s,'')", sqlStr(phpTree(list))), fmt.Sprintf("(4,'user_login',%s,'')", sqlStr(jsonTree(t, list))),
				fmt.Sprintf("(5,'user_login',%s,'')", sqlStr(phpTree(named))), fmt.Sprintf("(6,'user_login',%s,'')", sqlStr(jsonTree(t, named))),
				fmt.Sprintf("(7,'acme_topic',%s,'')", sqlStr(phpTree(named))), fmt.Sprintf("(8,'acme_topic','%s','')", word))
	}
	r, _, _ := anonymizeDump(t, in)
	login := rowCells(t, r.stdout, "wp_users")[0][colLogin].val
	list, named = []any{login}, tree{{"kind", word}, {"acme_user", login}}
	for i, p := range pairs {
		rows := rowCells(t, r.stdout, table(i))
		if len(rows) != 8 {
			t.Fatalf("%s: %d rows, want 8", table(i), len(rows))
		}
		for j, want := range []string{
			login, word, phpTree(list), jsonTree(t, list), phpTree(named), jsonTree(t, named), phpTree(named), word,
		} {
			if got := rows[j][2].val; got != want {
				t.Errorf("%s of row %d, whose %s is %q: %q, want %q", p[1], j+1, p[0], rows[j][1].val, got, want)
			}
		}
		if got := rows[0][3].val; got != word {
			t.Errorf("the note of the row with the key user_login, beside %s: %q, want it as it is", p[1], got)
		}
	}
}
