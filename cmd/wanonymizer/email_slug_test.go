package main

import (
	"bytes"
	"strings"
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/testutil"
)

// M-008.AC-02 (D-03; risk: a pack misses a column or a key, P×I 9): the
// email-slug rule writes the slug that Flamingo makes of the email
// replacement of its row's email column, the replacement that the same
// address gets everywhere in the run, also where the INSERT writes the
// slug before the email, and cut to the slug column's declared length
// with no dash at its end; a row whose email is empty gets an empty
// slug, which then holds nothing of the original.
func TestEmailSlugIsTheSlugOfItsRowsNewEmail(t *testing.T) {
	const cfg = `format: 1
tables:
  - suffix: kcnry_contacts
    match: [id, slug, email]
    columns: {id: keep, slug: email-slug, email: email}
  - suffix: options
    keys:
      rules:
        kcnry_email: email
`
	const addr = "rcnry.zed@mail.test"
	golden := readTestdata(t, formsFixture+".sql")
	var b bytes.Buffer
	b.Write(golden[:bytes.Index(golden, []byte("\n--\n-- Table structure"))])
	b.WriteString("\n" + createTableOf(t, golden, "wp_options"))
	b.WriteString("INSERT INTO `wp_options` VALUES (1,'kcnry_email','" + addr + "','on');\n")
	b.WriteString("\nCREATE TABLE `wp_kcnry_contacts` (\n  `id` bigint unsigned NOT NULL,\n" +
		"  `slug` varchar(12) NOT NULL DEFAULT '',\n  `email` varchar(100) NOT NULL DEFAULT '',\n" +
		"  PRIMARY KEY (`id`)\n) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;\n")
	b.WriteString("INSERT INTO `wp_kcnry_contacts` VALUES (1,'rcnry-zed-ma','" + addr + "'),(2,'rcnry-gone','');\n")
	b.WriteString("\n-- Dump completed\n")
	path := writeFile(t, t.TempDir(), "wanonymizer.yaml", []byte(cfg))

	r, _ := wooRun(t, b.Bytes(), testutil.Realistic, testutil.FileInput, "email slug", "--config", path)
	mustExit(t, r, 0)
	email := wooOptions(t, r.stdout)["kcnry_email"]
	if !testutil.ReRealisticEmail.MatchString(email) {
		t.Fatalf("kcnry_email: %q, want an email replacement", email)
	}
	one := wooRowByID(t, r.stdout, "wp_kcnry_contacts", "1")
	if one[2] != email {
		t.Errorf("contact 1 email: %q, want the run's replacement %q", one[2], email)
	}
	want := flamingoSlug(email)
	if len(want) > 12 {
		want = strings.TrimRight(want[:12], "-")
	}
	if one[1] != want {
		t.Errorf("contact 1 slug: %q, want %q, the slug of its new email %q cut to 12 characters", one[1], want, email)
	}
	if two := wooRowByID(t, r.stdout, "wp_kcnry_contacts", "2"); two[1] != "" {
		t.Errorf("contact 2, with no email: slug %q, want it empty", two[1])
	}
}
