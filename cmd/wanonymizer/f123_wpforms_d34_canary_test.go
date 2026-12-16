package main

import (
	"bytes"
	"strings"
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/testutil"
)

// F-123 (D-34): a golden-dump canary in each key of a WPForms form JSON
// that the pack rules outside settings.notifications, on the form post
// (100, post type wpforms) and the form template (110, wpforms-template):
// the legacy notification of a form before 1.4.3, the PayPal Standard
// receiver address, and each key of WPForms' redaction list at any
// depth. Addresses get the run's email replacement, the sender's name a
// name, secrets are emptied, and an unread add-on's other key keeps its
// bytes (sweep: false), on a file, on stdin, and with --strict.
func TestF123WPFormsD34Canaries(t *testing.T) {
	const (
		wantEmail = "email" // a new address, not the canary
		wantText  = "text"  // the text kept, its address replaced
		wantName  = "name"  // a new name, not the canary
		wantEmpty = "empty" // emptied whole
		wantKept  = "kept"  // byte for byte
		addonKept = "Kcnry Addon Person"
	)
	type canary struct{ path, key, orig, want string }
	addon := []canary{
		{"acme_addon/conn1/password", "password", "rcnry-pw", wantEmpty},
		{"acme_addon/conn1/secret", "secret", "rcnry-secret", wantEmpty},
		{"acme_addon/conn1/client_secret", "client_secret", "rcnry-cs", wantEmpty},
		{"acme_addon/conn1/api_key", "api_key", "rcnry-api-key", wantEmpty},
		{"acme_addon/conn1/apikey", "apikey", "rcnry-apikey", wantEmpty},
		{"acme_addon/conn1/access_token", "access_token", "rcnry-at", wantEmpty},
		{"acme_addon/conn1/refresh_token", "refresh_token", "rcnry-rt", wantEmpty},
		{"acme_addon/conn1/private_key", "private_key", "rcnry-pk", wantEmpty},
		{"acme_addon/conn1/tgm-updater-key", "tgm-updater-key", "rcnry-tgm", wantEmpty},
		{"acme_addon/label", "label", addonKept, wantKept},
	}
	settings := []canary{
		{"settings/notification_email", "notification_email", "rcnry.lto@mail.test", wantEmail},
		{"settings/notification_fromaddress", "notification_fromaddress", "rcnry.lfrom@mail.test", wantEmail},
		{"settings/notification_replyto", "notification_replyto", "rcnry.lreply@mail.test", wantEmail},
		{"settings/notification_fromname", "notification_fromname", "Rcnry Lname", wantName},
		{"settings/notification_subject", "notification_subject", "New rcnry.lsubj@mail.test", wantText},
		{"settings/confirmation_message", "confirmation_message", "Write rcnry.lconf@mail.test", wantText},
		{"settings/form_locker_password", "form_locker_password", "rcnry-locker", wantEmpty},
		{"settings/protection_password", "protection_password", "rcnry-prot", wantEmpty},
		{"settings/protection_password_confirm", "protection_password_confirm", "rcnry-protc", wantEmpty},
	}
	paypal := canary{"payments/paypal_standard/email", "email", "rcnry.pp@mail.test", wantEmail}

	q := func(s string) string { return strings.ReplaceAll(s, `"`, `\"`) }
	pairs := func(cs []canary) string {
		var b strings.Builder
		for _, c := range cs {
			b.WriteString(`"` + c.key + `":"` + c.orig + `",`)
		}
		return b.String()
	}
	conn := pairs(addon[:len(addon)-1])
	old := q(`"settings":{"form_title":"Kcnry `)
	ins := q(`"acme_addon":{"conn1":{`+strings.TrimSuffix(conn, ",")+`},"label":"`+addonKept+`"},`) +
		q(`"payments":{"paypal_standard":{"email":"`+paypal.orig+`"}},`) +
		q(`"settings":{`+pairs(settings)+`"form_title":"Kcnry `)

	in := readTestdata(t, formsFixture+".sql")
	if n := bytes.Count(in, []byte(old)); n != 2 {
		t.Fatalf("fixture: %d WPForms settings prefixes, want 2 (posts 100 and 110)", n)
	}
	in = bytes.ReplaceAll(in, []byte(old), []byte(ins))

	all := append(append(append([]canary{}, addon...), settings...), paypal)
	for _, mode := range []struct {
		name  string
		input string
		extra []string
	}{
		{"file", testutil.FileInput, nil},
		{"stdin", testutil.StdinInput, nil},
		{"file-strict", testutil.FileInput, []string{"--strict"}},
	} {
		r, _ := wooRun(t, in, testutil.Realistic, mode.input, "f123", mode.extra...)
		mustExit(t, r, 0)
		for _, id := range []string{"100", "110"} {
			row := wooRowByID(t, r.stdout, "wp_posts", id)[postContent]
			if strings.Contains(strings.ToLower(row), "rcnry") {
				t.Errorf("%s: wpforms post %s keeps a canary: %q", mode.name, id, row)
			}
			got := jsonStrings(t, row)
			for _, c := range all {
				v, ok := got[c.path]
				if !ok {
					t.Errorf("%s: post %s has no string at %s", mode.name, id, c.path)
					continue
				}
				switch c.want {
				case wantEmpty:
					if v != "" {
						t.Errorf("%s: post %s %s is %q, want it emptied", mode.name, id, c.path, v)
					}
				case wantKept:
					if v != c.orig {
						t.Errorf("%s: post %s %s is %q, want %q kept", mode.name, id, c.path, v, c.orig)
					}
				case wantEmail:
					if v == "" || v == c.orig || !strings.Contains(v, "@") {
						t.Errorf("%s: post %s %s is %q, want a new address", mode.name, id, c.path, v)
					}
				case wantName:
					if v == "" || v == c.orig || strings.Contains(v, "@") {
						t.Errorf("%s: post %s %s is %q, want a new name", mode.name, id, c.path, v)
					}
				case wantText:
					word, _, _ := strings.Cut(c.orig, " ")
					rest, found := strings.CutPrefix(v, word+" ")
					if !found || rest == "" || !strings.Contains(rest, "@") {
						t.Errorf("%s: post %s %s is %q, want %q and a new address", mode.name, id, c.path, v, word)
					}
				}
			}
		}
	}
}
