package main

import (
	"fmt"
	"strconv"
	"strings"
	"testing"
)

// assertUnreadableReports checks that the JSON report counts the values
// of want as unreadable, no more and no less, and that a line of the text
// report names each table and key or column with its count.
func assertUnreadableReports(t *testing.T, r result, rep jsonReport, want ...jsonUnreadable) {
	t.Helper()
	if !sameUnreadable(rep.UnreadableValues, want) {
		t.Errorf("unreadable_values = %+v, want %+v", rep.UnreadableValues, want)
	}
	for _, u := range want {
		found := false
		for _, l := range strings.Split(string(r.stderr), "\n") {
			found = found || word(u.Table).MatchString(l) && word(u.Key+u.Column).MatchString(l) &&
				strings.Contains(strings.ToLower(l), "unreadable") && word(strconv.Itoa(u.Values)).MatchString(l)
		}
		if !found {
			t.Errorf("no line of the text report names the %d unreadable values of %s, %s; stderr:\n%s", u.Values, u.Table, u.Key+u.Column, r.stderr)
		}
	}
}

// Q-021.AC-06 (D-07): a serialized array of 65,535 bytes that a text
// column cut in the middle of a string is empty, and both reports count
// it by its table and key or column: in a column of a table without a
// rule, in a key without a rule, in a key that a rule keeps, and in a
// column that a rule keeps.
func TestAnonymizeEmptiesASerializedValueCutAtTheEndOfItsColumn(t *testing.T) {
	const columnBytes = 65535
	items := make([]string, 2000)
	for i := range items {
		items[i] = phpStr(fmt.Sprintf("Scnry person %04d of a long list", i))
	}
	cut := phpList(items...)[:columnBytes]
	if i := strings.LastIndex(cut, "Scnry"); i < 0 || strings.Contains(cut[i:], `"`) {
		t.Fatalf("the value is not cut inside a string: it ends in %q", cut[len(cut)-40:])
	}
	in := stopHeader +
		ddl("wp_acme_cache", []string{"`id` int NOT NULL", "`payload` text NOT NULL"}) +
		insert("wp_acme_cache", "(1,"+sqlStr(cut)+")", "(2,'Kcnry payload')") +
		optionsDDL("wp_options") + insert("wp_options", "(1,'acme_people',"+sqlStr(cut)+",'no')", "(2,'acme_other','Kcnry other','no')") +
		metaDDL("wp_usermeta", "umeta_id", "user_id") +
		insert("wp_usermeta", "(1,1,'dismissed_wp_pointers',"+sqlStr(cut)+")", "(2,1,'rich_editing','true')") +
		postsDDL + insert("wp_posts", postRow(1, sqlStr(cut), "'Kcnry title'"))
	r, rep, raw := anonymizeDump(t, in)
	for what, b := range map[string][]byte{"stdout": r.stdout, "stderr": r.stderr, "the JSON report": raw} {
		assertNoCanary(t, what, b, sweptCanary)
	}

	cache, posts := rowCells(t, r.stdout, "wp_acme_cache"), rowCells(t, r.stdout, "wp_posts")
	if len(cache) != 2 || len(posts) != 1 {
		t.Fatalf("%d rows of wp_acme_cache and %d of wp_posts, want 2 and 1", len(cache), len(posts))
	}
	opts, meta := keyValues(t, r.stdout, "wp_options", 1, 2), keyValues(t, r.stdout, "wp_usermeta", 2, 3)
	for _, c := range []struct{ where, got, want string }{
		{"wp_acme_cache payload", cache[0][1].val, ""},
		{"wp_acme_cache payload of the other row", cache[1][1].val, "Kcnry payload"},
		{"wp_options acme_people", opts["acme_people"], ""},
		{"wp_options acme_other", opts["acme_other"], "Kcnry other"},
		{"wp_usermeta dismissed_wp_pointers", meta["dismissed_wp_pointers"], ""},
		{"wp_usermeta rich_editing", meta["rich_editing"], "true"},
		{"wp_posts post_content", posts[0][4].val, ""},
	} {
		if c.got != c.want {
			t.Errorf("%s holds %d bytes, %.60q; want %q", c.where, len(c.got), c.got, c.want)
		}
	}
	assertUnreadableReports(t, r, rep,
		jsonUnreadable{Table: "wp_acme_cache", Column: "payload", Values: 1},
		jsonUnreadable{Table: "wp_options", Key: "acme_people", Values: 1},
		jsonUnreadable{Table: "wp_usermeta", Key: "dismissed_wp_pointers", Values: 1},
		jsonUnreadable{Table: "wp_posts", Column: "post_content", Values: 1})
}

// Q-021.AC-06 (D-07): an array, an object of each kind, and a string is
// empty wherever its cut falls, from the shortest start of D-07 (a:2:{,
// O:8:", C:8:", s:14:") to the value less its last byte. The report
// counts each.
func TestAnonymizeEmptiesASerializedValueCutAtAnyByte(t *testing.T) {
	values := []struct{ start, whole string }{
		{`a:2:{`, phpArr([]phpElem{{"name", phpStr("Scnry; Mario}")}, {"more", phpList("i:7;", "d:0.5;", "b:1;", "N;")}})},
		{`O:8:"`, phpStdClass([]phpElem{{"name", phpStr("Scnry Mario")}, {"n", "i:7;"}})},
		{`C:8:"`, `C:8:"KcnryBox":16:{s:9:"Scnry Bob";}`},
		{`s:14:"`, phpStr(`Scnry "Mario";`)},
	}
	var cuts, rows []string
	for _, v := range values {
		if !strings.HasPrefix(v.whole, v.start) {
			t.Fatalf("the test's value %q does not start with %q", v.whole, v.start)
		}
		for n := len(v.start); n < len(v.whole); n++ {
			cuts = append(cuts, v.whole[:n])
			rows = append(rows, fmt.Sprintf("(%d,%s)", len(cuts), sqlStr(v.whole[:n])))
		}
	}
	r, rep, _ := anonymizeDump(t, stopHeader+
		ddl("wp_acme_cache", []string{"`id` int NOT NULL", "`payload` text NOT NULL"})+insert("wp_acme_cache", rows...))
	got := rowCells(t, r.stdout, "wp_acme_cache")
	if len(got) != len(cuts) {
		t.Fatalf("wp_acme_cache: %d rows, want %d", len(got), len(cuts))
	}
	for i, cut := range cuts {
		if got[i][1].val != "" {
			t.Errorf("the cut value %q became %q, want it empty", cut, got[i][1].val)
		}
	}
	assertUnreadableReports(t, r, rep, jsonUnreadable{Table: "wp_acme_cache", Column: "payload", Values: len(cuts)})
}

// Q-021.AC-06 (D-10): a string inside a swept serialized or JSON value
// that is a cut serialized value is emptied alone, whatever byte its cut
// falls after, a ; and a } included, also two levels deep. The other
// elements stay, the s: lengths are right, and both reports count the
// string by the table and the key or column of the value.
func TestAnonymizeEmptiesOnlyTheCutStringInsideASerializedOrJSONValue(t *testing.T) {
	cuts := []string{
		`a:2:{s:4:"name";s:11:"Scnry Ma`,
		`a:2:{s:4:"name";s:11:"Scnry Mario";`,
		`a:2:{s:4:"name";a:1:{i:0;s:11:"Scnry Mario";}`,
		`O:8:"stdClass":2:{s:4:"name";s:11:"Scnry Mario"`,
		`C:8:"KcnryBox":16:{s:9:"Scnry`,
		`s:20:"Scnry Mario`,
	}
	whole := phpArr([]phpElem{{"kcnry", phpStr("Kcnry inner")}})
	places := []struct {
		column string
		of     func(s string) string
	}{
		{"data", func(s string) string {
			return phpArr([]phpElem{{"before", phpStr("Kcnry before")}, {"cut", phpStr(s)}, {"whole", phpStr(whole)}, {"after", "i:5;"}})
		}},
		{"nested", func(s string) string {
			return phpArr([]phpElem{{"outer", phpStr(phpArr([]phpElem{{"cut", phpStr(s)}, {"next", phpStr("Kcnry next")}}))}, {"after", "i:5;"}})
		}},
		{"doc", func(s string) string {
			return `{"before":"Kcnry before","cut":` + strconv.Quote(s) + `,"list":["Kcnry item",5]}`
		}},
	}
	cols := []string{"`id` int NOT NULL"}
	for _, p := range places {
		cols = append(cols, "`"+p.column+"` longtext NOT NULL")
	}
	var rows, options []string
	for i, c := range cuts {
		cells := []string{fmt.Sprint(i + 1)}
		for _, p := range places {
			cells = append(cells, sqlStr(p.of(c)))
			options = append(options, fmt.Sprintf("(%d,'acme_%s_%d',%s,'no')", len(options)+1, p.column, i, sqlStr(p.of(c))))
		}
		rows = append(rows, "("+strings.Join(cells, ",")+")")
	}
	r, rep, _ := anonymizeDump(t, stopHeader+ddl("wp_acme_cache", cols)+insert("wp_acme_cache", rows...)+
		optionsDDL("wp_options")+insert("wp_options", options...))
	assertNoCanary(t, "stdout", r.stdout, sweptCanary)

	got := rowCells(t, r.stdout, "wp_acme_cache")
	if len(got) != len(cuts) {
		t.Fatalf("wp_acme_cache: %d rows, want %d", len(got), len(cuts))
	}
	opts := keyValues(t, r.stdout, "wp_options", 1, 2)
	var want []jsonUnreadable
	for j, p := range places {
		want = append(want, jsonUnreadable{Table: "wp_acme_cache", Column: p.column, Values: len(cuts)})
		for i, c := range cuts {
			if v := got[i][1+j].val; v != p.of("") {
				t.Errorf("column %s with the cut string %q = %q, want %q", p.column, c, v, p.of(""))
			}
			key := fmt.Sprintf("acme_%s_%d", p.column, i)
			if opts[key] != p.of("") {
				t.Errorf("key %s with the cut string %q = %q, want %q", key, c, opts[key], p.of(""))
			}
			want = append(want, jsonUnreadable{Table: "wp_options", Key: key, Values: 1})
		}
	}
	assertUnreadableReports(t, r, rep, want...)
}

// Q-021.AC-06 (D-07), edges: a serialized value that is whole stays, and
// so does a text that only resembles the start of one, alone and as a
// string inside a serialized and a JSON value; no report counts one.
func TestAnonymizeKeepsAWholeSerializedValueAndTextThatResemblesOne(t *testing.T) {
	kept := []string{
		phpArr([]phpElem{{"kcnry", phpStr("Kcnry; name}")}}),
		`a:0:{}`,
		phpStdClass([]phpElem{{"kcnry", phpStr("Kcnry")}}),
		phpStr("Kcnry text"),
		`b:1;`, `i:7;`, `N;`,
		`a: note`, `a:5`, `a:5: Kcnry`, `a:b:{`, `s: note`, `s:12`, `s:12: Kcnry`, `O: note`, `O:8 Kcnry`, `C:8: Kcnry`,
		`Kcnry a:5:{`, `as:12:"Kcnry`,
	}
	var rows []string
	for i, v := range kept {
		rows = append(rows, fmt.Sprintf("(%d,%s,%s,%s)", i+1, sqlStr(v),
			sqlStr(phpArr([]phpElem{{"kcnry", phpStr(v)}})), sqlStr(`{"kcnry":`+strconv.Quote(v)+`}`)))
	}
	r, rep, _ := anonymizeDump(t, stopHeader+ddl("wp_acme_cache", []string{
		"`id` int NOT NULL", "`payload` text NOT NULL", "`data` text NOT NULL", "`doc` text NOT NULL",
	})+insert("wp_acme_cache", rows...))
	got := rowCells(t, r.stdout, "wp_acme_cache")
	if len(got) != len(kept) {
		t.Fatalf("wp_acme_cache: %d rows, want %d", len(got), len(kept))
	}
	for i, v := range kept {
		for j, want := range []string{v, phpArr([]phpElem{{"kcnry", phpStr(v)}}), `{"kcnry":` + strconv.Quote(v) + `}`} {
			if got[i][1+j].val != want {
				t.Errorf("value %d of the row of %q = %q, want %q as it is", j+2, v, got[i][1+j].val, want)
			}
		}
	}
	assertUnreadableReports(t, r, rep)
}
