package main

import (
	"bytes"
	"strings"
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/testutil"
)

// F-125 (D-34): a golden-dump canary in each text key of a notification
// and a confirmation of the WPForms form template (post 110, post type
// wpforms-template): the subject and the message of a notification, and
// the message of a confirmation. Each keeps its text and gets the run's
// email replacement for its address, on a file, on stdin, and with
// --strict.
func TestF125WPFormsTemplateTextCanaries(t *testing.T) {
	type canary struct{ path, orig string }
	cs := []canary{
		{"settings/notifications/2/subject", "New rcnry.tplsubj@mail.test"},
		{"settings/notifications/2/message", "Write rcnry.tplmsg@mail.test"},
		{"settings/confirmations/1/message", "Thanks rcnry.tplconf@mail.test"},
	}

	q := func(s string) string { return strings.ReplaceAll(s, `"`, `\"`) }
	old := q(`"form_title":"Kcnry template","notifications":{`)
	ins := q(`"form_title":"Kcnry template",` +
		`"confirmations":{"1":{"type":"message","message":"` + cs[2].orig + `"}},` +
		`"notifications":{"2":{"subject":"` + cs[0].orig + `","message":"` + cs[1].orig + `"},`)

	in := readTestdata(t, formsFixture+".sql")
	if n := bytes.Count(in, []byte(old)); n != 1 {
		t.Fatalf("fixture: %d WPForms template notification prefixes, want 1 (post 110)", n)
	}
	in = bytes.Replace(in, []byte(old), []byte(ins), 1)

	for _, mode := range []struct {
		name  string
		input string
		extra []string
	}{
		{"file", testutil.FileInput, nil},
		{"stdin", testutil.StdinInput, nil},
		{"file-strict", testutil.FileInput, []string{"--strict"}},
	} {
		r, _ := wooRun(t, in, testutil.Realistic, mode.input, "f125", mode.extra...)
		mustExit(t, r, 0)
		row := wooRowByID(t, r.stdout, "wp_posts", "110")[postContent]
		if strings.Contains(strings.ToLower(row), "rcnry") {
			t.Errorf("%s: wpforms template post 110 keeps a canary: %q", mode.name, row)
		}
		got := jsonStrings(t, row)
		for _, c := range cs {
			v, ok := got[c.path]
			if !ok {
				t.Errorf("%s: post 110 has no string at %s", mode.name, c.path)
				continue
			}
			word, _, _ := strings.Cut(c.orig, " ")
			rest, found := strings.CutPrefix(v, word+" ")
			if !found || rest == "" || !strings.Contains(rest, "@") || strings.Contains(v, "rcnry") {
				t.Errorf("%s: post 110 %s is %q, want %q and a new address", mode.name, c.path, v, word)
			}
		}
	}
}
