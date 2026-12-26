package main

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/testutil"
)

// restForm is a form definition whose fields property holds, beside one
// default value that the config rules, addresses in a label, in a
// property name, and in texts that are JSON and serialized data
// themselves, and beside them what the sweep changes elsewhere: a phone
// number, an IP address, and the value of a name hint. The title holds
// an address too, and no rule names it. address writes the two addresses
// that a run replaces.
func restForm(json bool, title string, value string, address func(string) string) string {
	one, two := address("rcnry.one@rcnry-mail.it"), address("rcnry.two@rcnry-mail.it")
	label := "Ask " + one + ", kcnry@example.com, +1 201-555-0142, 8.8.8.8"
	serialized := phpArr([]phpElem{{"cc", phpStr(two)}, {"n", "i:2015550142;"}})
	broken := `a:1:{s:9:"rcnry";s:3:"` + one + `";}`
	if json {
		return fmt.Sprintf(`{"title":%q,"fields":[{"id":1,"label":%q,"defaultValue":%q,"first_name":"Kcnry","map":{%q:true},"data":%q,"text":%q,"cut":%q}]}`,
			title, label, value, one, serialized, `{"cc":"`+two+`"}`, broken)
	}
	return phpArr([]phpElem{{"title", phpStr(title)}, {"fields", gfPHPList(phpArr([]phpElem{
		{"id", "i:1;"}, {"label", phpStr(label)}, {"defaultValue", phpStr(value)}, {"first_name", phpStr("Kcnry")}, {"map", phpArr([]phpElem{{one, "b:1;"}})},
		{"data", phpStr(serialized)}, {"text", phpStr(`{"cc":"` + two + `"}`)}, {"cut", phpStr(broken)}}))}})
}

// Q-022.AC-01 (D-13; Q-022 F-01; risk: personal data stays in the output,
// P×I 9): a json: rule of a project config on one field under a property
// of a definition makes the run replace the email addresses in the rest of
// that property, and nothing else there: in each text, in a property name,
// and in a text that is JSON or serialized data. An address in a property
// that no rule names stays, and so does each one under a recursive path,
// which names no property, and with sweep: false. The report counts the
// value among those of the column's sweep, once per value. It holds in
// display_meta, in JSON and in PHP-serialized data, and in the JSON
// definition of another form plugin.
func TestARuleOfOneFieldReplacesTheAddressesInTheRestOfItsProperty(t *testing.T) {
	const title = "Kcnry kcnry.title@kcnry-mail.it"
	same := func(a string) string { return a }
	table := func(suffix, column, rule string) string {
		return "format: 1\ntables:\n  - suffix: " + suffix + "\n    columns:\n      " + column + ": " + rule + "\n"
	}
	gf := func(form string) [2]string {
		return [2]string{"wp_gf_form_meta", "(1," + sqlStr(form) + ",NULL,'{}'," + sqlStr(`{"one":{"to":"rcnry.one@rcnry-mail.it"},"two":{"to":"rcnry.two@rcnry-mail.it"}}`) + ")"}
	}
	for _, c := range []struct {
		name, rule string
		json, rest bool // rest: the addresses in the rest are replaced
	}{
		{"JSON", `{json: {"fields.*.defaultValue": filler}}`, true, true},
		{"PHP", `{json: {"fields.*.defaultValue": filler}}`, false, true},
		{"JSON, a pattern", `{json: {"fiel*.*.defaultValue": filler}}`, true, true},
		{"PHP, a pattern", `{json: {"fiel*.*.defaultValue": filler}}`, false, true},
		{"JSON, a recursive path", `{json: {"**.defaultValue": filler}}`, true, false},
		{"PHP, sweep: false", `{json: {"fields.*.defaultValue": filler}, sweep: false}`, false, false},
	} {
		for _, mode := range q008Modes {
			t.Run(c.name+" "+mode.name, func(t *testing.T) {
				cfg := writeFile(t, t.TempDir(), "wanonymizer.yaml", []byte(table("gf_form_meta", "display_meta", c.rule)))
				dump := formsDumpOf(t, [][2]string{gf(restForm(c.json, title, "Rcnry typed", same))})
				r, raw := wooRun(t, dump, testutil.Realistic, testutil.FileInput, "definition rest "+mode.name, append([]string{"--config", cfg}, mode.extra...)...)
				mustExit(t, r, 0)
				row := wooRowByID(t, r.stdout, "wp_gf_form_meta", "1")
				column := jsonStrings(t, row[4])
				address := same
				if c.rest {
					address = func(a string) string { return column[a[len("rcnry."):len("rcnry.one")]+"/to"] }
				}
				value := definitionStrings(t, row[1])["fields/0/defaultValue"]
				if !isFillerOf(value, "Rcnry typed") {
					t.Errorf("the ruled field: %q, want filler", value)
				}
				if want := restForm(c.json, title, value, address); row[1] != want {
					t.Errorf("display_meta:\ngot  %s\nwant %s", row[1], want)
				}
				want := []jsonSweptColumn(nil)
				if c.rest {
					want = []jsonSweptColumn{{Table: "wp_gf_form_meta", Column: "display_meta", Rows: 1, ValuesChanged: jsonCounts{Email: 1}}}
				}
				got := slices.DeleteFunc(decodeReport(t, raw).SweptColumns, func(s jsonSweptColumn) bool { return s.Column != "display_meta" })
				if !slices.Equal(got, want) {
					t.Errorf("swept_columns on display_meta = %+v, want %+v", got, want)
				}
			})
		}
	}
	t.Run("Fluent Forms", func(t *testing.T) {
		const form = `{"fields":[{"element":"input_text","attributes":{"name":"kcnry","value":"Rcnry typed"},"settings":{"label":"Ask %s, +1 201-555-0142"}}],"submitButton":{"text":"kcnry@kcnry-mail.it"}}`
		golden := createTableOf(t, readTestdata(t, formsFixture+".sql"), "wp_fluentform_forms")
		dump := []byte("SET NAMES utf8mb4;\n" + golden + "INSERT INTO `wp_fluentform_forms` (`id`,`title`,`status`,`form_fields`,`type`) VALUES (1,'Kcnry','published'," +
			sqlStr(fmt.Sprintf(form, "rcnry.one@rcnry-mail.it")) + ",'form');\n")
		cfg := writeFile(t, t.TempDir(), "wanonymizer.yaml", []byte(table("fluentform_forms", "form_fields", `{json: {"fields.*.attributes.value": filler}}`)))
		r, _ := wooRun(t, dump, testutil.Realistic, testutil.FileInput, "definition rest fluent forms", "--config", cfg)
		mustExit(t, r, 0)
		got := wooRowByID(t, r.stdout, "wp_fluentform_forms", "1")[3]
		v := definitionStrings(t, got)
		label, value := v["fields/0/settings/label"], v["fields/0/attributes/value"]
		now, ok := strings.CutSuffix(strings.TrimPrefix(label, "Ask "), ", +1 201-555-0142")
		if why := emailIn("", "")(now); why != "" || !ok {
			t.Errorf("the label: %q, want only its address replaced (%s)", label, why)
		}
		if want := strings.Replace(fmt.Sprintf(form, now), "Rcnry typed", value, 1); !isFillerOf(value, "Rcnry typed") || got != want {
			t.Errorf("form_fields:\ngot  %s\nwant %s", got, want)
		}
	})
}

// definitionStrings returns the strings of a JSON or PHP-serialized form
// definition by their paths.
func definitionStrings(t *testing.T, v string) map[string]string {
	t.Helper()
	if strings.HasPrefix(v, "{") {
		return jsonStrings(t, v)
	}
	out := map[string]string{}
	phpLeaves(mustPHP(t, "the definition", v), "", out)
	return out
}
