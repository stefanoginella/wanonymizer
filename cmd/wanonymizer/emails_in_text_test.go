package main

import (
	"bytes"
	"fmt"
	"regexp"
	"strings"
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/testutil"
)

// M-008.AC-03 (D-16; risk: a pack misses a column or a key, P×I 9): the
// emails-in-text rule gives each address inside a text the run's email
// replacement, the one that the same address gets in an option ruled
// email, also at a reserved domain (mail.test) that the sweep keeps, and
// keeps every other byte: in a plain key, the Gravity Forms confirmation
// message with its merge tag; in the serialized fields of a Contact Form
// 7 mail, the sender "[_site_title] <address>" and the additional
// headers "Reply-To: [your-email]", Cc, and Bcc on their own lines; in
// the JSON field of a confirmation, around a multibyte name. A text with
// no address keeps every byte, and the serialized value its s: lengths.
func TestEmailsInTextReplacesEachAddressAndKeepsTheText(t *testing.T) {
	const cfg = `format: 1
tables:
  - suffix: options
    keys:
      rules:
        kcnry_from: email
        kcnry_text: emails-in-text
        kcnry_none: emails-in-text
        kcnry_mail: {serialized: {sender: emails-in-text, additional_headers: emails-in-text}}
        kcnry_conf: {json: {"**.message": emails-in-text}}
`
	const addr, cc, bcc = "rcnry.text@mail.test", "rcnry.cc@mail.test", "Rcnry.Bcc@kcnry-mail.it"
	const textBefore, textAfter = "Thanks {Name (First):1.3}! Questions? Write to ", "."
	const none = "Reply-To: [your-email]\nCc: {admin_email}, [_site_admin_email]"
	const sender = "[_site_title] <" + addr + ">"
	const headers = "Reply-To: [your-email]\nCc: " + cc + ", {admin_email}\nBcc: " + bcc
	const msgBefore, msgAfter = "Grazie, Zoë! {all_fields} Mail ", " today."
	ser := func(s string) string { return fmt.Sprintf("s:%d:\"%s\";", len(s), s) }
	mail := "a:2:{" + ser("sender") + ser(sender) + ser("additional_headers") + ser(headers) + "}"
	conf := `{"5a1b2c3d4e5f7":{"message":"` + msgBefore + addr + msgAfter + `","url":""}}`
	esc := strings.NewReplacer(`\`, `\\`, "\n", `\n`, `'`, `\'`, `"`, `\"`).Replace
	row := func(id int, name, value string) string {
		return fmt.Sprintf("(%d,'%s','%s','on')", id, name, esc(value))
	}

	golden := readTestdata(t, formsFixture+".sql")
	var b bytes.Buffer
	b.Write(golden[:bytes.Index(golden, []byte("\n--\n-- Table structure"))])
	b.WriteString("\n" + createTableOf(t, golden, "wp_options"))
	b.WriteString("INSERT INTO `wp_options` VALUES " + strings.Join([]string{
		row(1, "kcnry_from", addr), row(2, "kcnry_text", textBefore+addr+textAfter), row(3, "kcnry_none", none),
		row(4, "kcnry_mail", mail), row(5, "kcnry_conf", conf),
	}, ",") + ";\n")
	b.WriteString("\n-- Dump completed\n")
	path := writeFile(t, t.TempDir(), "wanonymizer.yaml", []byte(cfg))

	r, _ := wooRun(t, b.Bytes(), testutil.Realistic, testutil.FileInput, "emails in text", "--config", path)
	mustExit(t, r, 0)
	for _, orig := range []string{addr, cc, bcc} {
		if bytes.Contains(bytes.ToLower(r.stdout), []byte(strings.ToLower(orig))) {
			t.Errorf("the output holds the address %q", orig)
		}
	}
	opts := wooOptions(t, r.stdout)
	repl := opts["kcnry_from"]
	if !testutil.ReRealisticEmail.MatchString(repl) {
		t.Fatalf("kcnry_from: %q, want an email replacement", repl)
	}
	if got, want := opts["kcnry_text"], textBefore+repl+textAfter; got != want {
		t.Errorf("kcnry_text: %q, want %q: the address replaced as kcnry_from, the merge tag and text kept", got, want)
	}
	if got := opts["kcnry_none"]; got != none {
		t.Errorf("kcnry_none: %q, want %q kept", got, none)
	}

	leaves := plainLeaves(t, "kcnry_mail", opts["kcnry_mail"])
	if got, want := leaves["sender"], "[_site_title] <"+repl+">"; got != want {
		t.Errorf("kcnry_mail sender: %q, want %q", got, want)
	}
	m := regexp.MustCompile(`^Reply-To: \[your-email\]\nCc: (\S+), \{admin_email\}\nBcc: (\S+)$`).
		FindStringSubmatch(leaves["additional_headers"])
	if m == nil {
		t.Fatalf("kcnry_mail additional_headers: %q, want the headers, merge tags, and line ends kept", leaves["additional_headers"])
	}
	for i, orig := range []string{cc, bcc} {
		if !testutil.ReRealisticEmail.MatchString(m[i+1]) || m[i+1] == repl {
			t.Errorf("kcnry_mail additional_headers: %q in place of %q, want an email replacement of its own", m[i+1], orig)
		}
	}

	if got, want := jsonStrings(t, opts["kcnry_conf"])["5a1b2c3d4e5f7/message"], msgBefore+repl+msgAfter; got != want {
		t.Errorf("kcnry_conf message: %q, want %q", got, want)
	}
}
