package main

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/testutil"
)

// Q-008.AC-01, AC-02: a stored value that is a configured choice of its
// field is kept byte for byte, also when the choice reads as a JSON or a
// serialized value.
func TestAChoiceThatReadsAsJSONIsKept(t *testing.T) {
	object, list, php := "{\"sku\":\"Kcnrymug\",\"size\":\"Large\"}", "[\"kcnry-a\",\"kcnry-b\"]", "a:1:{i:0;s:8:\"Kcnrymug\";}"
	var fields []map[string]any
	var rows []string
	var want [][2]string
	for _, typ := range []string{"select", "checkbox", "radio"} {
		for _, v := range []string{object, list, php} {
			id := len(rows) + 1
			fields = append(fields, map[string]any{"type": typ, "id": id, "choices": []map[string]string{{"text": "Mug", "value": v}}})
			key := fmt.Sprint(id)
			if typ == "checkbox" {
				key += ".1"
			}
			rows = append(rows, fmt.Sprintf("(%d,1,1,%s,%s,\x27\x27)", id, sqlStr(key), sqlStr(v)))
			want = append(want, [2]string{key, v})
		}
	}
	form, err := json.Marshal(map[string]any{"title": "Kcnry", "id": 1, "fields": fields})
	if err != nil {
		t.Fatal(err)
	}
	cf7 := "{\"sku\":\"Kcnrymug\"}"
	dump := formsDumpOf(t, [][2]string{
		{"wp_gf_entry_meta", strings.Join(rows, ",")},
		{"wp_gf_form_meta", "(1," + sqlStr(string(form)) + ",NULL,\x27{}\x27,\x27{}\x27)"},
		{"wp_postmeta", "(1,300,\x27_form\x27," + sqlStr("[select your-item \x27"+cf7+"\x27]") + "),(2,400,\x27_field_your-item\x27," + sqlStr(cf7) + ")"},
		{"wp_posts", formPostRow("300", "wpcf7_contact_form") + "," + formPostRow("400", "flamingo_inbound")},
	})
	r, _ := wooRun(t, dump, testutil.Realistic, testutil.FileInput, "q008 json choice")
	mustExit(t, r, 0)
	meta := gfMeta(t, r.stdout, "wp_gf_entry_meta")["1"]
	for i, w := range want {
		if got := meta[w[0]]; got != w[1] {
			t.Errorf("Gravity Forms %s %s: %q, want the choice kept as %q", fields[i]["type"], w[0], got, w[1])
		}
	}
	if got := wooMeta(t, r.stdout, "wp_postmeta")["400"]["_field_your-item"]; got != cf7 {
		t.Errorf("Contact Form 7 select: %q, want the choice kept as %q", got, cf7)
	}
}
