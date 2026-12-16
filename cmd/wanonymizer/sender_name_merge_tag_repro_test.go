package main

import (
	"bytes"
	"strconv"
	"strings"
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/testutil"
)

// F-02 repro (M-008.AC-03, Scope line 35: from_name a name, merge tags
// kept): a merge tag in a sender-name field keeps its bytes.
func TestReproSenderNameMergeTagKept(t *testing.T) {
	const q, bt = "\x27", "\x60"
	golden := readTestdata(t, formsFixture+".sql")
	var b bytes.Buffer
	b.Write(golden[:bytes.Index(golden, []byte("\n--\n-- Table structure"))])
	b.WriteString("\n" + createTableOf(t, golden, "wp_nf3_action_meta"))
	tags := []string{"{wp:site_title}", "{field:name}", "{site_name}"}
	var rows []string
	for i, tag := range tags {
		rows = append(rows, "("+strconv.Itoa(i+1)+",1,"+q+"from_name"+q+","+q+tag+q+","+q+"from_name"+q+","+q+tag+q+")")
	}
	b.WriteString("INSERT INTO " + bt + "wp_nf3_action_meta" + bt + " VALUES " + strings.Join(rows, ",") + ";\n")
	b.WriteString("\n" + createTableOf(t, golden, "wp_gf_form_meta"))
	display := strings.ReplaceAll("{\"title\":\"Kcnry\",\"fields\":[]}", "\"", "\\\"")
	notes := strings.ReplaceAll("{\"n1\":{\"id\":\"n1\",\"to\":\"{admin_email}\",\"fromName\":\"{Name (First):1.3}\"}}", "\"", "\\\"")
	b.WriteString("INSERT INTO " + bt + "wp_gf_form_meta" + bt + " VALUES (1," + q + display + q + ",NULL,NULL," + q + notes + q + ");\n")
	b.WriteString("\n-- Dump completed\n")

	r, _ := wooRun(t, b.Bytes(), testutil.Realistic, testutil.FileInput, "sender name merge tag")
	mustExit(t, r, 0)
	for i, row := range wooRows(t, r.stdout, "wp_nf3_action_meta") {
		if row[3] != tags[i] {
			t.Errorf("nf3_action_meta %s value: %q, want the merge tag %q kept", row[0], row[3], tags[i])
		}
		if row[5] != tags[i] {
			t.Errorf("nf3_action_meta %s meta_value: %q, want the merge tag %q kept", row[0], row[5], tags[i])
		}
	}
	gf := wooRows(t, r.stdout, "wp_gf_form_meta")
	if want := "\"fromName\":\"{Name (First):1.3}\""; len(gf) != 1 || !strings.Contains(gf[0][4], want) {
		t.Errorf("gf_form_meta notifications: %q, want %s kept", gf, want)
	}
}

// F-02 (M-008.AC-03): a sender name that holds a name beside a merge tag
// gets a name for its text and keeps the tag's bytes in place.
func TestSenderNameTextBesideAMergeTagGetsANameAndKeepsTheTag(t *testing.T) {
	const q, bt = "\x27", "\x60"
	golden := readTestdata(t, formsFixture+".sql")
	var b bytes.Buffer
	b.Write(golden[:bytes.Index(golden, []byte("\n--\n-- Table structure"))])
	b.WriteString("\n" + createTableOf(t, golden, "wp_nf3_action_meta"))
	const v = "Rcnry Ann Lee at {wp:site_title}"
	b.WriteString("INSERT INTO " + bt + "wp_nf3_action_meta" + bt + " VALUES (1,1," + q + "from_name" + q + "," + q + v + q + "," +
		q + "from_name" + q + "," + q + v + q + ");\n-- Dump completed\n")
	r, _ := wooRun(t, b.Bytes(), testutil.Realistic, testutil.FileInput, "sender name beside a tag")
	mustExit(t, r, 0)
	row := wooRows(t, r.stdout, "wp_nf3_action_meta")[0]
	name, ok := strings.CutSuffix(row[3], " {wp:site_title}")
	if !ok || strings.Contains(name, "Rcnry") || len(strings.Fields(name)) < 2 {
		t.Errorf("value %q, want a name then \" {wp:site_title}\"", row[3])
	}
}

// F-02: only a form notification's sender name (sender-name) keeps its
// merge tags; a name in brackets or braces in another column ruled name
// (a config table's, as a core or plugin column) is replaced whole, as
// any name.
func TestABracketedNameInAColumnRuledNameIsReplaced(t *testing.T) {
	cfg := writeFile(t, t.TempDir(), "wanonymizer.yaml", []byte(
		"format: 1\ntables:\n  - suffix: kcnry_people\n    match: [id, full]\n    columns: {id: keep, full: name}\n"))
	dump := stopHeader + "CREATE TABLE `wp_kcnry_people` (`id` int, `full` varchar(100));\n" +
		"INSERT INTO `wp_kcnry_people` VALUES (1,'[Rcnry Doe]'),(2,'Rcnry {Doe}');\n-- Dump completed\n"
	r, _ := wooRun(t, []byte(dump), testutil.Realistic, testutil.FileInput, "bracketed name", "--config", cfg)
	mustExit(t, r, 0)
	for _, row := range wooRows(t, r.stdout, "wp_kcnry_people") {
		if strings.Contains(row[1], "Rcnry") || strings.ContainsAny(row[1], "[]{}") {
			t.Errorf("row %s full: %q, want a name in place of the bracketed name", row[0], row[1])
		}
	}
}
