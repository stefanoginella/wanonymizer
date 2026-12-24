package main

import (
	"fmt"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/testutil"
)

// checkout is the definition of a form field, as a plugin that edits the
// fields of a checkout stores it: settings that stay, then its default
// value and a string under a name that is no setting. Each setting holds
// a digit and no form of a setting value (Q-019.AC-01), so that a hint
// of any kind would change it.
func checkout() tree {
	return tree{
		{"type", "kcnry-type-1"},
		{"label", "Kcnry label 2"},
		{"placeholder", "Kcnry placeholder 3"},
		{"required", "1"},
		{"position", "110200"},
		{"default", "Scnry 5550100"},
		{"acme_note", "Scnry 5550101"},
	}
}

// checkoutSettings are the names of the settings of checkout.
var checkoutSettings = []string{"type", "label", "placeholder", "required", "position"}

// checkDefinition checks the strings of the definition def, whose paths
// in out start with at: the settings kept as they are, a flag too
// (Q-019.AC-01), and each other string with the replacement of the hint
// of kind.
func checkDefinition(t *testing.T, what, kind, at string, def tree, kept []string, out map[string]string) {
	t.Helper()
	for _, f := range def {
		path := strings.TrimPrefix(at+"/"+f.key, "/")
		orig := f.val.(string)
		got, ok := out[path]
		switch {
		case !ok:
			t.Errorf("%s: no string at %s", what, path)
		case slices.Contains(kept, f.key) || orig == "1":
			if got != orig {
				t.Errorf("%s, %s (%s hint) = %q: %q, want the setting as it is", what, path, kind, orig, got)
			}
		default:
			if why := hintedWrong(kind, orig, got); why != "" {
				t.Errorf("%s, %s (%s hint) = %q: %q is %s, want the hint's replacement", what, path, kind, orig, got, why)
			}
		}
	}
}

// Q-019.AC-03 (D-03): in a serialized and in a JSON value, the type,
// label, placeholder, required flag, and position of a form field
// definition stay as they are under a name hint of each kind, a secret
// one included: where the hint is the name of the field, of a list of
// definitions, of a field around the definition, and of the option
// itself. Its default value, and a string under a name that is not
// listed, still get the replacement of the hint.
func TestAnonymizeKeepsTheSettingsOfAFieldDefinitionUnderEveryNameHint(t *testing.T) {
	var trees []optionTree
	for i, h := range hintNames {
		trees = append(trees,
			optionTree{fmt.Sprintf("checkout_%d", i), tree{{"billing", tree{
				{h[1], checkout()},
				{"acme_list", tree{{h[1], []any{checkout(), checkout()}}}},
				{"acme_outer", tree{{h[1], tree{{"acme_field", checkout()}}}}},
			}}}},
			optionTree{h[1], checkout()})
	}
	_, get := anonymizeTrees(t, "", trees)
	for _, f := range treeForms {
		for i, h := range hintNames {
			kind, name := h[0], h[1]
			vals := get(f, fmt.Sprintf("checkout_%d", i))
			for _, at := range []string{
				"billing/" + name, "billing/acme_list/" + name + "/0", "billing/acme_list/" + name + "/1",
				"billing/acme_outer/" + name + "/acme_field",
			} {
				checkDefinition(t, f.name, kind, at, checkout(), checkoutSettings, vals)
			}
			checkDefinition(t, f.name+" option "+name, kind, "", checkout(), checkoutSettings, get(f, name))
		}
	}
}

// Q-019.AC-03: a group of values is a field definition when it has a type
// or a label, and also a required flag, a placeholder, or a validation:
// each of the two with each of the three is enough. A group that meets
// only one of the two conditions still gets the hint everywhere.
func TestAnonymizeReadsAFieldDefinitionByItsTypeOrLabelAndASecondSetting(t *testing.T) {
	text := func(names ...string) tree {
		var def tree
		for i, n := range names {
			v := fmt.Sprintf("Scnry %s 55501%02d", n, i)
			if n == "required" {
				v = "1"
			}
			def = append(def, treeField{n, v})
		}
		return def
	}
	type group struct {
		names []string
		kept  bool
	}
	var groups []group
	for _, first := range []string{"type", "label"} {
		for _, second := range []string{"required", "placeholder", "validate", "validation"} {
			groups = append(groups, group{[]string{first, second, "position"}, true})
		}
	}
	for _, names := range [][]string{
		{"type", "position"}, {"label", "position"}, {"type", "label", "position"},
		{"required", "position"}, {"placeholder", "position"}, {"validate", "position"}, {"validation", "position"},
		{"required", "placeholder", "validate", "position"},
	} {
		groups = append(groups, group{names, false})
	}
	hints := [][2]string{{"email", "billing_email"}, {"secret", "account_password"}, {"last name", "billing_last_name"}, {"address part", "billing_city"}}
	var trees []optionTree
	for i, g := range groups {
		for j, h := range hints {
			trees = append(trees, optionTree{fmt.Sprintf("group_%d_%d", i, j), tree{{h[1], text(g.names...)}}})
		}
	}
	_, get := anonymizeTrees(t, "", trees)
	for _, f := range treeForms {
		for i, g := range groups {
			var kept []string
			if g.kept {
				kept = g.names
			}
			for j, h := range hints {
				checkDefinition(t, fmt.Sprintf("%s group %v", f.name, g.names), h[0], h[1], text(g.names...), kept,
					get(f, fmt.Sprintf("group_%d_%d", i, j)))
			}
		}
	}
}

// Q-019.AC-03: the group of a setting is the nearest array or object that
// holds it: a setting beside a definition, outside of it, and one in an
// array of its own inside the definition, still get the hint.
func TestAnonymizeReplacesASettingOutsideOfTheFieldDefinition(t *testing.T) {
	beside := tree{{"label", "Scnry beside 5550102"}, {"position", "5550103"}}
	inside := tree{{"label", "Scnry inside 5550104"}, {"position", "5550105"}}
	var trees []optionTree
	for i, h := range hintNames {
		def := append(checkout(), treeField{"acme_part", inside})
		trees = append(trees, optionTree{fmt.Sprintf("nested_%d", i),
			tree{{h[1], append(tree{{"acme_field", def}}, beside...)}}})
	}
	_, get := anonymizeTrees(t, "", trees)
	for _, f := range treeForms {
		for i, h := range hintNames {
			vals := get(f, fmt.Sprintf("nested_%d", i))
			checkDefinition(t, f.name+" definition", h[0], h[1]+"/acme_field", checkout(), checkoutSettings, vals)
			checkDefinition(t, f.name+" beside the definition", h[0], h[1], beside, nil, vals)
			checkDefinition(t, f.name+" inside the definition", h[0], h[1]+"/acme_field/acme_part", inside, nil, vals)
		}
	}
}

// Q-019.AC-03: each setting of the list of docs/sweep.md stays as it is
// in a form field definition, under a name hint of each kind, serialized
// and JSON. The list holds the settings that the AC names, and not the
// names that hold a default value.
func TestAnonymizeKeepsEachListedSettingOfAFieldDefinition(t *testing.T) {
	listed := testutil.DocsList(readFile(t, filepath.Join("..", "..", "docs", "sweep.md")), testutil.FieldSettingsHeading)
	for _, name := range checkoutSettings {
		if !slices.Contains(listed, name) {
			t.Errorf("the section %q of docs/sweep.md does not list %q: %q", testutil.FieldSettingsHeading, name, listed)
		}
	}
	for _, name := range []string{"default", "default_value", "value"} {
		if slices.Contains(listed, name) {
			t.Errorf("the section %q of docs/sweep.md lists %q, which holds a default value", testutil.FieldSettingsHeading, name)
		}
	}
	// definition is a field definition whose setting name holds a value
	// that a hint of any kind changes.
	definition := func(name string) tree {
		def := tree{{name, "Kcnry setting 5550100"}}
		for _, f := range (tree{{"type", "text"}, {"label", "Kcnry"}, {"required", "1"}}) {
			if f.key != name {
				def = append(def, f)
			}
		}
		return def
	}
	var trees []optionTree
	for _, h := range hintNames {
		var defs tree
		for i, name := range listed {
			defs = append(defs, treeField{fmt.Sprintf("field_%d", i), definition(name)})
		}
		trees = append(trees, optionTree{"fields_of_" + h[1], defs})
	}
	_, get := anonymizeTrees(t, "", trees)
	for _, f := range treeForms {
		for _, h := range hintNames {
			vals := get(f, "fields_of_"+h[1])
			for i, name := range listed {
				checkDefinition(t, f.name, h[0], fmt.Sprintf("field_%d", i), definition(name)[:1], []string{name}, vals)
			}
		}
	}
}

// Q-019.AC-03 (D-07): the detectors still read a setting that stays: an
// email address and a phone number that a site owner typed in the label
// or the placeholder of a field definition are replaced, the address as
// everywhere in the run, and the text around them stays.
func TestAnonymizeReplacesAnAddressTypedInTheLabelOfAFieldDefinition(t *testing.T) {
	const email, phone = "help@scnry-mail.it", "+39 312 345 6789"
	def := tree{
		{"type", "kcnry-type-1"},
		{"label", "Kcnry help: " + email + " or " + phone},
		{"placeholder", "Kcnry " + email},
		{"required", "1"},
	}
	trees := []optionTree{{"owner_note", tree{{"acme_note", email}, {"acme_call", phone}}}}
	for i, h := range hintNames {
		trees = append(trees, optionTree{fmt.Sprintf("typed_%d", i), tree{{h[1], def}}})
	}
	out, get := anonymizeTrees(t, "", trees)
	assertNoCanary(t, "stdout", out, sweptCanary)
	assertNoValue(t, "stdout", out, []string{phone})
	for _, f := range treeForms {
		note := get(f, "owner_note")
		newEmail, newPhone := note["acme_note"], note["acme_call"]
		if !reHintEmail[testutil.Realistic].MatchString(newEmail) || samePhoneForm(newPhone, phone) != "" {
			t.Fatalf("%s: the note's address and number became %q and %q, no replacements", f.name, newEmail, newPhone)
		}
		want := map[string]string{
			"type": "kcnry-type-1", "label": "Kcnry help: " + newEmail + " or " + newPhone,
			"placeholder": "Kcnry " + newEmail, "required": "1",
		}
		for i, h := range hintNames {
			vals := get(f, fmt.Sprintf("typed_%d", i))
			for name, w := range want {
				if got := vals[h[1]+"/"+name]; got != w {
					t.Errorf("%s, %s of a definition (%s hint): %q, want %q", f.name, name, h[0], got, w)
				}
			}
		}
	}
}
