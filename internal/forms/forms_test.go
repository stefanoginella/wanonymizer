package forms_test

import (
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/forms"
	"github.com/stefanoginella/wanonymizer/internal/packs"
)

// The definitions below take the shapes of R-011 and R-012 as the forms
// fixture (cmd/wanonymizer/testdata/forms.sql) holds them, unescaped
// from their SQL literals.

// gfDisplayMeta is a Gravity Forms display_meta: an advanced name, an
// address, an email, a paragraph, a list, a consent, a credit card, and
// a repeater with a nested field whose id is a string.
const gfDisplayMeta = `{"title":"Kcnry contact","id":1,"fields":[` +
	`{"type":"name","id":1,"label":"Name","nameFormat":"advanced","inputs":[{"id":"1.3","label":"First"},{"id":"1.6","label":"Last"}]},` +
	`{"type":"address","id":2,"label":"Address","inputs":[{"id":"2.1"},{"id":"2.2"},{"id":"2.3"},{"id":"2.4"},{"id":"2.5"},{"id":"2.6"}]},` +
	`{"type":"email","id":3,"label":"Email"},{"type":"textarea","id":5,"label":"Message"},` +
	`{"type":"list","id":7,"label":"Children","enableColumns":true,"choices":[{"text":"Child","value":"Child"}]},` +
	`{"type":"consent","id":10,"inputs":[{"id":"10.1"},{"id":"10.2"},{"id":"10.3"}]},` +
	`{"type":"creditcard","id":12,"inputs":[{"id":"12.1"},{"id":"12.4"}]},` +
	`{"type":"repeater","id":16,"fields":[{"type":"phone","id":"17","label":"Phone"}]}],` +
	`"version":"3.2.3.1","personalData":{"preventIP":false}}`

// nfRepeaterFields is a Ninja Forms repeater's fields setting.
const nfRepeaterFields = `a:2:{i:0;a:3:{s:2:"id";s:4:"15.1";s:4:"type";s:9:"firstname";s:5:"label";s:10:"Child name";}` +
	`i:1;a:3:{s:2:"id";s:4:"15.2";s:4:"type";s:7:"textbox";s:5:"label";s:10:"Child note";}}`

// ffFormFields is a Fluent Forms form_fields: a name and an address with
// their sub-fields, a repeater, and a text field inside a container.
const ffFormFields = `{"fields":[` +
	`{"index":0,"element":"input_name","attributes":{"name":"names"},"fields":{"first_name":{"element":"input_text","attributes":{"name":"first_name"}},"last_name":{"element":"input_text","attributes":{"name":"last_name"}}}},` +
	`{"index":1,"element":"input_email","attributes":{"name":"email"}},` +
	`{"index":3,"element":"address","attributes":{"name":"address_1"},"fields":{"zip":{"element":"input_text","attributes":{"name":"zip"}},"country":{"element":"select_country","attributes":{"name":"country"}}}},` +
	`{"index":5,"element":"input_file","attributes":{"name":"file-upload"}},` +
	`{"index":6,"element":"repeater_field","attributes":{"name":"repeater_field"},"fields":[{"element":"input_text","attributes":{"name":"child_name"}},{"element":"input_number","attributes":{"name":"child_age"}}]},` +
	`{"index":9,"element":"input_hidden","attributes":{"name":"hidden"}},` +
	`{"index":10,"element":"custom_html","attributes":[]},` +
	`{"index":11,"element":"container","columns":[{"fields":[{"element":"input_text","attributes":{"name":"input_text"}}]}]}],` +
	`"submitButton":{"element":"button","attributes":{"type":"submit"}}}`

// cf7Form is a Contact Form 7 _form: tags with autocomplete: options, a
// name that sanitize_key changes (your.phone), a select with values, an
// enclosing acceptance tag, and a submit tag with no name.
const cf7Form = "<label> Your name\n    [text* your-name autocomplete:name] </label>\n\n" +
	"<label> Your email\n    [email* your-email autocomplete:email] </label>\n\n" +
	"<label> Phone\n    [tel your.phone] </label>\n\n" +
	"<label> Your message (optional)\n    [textarea your-message] </label>\n\n" +
	"<label> Topic\n    [select your-topic \"Kcnry billing\" \"Kcnry other\"] </label>\n\n" +
	"[acceptance your-consent] Kcnry terms [/acceptance]\n\n[submit \"Submit\"]"

// wpEntryFields is a WPForms entry's fields JSON: a name, a textarea, a
// modern file upload with value_raw, and an add-on's signature.
const wpEntryFields = `{"1":{"name":"Name","value":"Rcnry-Ada Rcnry-Lovelace","id":1,"type":"name","first":"Rcnry-Ada","middle":"","last":"Rcnry-Lovelace"},` +
	`"5":{"name":"Café message","value":"Rcnry: the café order was late","id":5,"type":"textarea"},` +
	`"7":{"name":"Photos","value":"https:\/\/kcnry-forms.test\/a.jpg","value_raw":[{"value":"https:\/\/kcnry-forms.test\/a.jpg","file":"a.jpg","file_original":"Rcnry photo one.jpg","ext":"jpg","attachment_id":0}],"id":7,"type":"file-upload"},` +
	`"13":{"name":"Signature","value":"https:\/\/kcnry-forms.test\/s.png","id":13,"type":"signature"}}`

// M-008 risk "a missed type" (P×I 9): each reader gives each field of a
// definition its key, as the plugin's entries name it, and its type, as
// the plugin names it, in nested and multi-input shapes too.
func TestReadGivesEachFieldOfADefinitionItsKeyAndType(t *testing.T) {
	for _, tc := range []struct {
		name   string
		reader packs.FormReader
		def    forms.Definition
		want   []forms.Field
	}{
		{"gravity forms display_meta", packs.GravityForms, forms.Definition{Value: []byte(gfDisplayMeta)}, []forms.Field{
			{Key: "1", Type: "name"}, {Key: "2", Type: "address"}, {Key: "3", Type: "email"}, {Key: "5", Type: "textarea"},
			{Key: "7", Type: "list"}, {Key: "10", Type: "consent"}, {Key: "12", Type: "creditcard"},
			{Key: "16", Type: "repeater"}, {Key: "17", Type: "phone"},
		}},
		{"ninja forms nf3_fields row", packs.NinjaForms, forms.Definition{Field: "7", Value: []byte("firstname")}, []forms.Field{
			{Key: "7", Type: "firstname"},
		}},
		{"ninja forms repeater fields setting", packs.NinjaForms, forms.Definition{Key: "fields", Field: "15", Value: []byte(nfRepeaterFields)}, []forms.Field{
			{Key: "15.1", Type: "firstname"}, {Key: "15.2", Type: "textbox"},
		}},
		{"ninja forms field meta of no definition", packs.NinjaForms, forms.Definition{Key: "placeholder", Field: "9", Value: []byte("kcnry@example.test")}, nil},
		{"fluent forms form_fields", packs.FluentForms, forms.Definition{Value: []byte(ffFormFields)}, []forms.Field{
			{Key: "names", Type: "input_name"}, {Key: "email", Type: "input_email"}, {Key: "address_1", Type: "address"},
			{Key: "file-upload", Type: "input_file"}, {Key: "repeater_field", Type: "repeater_field"},
			{Key: "repeater_field[0]", Type: "input_text"}, {Key: "repeater_field[1]", Type: "input_number"},
			{Key: "hidden", Type: "input_hidden"}, {Key: "input_text", Type: "input_text"},
		}},
		{"contact form 7 _form", packs.ContactForm7, forms.Definition{Key: "_form", Value: []byte(cf7Form)}, []forms.Field{
			{Key: "your-name", Type: "text", Input: "name"}, {Key: "your-email", Type: "email", Input: "email"},
			{Key: "yourphone", Type: "tel"}, {Key: "your-message", Type: "textarea"},
			{Key: "your-topic", Type: "select", Choices: []string{"Kcnry billing", "Kcnry other"}},
			{Key: "your-consent", Type: "acceptance"},
		}},
		// Q-008.AC-01, the edge cases of a tag's choices that the golden test
		// does not reach (R-014): the spaces that Contact Form 7 strips or
		// joins (a UTF-8 à holds the byte of a latin1 no-break space), a pipe
		// with nothing after it, values with no space between them, a value
		// with no closing quote, and a tag's own input.
		{"contact form 7 choices", packs.ContactForm7, forms.Definition{Key: "_form", Value: []byte(
			"[checkbox* a \" Kcnry\u00a0\u200bone \"'Kcnry two| kcnry-2 ' \"Kcnry three|\" \"\" \"Kcnry voilà\"]\n" +
				"[select b autocomplete:country \"Kcnry four\" \"Kcnry five] [radio c data:kcnry]")}, []forms.Field{
			{Key: "a", Type: "checkbox", Choices: []string{"Kcnry one", "kcnry-2", "Kcnry voilà"}},
			{Key: "b", Type: "select", Input: "country", Choices: []string{"Kcnry four"}},
			{Key: "c", Type: "radio", Choices: []string{}},
		}},
		{"contact form 7 tags that name another tag, escaped, or in upper case", packs.ContactForm7, forms.Definition{Key: "_FORM", Value: []byte(
			"[textarea your-message] [count your-message] [[text escaped-tag]] [captchac cap-1] [captchar cap-1]\n" +
				"[Text* Your.Name tabindex:2 autocomplete:name]")}, []forms.Field{
			{Key: "your-message", Type: "textarea"}, {Key: "cap-1", Type: "captchar"}, {Key: "yourname", Type: "Text", Input: "name"},
		}},
		{"contact form 7 key that is no _form", packs.ContactForm7, forms.Definition{Key: "_mail", Value: []byte("[your-email]")}, nil},
		{"wpforms entry fields", packs.WPForms, forms.Definition{Value: []byte(wpEntryFields)}, []forms.Field{
			{Key: "1", Type: "name"}, {Key: "5", Type: "textarea"}, {Key: "7", Type: "file-upload"}, {Key: "13", Type: "signature"},
		}},
		{"wpforms entry fields from ID 0, a JSON list", packs.WPForms, forms.Definition{Value: []byte(
			`[{"name":"Name","value":"Rcnry","id":0,"type":"name"},{"name":"Email","value":"r@mail.test","id":1,"type":"email"}]`)}, []forms.Field{
			{Key: "0", Type: "name"}, {Key: "1", Type: "email"},
		}},
		{"wpforms entry with no field", packs.WPForms, forms.Definition{Value: []byte(`[]`)}, nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, err := forms.Read(tc.reader, tc.def)
			if err != nil {
				t.Fatalf("Read: %v", err)
			}
			if !slices.EqualFunc(got, tc.want, func(a, b forms.Field) bool { return reflect.DeepEqual(a, b) }) {
				t.Errorf("Read:\n got %+v\nwant %+v", got, tc.want)
			}
		})
	}
}

// M-008 risk "an original in an error" (P×I 6): a definition that its
// reader cannot read gives an error with no byte of the value.
func TestReadFailsOnAnUnreadableDefinitionWithNoByteOfIt(t *testing.T) {
	const canary = "rcnry-canary"
	for _, tc := range []struct {
		name   string
		reader packs.FormReader
		def    forms.Definition
	}{
		{"gravity forms display_meta not JSON", packs.GravityForms, forms.Definition{Value: []byte(`{"fields":[{"type":"` + canary)}},
		{"ninja forms fields setting not serialized", packs.NinjaForms, forms.Definition{Key: "fields", Field: "15", Value: []byte(`a:1:{s:2:"` + canary)}},
		{"fluent forms form_fields not JSON", packs.FluentForms, forms.Definition{Value: []byte(canary)}},
		{"wpforms fields not JSON", packs.WPForms, forms.Definition{Value: []byte(`{"1":` + canary)}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			_, err := forms.Read(tc.reader, tc.def)
			if err == nil {
				t.Fatal("Read: no error")
			}
			if strings.Contains(err.Error(), "rcnry") {
				t.Errorf("Read: error %q holds a byte of the value", err)
			}
		})
	}
}

// lookupCase is where an entry value sits, and what Lookup finds there.
type lookupCase struct {
	name   string
	form   string
	where  forms.Where
	want   forms.Field
	status forms.Status
}

// runLookups checks each case against the table.
func runLookups(t *testing.T, table *forms.Table, cases []lookupCase) {
	t.Helper()
	for _, tc := range cases {
		got, status := table.Lookup(tc.form, tc.where)
		if !reflect.DeepEqual(got, tc.want) || status != tc.status {
			t.Errorf("%s: Lookup = %+v, %d; want %+v, %d", tc.name, got, status, tc.want, tc.status)
		}
	}
}

// mustRead reads a definition that the test holds as readable.
func mustRead(t *testing.T, r packs.FormReader, d forms.Definition) []forms.Field {
	t.Helper()
	f, err := forms.Read(r, d)
	if err != nil {
		t.Fatalf("Read %s: %v", r, err)
	}
	return f
}

// M-008 risk "a missed type" (P×I 9), Gravity Forms (R-011): an entry
// meta key N or N.k is field N, input k; a 128-hex key is a file row of
// the type fileupload; a draft's submission JSON holds input IDs under
// submitted_values and partial_entry; the plugin's own keys are no entry
// values; a deleted field and a form with no definition are told apart.
func TestLookupTypesGravityFormsEntryValues(t *testing.T) {
	table := forms.NewTable(packs.GravityForms)
	table.Add("1", mustRead(t, packs.GravityForms, forms.Definition{Value: []byte(gfDisplayMeta)}))
	hex := strings.Repeat("8ae286a85aae7e42", 8)
	runLookups(t, table, []lookupCase{
		{"first name", "1", forms.Where{Key: "1.3"}, forms.Field{Key: "1", Type: "name", Input: "3"}, forms.Found},
		{"postcode", "1", forms.Where{Key: "2.5"}, forms.Field{Key: "2", Type: "address", Input: "5"}, forms.Found},
		{"email", "1", forms.Where{Key: "3"}, forms.Field{Key: "3", Type: "email"}, forms.Found},
		{"list cell", "1", forms.Where{Key: "7", Path: []string{"0", "Child"}}, forms.Field{Key: "7", Type: "list"}, forms.Found},
		{"nested repeater field", "1", forms.Where{Key: "17"}, forms.Field{Key: "17", Type: "phone"}, forms.Found},
		{"file row", "1", forms.Where{Key: hex, Path: []string{"url"}}, forms.Field{Type: "fileupload"}, forms.Found},
		{"file row of a form with no definition", "9", forms.Where{Key: strings.ToUpper(hex)}, forms.Field{Type: "fileupload"}, forms.Found},
		{"draft submitted value", "1", forms.Where{Path: []string{"submitted_values", "1.6"}}, forms.Field{Key: "1", Type: "name", Input: "6"}, forms.Found},
		{"draft partial entry value", "1", forms.Where{Path: []string{"partial_entry", "3"}}, forms.Field{Key: "3", Type: "email"}, forms.Found},
		{"draft partial entry ip", "1", forms.Where{Path: []string{"partial_entry", "ip"}}, forms.Field{}, forms.NotEntry},
		{"draft resume id", "1", forms.Where{Path: []string{"gform_unique_id"}}, forms.Field{}, forms.NotEntry},
		{"submission_data", "1", forms.Where{Key: "submission_data", Path: []string{"email"}}, forms.Field{}, forms.NotEntry},
		{"feed status", "1", forms.Where{Key: "feed_3_status"}, forms.Field{}, forms.NotEntry},
		{"three-part key", "1", forms.Where{Key: "1.3.1"}, forms.Field{}, forms.NotEntry},
		{"deleted field", "1", forms.Where{Key: "99"}, forms.Field{}, forms.NoField},
		{"form with no definition", "2", forms.Where{Key: "1.3"}, forms.Field{}, forms.NoForm},
	})
}

// Q-005.AC-01 (D-01), the edge cases of the reader that the golden test
// does not reach: a Gravity Forms radio value is a choice by the value or
// by the text of a choice (Gravity Forms stores the text where the value
// is empty), and by a choice of any display_meta definition of its form
// that the table holds (the run reads no gf_form_revisions definition);
// a radio field with no choices list has no choice; an empty value is no
// typed answer. Any other value has the input other.
func TestLookupGivesARadioValueThatIsNoChoiceOfItsFieldTheInputOther(t *testing.T) {
	table := forms.NewTable(packs.GravityForms)
	table.Add("1", mustRead(t, packs.GravityForms, forms.Definition{Value: []byte(`{"fields":[` +
		`{"type":"radio","id":3,"choices":[{"text":"Kcnry morning","value":""},{"text":"Kcnry evening","value":"kcnry-evening"}]},` +
		`{"type":"Radio","id":4},{"type":"text","id":5}]}`)}))
	table.Add("1", mustRead(t, packs.GravityForms, forms.Definition{Value: []byte(`{"fields":[` +
		`{"type":"radio","id":3,"choices":[{"text":"Kcnry night","value":"kcnry-night"}]}]}`)}))
	radio3 := forms.Field{Key: "3", Type: "radio"}
	other3 := forms.Field{Key: "3", Type: "radio", Input: forms.OtherInput}
	runLookups(t, table, []lookupCase{
		{"choice by its text", "1", forms.Where{Key: "3", Value: "Kcnry morning"}, radio3, forms.Found},
		{"choice by its value", "1", forms.Where{Key: "3", Value: "kcnry-evening"}, radio3, forms.Found},
		{"text of a choice with a value", "1", forms.Where{Key: "3", Value: "Kcnry evening"}, radio3, forms.Found},
		{"choice of the other definition", "1", forms.Where{Path: []string{"partial_entry", "3"}, Value: "kcnry-night"}, radio3, forms.Found},
		{"typed answer", "1", forms.Where{Key: "3", Value: "Rcnry typed"}, other3, forms.Found},
		{"typed answer in a draft", "1", forms.Where{Path: []string{"submitted_values", "3"}, Value: "Rcnry typed"}, other3, forms.Found},
		{"empty value", "1", forms.Where{Key: "3"}, radio3, forms.Found},
		{"radio with no choices list", "1", forms.Where{Key: "4", Value: "Rcnry typed"},
			forms.Field{Key: "4", Type: "Radio", Input: forms.OtherInput}, forms.Found},
		{"field with no choices", "1", forms.Where{Key: "5", Value: "Rcnry typed"}, forms.Field{Key: "5", Type: "text"}, forms.Found},
	})
}

// Q-008.AC-02 (D-01 to D-03), the edge cases of the Gravity Forms choice
// check that the golden tests do not reach (R-014): the forms of a price;
// a price after a value of a field that stores none; a product field
// without choices; a value joined by commas that choices make only in
// part; and the two readings of a latin1 value, which are never mixed.
func TestLookupComparesAGravityFormsValueInTheFormsThatItsFieldStores(t *testing.T) {
	const choices = `"choices":[{"text":"","value":"Kcnry mug"},{"text":"","value":"Caf\u00e9"},{"text":"","value":"a"},{"text":"","value":"a,b"}]`
	table := forms.NewTable(packs.GravityForms)
	table.Add("1", mustRead(t, packs.GravityForms, forms.Definition{Value: []byte(`{"fields":[` +
		`{"type":"Option","inputType":"Radio","id":1,` + choices + `},{"type":"radio","id":2,` + choices + `},` +
		`{"type":"quantity","inputType":"select","id":3,` + choices + `},{"type":"multiselect","id":4,` + choices + `},` +
		`{"type":"product","inputType":"price","id":5,` + choices + `},{"type":"shipping","inputType":"select","id":6}]}`)}))
	types := map[string]string{"1": "Option", "2": "radio", "3": "quantity", "4": "multiselect", "5": "product", "6": "shipping"}
	for _, tc := range []struct {
		name, key, value, alt string
		choice                bool
	}{
		{"no price", "1", "Kcnry mug", "", true},
		{"a price below one", "1", "Kcnry mug|0.5", "", true},
		{"a negative price", "1", "Kcnry mug|-5", "", true},
		{"an empty price", "1", "Kcnry mug|", "", false},
		{"a price with a symbol", "1", "Kcnry mug|$5", "", false},
		{"a price with zeros at its end", "1", "Kcnry mug|10.00", "", true},
		{"a price with no decimals after its point", "1", "Kcnry mug|10.", "", false},
		{"digits that start with a zero", "1", "Kcnry mug|0555", "", false},
		{"a price with a line after it", "1", "Kcnry mug|5\nRcnry", "", false},
		{"two prices", "1", "Kcnry mug|5|5", "", false},
		{"a price in a radio field", "2", "Kcnry mug|5", "", false},
		{"a price in a quantity field", "3", "Kcnry mug|5", "", false},
		{"commas in a radio field", "2", "a,a", "", false},
		{"the longer choice first", "4", "a,b,a", "", true},
		{"the shorter choice first", "4", "a,a,b", "", true},
		{"a comma at the end", "4", "a,", "", false},
		{"a comma at the start", "4", ",a", "", false},
		{"a part that starts as a choice", "4", "a,ab", "", false},
		{"a price that the visitor types", "5", "Rcnry 5", "", true},
		{"a field with no choices list", "6", "Kcnry mug|5", "", false},
		{"a price, the second reading", "1", "Caf\u00c3\u00a9|5", "Caf\u00e9|5", true},
		{"commas, the second reading", "4", "a,Caf\u00c3\u00a9", "a,Caf\u00e9", true},
		{"a part of each reading", "4", "Caf\u00e9,Caf\u00c3\u00a9", "Caf\xe9,Caf\u00e9", false},
	} {
		want := forms.Field{Key: tc.key, Type: types[tc.key]}
		if !tc.choice {
			want.Input = forms.OtherInput
		}
		runLookups(t, table, []lookupCase{{tc.name, "1", forms.Where{Key: tc.key, Value: tc.value, Alt: tc.alt}, want, forms.Found}})
	}
}

// Q-008.AC-02 (D-02; risk: a value that no rule reads stays in the
// output, P×I 9): only a JSON list of strings of a Gravity Forms
// multiselect is decided string by string; a list that holds another
// value, which the rewrite would keep, is decided whole.
func TestOnlyAJSONListOfStringsIsDecidedStringByString(t *testing.T) {
	for _, tc := range []struct {
		name, value string
		want        bool
	}{
		{"no string", `[]`, true},
		{"a number", `["Kcnry mug",5550100]`, false},
		{"cut", `["Kcnry mug","Rcn`, false},
	} {
		if got := forms.ChoiceList(packs.GravityForms, "multiselect", tc.value); got != tc.want {
			t.Errorf("%s: ChoiceList(%s) = %v, want %v", tc.name, tc.value, got, tc.want)
		}
	}
}

// M-008 risk "a missed type" (P×I 9), Ninja Forms (R-011): a key
// _field_<digits> is that field of the site's nf3_fields, a repeater's
// <child>_<row> value is the child's of the repeater's fields setting,
// read before or after the repeater's row; Flamingo's _field_<name> and
// the plugin's own keys are no entry values of Ninja Forms.
func TestLookupTypesNinjaFormsEntryValues(t *testing.T) {
	table := forms.NewTable(packs.NinjaForms)
	if _, st := table.Lookup("", forms.Where{Key: "_field_7"}); st != forms.NoForm {
		t.Errorf("_field_7 before any definition: status %d, want NoForm", st)
	}
	table.Add("", mustRead(t, packs.NinjaForms, forms.Definition{Key: "fields", Field: "15", Value: []byte(nfRepeaterFields)}))
	for id, typ := range map[string]string{"7": "firstname", "15": "repeater", "16": "signature"} {
		table.Add("1", mustRead(t, packs.NinjaForms, forms.Definition{Field: id, Value: []byte(typ)}))
	}
	runLookups(t, table, []lookupCase{
		{"first name", "", forms.Where{Key: "_field_7"}, forms.Field{Key: "7", Type: "firstname"}, forms.Found},
		{"first name, any form ID", "3", forms.Where{Key: "_FIELD_7"}, forms.Field{Key: "7", Type: "firstname"}, forms.Found},
		{"repeater child value", "", forms.Where{Key: "_field_15", Path: []string{"15.1_0", "value"}}, forms.Field{Key: "15.1", Type: "firstname"}, forms.Found},
		{"repeater child of row 2", "", forms.Where{Key: "_field_15", Path: []string{"15.2_2", "value"}}, forms.Field{Key: "15.2", Type: "textbox"}, forms.Found},
		{"repeater child id", "", forms.Where{Key: "_field_15", Path: []string{"15.1_0", "id"}}, forms.Field{}, forms.NotEntry},
		{"repeater child the setting lacks", "", forms.Where{Key: "_field_15", Path: []string{"15.3_0", "value"}}, forms.Field{}, forms.NoField},
		{"signature JSON", "", forms.Where{Key: "_field_16", Path: []string{"typed_name"}}, forms.Field{Key: "16", Type: "signature"}, forms.Found},
		{"deleted field", "", forms.Where{Key: "_field_99"}, forms.Field{}, forms.NoField},
		{"flamingo key", "", forms.Where{Key: "_field_your-name"}, forms.Field{}, forms.NotEntry},
		{"another plugin's key", "", forms.Where{Key: "_field_kcnry_color"}, forms.Field{}, forms.NotEntry},
		{"form ID key", "", forms.Where{Key: "_form_id"}, forms.Field{}, forms.NotEntry},
		{"paypal order", "", forms.Where{Key: "paypal_order_id"}, forms.Field{}, forms.NotEntry},
	})
}

// M-008 risk "a missed type" (P×I 9), Fluent Forms (R-012): a response
// path names the field and the sub-field input; a repeater cell
// name/row/column is the child of its column, in the response and in an
// entry_details row whose value is the serialized row; the plugin's own
// keys (a leading _, a captcha response) are no entry values.
func TestLookupTypesFluentFormsEntryValues(t *testing.T) {
	table := forms.NewTable(packs.FluentForms)
	table.Add("1", mustRead(t, packs.FluentForms, forms.Definition{Value: []byte(ffFormFields)}))
	runLookups(t, table, []lookupCase{
		{"first name", "1", forms.Where{Path: []string{"names", "first_name"}}, forms.Field{Key: "names", Type: "input_name", Input: "first_name"}, forms.Found},
		{"zip", "1", forms.Where{Path: []string{"address_1", "zip"}}, forms.Field{Key: "address_1", Type: "address", Input: "zip"}, forms.Found},
		{"email", "1", forms.Where{Path: []string{"email"}}, forms.Field{Key: "email", Type: "input_email"}, forms.Found},
		{"file list element", "1", forms.Where{Path: []string{"file-upload", "0"}}, forms.Field{Key: "file-upload", Type: "input_file"}, forms.Found},
		{"repeater text cell", "1", forms.Where{Path: []string{"repeater_field", "0", "0"}}, forms.Field{Key: "repeater_field[0]", Type: "input_text"}, forms.Found},
		{"repeater number cell, row 3", "1", forms.Where{Path: []string{"repeater_field", "3", "1"}}, forms.Field{Key: "repeater_field[1]", Type: "input_number"}, forms.Found},
		{"text field in a container", "1", forms.Where{Path: []string{"input_text"}}, forms.Field{Key: "input_text", Type: "input_text"}, forms.Found},
		{"entry_details sub-field", "1", forms.Where{Field: "names", Input: "last_name"}, forms.Field{Key: "names", Type: "input_name", Input: "last_name"}, forms.Found},
		{"entry_details field", "1", forms.Where{Field: "hidden"}, forms.Field{Key: "hidden", Type: "input_hidden"}, forms.Found},
		{"entry_details file", "1", forms.Where{Field: "file-upload", Input: "0"}, forms.Field{Key: "file-upload", Type: "input_file"}, forms.Found},
		{"entry_details repeater row", "1", forms.Where{Field: "repeater_field", Input: "0", Path: []string{"1"}}, forms.Field{Key: "repeater_field[1]", Type: "input_number"}, forms.Found},
		{"stripe name", "1", forms.Where{Path: []string{"__stripe_name"}}, forms.Field{}, forms.NotEntry},
		{"stripe billing city", "1", forms.Where{Path: []string{"__checkout_billing_address_details", "city"}}, forms.Field{}, forms.NotEntry},
		{"referer", "1", forms.Where{Path: []string{"_wp_http_referer"}}, forms.Field{}, forms.NotEntry},
		{"captcha response", "1", forms.Where{Path: []string{"g-recaptcha-response"}}, forms.Field{}, forms.NotEntry},
		{"deleted field", "1", forms.Where{Path: []string{"old_question"}}, forms.Field{}, forms.NoField},
		{"form with no definition", "2", forms.Where{Path: []string{"email"}}, forms.Field{}, forms.NoForm},
	})
}

// M-008 risk "a missed type" (P×I 9), Contact Form 7 and Flamingo
// (R-011): a Flamingo key _field_<name> is the tag whose name
// sanitize_key writes so, on any contact form of the site, with its
// autocomplete: input; a name that no tag has is told apart from a
// Ninja Forms key, and a name that two forms type differently is Mixed.
// The values that an older Flamingo kept in _fields, by posted name,
// are the tags of those names (M-008 F-41).
func TestLookupTypesFlamingoEntryValuesByTheTagsOfTheSite(t *testing.T) {
	table := forms.NewTable(packs.ContactForm7)
	table.Add("300", mustRead(t, packs.ContactForm7, forms.Definition{Key: "_form", Value: []byte(cf7Form)}))
	table.Add("301", mustRead(t, packs.ContactForm7, forms.Definition{Key: "_form", Value: []byte(
		"[email* your-email autocomplete:email] [text your-message]")}))
	runLookups(t, table, []lookupCase{
		{"name", "", forms.Where{Key: "_field_your-name"}, forms.Field{Key: "your-name", Type: "text", Input: "name"}, forms.Found},
		{"email on two forms", "", forms.Where{Key: "_field_your-email"}, forms.Field{Key: "your-email", Type: "email", Input: "email"}, forms.Found},
		{"phone of tag your.phone", "", forms.Where{Key: "_field_yourphone"}, forms.Field{Key: "yourphone", Type: "tel"}, forms.Found},
		{"checkbox element", "", forms.Where{Key: "_Field_Your-Topic", Path: []string{"0"}}, forms.Field{Key: "your-topic", Type: "select"}, forms.Found},
		{"two types of one name", "", forms.Where{Key: "_field_your-message"}, forms.Field{}, forms.Mixed},
		{"another plugin's key", "", forms.Where{Key: "_field_kcnry_color"}, forms.Field{}, forms.NoField},
		{"ninja forms key", "", forms.Where{Key: "_field_7"}, forms.Field{}, forms.NotEntry},
		{"fields list, whole", "", forms.Where{Key: "_fields"}, forms.Field{Type: "_fields"}, forms.Found},
		{"fields list, a value by name", "", forms.Where{Key: "_fields", Path: []string{"Your-Name"}},
			forms.Field{Key: "your-name", Type: "text", Input: "name"}, forms.Found},
		{"fields list, a list's element", "", forms.Where{Key: "_fields", Path: []string{"your-topic", "0"}},
			forms.Field{Key: "your-topic", Type: "select"}, forms.Found},
		{"fields list, a name of no tag", "", forms.Where{Key: "_fields", Path: []string{"kcnry-gone"}}, forms.Field{}, forms.NoField},
		{"sender name", "", forms.Where{Key: "_from_name"}, forms.Field{}, forms.NotEntry},
	})
}

// Q-008.AC-01 (F-16; risk: personal data stays in the output, P×I 9): a
// value of a name that two contact forms type differently is typed only
// when each of the tags has choices and one of them has the value, by the
// tag that has it; any other value stays Mixed, a typed one too.
func TestLookupTypesAChoiceOfTwoTagsOfOneNameByTheTagThatHasIt(t *testing.T) {
	table := forms.NewTable(packs.ContactForm7)
	for _, form := range []string{
		`[checkbox your-size "Kcnry small"] [select your-note "Kcnry small"]`,
		`[radio your-size "Kcnry large"] [text your-note]`,
	} {
		table.Add("", mustRead(t, packs.ContactForm7, forms.Definition{Key: "_form", Value: []byte(form)}))
	}
	runLookups(t, table, []lookupCase{
		{"choice of the first tag", "", forms.Where{Key: "_field_your-size", Value: "Kcnry small"}, forms.Field{Key: "your-size", Type: "checkbox"}, forms.Found},
		{"choice of the second tag", "", forms.Where{Key: "_field_your-size", Value: "Kcnry large"}, forms.Field{Key: "your-size", Type: "radio"}, forms.Found},
		{"choice of neither tag", "", forms.Where{Key: "_field_your-size", Value: "Rcnry typed"}, forms.Field{}, forms.Mixed},
		{"choice beside a text tag", "", forms.Where{Key: "_field_your-note", Value: "Kcnry small"}, forms.Field{}, forms.Mixed},
	})
}

// M-008 risk "a missed type" (P×I 9), WPForms (R-012): a fields JSON
// value takes the type of its own field object, its input the path in
// that object with each index as *; an entry_fields row takes the type
// that the entries of its form gave its field, as the value input; the
// field object's label, ID, and type are no entry values.
func TestLookupTypesWPFormsEntryValuesByTheTypesOfTheirEntries(t *testing.T) {
	table := forms.NewTable(packs.WPForms)
	table.Add("100", mustRead(t, packs.WPForms, forms.Definition{Value: []byte(wpEntryFields)}))
	runLookups(t, table, []lookupCase{
		{"first name", "100", forms.Where{Path: []string{"1", "first"}}, forms.Field{Key: "1", Type: "name", Input: "first"}, forms.Found},
		{"joined name", "100", forms.Where{Path: []string{"1", "value"}}, forms.Field{Key: "1", Type: "name", Input: "value"}, forms.Found},
		{"file of a value_raw element", "100", forms.Where{Path: []string{"7", "value_raw", "0", "file_original"}}, forms.Field{Key: "7", Type: "file-upload", Input: "value_raw.*.file_original"}, forms.Found},
		{"label", "100", forms.Where{Path: []string{"5", "name"}}, forms.Field{}, forms.NotEntry},
		{"type", "100", forms.Where{Path: []string{"5", "type"}}, forms.Field{}, forms.NotEntry},
		{"entry_fields row", "100", forms.Where{Field: "13"}, forms.Field{Key: "13", Type: "signature", Input: "value"}, forms.Found},
		{"entry_fields row of a deleted field", "100", forms.Where{Field: "99"}, forms.Field{}, forms.NoField},
		{"entry_fields row of a form with no entry read", "200", forms.Where{Field: "1"}, forms.Field{}, forms.NoForm},
	})
	table.Add("100", mustRead(t, packs.WPForms, forms.Definition{Value: []byte(`{"13":{"name":"Note","value":"x","id":13,"type":"text"}}`)}))
	runLookups(t, table, []lookupCase{
		{"field whose type changed between entries", "100", forms.Where{Field: "13"}, forms.Field{}, forms.Mixed},
		{"field of one type", "100", forms.Where{Field: "5"}, forms.Field{Key: "5", Type: "textarea", Input: "value"}, forms.Found},
	})
}
