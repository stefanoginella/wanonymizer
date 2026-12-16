package main

import (
	"bytes"
	"fmt"
	"strings"
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/testutil"
)

// M-008 D-21 (risk: a pack misses a column or a key, P×I 9): the
// name-and-email rule gives each address inside a text the run's email
// replacement, the one that the same address gets under the email rule,
// and each name the name rule's: Flamingo's sender "Name <address>" and
// a contact's "address\nName" lines. A name that is the account name of
// the user whom its address names takes that user's new first and last
// names, as one person stays one person (M-005 D-35); another name, in
// quotes beside another address, takes what the name rule gives it. The
// spaces, quotes, brackets, commas, blank lines, and line ends stay, in a
// plain key and in a serialized field, whose s: length is written again.
func TestNameAndEmailGivesEachAddressItsEmailAndEachNameItsName(t *testing.T) {
	const cfg = `format: 1
tables:
  - suffix: options
    keys:
      rules:
        kcnry_ada: email
        kcnry_zed: email
        kcnry_other: name
        kcnry_from: name-and-email
        kcnry_contact: name-and-email
        kcnry_list: name-and-email
        kcnry_ser: {serialized: {from: name-and-email}}
`
	const ada, adaName = "rcnry.ada@mail.test", "Rcnry-Ada Rcnry-Lovelace"
	const zed, zedName = "Rcnry.Zed@kcnry-mail.it", "Rcnry-Zed Rcnry-Other"
	const from = adaName + " <" + ada + ">"
	ser := func(s string) string { return fmt.Sprintf("s:%d:\"%s\";", len(s), s) }
	esc := strings.NewReplacer(`\`, `\\`, "\n", `\n`, `'`, `\'`, `"`, `\"`).Replace
	row := func(id int, key, value string) string {
		return fmt.Sprintf("(%d,'%s','%s','on')", id, key, esc(value))
	}

	golden := readTestdata(t, formsFixture+".sql")
	var b bytes.Buffer
	b.Write(golden[:bytes.Index(golden, []byte("\n--\n-- Table structure"))])
	for _, table := range []string{"wp_usermeta", "wp_users"} {
		b.WriteString("\n" + createTableOf(t, golden, table))
		b.Write(insertOf(t, golden, table))
	}
	b.WriteString("\n" + createTableOf(t, golden, "wp_options"))
	b.WriteString("INSERT INTO `wp_options` VALUES " + strings.Join([]string{
		row(1, "kcnry_ada", ada), row(2, "kcnry_zed", zed), row(3, "kcnry_other", zedName),
		row(4, "kcnry_from", from),
		row(5, "kcnry_contact", ada+"\n\n"+adaName+"\n"),
		row(6, "kcnry_list", `"`+zedName+`" <`+zed+">, "+from),
		row(7, "kcnry_ser", "a:1:{"+ser("from")+ser(from)+"}"),
	}, ",") + ";\n")
	b.WriteString("\n-- Dump completed\n")
	path := writeFile(t, t.TempDir(), "wanonymizer.yaml", []byte(cfg))

	r, _ := wooRun(t, b.Bytes(), testutil.Realistic, testutil.FileInput, "name and email", "--config", path)
	mustExit(t, r, 0)
	for _, orig := range []string{ada, zed, adaName, zedName} {
		if bytes.Contains(bytes.ToLower(r.stdout), []byte(strings.ToLower(orig))) {
			t.Errorf("the output holds %q", orig)
		}
	}
	opts := wooOptions(t, r.stdout)
	adaEmail, zedEmail, other := opts["kcnry_ada"], opts["kcnry_zed"], opts["kcnry_other"]
	for _, e := range []string{adaEmail, zedEmail} {
		if !testutil.ReRealisticEmail.MatchString(e) {
			t.Fatalf("kcnry_ada and kcnry_zed: %q, %q, want email replacements", adaEmail, zedEmail)
		}
	}
	if other == "" || other == zedName || strings.Contains(other, "@") {
		t.Fatalf("kcnry_other: %q, want a name replacement of %q", other, zedName)
	}
	um := wooMeta(t, r.stdout, "wp_usermeta")["23"]
	full := um["first_name"] + " " + um["last_name"]
	if um["first_name"] == "" || um["last_name"] == "" || full == adaName {
		t.Fatalf("user 23: first_name and last_name %q, want the new names of the account", full)
	}

	for key, want := range map[string]string{
		"kcnry_from":    full + " <" + adaEmail + ">",
		"kcnry_contact": adaEmail + "\n\n" + full + "\n",
		"kcnry_list":    `"` + other + `" <` + zedEmail + ">, " + full + " <" + adaEmail + ">",
	} {
		if got := opts[key]; got != want {
			t.Errorf("%s: %q, want %q", key, got, want)
		}
	}
	if got, want := plainLeaves(t, "kcnry_ser", opts["kcnry_ser"])["from"], full+" <"+adaEmail+">"; got != want {
		t.Errorf("kcnry_ser from: %q, want %q", got, want)
	}
	testutil.CheckSerializedValues(t, r.stdout)
}
