package main

import (
	"strings"
	"testing"
)

// M-008 F-27 (D-08: payment method IDs emptied): a Fluent Forms Stripe
// payment_note, an intent with its charges, holds the payment method ID
// at its top and in each charge; both are emptied, and the intent and
// charge IDs are kept.
func TestFluentPaymentNoteEmptiesItsPaymentMethodIDs(t *testing.T) {
	charge := phpArr([]phpElem{{"id", phpStr("ch_kcnryNote01")}, {"payment_method", phpStr("pm_rcnryNote02")}})
	note := phpArr([]phpElem{
		{"id", phpStr("pi_kcnryNote01")},
		{"payment_method", phpStr("pm_rcnryNote01")},
		{"charges", phpArr([]phpElem{{"data", "a:1:{i:0;" + charge + "}"}})},
	})
	const d = "'2026-12-01 10:00:00'"
	row := "(1,'kcnryffhash0002','','','','',1,0,1,NULL,'onetime','stripe',NULL,'visa','ch_kcnryNote01',1000,'paid','GBP','live'," +
		sqlStr(note) + "," + d + "," + d + ")"
	r, _, _ := anonymizeDump(t, string(formsDumpOf(t, [][2]string{{"wp_fluentform_transactions", row}})))
	mustExit(t, r, 0)
	got := plainLeaves(t, "payment_note", wooRowByID(t, r.stdout, "wp_fluentform_transactions", "1")[19])
	for _, at := range []string{"payment_method", "charges/data/0/payment_method"} {
		if got[at] != "" {
			t.Errorf("payment_note %s: %q, want it emptied (D-08)", at, got[at])
		}
	}
	for at, want := range map[string]string{"id": "pi_kcnryNote01", "charges/data/0/id": "ch_kcnryNote01"} {
		if got[at] != want {
			t.Errorf("payment_note %s: %q, want %q kept (D-08)", at, got[at], want)
		}
	}
}

// M-008 F-46: a Fluent Forms draft's response holds the referrer, the
// page of the resume link with its token (?fluent_state=), which is
// emptied; the response's fields keep their rules.
func TestFluentDraftReferrerIsEmptied(t *testing.T) {
	const st = "NGIxZDBjMGYtZmVlMC00YTExLWIwYTctZDJhMWYwMGRjYWZl"
	const d = "'2026-11-30 09:00:00'"
	dump := formsDumpOf(t, [][2]string{
		{"wp_fluentform_draft_submissions", `(1,1,'4b1d0c0f-fee0-4a11-b0a7-d2a1f00dcafe','saved_state_data',1,0,` +
			`'{\"_wp_http_referer\":\"\\/contact\\/?fluent_state=` + st + `\"}',` +
			`'https://site.test/contact/','Chrome','desktop','192.0.2.10',` + d + `,` + d + `)`},
	})
	r, _, _ := anonymizeDump(t, string(dump))
	mustExit(t, r, 0)
	if strings.Contains(string(r.stdout), st) {
		t.Errorf("the draft's referrer keeps the resume token: %q",
			wooRowByID(t, r.stdout, "wp_fluentform_draft_submissions", "1")[6])
	}
}
