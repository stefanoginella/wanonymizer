package main

import (
	"bytes"
	"strings"
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/testutil"
)

// formsSmallDump returns a dump of its own, in mysqldump order, with the
// tables of the forms fixture: a Gravity Forms entry of form 1, whose
// definition comes after it, and one of form 9, which has no definition
// in the dump; a Fluent Forms entry detail before its form 2 and its
// submission after; a Ninja Forms submission after its nf3_fields; and a
// WPForms entry with an email, a signature (a type that the pack does
// not map), and an entry field of a deleted field 5.
func formsSmallDump(t *testing.T) []byte {
	t.Helper()
	golden := readTestdata(t, formsFixture+".sql")
	var b bytes.Buffer
	b.Write(golden[:bytes.Index(golden, []byte("\n--\n-- Table structure"))])
	add := func(table string, rows ...string) {
		b.WriteString("\n" + createTableOf(t, golden, table))
		b.WriteString("INSERT INTO `" + table + "` VALUES " + strings.Join(rows, ",") + ";\n")
	}
	const d = "'2026-12-01 10:00:00'"
	add("wp_fluentform_entry_details", "(1,2,1,'email','','rcnry.small.ff@mail.test')")
	add("wp_fluentform_forms", "(2,'Kcnry small','published',NULL,"+
		`'{\"fields\":[{\"index\":0,\"element\":\"input_email\",\"attributes\":{\"name\":\"email\"}}]}',0,'form',NULL,1,`+d+","+d+")")
	add("wp_fluentform_submissions", `(1,2,1,'{\"email\":\"rcnry.small.ff@mail.test\"}','https://kcnry-forms.test/small/',0,`+
		"'unread',0,'Chrome','desktop','',NULL,NULL,NULL,NULL,NULL,NULL,NULL,NULL,"+d+","+d+")")
	add("wp_gf_entry",
		"(1,1,NULL,"+d+",NULL,0,0,'','https://kcnry-forms.test/small/','',NULL,NULL,NULL,NULL,NULL,NULL,NULL,NULL,NULL,'active',NULL)",
		"(2,9,NULL,"+d+",NULL,0,0,'','https://kcnry-forms.test/small/','',NULL,NULL,NULL,NULL,NULL,NULL,NULL,NULL,NULL,'active',NULL)")
	add("wp_gf_entry_meta", "(1,1,1,'3','rcnry.small.gf@mail.test','')", "(2,9,2,'1','Rcnry orphan one','')",
		"(3,9,2,'2','Rcnry orphan two','')")
	add("wp_gf_form_meta", `(1,'{\"title\":\"Kcnry small\",\"id\":1,\"fields\":[{\"type\":\"email\",\"id\":3,\"label\":\"Email\"}]}',`+
		"NULL,'{}','{}')")
	add("wp_nf3_fields", "(9,'Email','email_1','email',1,"+d+","+d+",'Email','email_1',0,0,'','above',0)")
	add("wp_postmeta", "(1,40,'_form_id','1')", "(2,40,'_field_9','rcnry.small.nf@mail.test')")
	add("wp_posts", "(40,0,"+d+","+d+",'','','','publish','closed','closed','','40','','',"+d+","+d+
		",'',0,'https://kcnry-forms.test/?post_type=nf_sub&p=40',0,'nf_sub','',0)")
	add("wp_wpforms_entries", `(1,200,0,0,'','',0,0,'{\"1\":{\"name\":\"Email\",\"value\":\"rcnry.small.wp@mail.test\",`+
		`\"id\":1,\"type\":\"email\"},\"2\":{\"name\":\"Signature\",\"value\":\"Rcnry small signature\",\"id\":2,`+
		`\"type\":\"signature\"}}','',`+d+","+d+",'','','',0)")
	add("wp_wpforms_entry_fields", "(1,1,200,1,'rcnry.small.wp@mail.test',"+d+")",
		"(2,1,200,2,'Rcnry small signature',"+d+")", "(3,1,200,5,'Rcnry small deleted answer',"+d+")")
	b.WriteString("\n-- Dump completed\n")
	return b.Bytes()
}

// M-011.AC-04 (supersedes M-008.AC-04; M-008 D-06, D-12): on a dump of
// its own, run from a FILE, the entry values with no known type are
// filler of their byte length and both reports count the same 5 of them:
// a field deleted from its WPForms form (an entry field that no field of
// its entry names), a signature, a type that the pack does not map (in
// the entry and in its entry field), and the two values of a Gravity
// Forms entry of form 9, which has no definition in the dump. The values
// before their definition, the Gravity Forms entry of form 1 and the
// Fluent Forms entry detail, hold their email replacement, and neither
// report counts values filled before their definition, prints a line of
// a one-pass read, or leaves format 1. Edges: a Fluent
// Forms submission after its form and a Ninja Forms submission after its
// nf3_fields hold their email replacement, the Fluent Forms one equal to
// its detail's.
func TestFormsReportsCountTheValuesWithoutTypeFromAFile(t *testing.T) {
	r, raw := wooRun(t, formsSmallDump(t), testutil.Realistic, testutil.FileInput, "forms small file")
	mustExit(t, r, 0)
	out := r.stdout
	checkFormCounts(t, "FILE", r.stderr, raw, 5)
	assertNoOnePassReport(t, r.stderr, raw)

	gf := gfMeta(t, out, "wp_gf_entry_meta")
	wp := jsonStrings(t, wooRowByID(t, out, "wp_wpforms_entries", "1")[wpEntryFieldsJSON])
	wpf := wpEntryFields(t, out)
	filler := map[string][2]string{
		"gf form 9 entry 2 key 1":           {gf["2"]["1"], "Rcnry orphan one"},
		"gf form 9 entry 2 key 2":           {gf["2"]["2"], "Rcnry orphan two"},
		"wpforms entry 2/value (signature)": {wp["2/value"], "Rcnry small signature"},
		"wpforms_entry_fields 2":            {wpf["2"], "Rcnry small signature"},
		"wpforms_entry_fields 5 (deleted)":  {wpf["5"], "Rcnry small deleted answer"},
	}
	detail := wooRowByID(t, out, "wp_fluentform_entry_details", "1")[5]
	sub := jsonStrings(t, wooRowByID(t, out, "wp_fluentform_submissions", "1")[ffResponse])["email"]
	emails := map[string]string{
		"fluentform submission email":   sub,
		"ninja forms _field_9":          wooMeta(t, out, "wp_postmeta")["40"]["_field_9"],
		"wpforms entry 1/value":         wp["1/value"],
		"wpforms_entry_fields 1":        wpf["1"],
		"gf form 1 entry 1 key 3":       gf["1"]["3"],
		"fluentform entry detail email": detail,
	}
	if detail != sub {
		t.Errorf("fluentform: the detail's email %q and the submission's %q differ, want one replacement", detail, sub)
	}
	for _, at := range sortedKeys(filler) {
		if v := filler[at]; !isFillerOf(v[0], v[1]) {
			t.Errorf("%s: %q, want filler of the %d bytes of %q", at, v[0], len(v[1]), v[1])
		}
	}
	for _, at := range sortedKeys(emails) {
		if !testutil.ReRealisticEmail.MatchString(emails[at]) {
			t.Errorf("%s: %q, want an email replacement", at, emails[at])
		}
	}
	if wp["1/value"] != wpf["1"] {
		t.Errorf("wpforms: entry email %q and entry field email %q differ, want one replacement", wp["1/value"], wpf["1"])
	}
}
