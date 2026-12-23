package main

import (
	"bytes"
	"strconv"
	"strings"
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/testutil"
)

// M-008 F-120 (M-008.AC-03): a sender name keeps each real merge tag of the
// four plugins whose sender names the sender-name rule takes, as each
// plugin's own pattern reads it, and the text beside it gets a name:
// Gravity Forms 3.2.3.1 field tags whose label holds a colon and date
// tags with a format (common.php:1469, :1705), Fluent Forms 7.0.1
// smartcodes with a date format (ShortCodeParser.php getOtherData),
// Ninja Forms tags, and WPForms tags with attributes.
func TestSenderNameKeepsEachPluginsRealMergeTags(t *testing.T) {
	const q, bt = "\x27", "\x60"
	golden := readTestdata(t, formsFixture+".sql")
	var b bytes.Buffer
	b.Write(golden[:bytes.Index(golden, []byte("\n--\n-- Table structure"))])
	b.WriteString("\n" + createTableOf(t, golden, "wp_nf3_action_meta"))
	tags := []string{
		"{Phone: Mobile:3}", "{Address: Street:4.1:value}", "{date_created:format:d M Y}", // Gravity Forms
		"{date.m/d/Y}", "{date.d/m/Y}", "{date.d M Y}", "{inputs.email}", // Fluent Forms
		"{field:email_1}", "{wp:site_title}", // Ninja Forms
		`{field_id="3"}`, `{date format="F j, Y"}`, // WPForms
	}
	var rows []string
	for i, tag := range tags {
		v := strings.ReplaceAll("Rcnry Ann "+tag, `"`, `\"`)
		rows = append(rows, "("+strconv.Itoa(i+1)+",1,"+q+"from_name"+q+","+q+v+q+","+q+"from_name"+q+","+q+v+q+")")
	}
	b.WriteString("INSERT INTO " + bt + "wp_nf3_action_meta" + bt + " VALUES " + strings.Join(rows, ",") + ";\n")
	b.WriteString("\n-- Dump completed\n")

	r, _ := wooRun(t, b.Bytes(), testutil.Realistic, testutil.FileInput, "f120 merge tag grammar")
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

// M-008 F-120 (M-008 Scope: from_name a name): braced text that has the shape
// of a plugin's tag but not its values is no tag, so its text gets a
// name: a Fluent Forms date. whose format is no PHP date format, a
// Gravity Forms field tag whose modifier is none of Gravity Forms', and
// a creator tag whose property holds a space.
func TestSenderNameNamesBracedTextOutsideThePluginsTagValues(t *testing.T) {
	const q, bt = "\x27", "\x60"
	golden := readTestdata(t, formsFixture+".sql")
	var b bytes.Buffer
	b.Write(golden[:bytes.Index(golden, []byte("\n--\n-- Table structure"))])
	b.WriteString("\n" + createTableOf(t, golden, "wp_nf3_action_meta"))
	names := []string{"{date.Rcnry Lee}", "{X:1:Rcnry Lee}", "{created_by:Rcnry Lee}", "{date_created:format:Rcnry Lee}"}
	var rows []string
	for i, n := range names {
		rows = append(rows, "("+strconv.Itoa(i+1)+",1,"+q+"from_name"+q+","+q+n+q+","+q+"from_name"+q+","+q+n+q+")")
	}
	b.WriteString("INSERT INTO " + bt + "wp_nf3_action_meta" + bt + " VALUES " + strings.Join(rows, ",") + ";\n")
	b.WriteString("\n-- Dump completed\n")

	r, _ := wooRun(t, b.Bytes(), testutil.Realistic, testutil.FileInput, "f120 braced names")
	mustExit(t, r, 0)
	out := wooRows(t, r.stdout, "wp_nf3_action_meta")
	if len(out) != len(names) {
		t.Fatalf("%d rows, want %d", len(out), len(names))
	}
	for i, row := range out {
		if strings.Contains(row[3], "Rcnry") {
			t.Errorf("row %s value %q, want the braced name %q replaced", row[0], row[3], names[i])
		}
	}
}
