package main

import (
	"encoding/json"
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/testutil"
)

// tree is an array with string keys, in order: a serialized array, or a
// JSON object. A value is a string, a tree, or a []any, which is a list.
type tree []treeField

type treeField struct {
	key string
	val any
}

// phpTree is v as PHP's serialize() writes it.
func phpTree(v any) string {
	switch v := v.(type) {
	case tree:
		elems := make([]phpElem, len(v))
		for i, f := range v {
			elems[i] = phpElem{f.key, phpTree(f.val)}
		}
		return phpArr(elems)
	case []any:
		vals := make([]string, len(v))
		for i, e := range v {
			vals[i] = phpTree(e)
		}
		return phpList(vals...)
	}
	return phpStr(v.(string))
}

// jsonTree is v as a JSON text.
func jsonTree(t *testing.T, v any) string {
	t.Helper()
	parts := func(n int, part func(i int) string) string {
		out := make([]string, n)
		for i := range out {
			out[i] = part(i)
		}
		return strings.Join(out, ",")
	}
	switch v := v.(type) {
	case tree:
		return "{" + parts(len(v), func(i int) string { return jsonTree(t, v[i].key) + ":" + jsonTree(t, v[i].val) }) + "}"
	case []any:
		return "[" + parts(len(v), func(i int) string { return jsonTree(t, v[i]) }) + "]"
	}
	b, err := json.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

// treeForm is one of the two forms in which optionTrees stores a tree,
// and what the names of its options start with.
type treeForm struct {
	name, prefix string
	write        func(t *testing.T, v any) string
	read         func(t *testing.T, text string) map[string]string
}

var treeForms = []treeForm{
	{"serialized", "acme_", func(_ *testing.T, v any) string { return phpTree(v) },
		func(t *testing.T, text string) map[string]string { return plainLeaves(t, "an option", text) }},
	{"JSON", "acme_json_", jsonTree, jsonStrings},
}

// optionTree is a tree that an option without a rule holds: the name of
// the option is a prefix of treeForm and key.
type optionTree struct {
	key string
	val any
}

// anonymizeTrees runs anonymize on a dump with the tables of before and
// an options table that holds each tree in both forms. It returns the
// output, and get, which gives the strings of the tree of key in a form
// after the run, by their path: the keys and list indexes joined by /.
func anonymizeTrees(t *testing.T, before string, trees []optionTree) (out []byte, get func(f treeForm, key string) map[string]string) {
	t.Helper()
	var rows []string
	for _, f := range treeForms {
		for _, tr := range trees {
			rows = append(rows, fmt.Sprintf("(%d,%s,%s,'no')", len(rows)+1, sqlStr(f.prefix+tr.key), sqlStr(f.write(t, tr.val))))
		}
	}
	r, _, _ := anonymizeDump(t, stopHeader+before+optionsDDL("wp_options")+insert("wp_options", rows...))
	opts := keyValues(t, r.stdout, "wp_options", 1, 2)
	return r.stdout, func(f treeForm, key string) map[string]string {
		t.Helper()
		text, ok := opts[f.prefix+key]
		if !ok {
			t.Fatalf("the output has no option %s%s", f.prefix, key)
		}
		return f.read(t, text)
	}
}

// hintNames are a name of each kind of name hint, by the kinds of
// hintCases.
var hintNames = func() [][2]string {
	var out [][2]string
	for _, h := range hintCases {
		out = append(out, [2]string{h.kind, h.name})
	}
	return out
}()

// hintedWrong reports why got is not what a name hint of kind (a kind of
// hintCases) gives orig in the realistic style, or "". An orig under a
// phone hint must hold a digit.
func hintedWrong(kind, orig, got string) string {
	if kind == "phone" {
		return samePhoneForm(got, orig)
	}
	i := slices.IndexFunc(hintCases, func(h hintCase) bool { return h.kind == kind })
	return hintCases[i].check(testutil.Realistic, got)
}

// namedValue is a value under the name of a column, a key, or a field.
type namedValue struct{ name, value string }

// inEveryPlace runs anonymize on a dump with the tables of before that
// holds each value under its name: as a column of a table without a rule,
// a key without a rule, a serialized field and a JSON property, and a
// list under such a field. own is the value after the run in each of
// these places, and under the same in a field acme_note under a field of
// that name, in a serialized and in a JSON value; both are by place, in
// the order of values.
func inEveryPlace(t *testing.T, before string, values []namedValue) (out []byte, own, under []map[string]string) {
	t.Helper()
	var in strings.Builder
	in.WriteString(stopHeader + before)
	var options []string
	for i, v := range values {
		box := tree{
			{v.name, v.value},
			{"acme_list", tree{{v.name, []any{v.value}}}},
			{"acme_box", tree{{v.name, tree{{"acme_note", v.value}}}}},
		}
		table := fmt.Sprintf("wp_acme_t%d", i)
		in.WriteString(ddl(table, []string{"`id` int NOT NULL", "`" + v.name + "` varchar(200) NOT NULL", "`data` longtext", "`doc` longtext"}))
		in.WriteString(insert(table, "(1,"+sqlStr(v.value)+","+sqlStr(phpTree(box))+","+sqlStr(jsonTree(t, box))+")"))
		options = append(options, fmt.Sprintf("(%d,'acme_%s_%d',%s,'no')", i+1, v.name, i, sqlStr(v.value)))
	}
	in.WriteString(optionsDDL("wp_options") + insert("wp_options", options...))
	r, _, _ := anonymizeDump(t, in.String())
	opts := keyValues(t, r.stdout, "wp_options", 1, 2)
	for i, v := range values {
		rows := rowCells(t, r.stdout, fmt.Sprintf("wp_acme_t%d", i))
		if len(rows) != 1 || len(rows[0]) != 4 {
			t.Fatalf("wp_acme_t%d: %v, want 1 row of 4 values", i, rows)
		}
		ser, js := plainLeaves(t, "data", rows[0][2].val), jsonStrings(t, rows[0][3].val)
		list, note := "acme_list/"+v.name+"/0", "acme_box/"+v.name+"/acme_note"
		for _, m := range []map[string]string{ser, js} {
			if len(m) != 3 {
				t.Fatalf("%s = %q: %d strings in its serialized or JSON value, want 3: %q", v.name, v.value, len(m), m)
			}
		}
		own = append(own, map[string]string{
			"a column": rows[0][1].val, "a key": opts[fmt.Sprintf("acme_%s_%d", v.name, i)],
			"a serialized field": ser[v.name], "a list in a serialized value": ser[list],
			"a JSON property": js[v.name], "a list in a JSON value": js[list],
		})
		under = append(under, map[string]string{"a serialized field": ser[note], "a JSON property": js[note]})
	}
	return r.stdout, own, under
}
