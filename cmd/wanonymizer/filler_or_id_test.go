package main

import (
	"fmt"
	"strings"
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/testutil"
)

// Q-022.AC-03 (D-11; risk: a pack misses a column or a key, P×I 9): in a
// project config, the filler-or-id rule keeps a value of digits only, as
// email-or-id does, also one in the form of a phone number, and makes any
// other text filler of its byte length. An empty value stays empty.
func TestFillerOrIDKeepsDigitsAndFillsAnyOtherText(t *testing.T) {
	const cfg = `format: 1
tables:
  - suffix: options
    keys:
      rules:
        kcnry_email_id: email-or-id
        kcnry_code_*: filler-or-id
`
	cases := []struct {
		key, value string
		kept       bool
	}{
		{"kcnry_email_id", "2015550142", true},
		{"kcnry_code_id", "7", true},
		{"kcnry_code_long_id", "2015550142", true},
		{"kcnry_code_empty", "", true},
		{"kcnry_code_text", "RCNRY-SMITH5", false},
		{"kcnry_code_mixed", "5|RCNRY-FREE", false},
		{"kcnry_code_spaced", "12 34", false},
		{"kcnry_code_signed", "-12", false},
		{"kcnry_code_decimal", "12.5", false},
	}
	var rows []string
	for i, c := range cases {
		rows = append(rows, fmt.Sprintf("(%d,'%s',%s,'on')", i+1, c.key, sqlStr(c.value)))
	}
	dump := formsDumpOf(t, [][2]string{{"wp_options", strings.Join(rows, ",")}})
	path := writeFile(t, t.TempDir(), "wanonymizer.yaml", []byte(cfg))
	r, raw := wooRun(t, dump, testutil.Realistic, testutil.FileInput, "filler or id", "--config", path)
	mustExit(t, r, 0)
	opts := wooOptions(t, r.stdout)
	for _, c := range cases {
		checkQ008Value(t, c.key, opts[c.key], c.value, c.kept)
	}
	assertNoCopiedValue(t, r, raw)
}
