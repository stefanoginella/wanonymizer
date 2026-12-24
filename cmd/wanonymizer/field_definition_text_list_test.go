package main

import (
	"fmt"
	"maps"
	"strings"
	"testing"
)

// textStrings returns the strings of a value that sits as text at path in
// the strings vals of a value around it, as read reads them, by their own
// path. A reader of serialized values reads a serialized string itself.
func textStrings(t *testing.T, vals map[string]string, path string, read func(*testing.T, string) map[string]string) map[string]string {
	t.Helper()
	if text, ok := vals[path]; ok {
		return read(t, text)
	}
	in := map[string]string{}
	for p, v := range vals {
		if rest, ok := strings.CutPrefix(p, path+"/"); ok {
			in[rest] = v
		}
	}
	return in
}

// Q-019.AC-03 (D-09; Q-019 F-03, F-04): a listed setting of a definition
// that holds a list as serialized or JSON text keeps the strings directly
// in it under a name hint of each kind, in a serialized and in a JSON
// value, as it keeps those of a real list. The strings of a list inside
// that list, of an array with names of its own, and of a list under a name
// that is not listed still get the replacement of the hint, and so does a
// list as text inside a real list.
func TestAnonymizeKeepsAListThatASettingHoldsAsText(t *testing.T) {
	kept := map[string]string{"0": "Kcnry-class 5550100", "1": "Kcnry-class 5550101"}
	hinted := map[string]struct {
		val        any    // what the text at this path of the definition holds
		path, orig string // a string of it
	}{
		"validate":        {tree{{"acme_note", "Scnry 5550102"}}, "acme_note", "Scnry 5550102"},
		"label_class":     {[]any{[]any{"Scnry 5550103"}}, "0/0", "Scnry 5550103"},
		"placeholder":     {tree{{"0", "Scnry 5550104"}, {"acme_note", ""}}, "0", "Scnry 5550104"},
		"options":         {[]any{"Scnry 5550105"}, "0", "Scnry 5550105"},
		"input_class/0":   {[]any{"Scnry 5550106"}, "0", "Scnry 5550106"},
		"acme_part/class": {[]any{"Scnry 5550107"}, "0", "Scnry 5550107"},
	}
	var trees []optionTree
	for i, h := range hintNames {
		for _, inner := range treeForms {
			text := func(v any) string { return inner.write(t, v) }
			trees = append(trees, optionTree{fmt.Sprintf("%s_%d", inner.name, i), tree{{h[1], tree{
				{"type", "text"}, {"required", "1"},
				{"class", text([]any{kept["0"], kept["1"]})},
				{"validate", text(hinted["validate"].val)},
				{"label_class", text(hinted["label_class"].val)},
				{"placeholder", text(hinted["placeholder"].val)},
				{"options", text(hinted["options"].val)},
				{"input_class", []any{text(hinted["input_class/0"].val)}},
				{"acme_part", tree{{"class", text(hinted["acme_part/class"].val)}}},
			}}}})
		}
	}
	_, get := anonymizeTrees(t, "", trees)
	for _, f := range treeForms {
		for i, h := range hintNames {
			for _, inner := range treeForms {
				what := fmt.Sprintf("%s text inside %s, %s hint", inner.name, f.name, h[0])
				vals := get(f, fmt.Sprintf("%s_%d", inner.name, i))
				if got := textStrings(t, vals, h[1]+"/class", inner.read); !maps.Equal(got, kept) {
					t.Errorf("%s: the list of class is %q, want it as it is, %q", what, got, kept)
				}
				for name, c := range hinted {
					got, ok := textStrings(t, vals, h[1]+"/"+name, inner.read)[c.path]
					if why := hintedWrong(h[0], c.orig, got); !ok || why != "" {
						t.Errorf("%s: %s of the text of %s = %q: %q is %s, want the hint's replacement", what, c.path, name, c.orig, got, why)
					}
				}
			}
		}
	}
}

// Q-019.AC-03 (Q-019 F-36): a listed setting that is itself a serialized
// string, as WordPress writes a value that it serialized twice, stays under
// a name hint of each kind.
func TestAnonymizeKeepsASettingThatIsASerializedString(t *testing.T) {
	label := phpStr("Kcnry 123")
	var trees []optionTree
	for i, h := range hintNames {
		trees = append(trees, optionTree{fmt.Sprintf("twice_%d", i),
			tree{{h[1], tree{{"label", label}, {"required", "1"}, {"default", phpStr("Scnry 5550100")}}}}})
	}
	_, get := anonymizeTrees(t, "", trees)
	for i, h := range hintNames {
		for _, f := range treeForms {
			vals := get(f, fmt.Sprintf("twice_%d", i))
			if got := vals[h[1]+"/label"]; got != label {
				t.Errorf("%s, a label that is a serialized string (%s hint): %q, want it as it is, %q", f.name, h[0], got, label)
			}
			if got, ok := vals[h[1]+"/default"]; !ok || strings.Contains(got, "5550100") {
				t.Errorf("%s, a default value that is a serialized string (%s hint): %q, want the hint's replacement", f.name, h[0], got)
			}
		}
	}
}
