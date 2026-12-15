package main

import (
	"bytes"
	"strings"
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/testutil"
)

// The forms blocks of a project config (M-008 D-05), on dumps of their
// own built from the tables of the forms fixture, so that the run's form
// state is proven apart from the form packs.

// gfEngineConfig is a config pack whose forms blocks read Gravity Forms'
// definitions, submitters, and entry meta. Its tables merge into those
// of the Gravity Forms pack, whose match columns they keep, and its
// blocks take the place of the pack's, so the types are the config's.
const gfEngineConfig = `format: 1
tables:
  - suffix: gf_form_meta
    columns: {form_id: keep}
    forms:
      - {role: definitions, reader: gravity-forms, form: form_id, value: display_meta}
  - suffix: gf_entry
    columns: {id: keep, form_id: keep}
    forms:
      - {role: entries, reader: gravity-forms, entry: id, user: created_by}
  - suffix: gf_entry_meta
    columns: {id: keep, meta_key: keep}
    keys: {key: meta_key, value: meta_value, rules: {userregistration_password: empty}}
    forms:
      - role: entries
        reader: gravity-forms
        form: form_id
        entry: entry_id
        keys: ["*"]
        types:
          name: {"3": first-name, "6": last-name, "*": name}
          address: {"1": street, "3": city, "4": state, "5": postcode, "6": country}
          email: email
          textarea: filler
          list: filler
`

// gfEngineDump returns a dump in mysqldump order whose Gravity Forms
// entry meta comes before the form definition that types it: entry 1 of
// Ann (user 23, logged in) with her first, last, and full name, an
// address whose postcode row comes before its country's name, her
// email, a paragraph, a list field, and a deleted field 99; entry 2 of a
// guest with a US address; entry 3 of form 9, which has no definition;
// entry 4, whose address has no country; and entry 5, whose country is
// the two letters UK, a name of GB that is no ISO code.
func gfEngineDump(t *testing.T) []byte {
	t.Helper()
	golden := readTestdata(t, formsFixture+".sql")
	var b bytes.Buffer
	b.Write(golden[:bytes.Index(golden, []byte("\n--\n-- Table structure"))])
	add := func(table string, rows ...string) {
		b.WriteString("\n" + createTableOf(t, golden, table))
		b.WriteString("INSERT INTO `" + table + "` VALUES " + strings.Join(rows, ",") + ";\n")
	}
	const d = "'2026-12-01 10:00:00'"
	entry := func(id, form, user string) string {
		return "(" + id + "," + form + ",NULL," + d + ",NULL,0,0,'','https://kcnry-forms.test/','',NULL,NULL,NULL,NULL,NULL,NULL,NULL," +
			user + ",NULL,'active',NULL)"
	}
	add("wp_gf_entry", entry("1", "1", "23"), entry("2", "1", "NULL"), entry("3", "9", "NULL"), entry("4", "1", "NULL"),
		entry("5", "1", "NULL"))
	add("wp_gf_entry_meta",
		"(1,1,1,'1.3','Rcnry-Ann','')", "(2,1,1,'1.6','Rcnry-Lee','')", "(3,1,1,'10','Rcnry-Ann Rcnry-Lee','')",
		"(4,1,1,'2.5','CB1 2AB','')", "(5,1,1,'2.6','United Kingdom','')", "(6,1,1,'3','rcnry.ann@mail.test','')",
		"(7,1,1,'5','Rcnry: call me after six','')",
		`(8,1,1,'7','a:1:{i:0;a:2:{s:5:\"Child\";s:9:\"Rcnry Kid\";s:4:\"Note\";s:11:\"Rcnry notes\";}}','')`,
		"(9,1,1,'99','Rcnry deleted answer','')",
		"(10,1,2,'1.3','Rcnry-Guest','')", "(11,1,2,'2.5','10001','')", "(12,1,2,'2.6','United States','')",
		"(13,9,3,'1','Rcnry orphan','')", "(14,1,4,'2.5','CB1 2AB','')",
		"(15,1,5,'2.5','SW1A 2AA','')", "(16,1,5,'2.6','UK','')")
	add("wp_gf_form_meta", `(1,'{\"title\":\"Kcnry\",\"id\":1,\"fields\":[{\"type\":\"name\",\"id\":1},{\"type\":\"address\",\"id\":2},`+
		`{\"type\":\"email\",\"id\":3},{\"type\":\"textarea\",\"id\":5},{\"type\":\"list\",\"id\":7},{\"type\":\"name\",\"id\":10}]}',`+
		"NULL,'{}','{}')")
	add("wp_usermeta", "(1,23,'first_name','Rcnry-Ann'),(2,23,'last_name','Rcnry-Lee')")
	add("wp_users", "(23,'rcnry_ann','$P$Brcnry','rcnry-ann','rcnry.ann@mail.test','','2026-10-15 08:00:00','',0,'Rcnry Ann Display')")
	b.WriteString("\n-- Dump completed\n")
	return b.Bytes()
}

// M-008.AC-04 and AC-02 (D-02, D-05, D-06, D-12, D-13): from a FILE, the
// first pass reads a form definition that the dump writes after its
// entries, so each entry value takes the rule of its field's type: a
// logged-in submitter's first, last, and full name equal to her account
// name take her user's new names, her email the user's new email, a
// paragraph and a list field's cells filler of their byte length (the
// list still a serialized value), an address's postcode, whose row comes
// before its country's name, one drawn again valid for that country
// (GB, US, and GB written UK), a postcode with no country its digits
// drawn again, and the country kept; a deleted field and a form with no
// definition are filler, and both reports count those 2 with no known
// type. On stdin the same
// values before the definition are filler, counted as filled before it
// once it comes, and the form with no definition as having no type.
func TestAFormsBlockTypesEntryValuesBeforeTheirDefinitionFromAFile(t *testing.T) {
	cfg := writeFile(t, t.TempDir(), "wanonymizer.yaml", []byte(gfEngineConfig))
	dump := gfEngineDump(t)

	r, raw := wooRun(t, dump, testutil.Realistic, testutil.FileInput, "forms engine file", "--config", cfg)
	mustExit(t, r, 0)
	checkFormCounts(t, "FILE", r.stderr, raw, 0, 2)
	testutil.CheckSerializedValues(t, r.stdout)
	user := wooRowByID(t, r.stdout, "wp_users", "23")
	display, email := user[9], user[4]
	first, last, _ := strings.Cut(display, " ")
	gf := gfMeta(t, r.stdout, "wp_gf_entry_meta")
	for _, c := range []struct{ at, got, want string }{
		{"1.3 (first name)", gf["1"]["1.3"], first},
		{"1.6 (last name)", gf["1"]["1.6"], last},
		{"10 (full name)", gf["1"]["10"], display},
		{"3 (email)", gf["1"]["3"], email},
		{"2.6 (country)", gf["1"]["2.6"], "United Kingdom"},
	} {
		if c.got != c.want {
			t.Errorf("entry 1, %s: %q, want %q", c.at, c.got, c.want)
		}
	}
	for _, c := range []struct{ at, got, orig string }{
		{"entry 1, 5 (paragraph)", gf["1"]["5"], "Rcnry: call me after six"},
		{"entry 1, 99 (deleted field)", gf["1"]["99"], "Rcnry deleted answer"},
		{"entry 3, 1 (form with no definition)", gf["3"]["1"], "Rcnry orphan"},
	} {
		if !isFillerOf(c.got, c.orig) {
			t.Errorf("%s: %q, want filler of %d bytes", c.at, c.got, len(c.orig))
		}
	}
	if v := gf["1"]["7"]; strings.Contains(v, "Rcnry") || !strings.Contains(v, `s:9:"`) || !strings.Contains(v, `s:11:"`) {
		t.Errorf("entry 1, 7 (list): %q, want each cell filler of its bytes", v)
	}
	for _, c := range []struct{ at, cc, orig, got string }{
		{"entry 1 (postcode before its country)", "GB", "CB1 2AB", gf["1"]["2.5"]},
		{"entry 2", "US", "10001", gf["2"]["2.5"]},
		{"entry 4 (no country)", "-", "CB1 2AB", gf["4"]["2.5"]},
		{"entry 5 (country UK)", "GB", "SW1A 2AA", gf["5"]["2.5"]},
	} {
		if why := testutil.PostcodeRedrawError(c.cc, c.orig, c.got); why != "" {
			t.Errorf("%s, 2.5: %q: %s", c.at, c.got, why)
		}
	}

	r, raw = wooRun(t, dump, testutil.Realistic, testutil.StdinInput, "forms engine stdin", "--config", cfg)
	mustExit(t, r, 0)
	// Before the definition: entry 1's 9 values (the list's 2 cells) and
	// 10 strings, entry 2's 3, entry 4's 1, entry 5's 2.
	checkFormCounts(t, "stdin", r.stderr, raw, 16, 1)
	gf = gfMeta(t, r.stdout, "wp_gf_entry_meta")
	for _, c := range []struct{ entry, key, orig string }{
		{"1", "1.3", "Rcnry-Ann"}, {"1", "2.5", "CB1 2AB"}, {"1", "2.6", "United Kingdom"},
		{"1", "3", "rcnry.ann@mail.test"}, {"2", "2.5", "10001"}, {"3", "1", "Rcnry orphan"},
	} {
		if v := gf[c.entry][c.key]; !isFillerOf(v, c.orig) {
			t.Errorf("stdin, entry %s, %s: %q, want filler of %d bytes", c.entry, c.key, v, len(c.orig))
		}
	}
}

// ffEngineConfig is a config pack whose forms blocks read Fluent Forms'
// definitions and submissions, and rule two of the plugin's own keys of
// a response.
const ffEngineConfig = `format: 1
tables:
  - suffix: fluentform_forms
    match: [id, form_fields]
    columns: {id: keep}
    forms:
      - {role: definitions, reader: fluent-forms, form: id, value: form_fields}
  - suffix: fluentform_submissions
    match: [id, form_id, response, user_id]
    columns:
      id: keep
      response:
        json:
          __stripe_email: email
          g-recaptcha-response: empty
    forms:
      - role: entries
        reader: fluent-forms
        form: form_id
        entry: id
        user: user_id
        value: response
        types:
          input_name: {first_name: first-name, last_name: last-name}
          input_email: email
          address: {address_line_1: street, city: city, zip: postcode, country: country}
          input_text: filler
          input_number: keep
`

// M-008.AC-05 and AC-02 (D-02, D-05, D-12, D-13; risk: a rewritten value
// breaks the dump, P×I 6): a JSON entry value is rewritten string by
// string by its fields' types, and keeps its structure: a repeater's
// cells by their column (a text filler, a number kept, in each row), a
// logged-in submitter's names equal to her account name her user's new
// names, the address's postcode drawn again for the country beside it,
// its street and city the fixed values; the plugin's own keys take the
// column's json rules (the Stripe email the user's new email, the
// captcha response emptied) or stay and are swept (the referer); a field
// that the form lacks is filler, counted. The definition keeps every
// byte.
func TestAFormsBlockRewritesAJSONEntryByItsFieldsAndKeepsItsStructure(t *testing.T) {
	golden := readTestdata(t, formsFixture+".sql")
	var b bytes.Buffer
	b.Write(golden[:bytes.Index(golden, []byte("\n--\n-- Table structure"))])
	add := func(table, rows string) {
		b.WriteString("\n" + createTableOf(t, golden, table) + "INSERT INTO `" + table + "` VALUES " + rows + ";\n")
	}
	const d = "'2026-12-01 10:00:00'"
	def := `{\"fields\":[{\"element\":\"input_name\",\"attributes\":{\"name\":\"names\"}},` +
		`{\"element\":\"input_email\",\"attributes\":{\"name\":\"email\"}},{\"element\":\"address\",\"attributes\":{\"name\":\"address_1\"}},` +
		`{\"element\":\"repeater_field\",\"attributes\":{\"name\":\"kids\"},\"fields\":[{\"element\":\"input_text\"},{\"element\":\"input_number\"}]}]}`
	add("wp_fluentform_forms", "(2,'Kcnry','published',NULL,'"+def+"',0,'form',NULL,1,"+d+","+d+")")
	response := `{\"_wp_http_referer\":\"\\/kcnry-contact\\/\",\"names\":{\"first_name\":\"Rcnry-Ann\",\"last_name\":\"Rcnry-Lee\"},` +
		`\"email\":\"rcnry.ann@mail.test\",\"address_1\":{\"address_line_1\":\"12 Rcnry Road\",\"city\":\"Rcnry-Town\",` +
		`\"zip\":\"CB1 2AB\",\"country\":\"GB\"},\"kids\":[[\"Rcnry Kid One\",\"7\"],[\"Rcnry Kid Two\",\"9\"]],` +
		`\"g-recaptcha-response\":\"rcnry-captcha\",\"__stripe_email\":\"rcnry.ann@mail.test\",\"gone\":\"Rcnry old answer\"}`
	add("wp_fluentform_submissions", "(1,2,1,'"+response+"','https://kcnry-forms.test/',23,'unread',0,'Chrome','desktop','',"+
		"NULL,NULL,NULL,NULL,NULL,NULL,NULL,NULL,"+d+","+d+")")
	add("wp_usermeta", "(1,23,'first_name','Rcnry-Ann'),(2,23,'last_name','Rcnry-Lee')")
	add("wp_users", "(23,'rcnry_ann','$P$Brcnry','rcnry-ann','rcnry.ann@mail.test','','2026-10-15 08:00:00','',0,'Rcnry Ann Display')")
	b.WriteString("\n-- Dump completed\n")
	dump := b.Bytes()

	cfg := writeFile(t, t.TempDir(), "wanonymizer.yaml", []byte(ffEngineConfig))
	r, raw := wooRun(t, dump, testutil.Realistic, testutil.FileInput, "forms engine json", "--config", cfg)
	mustExit(t, r, 0)
	checkFormCounts(t, "FILE", r.stderr, raw, 0, 1)
	if !bytes.Contains(r.stdout, []byte("'"+def+"'")) {
		t.Errorf("the form definition does not keep its bytes")
	}
	user := wooRowByID(t, r.stdout, "wp_users", "23")
	first, last, _ := strings.Cut(user[9], " ")
	in := jsonStrings(t, wooRowByID(t, dump, "wp_fluentform_submissions", "1")[ffResponse])
	out := jsonStrings(t, wooRowByID(t, r.stdout, "wp_fluentform_submissions", "1")[ffResponse])
	if len(out) != len(in) {
		t.Errorf("the response holds %d strings, want the %d of the input: %v", len(out), len(in), out)
	}
	for path, want := range map[string]string{
		"names/first_name": first, "names/last_name": last, "email": user[4], "__stripe_email": user[4],
		"address_1/address_line_1": "1 Example Street", "address_1/city": "Example City", "address_1/country": "GB",
		"kids/0/1": "7", "kids/1/1": "9", "g-recaptcha-response": "", "_wp_http_referer": "/kcnry-contact/",
	} {
		if out[path] != want {
			t.Errorf("response %s: %q, want %q", path, out[path], want)
		}
	}
	for _, path := range []string{"kids/0/0", "kids/1/0", "gone"} {
		if !isFillerOf(out[path], in[path]) {
			t.Errorf("response %s: %q, want filler of %d bytes", path, out[path], len(in[path]))
		}
	}
	if why := testutil.PostcodeRedrawError("GB", "CB1 2AB", out["address_1/zip"]); why != "" {
		t.Errorf("response address_1/zip: %q: %s", out["address_1/zip"], why)
	}
}

// formsDumpOf returns a dump in mysqldump order of the tables of the
// forms fixture with the rows given, by table.
func formsDumpOf(t *testing.T, tables [][2]string) []byte {
	t.Helper()
	golden := readTestdata(t, formsFixture+".sql")
	var b bytes.Buffer
	b.Write(golden[:bytes.Index(golden, []byte("\n--\n-- Table structure"))])
	for _, tr := range tables {
		b.WriteString("\n" + createTableOf(t, golden, tr[0]) + "INSERT INTO `" + tr[0] + "` VALUES " + tr[1] + ";\n")
	}
	b.WriteString("\n-- Dump completed\n")
	return b.Bytes()
}

// M-008.AC-01 (D-05; M-004 D-02; risk: personal data stays in the
// output, P×I 9): with --strict, a value of a forms block that its reader
// takes as no entry value and that no rule names is emptied, as --strict
// empties what no rule names: a Fluent Forms entry detail of the plugin's
// own field (_wp_http_referer), a column with no rule, and a WPForms
// payment's fields key whose value is no fields JSON, a key with no rule,
// whose row stays. Without --strict, both are kept and swept.
func TestStrictEmptiesTheFormsValuesThatNoRuleNames(t *testing.T) {
	const config = `format: 1
tables:
  - suffix: fluentform_entry_details
    match: [id, form_id, submission_id, field_name, sub_field_name, field_value]
    columns: {id: keep}
    forms:
      - {role: entries, reader: fluent-forms, form: form_id, entry: submission_id, field: field_name, input: sub_field_name,
         value: field_value, types: {input_email: email}}
  - suffix: wpforms_payment_meta
    match: [id, payment_id, meta_key, meta_value]
    columns: {id: keep, payment_id: keep, meta_key: keep}
    keys: {key: meta_key, value: meta_value, rules: {customer_email: email}}
    forms:
      - {role: entries, reader: wpforms, keys: [fields], types: {email: email}}
`
	cfg := writeFile(t, t.TempDir(), "wanonymizer.yaml", []byte(config))
	dump := formsDumpOf(t, [][2]string{
		{"wp_fluentform_entry_details", "(1,2,1,'_wp_http_referer','','/kcnry-contact/ rcnry plain')"},
		{"wp_wpforms_payment_meta", "(1,1,'fields','rcnry plain fields')"},
	})
	for _, strict := range []bool{false, true} {
		var extra []string
		if strict {
			extra = []string{"--strict"}
		}
		r, _ := wooRun(t, dump, testutil.Realistic, testutil.FileInput, "forms engine strict", append(extra, "--config", cfg)...)
		mustExit(t, r, 0)
		detail := wooRowByID(t, r.stdout, "wp_fluentform_entry_details", "1")[5]
		meta := wooMeta(t, r.stdout, "wp_wpforms_payment_meta")["1"]["fields"]
		want := map[bool][2]string{false: {"/kcnry-contact/ rcnry plain", "rcnry plain fields"}, true: {"", ""}}[strict]
		if detail != want[0] || meta != want[1] {
			t.Errorf("strict %v: the detail %q and the fields key %q, want %q and %q", strict, detail, meta, want[0], want[1])
		}
	}
}

// M-008.AC-04 (D-12): from a FILE, an entry value of a form plugin whose
// definitions the dump does not hold at all on its site (a Ninja Forms
// submission's _field_7 with no nf3_fields) is filler, counted as having
// no known type, not a value kept and swept.
func TestAnEntryValueOfASiteWithNoDefinitionIsFiller(t *testing.T) {
	const config = `format: 1
tables:
  - suffix: postmeta
    forms:
      - {role: entries, reader: ninja-forms, entry: post_id, keys: ["_field_*"], types: {textbox: filler}}
`
	cfg := writeFile(t, t.TempDir(), "wanonymizer.yaml", []byte(config))
	dump := formsDumpOf(t, [][2]string{{"wp_postmeta", "(1,40,'_field_7','Rcnry Ninja answer')"}})
	r, raw := wooRun(t, dump, testutil.Realistic, testutil.FileInput, "forms engine no definition", "--config", cfg)
	mustExit(t, r, 0)
	checkFormCounts(t, "FILE", r.stderr, raw, 0, 1)
	if v := wooMeta(t, r.stdout, "wp_postmeta")["40"]["_field_7"]; !isFillerOf(v, "Rcnry Ninja answer") {
		t.Errorf("_field_7: %q, want filler of 18 bytes", v)
	}
}
