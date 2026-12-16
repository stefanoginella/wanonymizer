package main

import (
	"bytes"
	"fmt"
	"strings"
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/testutil"
)

// M-008 F-14 (M-010 D-22, AC-03): under SET NAMES latin1, a form entry's
// JSON value takes each name in UTF-8 with \u escapes for each character
// from U+0080, as PHP's json_encode() writes it, so the JSON stays ASCII
// text that a latin1 column holds: 100 Fluent Forms responses, named by
// the es lists, whose accented names show the escapes, and no byte from
// 0x80 in any response.
func TestFormJSONNamesUnderLatin1AreEscapedASCII(t *testing.T) {
	golden := readTestdata(t, formsFixture+".sql")
	const d = "'2026-12-01 10:00:00'"
	var b strings.Builder
	b.WriteString("SET NAMES latin1;\n")
	b.WriteString(createTableOf(t, golden, "wp_fluentform_forms"))
	b.WriteString("INSERT INTO `wp_fluentform_forms` VALUES (2,'Kcnry','published',NULL," +
		`'{\"fields\":[{\"index\":0,\"element\":\"input_name\",\"attributes\":{\"name\":\"names\"}}]}',0,'form',NULL,1,` + d + "," + d + ");\n")
	b.WriteString(createTableOf(t, golden, "wp_fluentform_submissions"))
	b.WriteString("INSERT INTO `wp_fluentform_submissions` VALUES ")
	const n = 100
	for i := 1; i <= n; i++ {
		if i > 1 {
			b.WriteString(",")
		}
		fmt.Fprintf(&b, `(%d,2,%d,'{\"names\":{\"first_name\":\"Rcnry A%d\",\"last_name\":\"Rcnry B%d\"}}','https://kcnry-forms.test/',0,`+
			"'unread',0,'Chrome','desktop','',NULL,NULL,NULL,NULL,NULL,NULL,NULL,NULL,"+d+","+d+")", i, i, i, i)
	}
	b.WriteString(";\n")
	r, _ := wooRun(t, []byte(b.String()), testutil.Realistic, testutil.FileInput, "forms latin1 json", "--locale", "es")
	mustExit(t, r, 0)
	escapes := 0
	for _, row := range wooRows(t, r.stdout, "wp_fluentform_submissions") {
		resp := row[ffResponse]
		if i := bytes.IndexFunc([]byte(resp), func(c rune) bool { return c >= 0x80 }); i >= 0 {
			t.Errorf("submission %s: response %q holds a byte from 0x80, want ASCII JSON", row[0], resp)
		}
		if strings.Contains(resp, "Rcnry") {
			t.Errorf("submission %s: response %q keeps its names", row[0], resp)
		}
		escapes += strings.Count(resp, `\u00`)
		names := jsonStrings(t, resp)
		if names["names/first_name"] == "" || names["names/last_name"] == "" {
			t.Errorf("submission %s: names %v, want a first and a last name", row[0], names)
		}
	}
	if escapes == 0 {
		t.Error("no response holds a \\u escape: the es names of the run had no accent to show it")
	}
}
