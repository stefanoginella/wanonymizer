package main

import (
	"bytes"
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/testutil"
)

// q005RadioForm is a Gravity Forms 3.2.3.1 form 1 with two radio fields
// (B-048): field 3 with its Other choice on, and field 4 with it off.
// Each choice keeps its value in the field's choices list of display_meta
// (class-gf-field-radio.php); an entry stores the chosen choice's value,
// or, for an Other answer, the text that the visitor typed. The values
// differ from the texts, so a value is a choice only by its value.
const q005RadioForm = `(1,'{\"title\":\"Kcnry\",\"id\":1,\"fields\":[` +
	`{\"type\":\"radio\",\"id\":3,\"label\":\"Kcnry time\",\"enableOtherChoice\":true,\"choices\":[` +
	`{\"text\":\"Morning\",\"value\":\"kcnry-morning\",\"isSelected\":false,\"price\":\"\"},` +
	`{\"text\":\"Evening\",\"value\":\"kcnry-evening\",\"isSelected\":false,\"price\":\"\"}]},` +
	`{\"type\":\"radio\",\"id\":4,\"label\":\"Kcnry contact\",\"enableOtherChoice\":false,\"choices\":[` +
	`{\"text\":\"Yes please\",\"value\":\"kcnry-yes\",\"isSelected\":false,\"price\":\"\"},` +
	`{\"text\":\"No thanks\",\"value\":\"kcnry-no\",\"isSelected\":false,\"price\":\"\"}]}]}',NULL,'{}','{}')`

// The radio values of q005RadioForm's entries and drafts that are no
// choice of their field: typed Other answers, one of a field whose Other
// choice is off now (D-01), one with a multibyte character, and a value
// that is a choice of the other radio field only.
const (
	q005EntryOther       = "Rcnry-other-entry typed by the visitor"
	q005EntryClosedOther = "Rcnry-closed-entry café typed earlier"
	q005DraftOther       = "Rcnry-other-draft typed by the visitor"
	q005DraftClosedOther = "Rcnry-closed-draft typed earlier"
	q005OtherFieldChoice = "kcnry-morning"
)

// q005RadioDump returns a dump in mysqldump order, the drafts and the
// entries before the definition, with q005RadioForm, its entries 1 to 3
// in gf_entry_meta, and two drafts in gf_draft_submissions: entry 1 and
// draft 2 chose a choice in each radio field; entry 2
// and draft 1 typed an answer in each; entry 3 holds in field 4 a choice
// of field 3.
func q005RadioDump(t *testing.T) []byte {
	t.Helper()
	draft := func(v3, v4 string) string {
		return `{\"submitted_values\":{\"3\":\"` + v3 + `\",\"4\":\"` + v4 + `\"},` +
			`\"partial_entry\":{\"id\":null,\"form_id\":1,\"3\":\"` + v3 + `\",\"4\":\"` + v4 + `\"},` +
			`\"field_values\":\"\",\"page_number\":1,\"files\":[],\"gform_unique_id\":\"kcnry5f2a\"}`
	}
	return formsDumpOf(t, [][2]string{
		{"wp_gf_draft_submissions",
			"('rcnrydraft0000000000000000000001','rcnry.ada@mail.test',1,'2026-11-30 09:00:00','192.0.2.10'," +
				"'https://kcnry-forms.test/contact/','" + draft(q005DraftOther, q005DraftClosedOther) + "')," +
				"('rcnrydraft0000000000000000000002','rcnry.bea@mail.test',1,'2026-11-30 10:00:00','192.0.2.11'," +
				"'https://kcnry-forms.test/contact/','" + draft("kcnry-evening", "kcnry-no") + "')"},
		{"wp_gf_entry_meta",
			"(1,1,1,'3','kcnry-morning',''),(2,1,1,'4','kcnry-yes','')," +
				"(3,1,2,'3','" + q005EntryOther + "',''),(4,1,2,'4','" + q005EntryClosedOther + "','')," +
				"(5,1,3,'3','kcnry-evening',''),(6,1,3,'4','" + q005OtherFieldChoice + "','')"},
		{"wp_gf_form_meta", q005RadioForm},
	})
}

// Q-005.AC-01 (D-01; B-048; risk: personal data stays in the output,
// P×I 9): in a default and a --strict run, a Gravity Forms radio value
// that is no configured choice of its field becomes filler of its byte
// length, in gf_entry_meta and in both copies of a draft in
// gf_draft_submissions (submitted_values and partial_entry), whether the
// field's Other choice is on (field 3) or off (field 4); a value that is
// a choice of the other radio field only is no choice of its own; a value
// that is a choice of its field is kept byte for byte. No typed answer
// reaches the output, stderr, or the --report JSON.
func TestAGravityFormsRadioValueThatIsNoChoiceOfItsFieldBecomesFiller(t *testing.T) {
	dump := q005RadioDump(t)
	for _, mode := range []struct {
		name  string
		extra []string
	}{{"default", nil}, {"strict", []string{"--strict"}}} {
		t.Run(mode.name, func(t *testing.T) {
			r, raw := wooRun(t, dump, testutil.Realistic, testutil.FileInput, "q005 radio "+mode.name, mode.extra...)
			mustExit(t, r, 0)

			meta := gfMeta(t, r.stdout, "wp_gf_entry_meta")
			for _, c := range []struct{ entry, key, want string }{
				{"1", "3", "kcnry-morning"},
				{"1", "4", "kcnry-yes"},
				{"3", "3", "kcnry-evening"},
			} {
				if got := meta[c.entry][c.key]; got != c.want {
					t.Errorf("entry %s field %s (a choice): %q, want it kept as %q", c.entry, c.key, got, c.want)
				}
			}
			for _, c := range []struct{ entry, key, orig string }{
				{"2", "3", q005EntryOther},
				{"2", "4", q005EntryClosedOther},
				{"3", "4", q005OtherFieldChoice},
			} {
				if got := meta[c.entry][c.key]; !isFillerOf(got, c.orig) {
					t.Errorf("entry %s field %s (no choice of its field): %q, want filler of %d bytes", c.entry, c.key, got, len(c.orig))
				}
			}

			drafts := wooRows(t, r.stdout, "wp_gf_draft_submissions")
			if len(drafts) != 2 {
				t.Fatalf("the output holds %d drafts, want 2", len(drafts))
			}
			typed := jsonStrings(t, drafts[0][gfDraftSubmission])
			chosen := jsonStrings(t, drafts[1][gfDraftSubmission])
			for _, copyOf := range []string{"submitted_values", "partial_entry"} {
				for _, c := range []struct{ key, orig string }{{"3", q005DraftOther}, {"4", q005DraftClosedOther}} {
					if got := typed[copyOf+"/"+c.key]; !isFillerOf(got, c.orig) {
						t.Errorf("draft 1 %s/%s (no choice of its field): %q, want filler of %d bytes", copyOf, c.key, got, len(c.orig))
					}
				}
				for _, c := range []struct{ key, want string }{{"3", "kcnry-evening"}, {"4", "kcnry-no"}} {
					if got := chosen[copyOf+"/"+c.key]; got != c.want {
						t.Errorf("draft 2 %s/%s (a choice): %q, want it kept as %q", copyOf, c.key, got, c.want)
					}
				}
			}

			for _, out := range []struct {
				what string
				b    []byte
			}{{"the output", r.stdout}, {"stderr", r.stderr}, {"the --report JSON", raw}} {
				for _, canary := range []string{"Rcnry-other-entry", "Rcnry-closed-entry", "Rcnry-other-draft", "Rcnry-closed-draft"} {
					if bytes.Contains(out.b, []byte(canary)) {
						t.Errorf("%s holds the typed radio answer %q", out.what, canary)
					}
				}
			}
		})
	}
}
