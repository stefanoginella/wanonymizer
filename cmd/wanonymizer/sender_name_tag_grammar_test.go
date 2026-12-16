package main

import (
	"bytes"
	"strconv"
	"strings"
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/testutil"
)

// M-008.AC-03 (F-118): a sender name that is a merge tag of the grammar
// of Gravity Forms, Fluent Forms, Ninja Forms, or WPForms keeps its
// bytes, beside text that gets a name; only a braced plain name is no
// tag.
func TestSenderNameKeepsTheMergeTagsOfEachPluginGrammar(t *testing.T) {
	const q, bt = "\x27", "\x60"
	golden := readTestdata(t, formsFixture+".sql")
	var b bytes.Buffer
	b.Write(golden[:bytes.Index(golden, []byte("\n--\n-- Table structure"))])
	b.WriteString("\n" + createTableOf(t, golden, "wp_nf3_action_meta"))
	tags := []string{
		"{inputs.names.first_name}", "{wp.admin_email}", // Fluent Forms
		`{field_id="3"}`, `{query_var key="ref"}`, "{user_display}", // WPForms
		"{Email:2:value}", "{Name (First):1.3}", "{all_fields:noadmin}", // Gravity Forms
		"{field:email_1}", // Ninja Forms
	}
	var rows []string
	for i, tag := range tags {
		v := strings.ReplaceAll("Rcnry Ann "+tag, q, "")
		v = strings.ReplaceAll(v, `"`, `\"`)
		rows = append(rows, "("+strconv.Itoa(i+1)+",1,"+q+"from_name"+q+","+q+v+q+","+q+"from_name"+q+","+q+v+q+")")
	}
	b.WriteString("INSERT INTO " + bt + "wp_nf3_action_meta" + bt + " VALUES " + strings.Join(rows, ",") + ";\n")
	b.WriteString("\n-- Dump completed\n")

	r, _ := wooRun(t, b.Bytes(), testutil.Realistic, testutil.FileInput, "sender name tag grammar")
	mustExit(t, r, 0)
	out := wooRows(t, r.stdout, "wp_nf3_action_meta")
	if len(out) != len(tags) {
		t.Fatalf("%d rows, want %d", len(out), len(tags))
	}
	for i, row := range out {
		name, ok := strings.CutSuffix(row[3], " "+tags[i])
		if !ok || strings.Contains(name, "Rcnry") || name == "" {
			t.Errorf("row %s value %q, want a name then %q kept", row[0], row[3], " "+tags[i])
		}
	}
}
