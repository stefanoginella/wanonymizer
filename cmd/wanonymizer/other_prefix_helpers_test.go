package main

import (
	"fmt"
	"slices"
	"strings"
	"testing"
)

// otherPrefixCanary marks each value that a run with --prefix takes out
// of the options and sitemeta tables of another prefix.
const otherPrefixCanary = "xcnry"

// rowLeaves is the want of an otherPrefixKey whose row leaves the
// output.
const rowLeaves = ""

// otherPrefixKey is a row of an options or sitemeta table: its key, its
// value as an SQL literal, and the literal that the value becomes, or
// rowLeaves.
type otherPrefixKey struct {
	key, value, want string
}

// keptKey is a row whose value stays byte for byte.
func keptKey(key, value string) otherPrefixKey {
	return otherPrefixKey{key, sqlStr(value), sqlStr(value)}
}

// emptiedKey is a row whose value, a canary, becomes empty.
func emptiedKey(key string) otherPrefixKey {
	return otherPrefixKey{key, sqlStr(otherPrefixCanary + " value of " + key), "''"}
}

// removedKey is a row that leaves the output, with its canary.
func removedKey(key string) otherPrefixKey {
	return otherPrefixKey{key, sqlStr(otherPrefixCanary + " value of " + key), rowLeaves}
}

// fieldsKey is a row whose serialized or JSON value holds a canary in
// some of its fields, which its want holds empty: value gives the text
// with secret in those fields.
func fieldsKey(key string, value func(secret string) string) otherPrefixKey {
	return otherPrefixKey{key, sqlStr(value(otherPrefixCanary + " field")), sqlStr(value(""))}
}

// otherPrefixTable is an options or sitemeta table of a dump and its
// rows.
type otherPrefixTable struct {
	name string
	keys []otherPrefixKey
}

// row is the values of the row i of the table, with value as its value.
func (tb otherPrefixTable) row(i int, value string) []string {
	id, key := fmt.Sprint(i+1), sqlStr(tb.keys[i].key)
	if strings.HasSuffix(tb.name, "sitemeta") {
		return []string{id, "1", key, value}
	}
	return []string{id, key, value, "'on'"}
}

// sql is the CREATE TABLE of the table and one INSERT of its rows.
func (tb otherPrefixTable) sql() string {
	create := q004OptionsTable(tb.name)
	if strings.HasSuffix(tb.name, "sitemeta") {
		create = strings.Replace(q004SitemetaTable, "`wp_sitemeta`", "`"+tb.name+"`", 1)
	}
	rows := make([]string, len(tb.keys))
	for i, k := range tb.keys {
		rows[i] = "(" + strings.Join(tb.row(i, k.value), ",") + ")"
	}
	return create + "INSERT INTO `" + tb.name + "` VALUES " + strings.Join(rows, ",") + ";\n"
}

// want is the rows of the table in the output, as rowValues gives them.
func (tb otherPrefixTable) want() [][]string {
	var rows [][]string
	for i, k := range tb.keys {
		if k.want != rowLeaves {
			rows = append(rows, tb.row(i, k.want))
		}
	}
	return rows
}

// otherPrefixDump is a dump of one user and the tables.
func otherPrefixDump(tables []otherPrefixTable) string {
	d := stopHeader + stopUsersTable + stopUsersRow
	for _, tb := range tables {
		d += tb.sql()
	}
	return d
}

// checkOtherPrefixRows fails for each row of the tables in the output
// that is not the row that its want gives, byte for byte and in order,
// and for a canary anywhere in the output.
func checkOtherPrefixRows(t *testing.T, out []byte, tables []otherPrefixTable) {
	t.Helper()
	assertNoCanary(t, "stdout", out, otherPrefixCanary)
	for _, tb := range tables {
		got, want := rowValues(t, out, tb.name), tb.want()
		same := len(got) == len(want)
		for _, row := range got {
			if !slices.ContainsFunc(want, func(w []string) bool { return slices.Equal(w, row) }) {
				same = false
				t.Errorf("%s: the output holds the row %q, which is not wanted", tb.name, row)
			}
		}
		for _, row := range want {
			if !slices.ContainsFunc(got, func(g []string) bool { return slices.Equal(g, row) }) {
				same = false
				t.Errorf("%s: the output does not hold the row %q", tb.name, row)
			}
		}
		if same && !slices.EqualFunc(got, want, slices.Equal[[]string]) {
			t.Errorf("%s: the rows are not in the order of the dump: %q", tb.name, got)
		}
	}
}
