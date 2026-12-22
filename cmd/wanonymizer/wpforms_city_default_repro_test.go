package main

import (
	"bytes"
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/testutil"
)

// M-008 F-28 (M-008.AC-03): a WPForms form definition keeps every byte but its
// notification addresses and sender name: an address field's default
// values (city_default, address1_default, postal_default) and its
// placeholders are part of the definition and keep their bytes.
func TestWPFormsAddressDefaultsKept(t *testing.T) {
	in := readTestdata(t, formsFixture+".sql")
	old := []byte(`\"format\":\"first-last\"},`)
	add := []byte(`\"format\":\"first-last\"},\"4\":{\"id\":\"4\",\"type\":\"address\",\"label\":\"Address\",` +
		`\"scheme\":\"us\",\"address1_default\":\"Kcnry Main Street\",\"city_placeholder\":\"Kcnry City\",` +
		`\"city_default\":\"Kcnryville\",\"state_default\":\"IL\",\"postal_default\":\"62701\"},`)
	if !bytes.Contains(in, old) {
		t.Fatal("fixture: no WPForms name field to extend")
	}
	in = bytes.Replace(in, old, add, 1)
	r, _ := wooRun(t, in, testutil.Realistic, testutil.FileInput, "f28")
	mustExit(t, r, 0)
	got := jsonStrings(t, wooRowByID(t, r.stdout, "wp_posts", "100")[postContent])
	want := map[string]string{
		"fields/4/address1_default": "Kcnry Main Street",
		"fields/4/city_placeholder": "Kcnry City",
		"fields/4/city_default":     "Kcnryville",
		"fields/4/state_default":    "IL",
		"fields/4/postal_default":   "62701",
	}
	for p, w := range want {
		if got[p] != w {
			t.Errorf("wpforms form post 100 %s: %q, want %q kept (AC-03)", p, got[p], w)
		}
	}
}
