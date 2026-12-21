package main

import (
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/testutil"
)

// Repro: a project config whose own types map rules a choice type by its
// inputs keeps that rule for a value that is no choice of its field.
func TestAConfigInputRuleOfAChoiceTypeAppliesToAValueThatIsNoChoice(t *testing.T) {
	const form = `{"title":"Kcnry","id":1,"fields":[` +
		`{"type":"checkbox","id":4,"label":"Contact","inputs":[{"id":"4.1"},{"id":"4.2"}],"choices":[` +
		`{"text":"By mail","value":"kcnry-mail"},{"text":"By phone","value":"kcnry-phone"}]},` +
		`{"type":"option","inputType":"checkbox","id":6,"label":"Extras","inputs":[{"id":"6.1"}],"choices":[` +
		`{"text":"Wrap","value":"kcnry-wrap","price":"$10.00"}]}]}`
	cfg := writeFile(t, t.TempDir(), "wanonymizer.yaml", []byte(`format: 1
tables:
  - suffix: gf_entry_meta
    forms:
      - role: entries
        reader: gravity-forms
        form: form_id
        entry: entry_id
        keys: ["*"]
        types:
          checkbox: {"2": empty, "*": keep}
          option: {"1": keep}
  - suffix: postmeta
    forms:
      - role: entries
        reader: contact-form-7
        entry: post_id
        keys: ["_field_*", "_fields"]
        post_types: [flamingo_inbound, flamingo_contact]
        types:
          select: {"name": name, "*": keep}
`))
	dump := formsDumpOf(t, [][2]string{
		{"wp_gf_entry_meta", "(1,1,1,'4.2','Old rcnry quill',''),(2,1,1,'6.1','Old wrap|10',''),(3,1,2,'4.2','kcnry-phone','')"},
		{"wp_gf_form_meta", "(1," + sqlStr(form) + ",NULL,'{}','{}')"},
		{"wp_postmeta", "(1,300,'_form','[select your-person autocomplete:name data:people]'),(2,400,'_field_your-person','Old rcnry person')"},
		{"wp_posts", formPostRow("300", "wpcf7_contact_form") + "," + formPostRow("400", "flamingo_inbound")},
	})
	r, _ := wooRun(t, dump, testutil.Realistic, testutil.FileInput, "config input rule", "--config", cfg)
	mustExit(t, r, 0)
	meta := gfMeta(t, r.stdout, "wp_gf_entry_meta")
	if got := meta["2"]["4.2"]; got != "" {
		t.Errorf("4.2 of a choice: %q, want it emptied", got)
	}
	if got := meta["1"]["4.2"]; got != "" {
		t.Errorf("4.2 of no choice: %q, want it emptied by the config's input 2", got)
	}
	if got := meta["1"]["6.1"]; got != "Old wrap|10" {
		t.Errorf("6.1 of no choice: %q, want it kept by the config's input 1", got)
	}
	if got := wooMeta(t, r.stdout, "wp_postmeta")["400"]["_field_your-person"]; got == "Old rcnry person" {
		t.Errorf("_field_your-person: %q kept, want a name by the config's input name", got)
	}
}
