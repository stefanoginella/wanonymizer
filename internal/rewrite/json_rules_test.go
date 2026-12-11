package rewrite_test

import (
	"bytes"
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/rewrite"
)

// actionArgs is the JSON of an Action Scheduler action's args as
// WordPress writes it: the hook, its args with a customer's fields, and
// a locale; a kept string holds a \u escape and an escaped slash.
const actionArgs = `["woocommerce_created_customer",[23,{"first_name":"Ada","source":"caf\u00e9-checkout",` +
	`"note":"a\/b","user_email":"ada@mail.test","role":"customer"},true],"en_US"]`

// M-005.AC-06 (D-15; risk: a rewritten value breaks the dump): the field
// rules of a JSON value replace the strings that their paths name, by
// index in an array, * for each element, and property in an object,
// each written as a JSON string in the style of the old one (\u when
// the old one or the rule asks for it); every other byte of the value,
// escapes included, stays, and the sweep's visitor sees only the
// strings that no rule names.
func TestRewriteJSONReplacesTheFieldsThatItsRulesNameAndKeepsEveryOtherByte(t *testing.T) {
	to := func(v string) func([]byte) []byte { return func([]byte) []byte { return []byte(v) } }
	var leaves []string
	got, err := rewrite.RewriteJSONWith([]byte(actionArgs), []rewrite.Rule{
		{Path: "1.1.first_name", Replace: to("Zoë")},
		{Path: "1.1.user_email", Replace: to(`m"x@example.com`)},
		{Path: "1.1.source", Replace: to("thé")},
		{Path: "1.1.role", Replace: to("Zoë"), ASCII: true},
		{Path: "2", Replace: func(old []byte) []byte { return old }},
	}, rewrite.Visitor{Leaf: func(_ []string, old []byte) []byte {
		leaves = append(leaves, string(old))
		return old
	}})
	if err != nil {
		t.Fatalf("RewriteJSONWith: %v", err)
	}
	want := `["woocommerce_created_customer",[23,{"first_name":"Zoë","source":"th\u00e9",` +
		`"note":"a\/b","user_email":"m\"x@example.com","role":"Zo\u00eb"},true],"en_US"]`
	if string(got) != want {
		t.Errorf("RewriteJSONWith gave\n%s\nwant\n%s", got, want)
	}
	if wantLeaves := []string{"woocommerce_created_customer", "a/b"}; !slices.Equal(leaves, wantLeaves) {
		t.Errorf("the visitor saw %q, want only the strings that no rule names %q", leaves, wantLeaves)
	}

	got, err = rewrite.RewriteJSON([]byte(`{"a":[{"n":"x"},{"n":"y"},null,{"m":1}],"b":{"n":"z"}}`),
		[]rewrite.Rule{{Path: "a.*.n", Replace: to("w")}, {Path: "b", All: true, Replace: to("")}})
	if want := `{"a":[{"n":"w"},{"n":"w"},null,{"m":1}],"b":{"n":""}}`; err != nil || string(got) != want {
		t.Errorf("RewriteJSON with * and an All rule = %s, %v; want %s", got, err, want)
	}
}

// M-005.AC-06 (D-15; constitution: never silent): a rule's path that
// meets its field in another shape than a string makes the value
// unreadable, before any rule replaces a string, so that the caller
// empties it rather than copy a field that no rule read; a path that
// meets null, true, false, or an empty string, or that the value does
// not hold, changes nothing.
func TestRewriteJSONReportsAPathThatMeetsAnotherShapeAsUnreadable(t *testing.T) {
	called := false
	rule := func(path string) []rewrite.Rule {
		return []rewrite.Rule{{Path: "0.x", Replace: func(old []byte) []byte { called = true; return old }},
			{Path: path, Replace: func(old []byte) []byte { called = true; return []byte("new") }}}
	}
	for _, c := range []struct{ in, path string }{
		{`[{"x":"a"},{"b":{"c":"d"}}]`, "1.b"},     // ends at an object
		{`[{"x":"a"},[["d"]]]`, "1.0"},             // ends at an array
		{`[{"x":"a"},{"b":-1.5e3}]`, "1.b"},        // ends at a number
		{`[{"x":"a"},{"b":7}]`, "1.b.c"},           // goes on through a number
		{`[{"x":"a"},{"b":"{\"c\":1}"}]`, "1.b.c"}, // goes on through a string
		{`[{"x":"a"},{"b":{"c":"d"}}]`, "1.*"},     // * meets an object
	} {
		called = false
		if _, err := rewrite.RewriteJSON([]byte(c.in), rule(c.path)); !errors.Is(err, rewrite.ErrUnreadable) {
			t.Errorf("RewriteJSON(%s) with path %s: error %v, want ErrUnreadable", c.in, c.path, err)
		}
		if called {
			t.Errorf("RewriteJSON(%s) with path %s called a rule before its error", c.in, c.path)
		}
	}
	for _, c := range []struct{ in, path string }{
		{`[{"b":null}]`, "0.b.c"},
		{`[{"b":true}]`, "0.b"},
		{`[{"b":""}]`, "0.b.c"},
		{`[{"c":"d"}]`, "0.b"},
		{`[{"c":"d"}]`, "3.c"},
	} {
		in := []byte(c.in)
		got, err := rewrite.RewriteJSON(in, rule(c.path)[1:])
		if err != nil || !bytes.Equal(got, in) {
			t.Errorf("RewriteJSON(%s) with path %s = %s, %v; want the input", c.in, c.path, got, err)
		}
	}
	if _, err := rewrite.RewriteJSON([]byte(`dbd805e1073d111133293a24654a899b`), rule("0")); err == nil {
		t.Error("RewriteJSON of text that is not JSON: no error, want one")
	}
}

// M-005 report D-32 (risk: a rule pack misses a key; a rewritten value
// breaks the dump): a recursive path **.name replaces the string of
// each property of that name at any depth, at the top, in objects
// inside arrays, and inside a value of that name that is no string; a
// value of another shape does not match, so nothing is unreadable or
// emptied; the visitor sees every other string; and a fixed rule before
// it in the list takes a string that both name.
func TestRewriteJSONRecursivePathRulesAPropertyAtAnyDepthAndSkipsOtherShapes(t *testing.T) {
	to := func(v string) func([]byte) []byte { return func([]byte) []byte { return []byte(v) } }
	in := `{"n":"top","a":[101,{"n":"deep","m":"keep"},[{"x":{"n":"deeper"}}]],` +
		`"b":{"n":7},"c":{"n":null},"d":{"n":["in-list"]},"e":{"n":{"n":"inner"}},"f":"n","g":{"N":"case"}}`
	var leaves []string
	got, err := rewrite.RewriteJSONWith([]byte(in), []rewrite.Rule{
		{Path: "a.1.n", Replace: to("fixed")},
		{Path: "**.n", Replace: to("R")},
	}, rewrite.Visitor{Leaf: func(_ []string, old []byte) []byte {
		leaves = append(leaves, string(old))
		return old
	}})
	want := `{"n":"R","a":[101,{"n":"fixed","m":"keep"},[{"x":{"n":"R"}}]],` +
		`"b":{"n":7},"c":{"n":null},"d":{"n":["in-list"]},"e":{"n":{"n":"R"}},"f":"n","g":{"N":"case"}}`
	if err != nil || string(got) != want {
		t.Errorf("RewriteJSONWith = %s, %v;\nwant %s", got, err, want)
	}
	if wantLeaves := []string{"keep", "in-list", "n", "case"}; !slices.Equal(leaves, wantLeaves) {
		t.Errorf("the visitor saw %q, want only the strings that no rule names %q", leaves, wantLeaves)
	}

	for _, in := range []string{`[101,{}]`, `{"n":{"m":1}}`, `["n",[1,2]]`} {
		got, err := rewrite.RewriteJSON([]byte(in), []rewrite.Rule{{Path: "**.n", Replace: to("R")}})
		if err != nil || string(got) != in {
			t.Errorf("RewriteJSON(%s) with **.n = %s, %v; want the input", in, got, err)
		}
	}
}

// jsonNew is what FuzzRewriteJSONReadsBackAReplacedString puts before
// each replaced string: a quote, an escaped slash's slash, a backslash, a
// control character, and characters from U+0080 and beyond U+FFFF.
const jsonNew = "new\"/\\\x01é😀"

// M-005.AC-06 property (risk: a rewritten value breaks the dump): in any
// JSON array that WalkJSON reads, each string that an All rule on * or
// an index, or a recursive rule (M-005 D-32), replaces reads back from the output as its new bytes,
// whatever bytes they hold, in either style; the output reads as JSON
// again; and a rule whose Replace changes nothing gives the input byte
// for byte.
func FuzzRewriteJSONReadsBackAReplacedString(f *testing.F) {
	f.Add([]byte(actionArgs), false)
	f.Add([]byte(`["woocommerce_new_customer_note",[{"order_id":101,"customer_note":"ring \u00e9 twice"}],"en_US"]`), true)
	f.Add([]byte(` [ "a" , {"b": ["c\/d", 1.5e-3, null]}, "\ud83d\ude00" ] `), false)
	f.Add([]byte(`[[[]],{},"",true,false]`), true)
	f.Add([]byte(`["woocommerce_order_status_pending_to_processing_notification",[101,{"customer_note":7,`+
		`"x":[{"customer_note":"ring"},{"customer_note":{"customer_note":"tw\u00efce"}}]}],"en_US"]`), false)
	f.Fuzz(func(t *testing.T, in []byte, ascii bool) {
		if _, err := rewrite.WalkJSON(in, func(_ string, old []byte) []byte { return old }); err != nil {
			return
		}
		for _, path := range []string{"*", "1", "**.customer_note"} {
			all := !strings.HasPrefix(path, "**")
			keep, err := rewrite.RewriteJSON(in, []rewrite.Rule{{Path: path, All: all, Replace: func(old []byte) []byte { return old }}})
			if err != nil {
				continue // an object at the top: no element for *
			}
			if !bytes.Equal(keep, in) {
				t.Fatalf("a rule that changes nothing gave %q for %q", keep, in)
			}
			var replaced int
			out, err := rewrite.RewriteJSON(in, []rewrite.Rule{{Path: path, All: all, ASCII: ascii, Replace: func(old []byte) []byte {
				replaced++
				return append([]byte(jsonNew), old...)
			}}})
			if err != nil {
				t.Fatalf("RewriteJSON with path %s: %v, after the same rule read it", path, err)
			}
			var back int
			if _, err := rewrite.RewriteJSON(out, []rewrite.Rule{{Path: path, All: all, Replace: func(old []byte) []byte {
				if !bytes.HasPrefix(old, []byte(jsonNew)) {
					t.Errorf("a replaced string reads back as %q", old)
				}
				back++
				return old
			}}}); err != nil {
				t.Fatalf("the output does not read back: %v\nin  %q\nout %q", err, in, out)
			}
			if back != replaced {
				t.Fatalf("%d strings replaced, %d read back\nin  %q\nout %q", replaced, back, in, out)
			}
		}
	})
}
