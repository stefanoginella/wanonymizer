package main

import (
	"regexp"
	"strings"
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/testutil"
)

// Q-008 (AC-02; constitution: the pack docs match the new behavior): a
// config made from the gf_entry_meta block that docs/packs.md shows as
// the Gravity Forms pack's own, for an archive table and for the
// built-in table, fills a checkbox value that is no choice of its field,
// as the pack does.
func TestTheDocsBlockOfTheGravityFormsPackFillsAValueThatIsNoChoice(t *testing.T) {
	const old = "Zed old answer"
	docs := readDoc(t, "docs", "packs.md")
	m := regexp.MustCompile("(?s)The blocks of the Gravity Forms pack.*?```yaml\n(.*?)```").FindStringSubmatch(docs)
	if m == nil {
		t.Fatal("docs/packs.md has no Gravity Forms pack example")
	}
	i := strings.Index(m[1], "  - suffix: gf_entry_meta\n")
	if i < 0 {
		t.Fatal("the example has no gf_entry_meta block")
	}
	block := m[1][i:]
	archive := "format: 1\ntables:\n" + strings.Replace(block, "gf_entry_meta", "acme_gf_entry_archive", 1)
	builtin := "format: 1\ntables:\n  - suffix: gf_entry_meta\n" + block[strings.Index(block, "    forms:\n"):]
	golden := readTestdata(t, formsFixture+".sql")
	dump := q008GFDump(t, []map[string]string{{"4.1": old, "4.2": "kcnry-phone"}}, []string{"{}"})
	dump = append(dump, []byte(strings.ReplaceAll(createTableOf(t, golden, "wp_gf_entry_meta"), "wp_gf_entry_meta", "wp_acme_gf_entry_archive")+
		"INSERT INTO `wp_acme_gf_entry_archive` VALUES (1,1,1,'4.1','"+old+"',''),(2,1,1,'4.2','kcnry-phone','');\n")...)
	for _, c := range []struct{ name, cfg, table string }{
		{"pack without config", "", "wp_gf_entry_meta"},
		{"docs block on an archive table", archive, "wp_acme_gf_entry_archive"},
		{"docs block on the built-in table", builtin, "wp_gf_entry_meta"},
	} {
		t.Run(c.name, func(t *testing.T) {
			var extra []string
			if c.cfg != "" {
				extra = []string{"--config", writeFile(t, t.TempDir(), "wanonymizer.yaml", []byte(c.cfg))}
			}
			r, _ := wooRun(t, dump, testutil.Realistic, testutil.FileInput, "q008 docs", extra...)
			mustExit(t, r, 0)
			got := gfMeta(t, r.stdout, c.table)["1"]
			checkQ008Value(t, "4.1", got["4.1"], old, false)
			checkQ008Value(t, "4.2", got["4.2"], "kcnry-phone", true)
		})
	}
}
