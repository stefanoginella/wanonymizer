package main

import (
	"bytes"
	"fmt"
	"strings"
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/testutil"
)

// M-008 D-18 (risk: a pack misses a column or a key, P×I 9): the
// name-or-email rule gives a value with an @ the run's email
// replacement, the one that the same address gets under the email rule,
// and any other value the replacement that the name rule gives it, as a
// WPForms payment title holds the payer's name or email.
func TestNameOrEmailGivesAnEmailItsEmailAndANameItsName(t *testing.T) {
	const cfg = `format: 1
tables:
  - suffix: options
    keys:
      rules:
        kcnry_email: email
        kcnry_name: name
        kcnry_title_email: name-or-email
        kcnry_title_name: name-or-email
`
	const addr, name = "rcnry.payer@mail.test", "Rcnry-Zed Rcnry-Payer"
	row := func(id int, key, value string) string {
		return fmt.Sprintf("(%d,'%s','%s','on')", id, key, value)
	}
	golden := readTestdata(t, formsFixture+".sql")
	var b bytes.Buffer
	b.Write(golden[:bytes.Index(golden, []byte("\n--\n-- Table structure"))])
	b.WriteString("\n" + createTableOf(t, golden, "wp_options"))
	b.WriteString("INSERT INTO `wp_options` VALUES " + strings.Join([]string{
		row(1, "kcnry_email", addr), row(2, "kcnry_name", name),
		row(3, "kcnry_title_email", addr), row(4, "kcnry_title_name", name),
	}, ",") + ";\n")
	b.WriteString("\n-- Dump completed\n")
	path := writeFile(t, t.TempDir(), "wanonymizer.yaml", []byte(cfg))

	r, _ := wooRun(t, b.Bytes(), testutil.Realistic, testutil.FileInput, "name or email", "--config", path)
	mustExit(t, r, 0)
	opts := wooOptions(t, r.stdout)
	email, full := opts["kcnry_email"], opts["kcnry_name"]
	if !testutil.ReRealisticEmail.MatchString(email) {
		t.Fatalf("kcnry_email: %q, want an email replacement", email)
	}
	if full == "" || full == name || strings.Contains(full, "@") {
		t.Fatalf("kcnry_name: %q, want a name replacement of %q", full, name)
	}
	if got := opts["kcnry_title_email"]; got != email {
		t.Errorf("kcnry_title_email: %q, want the email rule's replacement %q", got, email)
	}
	if got := opts["kcnry_title_name"]; got != full {
		t.Errorf("kcnry_title_name: %q, want the name rule's replacement %q", got, full)
	}
}
