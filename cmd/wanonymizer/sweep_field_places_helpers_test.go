package main

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"
)

// The users of the sweep tests that need a known user. No two values of
// one user are equal, so that each replacement tells which value it is
// for. The emails are at a reserved domain, which no detector changes.
type sweptUser struct{ login, nicename, email, name string }

var (
	sweptAda = sweptUser{"rcnry_ada", "rcnry-ada-mail-test", "rcnry.ada@mail.test", "Rcnry Ada Lovelace"}
	sweptBea = sweptUser{"bea.rcnry", "rcnry-bea-office-test", "rcnry.bea@office.test", "Rcnry Bea Miller"}
)

// usersInsert is one INSERT of users into wp_users, with no table.
func usersInsert(users ...sweptUser) string {
	rows := make([]string, len(users))
	for i, u := range users {
		rows[i] = fmt.Sprintf("(%d,%s,'$P$Brcnry.pass.%d',%s,%s,'','2020-01-02 03:04:05','',0,%s)",
			i+1, sqlStr(u.login), i+1, sqlStr(u.nicename), sqlStr(u.email), sqlStr(u.name))
	}
	return insert("wp_users", rows...)
}

// newUsers returns the users that wp_users of the output holds, in the
// order of users, each with four new values.
func newUsers(t *testing.T, out []byte, users ...sweptUser) []sweptUser {
	t.Helper()
	rows := rowCells(t, out, "wp_users")
	if len(rows) != len(users) {
		t.Fatalf("wp_users: %d rows, want %d", len(rows), len(users))
	}
	var got []sweptUser
	for i, u := range users {
		r := rows[i]
		n := sweptUser{r[colLogin].val, r[colNice].val, r[colEmail].val, r[colName].val}
		got = append(got, n)
		if n.login == u.login || n.nicename == u.nicename || n.email == u.email || n.name == u.name ||
			n.login == "" || n.nicename == "" || n.email == "" || n.name == "" {
			t.Fatalf("wp_users row %d = %+v, want four new values for %+v", i+1, n, u)
		}
	}
	return got
}

// fieldPlace is a value of the output and the place that holds it.
type fieldPlace struct{ where, value string }

// anonymizeFields runs the CLI on a dump that holds each row of values
// under names, one value per name, in four places: a column of a table
// without a rule, a key without a rule, a key of a serialized array, and
// a JSON property. It returns, for each row and name, the value of the
// output in the four places. before is put ahead of the tables.
func anonymizeFields(t *testing.T, before string, names []string, rows [][]string, args ...string) (result, [][][]fieldPlace) {
	t.Helper()
	cols := []string{"`id` int NOT NULL"}
	for _, n := range names {
		cols = append(cols, "`"+n+"` varchar(200) NOT NULL DEFAULT ''")
	}
	cols = append(cols, "`data` longtext NOT NULL", "`doc` longtext NOT NULL")
	var tableRows, options []string
	for i, row := range rows {
		cells := []string{fmt.Sprint(i + 1)}
		elems := make([]phpElem, len(names))
		props := map[string]string{}
		for j, n := range names {
			cells = append(cells, sqlStr(row[j]))
			elems[j] = phpElem{n, phpStr(row[j])}
			props[n] = row[j]
			options = append(options, fmt.Sprintf("(%d,'acme_%d_%s',%s,'no')", len(options)+1, i, n, sqlStr(row[j])))
		}
		doc, err := json.Marshal(props)
		if err != nil {
			t.Fatal(err)
		}
		cells = append(cells, sqlStr(phpArr(elems)), sqlStr(string(doc)))
		tableRows = append(tableRows, "("+strings.Join(cells, ",")+")")
	}
	in := stopHeader + before + ddl("wp_acme_fields", cols) + insert("wp_acme_fields", tableRows...) +
		optionsDDL("wp_options") + insert("wp_options", options...)
	r, _, _ := anonymizeDump(t, in, args...)

	out := rowCells(t, r.stdout, "wp_acme_fields")
	if len(out) != len(rows) {
		t.Fatalf("wp_acme_fields: %d rows, want %d", len(out), len(rows))
	}
	opts := keyValues(t, r.stdout, "wp_options", 1, 2)
	got := make([][][]fieldPlace, len(rows))
	for i, row := range out {
		if len(row) != len(cols) {
			t.Fatalf("wp_acme_fields row %d: %d values, want %d", i+1, len(row), len(cols))
		}
		elems := phpStrings(t, row[len(row)-2].val)
		var props map[string]string
		if err := json.Unmarshal([]byte(row[len(row)-1].val), &props); err != nil {
			t.Fatalf("wp_acme_fields row %d: doc is no JSON object of strings: %v: %q", i+1, err, row[len(row)-1].val)
		}
		if len(elems) != len(names) || len(props) != len(names) {
			t.Fatalf("wp_acme_fields row %d: %d array keys and %d properties, want %d", i+1, len(elems), len(props), len(names))
		}
		for j, n := range names {
			key := fmt.Sprintf("acme_%d_%s", i, n)
			got[i] = append(got[i], []fieldPlace{
				{"column " + n, row[1+j].val},
				{"key " + key, opts[key]},
				{"serialized field " + n, elems[n]},
				{"JSON property " + n, props[n]},
			})
		}
	}
	return r, got
}

// assertFieldsKept runs anonymizeFields with value under each of names
// and checks that each place holds it as it is.
func assertFieldsKept(t *testing.T, before, value string, names ...string) {
	t.Helper()
	row := make([]string, len(names))
	for i := range row {
		row[i] = value
	}
	_, got := anonymizeFields(t, before, names, [][]string{row})
	for _, places := range got[0] {
		for _, p := range places {
			if p.value != value {
				t.Errorf("%s = %q, want %q as it is", p.where, p.value, value)
			}
		}
	}
}
