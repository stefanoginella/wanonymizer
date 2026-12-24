package main

import (
	"fmt"
	"strings"
	"testing"
)

// Q-019.AC-03 (D-09): the strings of a list directly under a listed
// setting of a definition stay under a name hint of each kind, as
// WooCommerce stores the validations and CSS classes of a checkout field.
// The strings of a list under a name that is not listed, of a list
// inside such a list, and of an array with names of its own there still
// get the replacement of the hint.
func TestAnonymizeKeepsTheListsOfSettingsOfAFieldDefinition(t *testing.T) {
	def := tree{
		{"class", []any{"Kcnry-class 5550100", "Kcnry-class 5550101"}},
		{"validate", tree{{"2", "Kcnry-check 5550102"}, {"5", "Kcnry-check 5550103"}}}, // integer keys with a gap
		{"label_class", []any{[]any{"Scnry 5550104"}, "Kcnry-class 5550105"}},
		{"input_class", tree{{"0", "Scnry 5550106"}, {"acme_note", "Scnry 5550107"}}},
		{"options", []any{"Scnry 5550108"}},
		{"type", "text"},
	}
	kept := map[string]string{
		"class/0": "Kcnry-class 5550100", "class/1": "Kcnry-class 5550101",
		"validate/2": "Kcnry-check 5550102", "validate/5": "Kcnry-check 5550103",
		"label_class/1": "Kcnry-class 5550105", "type": "text",
	}
	hinted := map[string]string{
		"label_class/0/0": "Scnry 5550104", "input_class/0": "Scnry 5550106",
		"input_class/acme_note": "Scnry 5550107", "options/0": "Scnry 5550108",
	}
	var trees []optionTree
	for i, h := range hintNames {
		trees = append(trees, optionTree{fmt.Sprintf("lists_%d", i), tree{{h[1], def}}})
	}
	_, get := anonymizeTrees(t, "", trees)
	for _, f := range treeForms {
		for i, h := range hintNames {
			vals := get(f, fmt.Sprintf("lists_%d", i))
			if len(vals) != len(kept)+len(hinted) {
				t.Fatalf("%s: %d strings, want %d: %q", f.name, len(vals), len(kept)+len(hinted), vals)
			}
			for path, want := range kept {
				if got := vals[h[1]+"/"+path]; got != want {
					t.Errorf("%s, %s under a %s hint: %q, want it as it is, %q", f.name, path, h[0], got, want)
				}
			}
			for path, orig := range hinted {
				got, ok := vals[h[1]+"/"+path]
				if why := hintedWrong(h[0], orig, got); !ok || why != "" {
					t.Errorf("%s, %s under a %s hint = %q: %q is %s, want the hint's replacement", f.name, path, h[0], orig, got, why)
				}
			}
		}
	}
}

// Q-019.AC-03: a definition is found when it is a serialized value inside
// a JSON one, JSON inside serialized, or serialized twice, and when the
// hint is a name of the outer value. A setting that holds a serialized or
// JSON array as text is no setting for the strings in it.
func TestAnonymizeKeepsTheSettingsOfAFieldDefinitionInsideAnotherValue(t *testing.T) {
	var trees []optionTree
	texts := map[string]string{"serialized": phpTree(checkout()), "JSON": jsonTree(t, checkout())}
	for i, h := range hintNames {
		for inner, text := range texts {
			list := phpTree([]any{"Scnry 5550110"})
			if inner == "JSON" {
				list = jsonTree(t, []any{"Scnry 5550110"})
			}
			trees = append(trees, optionTree{fmt.Sprintf("%s_%d", inner, i),
				tree{{h[1], text}, {"acme_def", tree{{h[1], tree{{"type", "text"}, {"class", list}, {"required", "1"}}}}}}})
		}
	}
	_, get := anonymizeTrees(t, "", trees)
	for _, f := range treeForms {
		for i, h := range hintNames {
			for _, inner := range treeForms {
				what := inner.name + " inside " + f.name
				vals := get(f, fmt.Sprintf("%s_%d", inner.name, i))
				at := func(path string) map[string]string {
					if text, ok := vals[path]; ok {
						return inner.read(t, text)
					}
					// plainLeaves reads a serialized string itself.
					in := map[string]string{}
					for p, v := range vals {
						if rest, ok := strings.CutPrefix(p, path+"/"); ok {
							in[rest] = v
						}
					}
					return in
				}
				checkDefinition(t, what, h[0], "", checkout(), checkoutSettings, at(h[1]))
				got, ok := at("acme_def/" + h[1] + "/class")["0"]
				if why := hintedWrong(h[0], "Scnry 5550110", got); !ok || why != "" {
					t.Errorf("%s: a string of a list as text under a %s hint: %q is %s", what, h[0], got, why)
				}
			}
		}
	}
}

// Q-019.AC-03: the settings of a definition stay in each kind of value
// that the sweep reads inside: a column of a table without a rule, one
// whose length the replacements do not fit, in a UNIQUE key too, a post's
// content and an option that a rule keeps, a value with a rule for one of
// its fields, which that rule still changes, and an options table of
// another prefix with --prefix.
func TestAnonymizeKeepsTheSettingsOfAFieldDefinitionInEveryPlace(t *testing.T) {
	const name = "billing_email"
	box := tree{{name, checkout()}, {"account_password", checkout()}}
	ser, js := phpTree(box), jsonTree(t, box)
	short := ddl("wp_acme_short", []string{"`id` int NOT NULL",
		fmt.Sprintf("`ser` varchar(%d) NOT NULL", len(ser)), fmt.Sprintf("`js` varchar(%d) NOT NULL", len(js))}, "UNIQUE KEY `ser` (`ser`)")
	config := otherPrefixConfig(t, `  - suffix: options
    keys:
      rules:
        acme_ruled:
          serialized:
            billing_email.label: empty
        acme_ruled_json:
          json:
            billing_email.label: empty
`)
	options := func(names ...string) string {
		var rows []string
		for i, n := range names {
			v := ser
			if strings.HasSuffix(n, "json") {
				v = js
			}
			rows = append(rows, fmt.Sprintf("(%d,%s,%s,'no')", i+1, sqlStr(n), sqlStr(v)))
		}
		return optionsDDL("wp_options") + insert("wp_options", rows...)
	}
	r, _, _ := anonymizeDump(t, stopHeader+
		ddl("wp_acme_long", []string{"`id` int NOT NULL", "`ser` longtext", "`js` longtext"})+insert("wp_acme_long", "(1,"+sqlStr(ser)+","+sqlStr(js)+")")+
		short+insert("wp_acme_short", "(1,"+sqlStr(ser)+","+sqlStr(js)+")")+
		postsDDL+insert("wp_posts", postRow(1, sqlStr(js), "''"))+
		options("theme_mods_acme", "acme_ruled", "acme_ruled_json"), "--config", config)
	opts := keyValues(t, r.stdout, "wp_options", 1, 2)
	long, cut := rowCells(t, r.stdout, "wp_acme_long")[0], rowCells(t, r.stdout, "wp_acme_short")[0]
	post := rowCells(t, r.stdout, "wp_posts")[0]
	r, _, _ = anonymizeDump(t, stopHeader+options("acme_other", "acme_other_json"), "--prefix", "wp_2_")
	other := keyValues(t, r.stdout, "wp_options", 1, 2)

	php, json := treeForms[0].read, treeForms[1].read
	for _, p := range []struct {
		place string
		vals  map[string]string
		ruled bool // a rule empties the label under billing_email
		short bool // the hint's replacement is cut to fit, or is a filler of the UNIQUE key
	}{
		{"a column", php(t, long[1].val), false, false},
		{"a JSON column", json(t, long[2].val), false, false},
		{"a short UNIQUE column", php(t, cut[1].val), false, true},
		{"a short JSON column", json(t, cut[2].val), false, true},
		{"post content", json(t, post[4].val), false, false},
		{"a kept option", php(t, opts["theme_mods_acme"]), false, false},
		{"a ruled value", php(t, opts["acme_ruled"]), true, false},
		{"a ruled JSON value", json(t, opts["acme_ruled_json"]), true, false},
		{"another prefix", php(t, other["acme_other"]), false, false},
		{"another prefix, JSON", json(t, other["acme_other_json"]), false, false},
	} {
		for _, h := range [][2]string{{"email", name}, {"secret", "account_password"}} {
			for _, f := range checkout() {
				path, orig := h[1]+"/"+f.key, f.val.(string)
				got, ok := p.vals[path]
				switch {
				case !ok:
					t.Errorf("%s: no string at %s", p.place, path)
				case path == name+"/label" && p.ruled:
					if got != "" {
						t.Errorf("%s: the ruled label is %q, want it empty by its rule", p.place, got)
					}
				case f.key == "default" || f.key == "acme_note":
					if why := hintedWrong(h[0], orig, got); why != "" && !p.short || got == orig {
						t.Errorf("%s, %s: %q became %q, want the hint's replacement", p.place, path, orig, got)
					}
				case got != orig:
					t.Errorf("%s, %s: %q became %q, want the setting as it is", p.place, path, orig, got)
				}
			}
		}
	}
}
