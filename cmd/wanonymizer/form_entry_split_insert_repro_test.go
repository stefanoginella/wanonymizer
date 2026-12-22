package main

import (
	"bytes"
	"strings"
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/testutil"
)

// M-008 F-13: one Gravity Forms entry whose meta rows mysqldump splits
// across two INSERTs of one table: the postcode row in the first, its
// country's row in the second. The entry set goes on through the second
// INSERT, so the postcode is drawn for GB, not with no country (letters
// kept, digits drawn again).
func TestFormEntrySetGoesOnAcrossSplitInserts(t *testing.T) {
	cfg := writeFile(t, t.TempDir(), "wanonymizer.yaml", []byte(gfEngineConfig))
	golden := readTestdata(t, formsFixture+".sql")
	var b bytes.Buffer
	b.Write(golden[:bytes.Index(golden, []byte("\n--\n-- Table structure"))])
	const d = "'2026-12-01 10:00:00'"
	b.WriteString("\n" + createTableOf(t, golden, "wp_gf_entry"))
	b.WriteString("INSERT INTO `wp_gf_entry` VALUES (1,1,NULL," + d + ",NULL,0,0,'','https://kcnry-forms.test/','',NULL,NULL,NULL,NULL,NULL,NULL,NULL,NULL,NULL,'active',NULL);\n")
	b.WriteString("\n" + createTableOf(t, golden, "wp_gf_entry_meta"))
	b.WriteString("INSERT INTO `wp_gf_entry_meta` VALUES (1,1,1,'1.3','Rcnry-Guest',''),(2,1,1,'2.5','CB1 2AB','');\n")
	b.WriteString("INSERT INTO `wp_gf_entry_meta` VALUES (3,1,1,'2.6','United Kingdom','');\n")
	b.WriteString("\n" + createTableOf(t, golden, "wp_gf_form_meta"))
	b.WriteString(`INSERT INTO ` + "`wp_gf_form_meta`" + ` VALUES (1,'{\"title\":\"Kcnry\",\"id\":1,\"fields\":[{\"type\":\"name\",\"id\":1},{\"type\":\"address\",\"id\":2}]}',NULL,'{}','{}');` + "\n")
	b.WriteString("\n-- Dump completed\n")
	dump := b.Bytes()

	for _, seed := range []string{"f13 a", "f13 b", "f13 c", "f13 d", "f13 e"} {
		r, _ := wooRun(t, dump, testutil.Realistic, testutil.FileInput, seed, "--config", cfg)
		mustExit(t, r, 0)
		gf := gfMeta(t, r.stdout, "wp_gf_entry_meta")
		got := gf["1"]["2.5"]
		if why := testutil.PostcodeRedrawError("GB", "CB1 2AB", got); why != "" {
			t.Errorf("seed %q: 2.5: %q: %s", seed, got, why)
		}
		if strings.HasPrefix(got, "CB") && strings.HasSuffix(got, "AB") {
			t.Errorf("seed %q: 2.5: %q keeps every letter: drawn with no country, the entry set ended at the split INSERT", seed, got)
		}
	}
}
