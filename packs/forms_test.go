package packs_test

import (
	"slices"
	"strings"
	"testing"

	"github.com/stefanoginella/wanonymizer/packs"
)

// formsPack names where the form plugins of M-008 keep their definitions
// and entry values, in each shape that Scope asks a pack to rule: a
// definition per row (gf_form_meta, nf3_fields) and under a key
// (postmeta _form), entry values under keys (gf_entry_meta, the
// _field_ keys of Ninja Forms and Flamingo in one postmeta), in a JSON
// column with rules of its own (gf_draft_submissions), and a row per
// field and input (fluentform_entry_details), and the submitter of each
// entry (gf_entry).
const formsPack = `format: 1
tables:
  - suffix: gf_form_meta
    match: [form_id, display_meta, notifications]
    columns:
      notifications: {json: {"**.cc": email}}
    forms:
      - {role: definitions, reader: gravity-forms, form: form_id, value: display_meta}
  - suffix: gf_entry
    match: [id, form_id, created_by, ip]
    columns: {id: keep, form_id: keep, ip: ip}
    forms:
      - {role: entries, reader: gravity-forms, entry: id, user: created_by}
  - suffix: gf_entry_meta
    match: [id, form_id, entry_id, meta_key, meta_value]
    columns: {id: keep, form_id: keep, entry_id: keep, meta_key: keep}
    keys:
      key: meta_key
      value: meta_value
      rules:
        userregistration_password: empty
    forms:
      - role: entries
        reader: gravity-forms
        form: form_id
        entry: entry_id
        keys: ["*"]
        types:
          name:
            3: first-name
            6: last-name
            "*": name
          address:
            1: street
            3: city
            4: state
            5: postcode
            6: country
          email: email
          fileupload: file-url
          TextArea: filler
  - suffix: gf_draft_submissions
    match: [uuid, form_id, submission]
    columns:
      uuid: empty
      submission: {json: {partial_entry.ip: ip}}
    forms:
      - {role: entries, reader: gravity-forms, form: form_id, value: submission, types: {email: email}}
  - suffix: postmeta
    match: [meta_id, post_id, meta_key, meta_value]
    columns: {meta_id: keep, post_id: keep, meta_key: keep}
    keys:
      key: meta_key
      value: meta_value
      rules:
        _form: keep
    forms:
      - {role: definitions, reader: contact-form-7, keys: [_form]}
      - {role: entries, reader: contact-form-7, entry: post_id, keys: [_field_*], types: {text: {name: name, "*": filler}}}
      - {role: entries, reader: ninja-forms, entry: post_id, keys: [_field_*], types: {signature: empty}}
  - suffix: nf3_fields
    match: [id, type, parent_id]
    forms:
      - {role: definitions, reader: ninja-forms, form: parent_id, field: id, value: type}
  - suffix: fluentform_entry_details
    match: [id, form_id, submission_id, field_name, sub_field_name, field_value]
    columns: {id: keep}
    forms:
      - role: entries
        reader: fluent-forms
        form: form_id
        entry: submission_id
        field: field_name
        input: sub_field_name
        value: field_value
        types: {input_name: {first_name: first-name, last_name: last-name}}
`

// M-008 D-05, D-11, D-12 (risk: a pack misses a column or a key, P×I
// 9): a table's forms blocks load with their role, reader, and columns
// in lower case, a block of keys reads the value column of the table's
// keys, and the columns that a block names need no rule; types give a
// field type's rule (one for every input, or one per input, * for the
// others) compared without ASCII case, and no rule for a type that the
// block does not map or an input that its map does not name without *;
// and a block reads the keys that its names match, in ASCII without
// case.
func TestLoadReadsTheFormsBlocksOfATable(t *testing.T) {
	p, err := packs.Load([]byte(formsPack))
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	forms := func(name string, columns ...string) []packs.Forms {
		t.Helper()
		table, m := p.Match(name, "", columns)
		if m != packs.Matched {
			t.Fatalf("Match(%s) = %d, want Matched", name, m)
		}
		return table.Forms()
	}
	meta := forms("wp_gf_entry_meta", "id", "form_id", "entry_id", "meta_key", "meta_value")
	if len(meta) != 1 {
		t.Fatalf("gf_entry_meta: %d forms blocks, want 1", len(meta))
	}
	entries := meta[0]
	if entries.Role != packs.FormEntries || entries.Reader != packs.GravityForms || entries.Form != "form_id" ||
		entries.Entry != "entry_id" || entries.Value != "meta_value" || !slices.Equal(entries.Keys, []string{"*"}) {
		t.Errorf("gf_entry_meta block %+v, want gravity-forms entries of form_id, entry_id, meta_value, keys *", entries)
	}
	for _, c := range []struct {
		typ, input string
		want       packs.Rule
		ok         bool
	}{
		{"name", "3", packs.FirstName, true},
		{"name", "6", packs.LastName, true},
		{"name", "", packs.Name, true},
		{"name", "8", packs.Name, true},
		{"address", "5", packs.Postcode, true},
		{"address", "6", packs.FormCountry, true},
		{"address", "4", packs.FormState, true},
		{"address", "2", "", false},
		{"Email", "", packs.Email, true},
		{"fileupload", "", packs.FileURL, true},
		{"textarea", "", packs.Filler, true},
		{"signature", "", "", false},
	} {
		if got, ok := entries.Type(c.typ, c.input); got != c.want || ok != c.ok {
			t.Errorf("Type(%q, %q) = %q, %v; want %q, %v", c.typ, c.input, got, ok, c.want, c.ok)
		}
	}

	if def := forms("wp_gf_form_meta", "form_id", "display_meta", "notifications"); len(def) != 1 ||
		def[0].Role != packs.FormDefinitions || def[0].Value != "display_meta" || def[0].Form != "form_id" {
		t.Errorf("gf_form_meta blocks %+v, want a gravity-forms definition of display_meta by form_id", def)
	}
	if sub := forms("wp_gf_entry", "id", "form_id", "created_by", "ip"); len(sub) != 1 || sub[0].Entry != "id" ||
		sub[0].User != "created_by" || sub[0].Value != "" {
		t.Errorf("gf_entry blocks %+v, want the submitter created_by of each entry id, and no value", sub)
	}
	details := forms("wp_fluentform_entry_details", "id", "form_id", "submission_id", "field_name", "sub_field_name", "field_value")
	if len(details) != 1 || details[0].Field != "field_name" || details[0].Input != "sub_field_name" {
		t.Errorf("fluentform_entry_details blocks %+v, want field_name and sub_field_name", details)
	} else if r, ok := details[0].Type("input_name", "LAST_NAME"); r != packs.LastName || !ok {
		t.Errorf("fluentform input_name last_name: %q, %v; want last-name", r, ok)
	}

	post := forms("wp_2_postmeta", "meta_id", "post_id", "meta_key", "meta_value")
	if len(post) != 3 || post[0].Reader != packs.ContactForm7 || post[0].Role != packs.FormDefinitions ||
		post[1].Reader != packs.ContactForm7 || post[2].Reader != packs.NinjaForms {
		t.Fatalf("postmeta blocks %+v, want the contact-form-7 definition, then its entries and ninja-forms's", post)
	}
	for _, c := range []struct {
		block int
		key   string
		want  bool
	}{
		{0, "_form", true}, {0, "_FORM", true}, {0, "_form_id", false},
		{1, "_field_your-name", true}, {1, "_field_7", true}, {1, "_fields", false},
		{2, "_field_7", true},
	} {
		if got := post[c.block].ReadsKey("wp_2_postmeta", c.key); got != c.want {
			t.Errorf("postmeta block %d ReadsKey(%q) = %v, want %v", c.block, c.key, got, c.want)
		}
	}
	if fields := forms("wp_nf3_fields", "id", "type", "parent_id"); len(fields) != 1 || fields[0].Field != "id" || fields[0].Value != "type" {
		t.Errorf("nf3_fields blocks %+v, want the field id and its type", fields)
	}
}

// M-008 D-04 (risk: a pack misses a column or a key): file-url is a rule
// of the fixed list, for a column, a key, a field of a serialized or
// JSON value, and a field type.
func TestLoadTakesTheFileURLRule(t *testing.T) {
	const pack = `format: 1
tables:
  - suffix: uploads
    match: [id, url, meta_key, meta_value]
    columns: {id: keep, url: file-url, meta_key: keep}
    keys:
      key: meta_key
      value: meta_value
      rules:
        file: file-url
        files: {serialized: {"*.path": file-url}}
`
	p, err := packs.Load([]byte(pack))
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	table, _ := p.Match("wp_uploads", "", []string{"id", "url", "meta_key", "meta_value"})
	if r, _ := table.Rule("url"); r != packs.FileURL {
		t.Errorf("column url: %q, want file-url", r)
	}
	if r, _ := table.Keys().Rule("wp_uploads", "file"); r.Rule != packs.FileURL {
		t.Errorf("key file: %q, want file-url", r.Rule)
	}
	if r, _ := table.Keys().Rule("wp_uploads", "files"); !slices.Equal(r.Fields, []packs.Field{{Path: "*.path", Rule: packs.FileURL}}) {
		t.Errorf("key files: fields %v, want *.path file-url", r.Fields)
	}
}

// M-008 D-03 (risk: a pack misses a column or a key): email-slug is a
// rule of a column, of a table or of a when block, whose source is the
// one column that the same columns map rules email; as a key's, a
// field's, or a field type's rule, or beside no or two email columns,
// it fails the load.
func TestLoadTakesTheEmailSlugRuleOfAColumnWithItsEmailColumn(t *testing.T) {
	const pack = `format: 1
tables:
  - suffix: contacts
    match: [id, email, slug]
    columns: {id: keep, email: email, slug: email-slug}
  - suffix: posts
    match: [id, post_title, post_name, post_type]
    columns: {id: keep, post_title: keep, post_name: keep, post_type: keep}
    when:
      - column: post_type
        value: flamingo_contact
        columns: {post_title: email, post_name: email-slug}
`
	p, err := packs.Load([]byte(pack))
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	contacts, _ := p.Match("wp_contacts", "", []string{"id", "email", "slug"})
	if r, _ := contacts.Column("slug"); r.Rule != packs.EmailSlug || r.Value != "email" {
		t.Errorf("column slug: %q of %q, want email-slug of email", r.Rule, r.Value)
	}
	posts, _ := p.Match("wp_posts", "", []string{"id", "post_title", "post_name", "post_type"})
	if r, _ := posts.RowColumn([]string{"flamingo_contact"}, "post_name"); r.Rule != packs.EmailSlug || r.Value != "post_title" {
		t.Errorf("a contact's post_name: %q of %q, want email-slug of post_title", r.Rule, r.Value)
	}
	if got := posts.SlugSources(); !slices.Equal(got, []string{"post_title"}) {
		t.Errorf("posts slug sources %v, want [post_title]", got)
	}

	for _, c := range []struct{ name, old, new, word string }{
		{"a key's rule", "columns: {id: keep, email: email, slug: email-slug}",
			"columns: {id: keep, slug: keep}\n    keys: {key: slug, value: email, rules: {a: email-slug}}", "of a column only"},
		{"a field's rule", "slug: email-slug}", "slug: {json: {a: email-slug}}}", "of a column only"},
		{"no email column", "email: email, slug", "email: keep, slug", "exactly one column ruled email"},
		{"two email columns", "id: keep, email: email", "id: email, email: email", "exactly one column ruled email"},
		{"no email column in its when block", "{post_title: email, post_name: email-slug}", "{post_title: keep, post_name: email-slug}",
			"exactly one column ruled email"},
	} {
		t.Run(c.name, func(t *testing.T) {
			bad := strings.Replace(pack, c.old, c.new, 1)
			if bad == pack {
				t.Fatalf("the case does not change the pack")
			}
			if _, err := packs.Load([]byte(bad)); err == nil || !strings.Contains(err.Error(), c.word) {
				t.Errorf("Load: %v, want an error that says %q", err, c.word)
			}
		})
	}
	const typed = `format: 1
tables:
  - suffix: postmeta
    match: [meta_id, post_id, meta_key, meta_value]
    columns: {meta_id: keep, post_id: keep, meta_key: keep}
    keys: {key: meta_key, value: meta_value, rules: {}}
    forms:
      - {role: entries, reader: contact-form-7, entry: post_id, keys: ["_field_*"], types: {email: email-slug}}
`
	if _, err := packs.Load([]byte(typed)); err == nil || !strings.Contains(err.Error(), "of a column only") {
		t.Errorf("Load of a field type ruled email-slug: %v, want an error that says it is a column's rule only", err)
	}
}

// M-008 D-16 (risk: a pack misses a column or a key): emails-in-text is
// a rule of the fixed list, for a column, a key, and a field of a
// serialized or JSON value.
func TestLoadTakesTheEmailsInTextRule(t *testing.T) {
	const pack = `format: 1
tables:
  - suffix: mails
    match: [id, body, meta_key, meta_value]
    columns: {id: keep, body: emails-in-text, meta_key: keep}
    keys:
      key: meta_key
      value: meta_value
      rules:
        headers: emails-in-text
        _mail: {serialized: {sender: emails-in-text}}
        confirmations: {json: {"**.message": emails-in-text}}
`
	p, err := packs.Load([]byte(pack))
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	table, _ := p.Match("wp_mails", "", []string{"id", "body", "meta_key", "meta_value"})
	if r, _ := table.Rule("body"); r != packs.EmailsInText {
		t.Errorf("column body: %q, want emails-in-text", r)
	}
	if r, _ := table.Keys().Rule("wp_mails", "headers"); r.Rule != packs.EmailsInText {
		t.Errorf("key headers: %q, want emails-in-text", r.Rule)
	}
	if r, _ := table.Keys().Rule("wp_mails", "_mail"); !slices.Equal(r.Fields, []packs.Field{{Path: "sender", Rule: packs.EmailsInText}}) {
		t.Errorf("key _mail: fields %v, want sender emails-in-text", r.Fields)
	}
	if r, _ := table.Keys().Rule("wp_mails", "confirmations"); !r.JSON ||
		!slices.Equal(r.Fields, []packs.Field{{Path: "**.message", Rule: packs.EmailsInText}}) {
		t.Errorf("key confirmations: JSON %v, fields %v, want **.message emails-in-text", r.JSON, r.Fields)
	}
}

// M-008 D-21 (risk: a pack misses a column or a key): name-and-email is
// a rule of the fixed list, for a column, a when block's column, a key,
// and a field of a serialized value.
func TestLoadTakesTheNameAndEmailRule(t *testing.T) {
	const pack = `format: 1
tables:
  - suffix: posts
    match: [id, post_content, post_type, meta_key, meta_value]
    columns: {id: keep, post_content: name-and-email, post_type: keep, meta_key: keep}
    when:
      - column: post_type
        value: flamingo_contact
        columns: {post_content: name-and-email}
    keys:
      key: meta_key
      value: meta_value
      rules:
        _from: name-and-email
        _mail: {serialized: {sender: name-and-email}}
`
	p, err := packs.Load([]byte(pack))
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	table, _ := p.Match("wp_posts", "", []string{"id", "post_content", "post_type", "meta_key", "meta_value"})
	if r, _ := table.Rule("post_content"); r != packs.NameAndEmail {
		t.Errorf("column post_content: %q, want name-and-email", r)
	}
	if r, _ := table.RowColumn([]string{"flamingo_contact"}, "post_content"); r.Rule != packs.NameAndEmail {
		t.Errorf("a contact's post_content: %q, want name-and-email", r.Rule)
	}
	if r, _ := table.Keys().Rule("wp_posts", "_from"); r.Rule != packs.NameAndEmail {
		t.Errorf("key _from: %q, want name-and-email", r.Rule)
	}
	if r, _ := table.Keys().Rule("wp_posts", "_mail"); !slices.Equal(r.Fields, []packs.Field{{Path: "sender", Rule: packs.NameAndEmail}}) {
		t.Errorf("key _mail: fields %v, want sender name-and-email", r.Fields)
	}
}

// M-008 D-17, D-18 (risk: a pack misses a column or a key, P×I 9): a
// forms block names a payment column, in lower case: beside entry in a
// block that reads no value (the link of each payment to its entry),
// and in place of entry in a block that reads values; and name-or-email
// is a rule of the fixed list, for a column, a key, a field of a
// serialized or JSON value, and a field type.
func TestLoadTakesThePaymentColumnAndTheNameOrEmailRule(t *testing.T) {
	const pack = `format: 1
tables:
  - suffix: wpforms_payments
    match: [id, entry_id, title]
    columns: {id: keep, entry_id: keep, title: name-or-email}
    forms:
      - {role: entries, reader: wpforms, entry: entry_id, payment: ID}
  - suffix: wpforms_payment_meta
    match: [id, payment_id, meta_key, meta_value]
    columns: {id: keep, meta_key: keep}
    keys:
      key: meta_key
      value: meta_value
      rules:
        payer: name-or-email
        log: {json: {"*.who": name-or-email}}
    forms:
      - {role: entries, reader: wpforms, payment: Payment_ID, keys: [fields], types: {name: name-or-email}}
`
	p, err := packs.Load([]byte(pack))
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	pay, _ := p.Match("wp_wpforms_payments", "", []string{"id", "entry_id", "title"})
	if f := pay.Forms(); len(f) != 1 || f[0].Entry != "entry_id" || f[0].Payment != "id" || f[0].Value != "" {
		t.Errorf("wpforms_payments blocks %+v, want the link of payment id to entry entry_id, and no value", f)
	}
	if r, _ := pay.Rule("title"); r != packs.NameOrEmail {
		t.Errorf("column title: %q, want name-or-email", r)
	}
	meta, _ := p.Match("wp_wpforms_payment_meta", "", []string{"id", "payment_id", "meta_key", "meta_value"})
	f := meta.Forms()
	if len(f) != 1 || f[0].Payment != "payment_id" || f[0].Entry != "" || !slices.Equal(f[0].Keys, []string{"fields"}) {
		t.Fatalf("wpforms_payment_meta blocks %+v, want the keys fields of the entry of payment payment_id", f)
	}
	if r, ok := f[0].Type("name", ""); r != packs.NameOrEmail || !ok {
		t.Errorf("type name: %q, %v; want name-or-email", r, ok)
	}
	if r, _ := meta.Keys().Rule("wp_wpforms_payment_meta", "payer"); r.Rule != packs.NameOrEmail {
		t.Errorf("key payer: %q, want name-or-email", r.Rule)
	}
	if r, _ := meta.Keys().Rule("wp_wpforms_payment_meta", "log"); !slices.Equal(r.Fields, []packs.Field{{Path: "*.who", Rule: packs.NameOrEmail}}) {
		t.Errorf("key log: fields %v, want *.who name-or-email", r.Fields)
	}
}

// M-008 D-05, D-11, D-12 (risk: a pack misses a column or a key, P×I
// 9): a forms block that cannot be read, or that would leave a value
// without its rule or rule one value twice, fails the load: an unknown
// key, role, or reader, or none; a reader without its role (wpforms
// reads no definitions); a type mapped to an unknown rule, or to a rule
// that no field takes; a block beside a keep or empty action or
// locations; a value column beside keys, keys outside a table of keys,
// or neither without the entry column and the user or payment column; a
// payment beside the entry of a block that reads values, or on a
// definitions block; a column that is no
// match column, that holds a rule other than keep (or, for an entries
// block's value, other than its fields, and for a definitions block's
// value, other than keep or json: fields), or that a when block rules; a
// definition's key that is a pattern or has a rule other than keep;
// types on a definitions block or none on an entries block; the
// columns that a reader needs left out; and two blocks that read one
// value.
func TestLoadRejectsAFormsBlockThatCannotBeRead(t *testing.T) {
	for _, c := range []struct {
		name, old, new, word string // word: what the error names
	}{
		{"unknown key", "{role: definitions, reader: gravity-forms, form: form_id,", "{role: definitions, readr: gravity-forms, form: form_id,", "readr"},
		{"no role", "{role: definitions, reader: gravity-forms,", "{reader: gravity-forms,", "no role"},
		{"unknown role", "{role: definitions, reader: gravity-forms,", "{role: definition, reader: gravity-forms,", "definition"},
		{"no reader", "{role: definitions, reader: gravity-forms,", "{role: definitions,", "no reader"},
		{"unknown reader", "reader: ninja-forms, form: parent_id", "reader: ninja_forms, form: parent_id", "ninja_forms"},
		{"a reader without its role", "{role: definitions, reader: gravity-forms, form: form_id, value: display_meta}",
			"{role: definitions, reader: wpforms, form: form_id, value: display_meta}", "no definitions role"},
		{"a type mapped to an unknown rule", "fileupload: file-url", "fileupload: file-link", "file-link"},
		{"an input mapped to an unknown rule", "3: first-name", "3: given-name", "given-name"},
		{"remove as a type's rule", "email: email\n", "email: remove\n", "remove"},
		{"* as a type", "email: email\n", "\"*\": filler\n", "type *"},
		{"a type named twice", "email: email\n", "email: email\n          EMAIL: filler\n", "EMAIL"},
		{"an input named twice", "6: last-name\n", "6: last-name\n            x: filler\n            X: filler\n", "input X"},
		{"an input that is no rule", "6: last-name", "6: [last-name]", "input 6"},
		{"a block beside a keep action", "    match: [id, type, parent_id]\n", "    match: [id, type, parent_id]\n    action: keep\n", "forms"},
		{"a block beside an empty action", "    match: [id, type, parent_id]\n", "    match: [id, type, parent_id]\n    action: empty\n", "forms"},
		{"a block beside locations", "    match: [id, type, parent_id]\n",
			"    match: [id, type, parent_id]\n    locations: {role: tax-rate, id: id, country: type, state: parent_id}\n", "forms"},
		{"value beside keys", "keys: [_form]}", "keys: [_form], value: meta_id}", "beside keys"},
		{"keys outside a table of keys", "value: submission,", "keys: [submission],", "table of keys"},
		{"value the keys' value column", "keys: [_form]}", "value: meta_value}", "meta_value"},
		{"no value, keys, or submitter", "{role: entries, reader: gravity-forms, entry: id, user: created_by}",
			"{role: entries, reader: gravity-forms, entry: id}", "no value column or keys"},
		{"a payment without its entry", "{role: entries, reader: gravity-forms, entry: id, user: created_by}",
			"{role: entries, reader: gravity-forms, payment: id}", "no value column or keys"},
		{"a payment beside the entry of a block that reads values", "        entry: submission_id\n",
			"        entry: submission_id\n        payment: id\n", "beside entry"},
		{"a payment on a definitions block", "form: form_id, value: display_meta}",
			"form: form_id, payment: notifications, value: display_meta}", "payment column"},
		{"a column that is no match column", "match: [id, type, parent_id]", "match: [id, type]", "parent_id"},
		{"a column ruled other than keep", "columns: {id: keep, form_id: keep, ip: ip}", "columns: {id: keep, form_id: keep, ip: ip, created_by: empty}", "created_by"},
		{"an entries value ruled whole", "submission: {json: {partial_entry.ip: ip}}", "submission: filler", "submission"},
		{"a definition's value ruled", "notifications: {json: {\"**.cc\": email}}", "notifications: {json: {\"**.cc\": email}}\n      display_meta: filler", "display_meta"},
		{"a definition's value with serialized rules", "notifications: {json: {\"**.cc\": email}}",
			"notifications: {json: {\"**.cc\": email}}\n      display_meta: {serialized: {title: filler}}", "json:"},
		{"a when block on a column a block reads", "columns: {id: keep, form_id: keep, ip: ip}",
			"columns: {id: keep, form_id: keep, ip: ip}\n    when: [{column: form_id, value: \"1\", columns: {id: empty}}]", "entry column id"},
		{"a definition's key with another rule", "        _form: keep\n", "        _form: empty\n", "_form"},
		{"a definition's key as a pattern", "keys: [_form]}", "keys: [_form*]}", "_form*"},
		{"a key named twice", "keys: [_field_*], types: {text", "keys: [_field_*, _FIELD_*], types: {text", "_FIELD_*"},
		{"types on a definitions block", "form: form_id, value: display_meta}", "form: form_id, value: display_meta, types: {email: email}}", "types"},
		{"an entries block without types", ", value: submission, types: {email: email}}", ", value: submission}", "no types"},
		{"types on a submitter block", "entry: id, user: created_by}", "entry: id, user: created_by, types: {email: email}}", "types"},
		{"a reader's form column left out", "{role: entries, reader: gravity-forms, form: form_id, value: submission,",
			"{role: entries, reader: gravity-forms, value: submission,", "no form column"},
		{"a Ninja Forms definition without its field", "form: parent_id, field: id, value: type", "form: parent_id, value: type", "field column"},
		{"an input without its field", "        field: field_name\n", "", "input"},
		{"one column in two places", "entry: submission_id", "entry: form_id", "form_id"},
		{"two blocks of one reader that read one value", "{role: entries, reader: ninja-forms, entry: post_id, keys: [_field_*]",
			"{role: entries, reader: contact-form-7, entry: post_id, keys: [_field_7]", "forms 2 and 3"},
		{"a definition and entries that read one key", "{role: entries, reader: ninja-forms, entry: post_id, keys: [_field_*]",
			"{role: entries, reader: ninja-forms, entry: post_id, keys: [_f*]", "forms 1 and 3"},
	} {
		t.Run(c.name, func(t *testing.T) {
			data := strings.Replace(formsPack, c.old, c.new, 1)
			if data == formsPack {
				t.Fatalf("edit %q does not change the pack", c.old)
			}
			_, err := packs.Load([]byte(data))
			if err == nil {
				t.Fatalf("Load accepted the pack:\n%s", data)
			}
			if !strings.Contains(err.Error(), c.word) {
				t.Errorf("Load error %q does not name %q", err, c.word)
			}
		})
	}
}

// M-008 D-05 (risk: a pack misses a column or a key, P×I 9): a later
// pack adds its forms blocks to an earlier pack's table, as the Ninja
// Forms and Contact Form 7 packs do to the core postmeta, and a block
// that both give loads once; two packs whose blocks of one reader read
// one value fail; and a config's block takes the place of each block of
// the packs that reads one value with it, listed as forms <reader>
// <role>, while a block of another reader on keys stays.
func TestFormsBlocksOfTwoPacksAndOfAConfig(t *testing.T) {
	const core = `format: 1
tables:
  - suffix: postmeta
    match: [meta_id, post_id, meta_key, meta_value]
    columns: {meta_id: keep, post_id: keep, meta_key: keep}
    keys: {key: meta_key, value: meta_value}
`
	const ninja = `format: 1
tables:
  - suffix: postmeta
    forms:
      - {role: entries, reader: ninja-forms, entry: post_id, keys: [_field_*], types: {email: email}}
`
	const cf7 = `format: 1
tables:
  - suffix: postmeta
    forms:
      - {role: entries, reader: contact-form-7, entry: post_id, keys: [_field_*], types: {email: email}}
`
	columns := []string{"meta_id", "post_id", "meta_key", "meta_value"}
	p, err := packs.Load([]byte(core), []byte(ninja), []byte(cf7), []byte(ninja))
	if err != nil {
		t.Fatalf("Load of the core, Ninja Forms, Contact Form 7, and Ninja Forms packs: %v", err)
	}
	table, _ := p.Match("wp_postmeta", "", columns)
	if f := table.Forms(); len(f) != 2 || f[0].Reader != packs.NinjaForms || f[1].Reader != packs.ContactForm7 {
		t.Errorf("postmeta blocks %+v, want ninja-forms's once, then contact-form-7's", f)
	}

	other := strings.Replace(ninja, "{email: email}", "{email: filler}", 1)
	if _, err := packs.Load([]byte(core), []byte(ninja), []byte(other)); err == nil ||
		!strings.HasPrefix(err.Error(), "pack 3: ") || !strings.Contains(err.Error(), "read one value") {
		t.Errorf("Load error %v, want one of pack 3 that names two blocks that read one value", err)
	}

	p, overrides, err := packs.LoadWithConfig([]byte(other), []byte(core), []byte(ninja), []byte(cf7))
	if err != nil {
		t.Fatalf("LoadWithConfig: %v", err)
	}
	table, _ = p.Match("wp_postmeta", "", columns)
	f := table.Forms()
	if len(f) != 2 || f[0].Reader != packs.ContactForm7 || f[1].Reader != packs.NinjaForms {
		t.Fatalf("postmeta blocks %+v, want contact-form-7's, then the config's ninja-forms", f)
	}
	if r, _ := f[1].Type("email", ""); r != packs.Filler {
		t.Errorf("the config's ninja-forms email: %q, want filler", r)
	}
	if want := []packs.Override{{Suffix: "postmeta", What: "forms ninja-forms entries"}}; !slices.Equal(overrides, want) {
		t.Errorf("replaced rules %+v, want %+v", overrides, want)
	}
}
