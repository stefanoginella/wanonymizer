package main

import (
	"bytes"
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/testutil"
)

// F-121 (M-008.AC-03): a literal address that an admin types into a
// WPForms notification's message or subject, or a confirmation's
// message, gets the run's email replacement.
func TestF121WPFormsMessageAddressReplaced(t *testing.T) {
	in := readTestdata(t, formsFixture+".sql")
	edits := [][2]string{
		{`\"subject\":\"New Entry: Kcnry contact\"`, `\"subject\":\"New Entry for rcnry.subj@mail.test\"`},
		{`\"carboncopy\":\"rcnry.wpcc@mail.test\",\"message\":\"`, `\"carboncopy\":\"rcnry.wpcc@mail.test\",\"message\":\"Reply to rcnry.msg@mail.test `},
		{`Thanks, we will reply soon.`, `Thanks, write to rcnry.conf@mail.test.`},
	}
	for _, e := range edits {
		if !bytes.Contains(in, []byte(e[0])) {
			t.Fatalf("fixture: no %q", e[0])
		}
		in = bytes.Replace(in, []byte(e[0]), []byte(e[1]), 1)
	}
	for _, mode := range []struct {
		name  string
		input string
		extra []string
	}{
		{"file", testutil.FileInput, nil},
		{"stdin", testutil.StdinInput, nil},
		{"file-strict", testutil.FileInput, []string{"--strict"}},
	} {
		r, _ := wooRun(t, in, testutil.Realistic, mode.input, "f121", mode.extra...)
		mustExit(t, r, 0)
		row := wooRowByID(t, r.stdout, "wp_posts", "100")[postContent]
		for _, a := range []string{"rcnry.subj@mail.test", "rcnry.msg@mail.test", "rcnry.conf@mail.test"} {
			if bytes.Contains([]byte(row), []byte(a)) {
				t.Errorf("%s: wpforms form post 100 keeps the literal address %s (AC-03)", mode.name, a)
			}
		}
	}
}
