package main

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/testutil"
)

// gfCopiedAddresses and gfCopiedNames name the addresses and the sender
// names that the copies of gfCopiesJSON and gfCopiesPHP hold, one for
// each place.
var (
	gfCopiedAddresses = []string{"to", "toEmail", "cc", "bcc", "replyTo", "from", "route", "subject", "message", "thanks", "query",
		"oldTo", "oldFrom", "oldReplyTo", "oldBcc", "oldRoute", "oldMessage", "autoFrom", "autoReplyTo", "autoBcc", "autoMessage", "oldThanks"}
	gfCopiedNames = []string{"fromName", "oldFromName", "autoFromName"}
)

// gfCopiedValues returns the original of each address and sender name.
func gfCopiedValues() map[string]string {
	m := map[string]string{"fromName": "Rcnry Forms Desk", "oldFromName": "Rcnry Old Desk", "autoFromName": "Rcnry Auto Desk"}
	for _, at := range gfCopiedAddresses {
		m[at] = "rcnry." + strings.ToLower(at) + "@rcnry-mail.it"
	}
	return m
}

// gfOutside is what a form holds beside its copies: phone is a text in
// the message of a notification, and fields are the form's fields.
type gfOutside struct{ phone, jsonFields, phpFields string }

// gfKeptOutside holds what the sweep would change, and a field whose own
// properties have the names of a notification's.
var gfKeptOutside = gfOutside{
	phone: "+1 201-555-0142",
	jsonFields: `{"type":"email","id":3,"label":"Email"},{"type":"textarea","id":5,"label":"Message"},` +
		`{"type":"radio","id":9,"choices":[{"text":"Gold","value":"kcnry-gold"}]},` +
		`{"type":"html","id":8,"label":"Caf\u00e9 \/ café","to":"kcnry.to@kcnry-mail.it","toEmail":"kcnry.toemail@kcnry-mail.it",` +
		`"email":"kcnry.email@kcnry-mail.it","from":"kcnry.from@kcnry-mail.it","fromName":"Kcnry Field Sender",` +
		`"message":"<b>Call +1 201-555-0142<\/b> or kcnry.msg@kcnry-mail.it","routing":[{"email":"kcnry.route@kcnry-mail.it"}]}`,
	phpFields: gfPHPList(phpArr([]phpElem{{"type", phpStr("html")}, {"id", "i:8;"}, {"label", phpStr("Café")},
		{"to", phpStr("kcnry.to@kcnry-mail.it")}, {"email", phpStr("kcnry.email@kcnry-mail.it")},
		{"from", phpStr("kcnry.from@kcnry-mail.it")}, {"fromName", phpStr("Kcnry Field Sender")},
		{"message", phpStr("Call +1 201-555-0142 or kcnry.msg@kcnry-mail.it")}})),
}

// gfPlainOutside holds nothing that the sweep would change.
var gfPlainOutside = gfOutside{
	phone:      "us",
	jsonFields: `{"type":"consent","id":10,"label":"Caf\u00e9 \/ terms"}`,
	phpFields:  gfPHPList(phpArr([]phpElem{{"type", phpStr("consent")}, {"id", "i:10;"}})),
}

// gfCopiesJSON is a display_meta that holds copies of the notifications
// and confirmations, and the older keys notification, autoResponder, and
// confirmation (R-021), with the addresses and sender names v. It has the
// escapes of PHP's json_encode, merge tags, and spaces between its
// tokens.
func gfCopiesJSON(v map[string]string, o gfOutside) string {
	pairs := []string{"%phone%", o.phone, "%fields%", o.jsonFields}
	for _, at := range sortedKeys(v) {
		pairs = append(pairs, "%"+at+"%", v[at])
	}
	return strings.NewReplacer(pairs...).Replace(`{"title":"Kcnry caf\u00e9 \/ one", "id": 1, "ratio":1.50, "fields":[%fields%],` +
		`"notifications":{"5a1b2c3d4e5f6":{"id":"5a1b2c3d4e5f6","isActive":true,"name":"Kcnry Admin","event":"form_submission",` +
		`"to":"%to%, {admin_email}","toType":"routing","toEmail":"%toEmail%","toField":"3","cc":"%cc%","bcc":"{Email:3},%bcc%",` +
		`"replyTo":"%replyTo%","from":"%from%","fromName":"%fromName%","subject":"{form_title} \/ %subject%",` +
		`"message":"<p>Caf\u00e9: write to %message% or call %phone%<\/p>{all_fields}",` +
		`"routing":[{"fieldId":"9","operator":"is","value":"kcnry-gold","email":"%route%"}]},` +
		`"5a1b2c3d4e5f8":{"id":"5a1b2c3d4e5f8","to":"3","toType":"field","from":"{admin_email}","fromName":"{form_title}","replyTo":""}},` +
		`"confirmations":{"5a1b2c3d4e5f7":{"id":"5a1b2c3d4e5f7","type":"message","message":"Thanks {Name (First):1.3}!<br \/>Ask %thanks%.",` +
		`"url":"https:\/\/kcnry-forms.test\/","queryString":"desk=%query%&mail={Email:3}"}},` +
		`"notification":{"to":"%oldTo%","from":"%oldFrom%","fromName":"%oldFromName%","replyTo":"%oldReplyTo%","bcc":"%oldBcc%",` +
		`"subject":"Kcnry","message":"%oldMessage%: {all_fields}","routing":[{"fieldId":"9","operator":"is","value":"kcnry-gold","email":"%oldRoute%"}]},` +
		`"autoResponder":{"toField":"3","from":"%autoFrom%","fromName":"%autoFromName%","replyTo":"%autoReplyTo%","bcc":"%autoBcc%",` +
		`"subject":"Kcnry","message":"Hello {Name:1}, %autoMessage%"},` +
		`"confirmation":{"type":"message","message":"Thanks! %oldThanks%","url":"","queryString":""},"version":"3.2.3.1"}`)
}

// gfCopiesPHP is gfCopiesJSON as an old Gravity Forms version serialized
// a form, each string with its byte length.
func gfCopiesPHP(v map[string]string, o gfOutside) string {
	s := func(k, val string) phpElem { return phpElem{k, phpStr(val)} }
	route := func(at string) phpElem {
		return phpElem{"routing", gfPHPList(phpArr([]phpElem{s("fieldId", "9"), s("operator", "is"), s("email", v[at])}))}
	}
	return phpArr([]phpElem{
		s("title", "Kcnry café"), {"id", "i:2;"}, {"ratio", "d:1.5;"}, {"isActive", "b:1;"}, {"fields", o.phpFields},
		{"notifications", phpArr([]phpElem{{"5a1b2c3d4e5f6", phpArr([]phpElem{
			s("id", "5a1b2c3d4e5f6"), s("to", v["to"]+", {admin_email}"), s("toEmail", v["toEmail"]), s("cc", v["cc"]),
			s("bcc", "{Email:3},"+v["bcc"]), s("replyTo", v["replyTo"]), s("from", v["from"]), s("fromName", v["fromName"]),
			s("subject", "{form_title} / "+v["subject"]),
			s("message", "<p>Café: write to "+v["message"]+" or call "+o.phone+"</p>{all_fields}"), route("route"),
		})}})},
		{"confirmations", phpArr([]phpElem{{"5a1b2c3d4e5f7", phpArr([]phpElem{
			s("message", "Thanks {Name (First):1.3}! Ask "+v["thanks"]+"."), s("queryString", "desk="+v["query"]+"&mail={Email:3}"),
		})}})},
		{"notification", phpArr([]phpElem{
			s("to", v["oldTo"]), s("from", v["oldFrom"]), s("fromName", v["oldFromName"]), s("replyTo", v["oldReplyTo"]),
			s("bcc", v["oldBcc"]), s("message", v["oldMessage"]+": {all_fields}"), route("oldRoute"),
		})},
		{"autoResponder", phpArr([]phpElem{
			s("toField", "3"), s("from", v["autoFrom"]), s("fromName", v["autoFromName"]), s("replyTo", v["autoReplyTo"]),
			s("bcc", v["autoBcc"]), s("message", "Hello {Name:1}, "+v["autoMessage"]),
		})},
		{"confirmation", phpArr([]phpElem{s("message", "Thanks! "+v["oldThanks"]), s("url", "")})},
	})
}

// gfNotificationsOf is a notifications column that holds each address and
// sender name of v once, in a notification of the name of its place.
func gfNotificationsOf(t *testing.T, v map[string]string) string {
	t.Helper()
	m := map[string]map[string]string{}
	for at, value := range v {
		key := "to"
		if slices.Contains(gfCopiedNames, at) {
			key = "fromName"
		}
		m[at] = map[string]string{key: value}
	}
	return q008JSON(t, m)
}

// checkDisplayMeta checks a display_meta of the output against want, its
// values one by one and, with every, every byte.
func checkDisplayMeta(t *testing.T, where, want, got string, every bool) {
	t.Helper()
	var diffs []string
	none := pathsIn()
	if strings.HasPrefix(want, "{") {
		diffs = compareJSON(want, got, none)
	} else {
		v, err := readPHP(got)
		if err != nil {
			t.Errorf("%s does not read as PHP reads it (%v): %q", where, err, got)
			return
		}
		diffs = comparePHP(mustPHP(t, "the wanted "+where, want), v, "", none)
	}
	for _, d := range diffs {
		t.Errorf("%s, the wanted value against the output: %s", where, d)
	}
	if every && len(diffs) == 0 && got != want {
		t.Errorf("%s holds other bytes than its input with the new addresses and names:\ngot  %s\nwant %s", where, got, want)
	}
}

// Q-022.AC-01 (D-05; B-119; risk: personal data stays in the output, P×I
// 9): in a default and a --strict run, each address and each sender name
// in the copies of the notifications and confirmations in display_meta,
// and in the older keys notification, autoResponder, and confirmation,
// gets the replacement that the same value gets in the notifications
// column, in gf_form_meta and in gf_form_revisions, in a JSON and in a
// PHP-serialized definition. In gf_form_meta every other byte stays:
// escapes, merge tags, numbers, an address and a phone number that the
// sweep would change, and the properties of a field that have the names
// of a notification's. The entries of the form still take the rules of
// their field types. No address or name of the copies reaches the output,
// stderr, or the --report JSON.
func TestTheNotificationCopiesInDisplayMetaGetTheReplacementsOfTheColumn(t *testing.T) {
	orig := gfCopiedValues()
	rows := func(o gfOutside) [2]string { return [2]string{gfCopiesJSON(orig, o), gfCopiesPHP(orig, o)} }
	meta, revisions := rows(gfKeptOutside), rows(gfPlainOutside)
	dump := formsDumpOf(t, [][2]string{
		{"wp_gf_entry_meta", "(1,1,1,'3','rcnry.entry@rcnry-mail.it',''),(2,1,1,'5','Rcnry typed message',''),(3,1,1,'9','kcnry-gold','')," +
			"(4,1,2,'9','Rcnry typed choice','')"},
		{"wp_gf_form_meta", "(1," + sqlStr(meta[0]) + ",NULL,'{}'," + sqlStr(gfNotificationsOf(t, orig)) + ")," +
			"(2," + sqlStr(meta[1]) + ",NULL,'{}','{}')"},
		{"wp_gf_form_revisions", "(1,1," + sqlStr(revisions[0]) + ",'2026-12-01 10:00:00'),(2,2," + sqlStr(revisions[1]) + ",'2026-12-01 10:00:00')"},
	})
	for _, mode := range q008Modes {
		t.Run(mode.name, func(t *testing.T) {
			r, raw := wooRun(t, dump, testutil.Realistic, testutil.FileInput, "gf display_meta copies "+mode.name, mode.extra...)
			mustExit(t, r, 0)
			column := jsonStrings(t, wooRowByID(t, r.stdout, "wp_gf_form_meta", "1")[4])
			now := map[string]string{}
			for _, at := range gfCopiedAddresses {
				now[at] = column[at+"/to"]
				if why := emailIn("", "")(now[at]); why != "" {
					t.Fatalf("the notifications column holds %q for %q: %s", now[at], orig[at], why)
				}
			}
			for _, at := range gfCopiedNames {
				now[at] = column[at+"/fromName"]
				if why := aName(orig[at])(now[at]); why != "" {
					t.Fatalf("the notifications column holds %q for %q: %s", now[at], orig[at], why)
				}
			}
			for _, c := range []struct {
				id, form string
				want     func(map[string]string, gfOutside) string
			}{{"1", "JSON", gfCopiesJSON}, {"2", "PHP", gfCopiesPHP}} {
				checkDisplayMeta(t, "gf_form_meta display_meta ("+c.form+")", c.want(now, gfKeptOutside),
					wooRowByID(t, r.stdout, "wp_gf_form_meta", c.id)[1], true)
				checkDisplayMeta(t, "gf_form_revisions display_meta ("+c.form+")", c.want(now, gfPlainOutside),
					wooRowByID(t, r.stdout, "wp_gf_form_revisions", c.id)[2], false)
			}
			entries := gfMeta(t, r.stdout, "wp_gf_entry_meta")
			if v := entries["1"]["3"]; emailIn("", "")(v) != "" {
				t.Errorf("entry 1 email: %q, want an email replacement", v)
			}
			checkQ008Value(t, "entry 1 paragraph", entries["1"]["5"], "Rcnry typed message", false)
			checkQ008Value(t, "entry 1 choice", entries["1"]["9"], "kcnry-gold", true)
			checkQ008Value(t, "entry 2 typed choice", entries["2"]["9"], "Rcnry typed choice", false)
			assertNoCopiedValue(t, r, raw)
		})
	}
}

// assertNoCopiedValue fails when the canary of a replaced value is in the
// output, stderr, or the --report JSON.
func assertNoCopiedValue(t *testing.T, r result, raw []byte) {
	t.Helper()
	assertNoCanary(t, "the output", r.stdout, ruledCanary)
	assertNoCanary(t, "stderr", r.stderr, ruledCanary)
	assertNoCanary(t, "the --report JSON", raw, ruledCanary)
}

// gfReadableForms are definitions with no address to replace: with no
// copy, and with copies that are empty or have another shape, which is
// valid.
func gfReadableForms() []string {
	forms := []string{
		`{ "title" : "Kcnry caf\u00e9 \/ café", "id": 1, "ratio":1.50e1, "fields":[{"type":"text","id":5,"to":"","from":null}] }`,
		`{"title":"Kcnry","fields":[],"notifications":{"5a1":{"to":"","cc":null,"bcc":false,"fromName":"","message":null,"routing":null},` +
			`"5a2":{"to":"3","routing":[]},"5a3":{"to":"{admin_email}","routing":""},"5a4":{"routing":false}},` +
			`"confirmations":{"5a5":{"message":""},"5a6":{"message":null}}}`,
		phpArr([]phpElem{{"title", phpStr("Kcnry café")}, {"fields", "a:0:{}"}}),
	}
	keys := []string{"notifications", "confirmations", "notification", "autoResponder", "confirmation"}
	for _, shape := range []struct{ json, php string }{{"[]", "a:0:{}"}, {"null", "N;"}, {`""`, phpStr("")}, {"false", "b:0;"}} {
		text, elems := `{"title":"Kcnry"`, []phpElem{{"title", phpStr("Kcnry")}}
		for _, k := range keys {
			text += `,"` + k + `":` + shape.json
			elems = append(elems, phpElem{k, shape.php})
		}
		forms = append(forms, text+"}", phpArr(elems))
	}
	return forms
}

// gfUnreadableForms are definitions that no run can read: a JSON and a
// serialized one that are cut, and a text that is neither.
var gfUnreadableForms = []string{
	`{"title":"Rcnry","fields":[],"notifications":{"5a1":{"to":"rcnry.cut@rcnry-mail.it","cc":"rcnry.`,
	`a:2:{s:5:"title";s:5:"Rcnry";s:12:"notification";a:1:{s:2:"to";s:24:"rcnry.php@rcnry`,
	`Rcnry form, write to rcnry.plain@rcnry-mail.it`,
}

// Q-022.AC-01 (D-06; constitution: never silent; risk: personal data
// stays in the output, P×I 9): in a default and a --strict run, a
// display_meta that the run can read keeps every byte when it has no
// copy, or copies that are empty or null, in JSON and in PHP-serialized
// data; one that the run cannot read is emptied, and both reports count
// it. This holds in gf_form_meta and in gf_form_revisions.
func TestOnlyADisplayMetaThatTheRunCannotReadIsEmptied(t *testing.T) {
	readable := gfReadableForms()
	var meta, revisions []string
	for i, f := range slices.Concat(readable, gfUnreadableForms) {
		meta = append(meta, fmt.Sprintf("(%d,%s,NULL,'{}','{}')", i+1, sqlStr(f)))
		revisions = append(revisions, fmt.Sprintf("(%d,%d,%s,'2026-12-01 10:00:00')", i+1, i+1, sqlStr(f)))
	}
	dump := formsDumpOf(t, [][2]string{
		{"wp_gf_form_meta", strings.Join(meta, ",")},
		{"wp_gf_form_revisions", strings.Join(revisions, ",")},
	})
	for _, mode := range q008Modes {
		t.Run(mode.name, func(t *testing.T) {
			r, raw := wooRun(t, dump, testutil.Realistic, testutil.FileInput, "gf display_meta unreadable "+mode.name, mode.extra...)
			mustExit(t, r, 0)
			for _, c := range []struct {
				table string
				col   int
			}{{"wp_gf_form_meta", 1}, {"wp_gf_form_revisions", 2}} {
				rows := wooRows(t, r.stdout, c.table)
				if len(rows) != len(meta) {
					t.Fatalf("%s holds %d rows, want %d", c.table, len(rows), len(meta))
				}
				for i, row := range rows {
					want := ""
					if i < len(readable) {
						want = readable[i]
					}
					if row[c.col] != want {
						t.Errorf("%s %s display_meta: %q, want %q", c.table, row[0], row[c.col], want)
					}
				}
				n := 0
				for _, u := range decodeReport(t, raw).UnreadableValues {
					if u.Table == c.table && u.Column == "display_meta" {
						n += u.Values
					}
				}
				if n != len(gfUnreadableForms) {
					t.Errorf("the --report JSON counts %d unreadable display_meta of %s, want %d", n, c.table, len(gfUnreadableForms))
				}
				if lines := reportLines(r.stderr, "unreadable values", c.table+",", "display_meta: "+fmt.Sprint(len(gfUnreadableForms))+" "); len(lines) != 1 {
					t.Errorf("the text report has %d lines on %d unreadable display_meta of %s, want 1", len(lines), len(gfUnreadableForms), c.table)
				}
			}
			assertNoCopiedValue(t, r, raw)
		})
	}
}
