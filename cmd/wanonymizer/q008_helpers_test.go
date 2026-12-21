package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"regexp"
	"strings"
	"testing"
)

// q008Modes are the runs that Q-008 names: a default and a --strict one.
var q008Modes = []struct {
	name  string
	extra []string
}{{"default", nil}, {"strict", []string{"--strict"}}}

// reQ008Canary finds the marker of a value that is no choice of its
// field in a Q-008 dump: each such value holds one of its own, unless it
// is a choice of another field or a part of a choice.
var reQ008Canary = regexp.MustCompile(`Rcnry-[a-z]+`)

// assertNoQ008Canary fails when a marker of the dump (reQ008Canary) is
// in the output, stderr, or the --report JSON of its run.
func assertNoQ008Canary(t *testing.T, dump []byte, r result, raw []byte) {
	t.Helper()
	canaries := map[string]bool{}
	for _, c := range reQ008Canary.FindAll(dump, -1) {
		canaries[string(c)] = true
	}
	if len(canaries) == 0 {
		t.Fatal("the dump holds no canary")
	}
	for _, out := range []struct {
		what string
		b    []byte
	}{{"the output", r.stdout}, {"stderr", r.stderr}, {"the --report JSON", raw}} {
		for _, c := range sortedKeys(canaries) {
			if bytes.Contains(out.b, []byte(c)) {
				t.Errorf("%s holds the typed value of %q", out.what, c)
			}
		}
	}
}

// checkQ008Value checks one entry value of the output: got is orig byte
// for byte when it is kept, else filler of its byte length.
func checkQ008Value(t *testing.T, where, got, orig string, kept bool) {
	t.Helper()
	switch {
	case kept && got != orig:
		t.Errorf("%s (a choice): %q, want it kept as %q", where, got, orig)
	case !kept && !isFillerOf(got, orig):
		t.Errorf("%s (no choice of its field): %q, want filler of %d bytes", where, got, len(orig))
	}
}

// q008PHPList is vals as PHP's serialize() writes a list of strings.
func q008PHPList(vals ...string) string {
	var b strings.Builder
	fmt.Fprintf(&b, "a:%d:{", len(vals))
	for i, v := range vals {
		fmt.Fprintf(&b, "i:%d;%s", i, phpStr(v))
	}
	b.WriteString("}")
	return b.String()
}

// checkQ008PHPList checks each element of a list of the output that PHP
// serialized (checkQ008Value): the list must still read as PHP reads it.
func checkQ008PHPList(t *testing.T, where, got string, orig []string, kept []bool) {
	t.Helper()
	v, err := readPHP(got)
	if err != nil || v.kind != 'a' || len(v.vals) != len(orig) {
		t.Errorf("%s: %q does not read as a PHP list of %d strings (%v)", where, got, len(orig), err)
		return
	}
	for i, o := range orig {
		checkQ008Value(t, fmt.Sprintf("%s, element %d", where, i), v.vals[i].str, o, kept[i])
	}
}

// q008JSON is v as JSON text with & as it is, as PHP's json_encode()
// writes it.
func q008JSON(t *testing.T, v any) string {
	t.Helper()
	var b bytes.Buffer
	enc := json.NewEncoder(&b)
	enc.SetEscapeHTML(false)
	if err := enc.Encode(v); err != nil {
		t.Fatal(err)
	}
	return strings.TrimSuffix(b.String(), "\n")
}

// q008Latin1Dump returns a dump that declares SET NAMES latin1, of the
// tables of the forms fixture with the rows given, by table.
func q008Latin1Dump(t *testing.T, tables [][2]string) []byte {
	t.Helper()
	golden := readTestdata(t, formsFixture+".sql")
	var b strings.Builder
	b.WriteString("SET NAMES latin1;\n")
	for _, tr := range tables {
		b.WriteString(createTableOf(t, golden, tr[0]) + "INSERT INTO `" + tr[0] + "` VALUES " + tr[1] + ";\n")
	}
	return []byte(b.String())
}
