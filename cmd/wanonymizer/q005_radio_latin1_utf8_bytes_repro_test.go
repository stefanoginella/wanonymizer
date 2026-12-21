package main

import (
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/testutil"
)

// Review finding: under SET NAMES latin1, a gf_entry_meta radio value
// that is a configured choice stored as UTF-8 bytes in a latin1 table
// (a double-encoded site: Café as 43 61 66 C3 A9; Caf\u00e9 in
// display_meta JSON) must be kept (Q-005 AC-01).
func TestQ005RadioChoiceAsUTF8BytesUnderLatin1IsKept(t *testing.T) {
	golden := readTestdata(t, formsFixture+".sql")
	form := `(1,'{\"title\":\"Kcnry\",\"id\":1,\"fields\":[` +
		`{\"type\":\"radio\",\"id\":3,\"label\":\"Kcnry place\",\"choices\":[` +
		`{\"text\":\"Caf\\u00e9\",\"value\":\"Caf\\u00e9\",\"isSelected\":false,\"price\":\"\"},` +
		`{\"text\":\"Bar\",\"value\":\"Bar\",\"isSelected\":false,\"price\":\"\"}]}]}',NULL,'{}','{}')`
	for _, c := range []struct {
		name, names, cafe string
	}{
		{"latin1 utf8 bytes", "SET NAMES latin1;\n", "Caf\xc3\xa9"},
		{"utf8mb4 control", "SET NAMES utf8mb4;\n", "Caf\xc3\xa9"},
	} {
		t.Run(c.name, func(t *testing.T) {
			dump := c.names +
				createTableOf(t, golden, "wp_gf_entry_meta") +
				"INSERT INTO `wp_gf_entry_meta` VALUES (1,1,1,'3','" + c.cafe + "',''),(2,1,2,'3','Bar','');\n" +
				createTableOf(t, golden, "wp_gf_form_meta") +
				"INSERT INTO `wp_gf_form_meta` VALUES " + form + ";\n"
			r, _ := wooRun(t, []byte(dump), testutil.Realistic, testutil.FileInput, "q005 latin1 utf8 bytes "+c.name)
			mustExit(t, r, 0)
			meta := gfMeta(t, r.stdout, "wp_gf_entry_meta")
			if got := meta["2"]["3"]; got != "Bar" {
				t.Errorf("entry 2 (ASCII choice): %q, want Bar kept", got)
			}
			if got := meta["1"]["3"]; got != c.cafe {
				t.Errorf("entry 1 (choice Café): %q (% x), want it kept as %q (% x)", got, got, c.cafe, c.cafe)
			}
		})
	}
}
