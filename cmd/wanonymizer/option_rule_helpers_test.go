package main

import (
	"bytes"
	"fmt"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/testutil"
)

// q007Option is an option that a Q-007 test puts in a dump of its own:
// its name and its value as WordPress stores it.
type q007Option struct {
	name, value string
}

// q007OptionRow returns the option as row i (from 0) of a wp_options
// INSERT of the WooCommerce fixture's columns: its ID i+1, autoload off.
func q007OptionRow(i int, o q007Option) string {
	return "(" + strconv.Itoa(i+1) + "," + sqlStr(o.name) + "," + sqlStr(o.value) + ",'off')"
}

// q007OptionsDump returns a dump of the WooCommerce fixture's wp_options
// table that holds the options, in their order.
func q007OptionsDump(t *testing.T, opts []q007Option) []byte {
	t.Helper()
	rows := make([]string, len(opts))
	for i, o := range opts {
		rows[i] = q007OptionRow(i, o)
	}
	return []byte("SET NAMES utf8mb4;\n" + createTableOf(t, readTestdata(t, wooFixture+".sql"), "wp_options") +
		"INSERT INTO `wp_options` VALUES " + strings.Join(rows, ",") + ";\n")
}

// q007KeyTable returns the report's table of keys name, and fails the
// test when the report has none.
func q007KeyTable(t *testing.T, raw []byte, name string) jsonKeyTable {
	t.Helper()
	rep := decodeReport(t, raw)
	i := slices.IndexFunc(rep.KeyTables, func(k jsonKeyTable) bool { return k.Name == name })
	if i < 0 {
		t.Fatalf("the report has no table of keys %s: %+v", name, rep.KeyTables)
	}
	return rep.KeyTables[i]
}

// assertKeyTableNotSwept fails when the sweep changed a value in the
// table of keys name: each value that the test checks there is then the
// work of a rule, not of the second net.
func assertKeyTableNotSwept(t *testing.T, raw []byte, name string) {
	t.Helper()
	if k := q007KeyTable(t, raw, name); k.ValuesChanged != (jsonCounts{}) {
		t.Errorf("the sweep changed %+v in %s (keys without a rule: %+v): a value has no rule",
			k.ValuesChanged, name, k.KeysWithoutRule)
	}
}

// assertColumnsNotSwept fails when the sweep changed a value in a column
// of table: each value that the test checks there is then the work of a
// rule.
func assertColumnsNotSwept(t *testing.T, raw []byte, table string) {
	t.Helper()
	for _, c := range decodeReport(t, raw).SweptColumns {
		if c.Table == table && (c.ValuesChanged != jsonCounts{}) {
			t.Errorf("the sweep changed %+v in column %s of %s: a value has no rule", c.ValuesChanged, c.Column, table)
		}
	}
}

// assertOptionsKeptUnderStrict runs a dump of the options alone with
// --strict, which removes the row of each key without a rule, and fails
// unless each option's row is in the output byte for byte and the
// report names no key of wp_options without a rule and counts no row
// removed without one.
func assertOptionsKeptUnderStrict(t *testing.T, seed string, opts []q007Option) {
	t.Helper()
	r, raw := wooRun(t, q007OptionsDump(t, opts), testutil.Realistic, testutil.FileInput, seed, "--strict")
	mustExit(t, r, 0)
	for i, o := range opts {
		if row := q007OptionRow(i, o); !bytes.Contains(r.stdout, []byte(row)) {
			t.Errorf("the option %s is not in the output byte for byte: want the row %s", o.name, row)
		}
	}
	k := q007KeyTable(t, raw, "wp_options")
	if len(k.KeysWithoutRule) != 0 || k.OtherKeysWithoutRule.Keys != 0 || k.RowsRemovedWithoutRule != 0 {
		t.Errorf("the report lists keys of wp_options without a rule: %+v, %d other keys, %d rows removed without a rule",
			k.KeysWithoutRule, k.OtherKeysWithoutRule.Keys, k.RowsRemovedWithoutRule)
	}
}

// phpObj is a serialized object of class cls whose properties are all
// private, each name behind the \0Class\0 prefix that PHP gives a
// private property, as every property of the PayPal Payments 4.2.3
// entities is.
func phpObj(cls string, props []phpElem) string {
	var b strings.Builder
	fmt.Fprintf(&b, "O:%d:\"%s\":%d:{", len(cls), cls, len(props))
	for _, p := range props {
		b.WriteString(phpStr("\x00"+cls+"\x00"+p.key) + p.val)
	}
	b.WriteString("}")
	return b.String()
}

// phpStdClass is a serialized stdClass object, as PHP's json_decode
// makes one: public properties, with no prefix.
func phpStdClass(props []phpElem) string {
	var b strings.Builder
	fmt.Fprintf(&b, "O:8:\"stdClass\":%d:{", len(props))
	for _, p := range props {
		b.WriteString(phpStr(p.key) + p.val)
	}
	b.WriteString("}")
	return b.String()
}

// sqlStrNUL is s as a quoted SQL string, escaped as mysqldump writes it,
// a NUL byte as \0.
func sqlStrNUL(s string) string {
	return strings.ReplaceAll(sqlStr(s), "\x00", `\0`)
}
