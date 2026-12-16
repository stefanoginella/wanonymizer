package main

import (
	"regexp"
	"strings"
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/testutil"
)

// formsKeys are the keys of a forms block (M-008 D-05, D-17, D-25).
var formsKeys = []string{"forms", "role", "reader", "form", "entry", "user", "payment", "field", "input", "value",
	"keys", "types", "post_types"}

// M-008 F-16 (D-05; constitution: the pack docs match the behavior):
// docs/packs.md documents each key of a forms block, and its forms
// example marked as a config file, on a table of a suffix of its own,
// loads with --config and rules that table's entry values by the types
// of the Gravity Forms definitions of the site.
func TestThePackDocsDocumentTheFormsKeysAndTheirExampleRules(t *testing.T) {
	docs := readDoc(t, "docs", "packs.md")
	for _, key := range formsKeys {
		if !strings.Contains(docs, "`"+key+"`") && !regexp.MustCompile(`(?m)^\s*-?\s*`+regexp.QuoteMeta(key)+`:`).MatchString(docs) {
			t.Errorf("docs/packs.md does not document the forms key %s", key)
		}
	}
	var example string
	for _, m := range reYAMLExample.FindAllStringSubmatch(docs, -1) {
		if !strings.Contains(m[2], "acme_gf_entry_archive") {
			continue
		}
		if example != "" {
			t.Fatal("docs/packs.md has two forms examples on acme_gf_entry_archive")
		}
		example = m[2]
	}
	if example == "" || !strings.Contains(example, "forms:") {
		t.Fatalf("docs/packs.md has no config example with a forms block on acme_gf_entry_archive")
	}
	cfg := writeFile(t, t.TempDir(), "wanonymizer.yaml", []byte(example))
	golden := readTestdata(t, formsFixture+".sql")
	dump := formsDumpOf(t, [][2]string{
		{"wp_gf_form_meta", `(1,'{\"title\":\"Kcnry\",\"id\":1,\"fields\":[{\"type\":\"name\",\"id\":1},{\"type\":\"textarea\",\"id\":5}]}',NULL,'{}','{}')`},
	})
	dump = append(dump, []byte(strings.ReplaceAll(createTableOf(t, golden, "wp_gf_entry_meta"), "wp_gf_entry_meta", "wp_acme_gf_entry_archive")+
		"INSERT INTO `wp_acme_gf_entry_archive` VALUES (1,1,1,'1.3','Rcnry-Archived',''),(2,1,1,'5','Rcnry archived note','');\n")...)
	r, _ := wooRun(t, dump, testutil.Realistic, testutil.FileInput, "forms docs example", "--config", cfg)
	mustExit(t, r, 0)
	got := gfMeta(t, r.stdout, "wp_acme_gf_entry_archive")["1"]
	if v := got["1.3"]; v == "" || strings.Contains(v, "Rcnry") {
		t.Errorf("archive 1.3 (a first name): %q, want a name", v)
	}
	if v := got["5"]; !isFillerOf(v, "Rcnry archived note") {
		t.Errorf("archive 5 (a paragraph): %q, want filler", v)
	}
}
