package main

import (
	"strings"
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/testutil"
)

// Q-008, docs/packs.md (forms): "Inside a serialized or JSON entry value,
// each string takes the rule of its field's type, and the value keeps its
// structure". That holds too for a Gravity Forms choice field whose type
// a config gives a rule other than keep or filler, when the value is no
// choice of its field.
func TestAConfigRuleOfAGravityFormsChoiceTypeKeepsTheStructureOfAValue(t *testing.T) {
	const config = `format: 1
tables:
  - suffix: gf_entry_meta
    forms:
      - role: entries
        reader: gravity-forms
        form: form_id
        entry: entry_id
        keys: ["*"]
        types:
          select: emails-in-text
          text: emails-in-text
`
	const form = `{"title":"Kcnry","id":1,"fields":[` +
		`{"type":"select","id":3,"choices":[{"text":"Morning","value":"kcnry-morning"}]},{"type":"text","id":5}]}`
	const php = `a:1:{i:0;s:13:"zoe@mail.test";}`
	const js = `{"to":"zoe@mail.test"}`
	dump := formsDumpOf(t, [][2]string{
		{"wp_gf_entry_meta", "(1,1,1,'3'," + sqlStr(php) + ",''),(2,1,2,'3'," + sqlStr(js) + ",''),(3,1,3,'5'," + sqlStr(php) + ",'')"},
		{"wp_gf_form_meta", "(1," + sqlStr(form) + ",NULL,'{}','{}')"},
	})
	cfg := writeFile(t, t.TempDir(), "wanonymizer.yaml", []byte(config))
	r, _ := wooRun(t, dump, testutil.Realistic, testutil.FileInput, "q008 config rule", "--config", cfg)
	mustExit(t, r, 0)
	meta := gfMeta(t, r.stdout, "wp_gf_entry_meta")
	t.Logf("select, serialized: %q; select, JSON: %q; text, serialized: %q", meta["1"]["3"], meta["2"]["3"], meta["3"]["5"])
	for _, c := range []struct{ what, got string }{{"select", meta["1"]["3"]}, {"text", meta["3"]["5"]}} {
		v, err := readPHP(c.got)
		if err != nil || v.kind != 'a' || len(v.vals) != 1 || !strings.HasSuffix(v.vals[0].str, "@example.com") {
			t.Errorf("%s: %q, want a PHP list of one new address (%v)", c.what, c.got, err)
		}
	}
	for _, line := range strings.Split(string(r.stderr), "\n") {
		if strings.Contains(line, "unreadable") {
			t.Errorf("the report says %q", line)
		}
	}
}
