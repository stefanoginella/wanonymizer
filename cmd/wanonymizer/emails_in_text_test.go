package main

import (
	"bytes"
	"fmt"
	"net/netip"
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
// The rest of a ruled text is still swept, as a kept value is (M-005
// F-22): a phone number and a public IP address in the confirmation
// text, plain and in JSON, get the sweep's replacements, counted in the
// report with the table, and the address that the rule replaced is not
// swept again.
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
	const phone, ip = "+44 20 7946 0123", "8.8.4.4"
	const textBefore, textAfter = "Thanks {Name (First):1.3}! Questions? Write to ", ", or call " + phone + " (from " + ip + ")."
	const none = "Reply-To: [your-email]\nCc: {admin_email}, [_site_admin_email]"
	const sender = "[_site_title] <" + addr + ">"
	const headers = "Reply-To: [your-email]\nCc: " + cc + ", {admin_email}\nBcc: " + bcc
	const msgBefore, msgAfter = "Grazie, Zoë! {all_fields} Mail ", " today, or call " + phone + " (from " + ip + ")."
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

	r, rep := wooRun(t, b.Bytes(), testutil.Realistic, testutil.FileInput, "emails in text", "--config", path)
	mustExit(t, r, 0)
	for _, orig := range []string{addr, cc, bcc, phone, ip} {
		if bytes.Contains(bytes.ToLower(r.stdout), []byte(strings.ToLower(orig))) {
			t.Errorf("the output holds %q", orig)
		}
	}
	// The sweep's changes count with the table, as a kept key's do: a
	// phone and an IP in each of the two texts that hold them, and no
	// email, since the rule replaced every address before the sweep.
	var changed *jsonCounts
	for _, kt := range decodeReport(t, rep).KeyTables {
		if kt.Name == "wp_options" {
			changed = &kt.ValuesChanged
		}
	}
	if want := (jsonCounts{Phone: 2, IP: 2}); changed == nil || *changed != want {
		t.Errorf("report: wp_options values_changed %+v, want %+v", changed, want)
	}
	opts := wooOptions(t, r.stdout)
	repl := opts["kcnry_from"]
	if !testutil.ReRealisticEmail.MatchString(repl) {
		t.Fatalf("kcnry_from: %q, want an email replacement", repl)
	}
	// sweptText checks a text with the address, the phone, and the IP:
	// the address as kcnry_from, the phone a number of its length, the IP
	// one of 240.0.0.0/4, every other byte kept.
	sweptText := func(what, got, before, after string) {
		t.Helper()
		pattern := regexp.QuoteMeta(before + repl + after)
		pattern = strings.Replace(pattern, regexp.QuoteMeta(phone), `(.+?)`, 1)
		pattern = strings.Replace(pattern, regexp.QuoteMeta(ip), `(\S+?)`, 1)
		m := regexp.MustCompile("^" + pattern + "$").FindStringSubmatch(got)
		if m == nil {
			t.Errorf("%s: %q, want %q with the address replaced as kcnry_from, the phone and IP swept, "+
				"the merge tags and text kept", what, got, before+repl+after)
			return
		}
		if m[1] == phone || len(m[1]) != len(phone) {
			t.Errorf("%s: the phone became %q, want the sweep's number of its length", what, m[1])
		}
		if a, err := netip.ParseAddr(m[2]); err != nil || !netip.MustParsePrefix("240.0.0.0/4").Contains(a) {
			t.Errorf("%s: the IP became %q, want the sweep's address of 240.0.0.0/4", what, m[2])
		}
	}
	sweptText("kcnry_text", opts["kcnry_text"], textBefore, textAfter)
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

	sweptText("kcnry_conf message", jsonStrings(t, opts["kcnry_conf"])["5a1b2c3d4e5f7/message"], msgBefore, msgAfter)
}
