package main

import (
	"bytes"
	"strings"
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/testutil"
)

// M-008 F-21: a WPForms legacy provider field map
// (providers.<slug>.<conn>.fields) whose key is "email" holds a field
// reference such as "2.value.email", not an address; AC-03 keeps every
// byte of a form definition outside the notification, confirmation,
// routing, and approval settings.
func TestReproF21ProviderFieldMapEmailKept(t *testing.T) {
	golden := readTestdata(t, formsFixture+".sql")
	old := []byte(",\\\"meta\\\":{\\\"template\\\":\\\"blank\\\"}}")
	providers := ",\\\"providers\\\":{\\\"constant-contact\\\":{\\\"connection_1\\\":{\\\"connection_name\\\":\\\"Kcnry list\\\",\\\"list_id\\\":\\\"1\\\",\\\"fields\\\":{\\\"email\\\":\\\"2.value.email\\\",\\\"first_name\\\":\\\"1.first.name\\\"}}}}"
	if n := bytes.Count(golden, old); n != 1 {
		t.Fatalf("fixture: %d matches of the form meta, want 1", n)
	}
	dump := bytes.Replace(golden, old, append([]byte(providers), old...), 1)
	r, _ := wooRun(t, dump, testutil.Realistic, testutil.FileInput, "f21")
	mustExit(t, r, 0)
	content := wooRowByID(t, r.stdout, "wp_posts", "100")[4]
	i := strings.Index(content, "\"providers\"")
	if i < 0 {
		t.Fatalf("post_content %q has no providers", content)
	}
	want := "\"fields\":{\"email\":\"2.value.email\",\"first_name\":\"1.first.name\"}"
	if !strings.Contains(content[i:], want) {
		t.Errorf("provider field map: got %s, want %s kept byte for byte", content[i:], want)
	}
}
