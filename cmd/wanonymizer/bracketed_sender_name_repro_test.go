package main

import (
	"bytes"
	"strconv"
	"strings"
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/testutil"
)

// F-118 repro (M-008 Scope line 36: from_name a name): a literal sender
// name in brackets or braces, with no @, gets a name.
func TestReproF118BracketedSenderNameReplaced(t *testing.T) {
	const q, bt = "\x27", "\x60"
	golden := readTestdata(t, formsFixture+".sql")
	var b bytes.Buffer
	b.Write(golden[:bytes.Index(golden, []byte("\n--\n-- Table structure"))])
	b.WriteString("\n" + createTableOf(t, golden, "wp_nf3_action_meta"))
	names := []string{"[Rcnry Ann Lee]", "{Rcnry Ann Lee}"}
	var rows []string
	for i, n := range names {
		rows = append(rows, "("+strconv.Itoa(i+1)+",1,"+q+"from_name"+q+","+q+n+q+","+q+"from_name"+q+","+q+n+q+")")
	}
	b.WriteString("INSERT INTO " + bt + "wp_nf3_action_meta" + bt + " VALUES " + strings.Join(rows, ",") + ";\n")
	b.WriteString("\n-- Dump completed\n")

	r, _ := wooRun(t, b.Bytes(), testutil.Realistic, testutil.FileInput, "f118 bracketed sender name")
	mustExit(t, r, 0)
	for i, row := range wooRows(t, r.stdout, "wp_nf3_action_meta") {
		if strings.Contains(row[3], "Rcnry") {
			t.Errorf("nf3_action_meta %s value: %q, want the literal name %q replaced", row[0], row[3], names[i])
		}
		if strings.Contains(row[5], "Rcnry") {
			t.Errorf("nf3_action_meta %s meta_value: %q, want the literal name %q replaced", row[0], row[5], names[i])
		}
	}
}
