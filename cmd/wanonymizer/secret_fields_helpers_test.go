package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// textField is a name with no hint: the value under it is swept as text.
const textField = "acme_note"

// secretField is a value under the name of a column, a key, or a field.
type secretField struct{ name, value string }

// secretFlags are the values that stay under each secret name (Q-020
// D-01).
var secretFlags = []string{"yes", "no", "on", "off", "true", "false", "0", "1"}

// phpJSON is v as PHP's json_encode() writes it, with \/ for each /.
func phpJSON(t *testing.T, v any) string {
	t.Helper()
	var b bytes.Buffer
	enc := json.NewEncoder(&b)
	enc.SetEscapeHTML(false)
	if err := enc.Encode(v); err != nil {
		t.Fatal(err)
	}
	return strings.ReplaceAll(strings.TrimSuffix(b.String(), "\n"), "/", `\/`)
}

// sweepSecretFields runs anonymize on a dump with the tables of before
// that holds each field in every place where the sweep meets a value: as
// a column of a table without a rule, a key without a rule, a field and
// a list of a serialized and of a JSON value, and, for a textField, the
// content of a post. It returns the output, and the value of each field
// after the run by its place, in the order of fields. The serialized
// values must read back as PHP reads them, and the field after each
// value must stay.
func sweepSecretFields(t *testing.T, before string, fields []secretField) (out []byte, got []map[string]string) {
	t.Helper()
	const after = "kcnry after, 42"
	var in strings.Builder
	in.WriteString(stopHeader + before)
	var options, posts []string
	for i, f := range fields {
		list := phpArr([]phpElem{{f.name, phpList(phpStr(f.value))}})
		ser := phpArr([]phpElem{{f.name, phpStr(f.value)}, {"acme_list", list}, {"acme_after", phpStr(after)}})
		js := phpJSON(t, map[string]any{f.name: f.value, "acme_list": map[string]any{f.name: []string{f.value}}, "acme_after": after})
		table := fmt.Sprintf("wp_acme_s%d", i)
		in.WriteString(ddl(table, []string{"`id` int NOT NULL", "`" + f.name + "` longtext", "`data` longtext", "`doc` longtext"}))
		in.WriteString(insert(table, "(1,"+sqlStr(f.value)+","+sqlStr(ser)+","+sqlStr(js)+")"))
		options = append(options, fmt.Sprintf("(%d,%s,%s,'no')", i+1, sqlStr(f.name), sqlStr(f.value)))
		content := "Kcnry content" // the other names stand for no post
		if f.name == textField {
			content = f.value
		}
		posts = append(posts, postRow(i+1, sqlStr(content), "'Kcnry title'"))
	}
	in.WriteString(optionsDDL("wp_options") + insert("wp_options", options...) + postsDDL + insert("wp_posts", posts...))
	r, _, raw := anonymizeDump(t, in.String())
	assertNoCanary(t, "stderr", r.stderr, sweptCanary)
	assertNoCanary(t, "the report", raw, sweptCanary)
	opts, contents := rowCells(t, r.stdout, "wp_options"), rowCells(t, r.stdout, "wp_posts")
	if len(opts) != len(fields) || len(contents) != len(fields) {
		t.Fatalf("%d options and %d posts in the output, want %d each", len(opts), len(contents), len(fields))
	}
	for i, f := range fields {
		rows := rowCells(t, r.stdout, fmt.Sprintf("wp_acme_s%d", i))
		if len(rows) != 1 || len(rows[0]) != 4 {
			t.Fatalf("wp_acme_s%d: %v, want 1 row of 4 values", i, rows)
		}
		ser, js := plainLeaves(t, "data", rows[0][2].val), jsonStrings(t, rows[0][3].val)
		for form, m := range map[string]map[string]string{"serialized": ser, "JSON": js} {
			if len(m) != 3 || m["acme_after"] != after {
				t.Errorf("%s = %q: the %s value holds %q, want 3 strings and acme_after as it was", f.name, f.value, form, m)
			}
		}
		places := map[string]string{
			"a column": rows[0][1].val, "an option": opts[i][2].val,
			"a serialized field": ser[f.name], "a list in a serialized value": ser["acme_list/"+f.name+"/0"],
			"a JSON property": js[f.name], "a list in a JSON value": js["acme_list/"+f.name+"/0"],
		}
		if f.name == textField {
			places["a post's content"] = contents[i][4].val
		}
		got = append(got, places)
	}
	return r.stdout, got
}

// checkSecretFields sweeps the values of emptied and kept in every place
// and fails for each of emptied that is not empty after the run, and
// each of kept that is not as it was.
func checkSecretFields(t *testing.T, emptied, kept []secretField) {
	t.Helper()
	out, got := sweepSecretFields(t, "", slices.Concat(emptied, kept))
	for i, places := range got {
		for place, v := range places {
			if i < len(emptied) {
				if v != "" {
					t.Errorf("%s = %q in %s: %q, want it empty", emptied[i].name, emptied[i].value, place, v)
				}
			} else if k := kept[i-len(emptied)]; v != k.value {
				t.Errorf("%s = %q in %s: %q, want it as it is", k.name, k.value, place, v)
			}
		}
	}
	assertNoCanary(t, "stdout", out, sweptCanary)
}

// checkDocsNames fails for each name that docs/sweep.md does not list as
// a code span.
func checkDocsNames(t *testing.T, names []string) {
	t.Helper()
	page := readFile(t, filepath.Join("..", "..", "docs", "sweep.md"))
	for _, n := range names {
		if !bytes.Contains(page, []byte("`"+n+"`")) {
			t.Errorf("docs/sweep.md does not list the name `%s`", n)
		}
	}
}

// sweptText is a text and what it is after the sweep.
type sweptText struct{ in, want string }

// checkSweptTexts sweeps each text in every place, with the tables of
// before in the dump, and fails for each that is not its want. In a
// want, want(out) puts what only the output gives, such as the
// replacement of an email.
func checkSweptTexts(t *testing.T, before string, texts []sweptText, want func(out []byte, want string) string) {
	t.Helper()
	fields := make([]secretField, len(texts))
	for i, x := range texts {
		fields[i] = secretField{textField, x.in}
	}
	out, got := sweepSecretFields(t, before, fields)
	for i, places := range got {
		w := want(out, texts[i].want)
		for place, v := range places {
			if v != w {
				t.Errorf("%q in %s:\n got %q\nwant %q", texts[i].in, place, v, w)
			}
		}
	}
	assertNoCanary(t, "stdout", out, sweptCanary)
}

// asWritten is the want of checkSweptTexts for texts whose wants hold no
// part that only the output gives.
func asWritten(_ []byte, want string) string { return want }

// janesAddress is the email of the user of janesUser, and janesMark
// stands in a want for its replacement, written with %40.
const (
	janesAddress = "scnry.jane@scnry-shop.it"
	janesMark    = "<jane>"
)

// janesUser is a users table with one user, whose email is janesAddress.
var janesUser = stopUsersTable + insert("wp_users",
	"(1,'rcnry_jane','$P$Brcnry.pass','rcnry-jane',"+sqlStr(janesAddress)+",'','2020-01-02 03:04:05','',0,'Rcnry Jane')")

// withJanesReplacement puts the new email that the users table of
// janesUser holds in out, its @ written as %40, for each janesMark.
func withJanesReplacement(t *testing.T) func(out []byte, want string) string {
	return func(out []byte, want string) string {
		t.Helper()
		rows := rowCells(t, out, "wp_users")
		if len(rows) != 1 || !strings.HasSuffix(rows[0][colEmail].val, "@example.com") {
			t.Fatalf("wp_users: %v, want one user with a new email at example.com", rows)
		}
		return strings.ReplaceAll(want, janesMark, strings.Replace(rows[0][colEmail].val, "@", "%40", 1))
	}
}
