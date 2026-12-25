package main

import (
	"fmt"
	"testing"
)

// keyForms are values with the form of a key (Q-020 D-05): 16 characters
// or more in one piece, or 8 or more with letters and digits.
var keyForms = []string{
	"7f3a9c2e51d8b6047f3a9c2e51d8b604",
	"SCNRY-7F3A9-C2E51-D8B60",
	"scnry_7f3a9c2e",
	"scnry7f3",         // 8 with letters and digits
	"ScnryQwertzuiopa", // 16 letters
}

// noKeyForms are values under a license name that are no key (Q-020
// D-05).
var noKeyForms = []string{
	"valid", "lifetime", "kcnry12",
	"KcnryQwertzuiop", // 15 letters
	"no_activations_left_kcnry", "invalid-item-name-mismatch",
	"2026-12-31", "2026-12-31 23:59:59", "2026-12-31T23:59:59+00:00",
	"1798675199", "49.90", "12345678901234567",
	"https://kcnry-shop.it/license/7f3a9c2e", "Kcnry Plan 7f3a9c2e51d8b604 for 5 sites",
	"yes", "no", "on", "off", "true", "false", "0", "1",
}

// Q-020.AC-04 (D-01, D-05): under a name that ends in license or licence,
// a value with the form of a key is empty and every other value stays, in
// every place where the sweep meets it; a value with the form of a key
// stays under a name that only holds the word license before its end, and
// under a name that ends in the word key alone.
func TestAnonymizeEmptiesAKeyUnderALicenseNameAndKeepsOtherValues(t *testing.T) {
	var emptied, kept []secretField
	for _, n := range []string{"license", "licence", "acf_pro_license", "acme_licence", "acmeLicense"} {
		for _, v := range keyForms {
			emptied = append(emptied, secretField{n, v})
		}
		for _, v := range noKeyForms {
			kept = append(kept, secretField{n, v})
		}
	}
	for _, n := range []string{"acme_license_plan", "acme_key", "key"} {
		kept = append(kept, secretField{n, "kcnry7f3a9c2e51d8b604"})
	}
	checkSecretFields(t, emptied, kept)
}

// Q-020.AC-04 (D-02, D-05): a value with the form of a key is empty under
// the name key directly inside a group whose name ends in settings or
// holds license, as an option, a column, and a field, serialized and
// JSON, and every other value there stays; it stays in a group of another
// name, and where another group sits between the two.
func TestAnonymizeEmptiesAKeyDirectlyInsideALicenseOrSettingsGroup(t *testing.T) {
	const key = "7f3a9c2e51d8b6047f3a9c2e51d8b604"
	type groupValue struct {
		group, inner, value string // inner: a group between group and key, or ""
		emptied             bool
	}
	var values []groupValue
	for _, g := range []string{"acme_settings", "settings", "acme_license", "acme_license_data", "licenseInfo"} {
		for _, v := range keyForms {
			values = append(values, groupValue{g, "", v, true})
		}
		for _, v := range noKeyForms {
			values = append(values, groupValue{g, "", v, false})
		}
		values = append(values, groupValue{g, "acme_cart", key, false})
	}
	for _, g := range []string{"acme_cart", "acme_settings_page", "acme_form"} {
		values = append(values, groupValue{g, "", key, false})
	}

	// Each value in a serialized and a JSON group: a column, an option,
	// and a field of another value.
	in := stopHeader
	var options []string
	for i, v := range values {
		var fields any = map[string]any{"key": v.value, "acme_after": "kcnry after"}
		ser := phpArr([]phpElem{{"key", phpStr(v.value)}, {"acme_after", phpStr("kcnry after")}})
		if v.inner != "" {
			fields, ser = map[string]any{v.inner: fields}, phpArr([]phpElem{{v.inner, ser}})
		}
		js := phpJSON(t, fields)
		table := fmt.Sprintf("wp_acme_g%d", i)
		in += ddl(table, []string{"`id` int NOT NULL", "`" + v.group + "` longtext", "`data` longtext", "`doc` longtext"}) +
			insert(table, "(1,"+sqlStr(ser)+","+sqlStr(phpArr([]phpElem{{v.group, ser}}))+","+
				sqlStr(phpJSON(t, map[string]any{v.group: fields}))+")")
		options = append(options, fmt.Sprintf("(%d,%s,%s,'no')", 2*i+1, sqlStr(v.group), sqlStr(ser)),
			fmt.Sprintf("(%d,%s,%s,'no')", 2*i+2, sqlStr(v.group), sqlStr(js)))
	}
	r, _, _ := anonymizeDump(t, in+optionsDDL("wp_options")+insert("wp_options", options...))
	opts := rowCells(t, r.stdout, "wp_options")
	if len(opts) != len(options) {
		t.Fatalf("%d options in the output, want %d", len(opts), len(options))
	}
	for i, v := range values {
		rows := rowCells(t, r.stdout, fmt.Sprintf("wp_acme_g%d", i))
		if len(rows) != 1 || len(rows[0]) != 4 {
			t.Fatalf("wp_acme_g%d: %v, want 1 row of 4 values", i, rows)
		}
		path := ""
		if v.inner != "" {
			path = v.inner + "/"
		}
		want := v.value
		if v.emptied {
			want = ""
		}
		for _, p := range []struct {
			place, path string
			strings     map[string]string
		}{
			{"a column", path, plainLeaves(t, v.group, rows[0][1].val)},
			{"a serialized field", v.group + "/" + path, plainLeaves(t, "data", rows[0][2].val)},
			{"a JSON property", v.group + "/" + path, jsonStrings(t, rows[0][3].val)},
			{"a serialized option", path, plainLeaves(t, v.group, opts[2*i][2].val)},
			{"a JSON option", path, jsonStrings(t, opts[2*i+1][2].val)},
		} {
			if got, ok := p.strings[p.path+"key"]; !ok || got != want {
				t.Errorf("%s%skey = %q in %s: %q, want %q", v.group+"/", path, v.value, p.place, got, want)
			}
			if got := p.strings[p.path+"acme_after"]; got != "kcnry after" {
				t.Errorf("%s%sacme_after beside key = %q in %s: %q, want it as it was", v.group+"/", path, v.value, p.place, got)
			}
		}
	}
	assertNoCanary(t, "stdout", r.stdout, sweptCanary)
}
