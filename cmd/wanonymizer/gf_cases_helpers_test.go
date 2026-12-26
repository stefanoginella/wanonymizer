package main

import (
	"fmt"
	"strings"
	"testing"
)

// gfFormDump returns a dump in mysqldump order, the drafts and the
// entries before the definition form, the display_meta of a Gravity Forms
// form 1: the entry i+1 holds entries[i], its values by meta key, and the
// draft i+1 submissions[i], its submission JSON.
func gfFormDump(t *testing.T, form string, entries []map[string]string, submissions []string) []byte {
	t.Helper()
	var meta, drafts []string
	for i, e := range entries {
		for _, key := range sortedKeys(e) {
			meta = append(meta, fmt.Sprintf("(%d,1,%d,'%s',%s,'')", len(meta)+1, i+1, key, sqlStr(e[key])))
		}
	}
	for i, s := range submissions {
		drafts = append(drafts, fmt.Sprintf("('rcnrydraft%022d','rcnry.ada@mail.test',1,'2026-11-30 09:00:00','192.0.2.10',"+
			"'https://kcnry-forms.test/contact/',%s)", i+1, sqlStr(s)))
	}
	return formsDumpOf(t, [][2]string{
		{"wp_gf_draft_submissions", strings.Join(drafts, ",")},
		{"wp_gf_entry_meta", strings.Join(meta, ",")},
		{"wp_gf_form_meta", q008GFFormRow(form)},
	})
}

// gfCasesDump returns the gfFormDump of form that holds each case in an
// entry and in a draft of its own. A draft's submitted_values hold the
// value of a field with inputs in an object of its inputs, as Gravity
// Forms writes it, and under its input ID, as partial_entry does.
func gfCasesDump(t *testing.T, form string, cases []q008GFCase) []byte {
	t.Helper()
	var entries []map[string]string
	var submissions []string
	for _, c := range cases {
		entry := map[string]string{c.key: c.value}
		submitted := map[string]any{c.key: c.value}
		if c.key != c.field {
			submitted[c.field] = map[string]string{c.key: c.value, c.field + ".9": ""}
		}
		entries = append(entries, entry)
		submissions = append(submissions, q008GFSubmission(t, submitted, entry))
	}
	return gfFormDump(t, form, entries, submissions)
}

// gfCaseValues returns what the output out of a gfCasesDump's run holds
// for each case, by where it sits: in the entry, and in each copy of the
// draft.
func gfCaseValues(t *testing.T, out []byte, cases []q008GFCase) []map[string]string {
	t.Helper()
	meta := gfMeta(t, out, "wp_gf_entry_meta")
	drafts := wooRows(t, out, "wp_gf_draft_submissions")
	if len(drafts) != len(cases) {
		t.Fatalf("the output holds %d drafts, want %d", len(drafts), len(cases))
	}
	values := make([]map[string]string, len(cases))
	for i, c := range cases {
		draft := jsonStrings(t, drafts[i][gfDraftSubmission])
		values[i] = map[string]string{"gf_entry_meta " + c.key: meta[fmt.Sprint(i+1)][c.key]}
		paths := []string{"submitted_values/" + c.key, "partial_entry/" + c.key}
		if c.key != c.field {
			paths = append(paths, "submitted_values/"+c.field+"/"+c.key)
		}
		for _, p := range paths {
			values[i]["draft "+p] = draft[p]
		}
	}
	return values
}

// checkGFCases checks the values (gfCaseValues) of each case: each one is
// kept byte for byte, or filler of its byte length.
func checkGFCases(t *testing.T, cases []q008GFCase, values []map[string]string) {
	t.Helper()
	for i, c := range cases {
		for _, where := range sortedKeys(values[i]) {
			checkQ008Value(t, fmt.Sprintf("%s of %q", where, c.value), values[i][where], c.value, c.kept)
		}
	}
}
