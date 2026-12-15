package main

import (
	"bytes"
	"strings"
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/testutil"
)

// M-008.AC-03 (Scope: merge tags kept): a list that the email-list rule
// rules keeps each merge tag of a form plugin ({admin_email},
// {Name (First):1.3}, {all_fields} of Gravity Forms, {field:email},
// {wp:admin_email}, {other:user_ip} of Ninja Forms, {inputs.email},
// {field_id="3"}, [your-email], [_site_admin_email]) and a recipient field ID
// of only digits byte for byte, with the commas and spaces around them,
// and each literal address in it gets the run's email replacement, the
// one that the same address gets in an option ruled email; a list of
// only merge tags and a field ID keeps every byte.
func TestEmailListKeepsMergeTagsAndFieldIDs(t *testing.T) {
	const cfg = `format: 1
tables:
  - suffix: options
    keys:
      rules:
        kcnry_recipients: email-list
        kcnry_tags: email-list
        kcnry_from: email
`
	const addr = "rcnry.list@mail.test"
	const tags = `{admin_email}, [your-email],{field:email} , {field_id=\"3\"}, 3, {Name (First):1.3}, {all_fields}, ` +
		`{wp:admin_email}, {other:user_ip}, {inputs.email}, [_site_admin_email]`
	golden := readTestdata(t, formsFixture+".sql")
	var b bytes.Buffer
	b.Write(golden[:bytes.Index(golden, []byte("\n--\n-- Table structure"))])
	b.WriteString("\n" + createTableOf(t, golden, "wp_options"))
	b.WriteString("INSERT INTO `wp_options` VALUES (1,'kcnry_recipients','" + addr + ", " + tags + "','on')," +
		"(2,'kcnry_tags','" + tags + "','on'),(3,'kcnry_from','" + addr + "','on');\n")
	b.WriteString("\n-- Dump completed\n")
	path := writeFile(t, t.TempDir(), "wanonymizer.yaml", []byte(cfg))

	r, _ := wooRun(t, b.Bytes(), testutil.Realistic, testutil.FileInput, "email list merge tags", "--config", path)
	mustExit(t, r, 0)
	opts := wooOptions(t, r.stdout)
	repl := opts["kcnry_from"]
	if !testutil.ReRealisticEmail.MatchString(repl) {
		t.Fatalf("kcnry_from: %q, want an email replacement", repl)
	}
	wantTags := strings.ReplaceAll(tags, `\"`, `"`)
	if got, want := opts["kcnry_recipients"], repl+", "+wantTags; got != want {
		t.Errorf("kcnry_recipients: %q, want %q: the address replaced, each merge tag and field ID kept", got, want)
	}
	if got := opts["kcnry_tags"]; got != wantTags {
		t.Errorf("kcnry_tags: %q, want %q kept", got, wantTags)
	}
}

// M-008.AC-01 (security review of T-04): a part of an email list in
// brackets is a merge tag only when it is one tag with no @: an address
// in braces or square brackets, or two tags whose second holds an
// address, gets the run's email replacement whole, and no byte of the
// original address stays.
func TestEmailListReplacesAnAddressInsideBrackets(t *testing.T) {
	const cfg = `format: 1
tables:
  - suffix: options
    keys:
      rules:
        kcnry_wrapped: email-list
`
	parts := []string{"{rcnry.brace@mail.test}", "[rcnry.square@mail.test]", "{Email:3}{rcnry.two@mail.test}"}
	golden := readTestdata(t, formsFixture+".sql")
	var b bytes.Buffer
	b.Write(golden[:bytes.Index(golden, []byte("\n--\n-- Table structure"))])
	b.WriteString("\n" + createTableOf(t, golden, "wp_options"))
	b.WriteString("INSERT INTO `wp_options` VALUES (1,'kcnry_wrapped','" + strings.Join(parts, ", ") + "','on');\n")
	b.WriteString("\n-- Dump completed\n")
	path := writeFile(t, t.TempDir(), "wanonymizer.yaml", []byte(cfg))

	r, _ := wooRun(t, b.Bytes(), testutil.Realistic, testutil.FileInput, "email list wrapped", "--config", path)
	mustExit(t, r, 0)
	got := strings.Split(wooOptions(t, r.stdout)["kcnry_wrapped"], ", ")
	if len(got) != len(parts) {
		t.Fatalf("kcnry_wrapped: %q, want %d parts", got, len(parts))
	}
	for i, g := range got {
		if !testutil.ReRealisticEmail.MatchString(g) {
			t.Errorf("part %q became %q, want an email replacement", parts[i], g)
		}
	}
}
