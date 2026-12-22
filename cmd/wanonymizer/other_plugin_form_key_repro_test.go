package main

import (
	"bytes"
	"strings"
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/testutil"
)

// M-008 F-33: a _form postmeta value of a post that is no contact form
// (another plugin's key) is kept byte for byte, unswept, also with
// --strict, while the same value under a key without a rule is swept or
// dropped.
func TestF33OtherPluginFormKeyKeptUnswept(t *testing.T) {
	golden := readTestdata(t, formsFixture+".sql")
	const leak = "scnry.leak@scnry-mail.it"
	for _, extra := range [][]string{nil, {"--strict"}} {
		var b bytes.Buffer
		b.Write(golden[:bytes.Index(golden, []byte("\n--\n-- Table structure"))])
		b.WriteString("\n" + createTableOf(t, golden, "wp_postmeta"))
		b.WriteString("INSERT INTO \x60wp_postmeta\x60 VALUES (1,500,\x27_form\x27,\x27Saved by Kcnry plugin: " + leak + "\x27),(2,500,\x27_kform\x27,\x27Saved by Kcnry plugin: " + leak + "\x27);\n")
		b.WriteString("\n-- Dump completed\n")
		r, _ := wooRun(t, b.Bytes(), testutil.Realistic, testutil.FileInput, "f33", extra...)
		mustExit(t, r, 0)
		for _, row := range wooRows(t, r.stdout, "wp_postmeta") {
			t.Logf("%v: %v", extra, row)
			if strings.Contains(strings.Join(row, " "), leak) {
				t.Errorf("%v: row %v keeps the email %q", extra, row, leak)
			}
		}
	}
}
