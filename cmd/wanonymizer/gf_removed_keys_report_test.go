package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/testutil"
)

// keyTableBlock returns the lines of the text report on the table of keys
// table: its head line and the indented lines under it.
func keyTableBlock(t *testing.T, stderr []byte, table string) string {
	t.Helper()
	_, rest, ok := strings.Cut("\n"+string(stderr), "\ntable of keys "+table+": ")
	if !ok {
		t.Fatalf("the text report has no table of keys %s", table)
	}
	lines := strings.Split(rest, "\n")
	n := 1
	for n < len(lines) && strings.HasPrefix(lines[n], " ") {
		n++
	}
	return strings.Join(lines[:n], "\n")
}

// jsonListsRows reports whether n holds an object with the string name
// and the number rows, at any depth.
func jsonListsRows(n *jsonNode, name string, rows int) bool {
	if n.isObj {
		has := func(want any) bool {
			return slices.ContainsFunc(n.vals, func(v *jsonNode) bool { return !v.isObj && !v.isArr && v.val == want })
		}
		if has(name) && has(json.Number(strconv.Itoa(rows))) {
			return true
		}
	}
	return slices.ContainsFunc(n.vals, func(v *jsonNode) bool { return jsonListsRows(v, name, rows) })
}

// Q-022.AC-02 (D-10; constitution: never silent): in a default and a
// --strict run, both reports give each entry table of Gravity Forms the
// names of the rules that removed its rows, each with the number of rows
// that it removed there: the rows of each gform_product_info_* key count
// under that one name. The recorded base of M-011.AC-03 holds that a table
// with no such row, and every other table with a removed key, keeps its
// report.
func TestTheReportsCountTheRemovedRowsOfAGravityFormsEntryTable(t *testing.T) {
	const info, order = "gform_product_info_*", "payment_element_order"
	rows := func(keys ...string) string {
		var out []string
		for i, k := range keys {
			value := gfProductInfo
			if k == order {
				value = gfPaymentElementOrder
			}
			out = append(out, fmt.Sprintf("(%d,1,%d,'%s',%s,'')", i+1, i+1, k, sqlStr(value)))
		}
		return strings.Join(out, ",")
	}
	dump := formsDumpOf(t, [][2]string{
		{"wp_2_gf_entry_meta", rows(order)},
		{"wp_gf_entry_meta", rows("gform_product_info__", "gform_product_info_1_", "gform_product_info_1_1", order, order)},
	})
	want := []struct {
		table, rule string
		rows        int
	}{{"wp_gf_entry_meta", info, 3}, {"wp_gf_entry_meta", order, 2}, {"wp_2_gf_entry_meta", order, 1}}
	for _, mode := range q008Modes {
		t.Run(mode.name, func(t *testing.T) {
			r, raw := wooRun(t, dump, testutil.Realistic, testutil.FileInput, "gf removed keys report "+mode.name, mode.extra...)
			mustExit(t, r, 0)
			d := json.NewDecoder(bytes.NewReader(raw))
			d.UseNumber()
			rep, err := parseJSONNode(d)
			if err != nil {
				t.Fatalf("the --report JSON does not read: %v", err)
			}
			tables := map[string]*jsonNode{}
			for _, n := range rep.get("key_tables").vals {
				tables[n.get("name").str()] = n
			}
			for _, w := range want {
				re := regexp.MustCompile(regexp.QuoteMeta(w.rule) + `[^\n,;]*\b` + strconv.Itoa(w.rows) + ` rows?\b`)
				if block := keyTableBlock(t, r.stderr, w.table); !re.MatchString(block) {
					t.Errorf("the text report does not name %s with %d removed rows of %s:\n%s", w.rule, w.rows, w.table, block)
				}
				if n := tables[w.table]; n == nil || !jsonListsRows(n, w.rule, w.rows) {
					t.Errorf("the --report JSON does not name %s with %d removed rows of %s", w.rule, w.rows, w.table)
				}
			}
		})
	}
}
