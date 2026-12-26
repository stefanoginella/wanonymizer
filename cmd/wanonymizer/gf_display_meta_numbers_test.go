package main

import (
	"strings"
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/testutil"
)

// gfNumbersJSON is a display_meta whose copies hold a number in each
// place where an address, a name, or a text is expected, beside two
// copies of the address addr.
func gfNumbersJSON(addr string) string {
	return strings.ReplaceAll(`{"title":"Kcnry caf\u00e9","notifications":{`+
		`"5a1":{"to":3,"cc":"%a%","message":0,"routing":[{"fieldId":"3","operator":"is","value":5,"email":"%a%"}]},`+
		`"5a2":{"name":1,"toEmail":3, "cc":4,"bcc":5,"replyTo":6,"from":7,"fromName":8,"subject":-9,"message":1.50,`+
		`"routing":[{"value":2e1,"email":9}],"conditionalLogic":{"rules":[{"value":10}]}}},`+
		`"confirmations":{"5a3":{"name":1,"message":0,"url":2,"queryString":3,"conditionalLogic":{"rules":[{"value":4}]}}},`+
		`"notification":{"to":3,"bcc":4,"from":5,"replyTo":6,"fromName":7,"subject":8,"message":0,"routing":[{"value":5,"email":9}]},`+
		`"autoResponder":{"bcc":4,"from":5,"replyTo":6,"fromName":7,"subject":8,"message":0},`+
		`"confirmation":{"message":0,"url":1,"queryString":2}}`, "%a%", addr)
}

// gfNumbersPHP is gfNumbersJSON as an old Gravity Forms version
// serialized a form.
func gfNumbersPHP(addr string) string {
	// nums is an array with an integer under each key, and with more.
	nums := func(keys string, more ...phpElem) string {
		var elems []phpElem
		for _, k := range strings.Fields(keys) {
			elems = append(elems, phpElem{k, "i:3;"})
		}
		return phpArr(append(elems, more...))
	}
	rules := phpElem{"conditionalLogic", phpArr([]phpElem{{"rules", gfPHPList(nums("value"))}})}
	routing := phpElem{"routing", gfPHPList(nums("value email"))}
	return phpArr([]phpElem{
		{"title", phpStr("Kcnry café")},
		{"notifications", phpArr([]phpElem{
			{"5a1", nums("to", phpElem{"cc", phpStr(addr)}, phpElem{"message", "i:0;"},
				phpElem{"routing", gfPHPList(nums("value", phpElem{"email", phpStr(addr)}))})},
			{"5a2", nums("name toEmail cc bcc replyTo from fromName subject", phpElem{"message", "d:1.5;"}, routing, rules)},
		})},
		{"confirmations", phpArr([]phpElem{{"5a3", nums("name message url queryString", rules)}})},
		{"notification", nums("to bcc from replyTo fromName subject message", routing)},
		{"autoResponder", nums("bcc from replyTo fromName subject message")},
		{"confirmation", nums("message url queryString")},
	})
}

// Q-022.AC-01 (D-06; risk: personal data stays in the output, P×I 9): in
// a default and a --strict run, a copy in display_meta that holds a number
// where an address, a name, or a text is expected is a definition that the
// run can read, as a number holds no address: it is not emptied, and no
// report counts it as unreadable. The addresses beside the numbers get the
// replacement of the notifications column, and each number stays, in JSON
// and in PHP-serialized data, in gf_form_meta, where every other byte
// stays too, and in gf_form_revisions.
func TestANumberInADisplayMetaCopyStaysAndDoesNotEmptyTheForm(t *testing.T) {
	const addr = "rcnry.number@rcnry-mail.it"
	forms := []struct {
		id, name string
		form     func(addr string) string
	}{{"1", "JSON", gfNumbersJSON}, {"2", "PHP", gfNumbersPHP}}
	var meta, revisions []string
	for _, f := range forms {
		v := sqlStr(f.form(addr))
		meta = append(meta, "("+f.id+","+v+",NULL,'{}',"+sqlStr(gfNotificationsOf(t, map[string]string{"one": addr}))+")")
		revisions = append(revisions, "("+f.id+","+f.id+","+v+",'2026-12-01 10:00:00')")
	}
	dump := formsDumpOf(t, [][2]string{
		{"wp_gf_form_meta", strings.Join(meta, ",")},
		{"wp_gf_form_revisions", strings.Join(revisions, ",")},
	})
	for _, mode := range q008Modes {
		t.Run(mode.name, func(t *testing.T) {
			r, raw := wooRun(t, dump, testutil.Realistic, testutil.FileInput, "gf display_meta numbers "+mode.name, mode.extra...)
			mustExit(t, r, 0)
			now := jsonStrings(t, wooRowByID(t, r.stdout, "wp_gf_form_meta", "1")[4])["one/to"]
			if why := emailIn("", "")(now); why != "" {
				t.Fatalf("the notifications column holds %q for %q: %s", now, addr, why)
			}
			for _, f := range forms {
				for _, c := range []struct {
					table string
					col   int
					every bool
				}{{"wp_gf_form_meta", 1, true}, {"wp_gf_form_revisions", 2, false}} {
					where := c.table + " display_meta (" + f.name + ")"
					got := wooRowByID(t, r.stdout, c.table, f.id)[c.col]
					if got == "" {
						t.Errorf("%s is emptied, want its addresses replaced and its numbers kept", where)
						continue
					}
					checkDisplayMeta(t, where, f.form(now), got, c.every)
				}
			}
			if u := decodeReport(t, raw).UnreadableValues; len(u) != 0 {
				t.Errorf("the --report JSON counts unreadable values, want none: %+v", u)
			}
			if lines := reportLines(r.stderr, "unreadable values"); len(lines) != 0 {
				t.Errorf("the text report counts unreadable values, want none: %q", lines)
			}
			assertNoCopiedValue(t, r, raw)
		})
	}
}
