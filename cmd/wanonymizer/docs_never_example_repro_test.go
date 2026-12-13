package main

import (
	"bufio"
	"bytes"
	"strconv"
	"strings"
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/testutil"
)

// F-30, M-006.AC-08: each email, phone number, or IP address of a never
// list in the local file examples of docs/packs.md is one that the sweep
// replaces, so that the example shows what the list keeps: a run without
// the list, on a table without a rule that holds each one, writes none of
// them.
func TestReproDocsNeverExamplesAreValuesTheSweepReplaces(t *testing.T) {
	docs := readDoc(t, "docs", "packs.md")
	var entries []string
	for _, m := range reYAMLExample.FindAllStringSubmatch(docs, -1) {
		if !strings.Contains(m[1], ".local.") {
			continue
		}
		in := false
		sc := bufio.NewScanner(strings.NewReader(m[2]))
		for sc.Scan() {
			line := sc.Text()
			switch {
			case !strings.HasPrefix(line, " "):
				in = strings.TrimSpace(line) == "never:"
			case in:
				e := strings.Trim(strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(line), "-")), `"'`)
				if strings.ContainsAny(e, "@0123456789") {
					entries = append(entries, e)
				}
			}
		}
	}
	if len(entries) == 0 {
		t.Fatal("docs/packs.md has no never entry with an email, a phone number, or an IP address")
	}
	var rows []string
	for i, e := range entries {
		rows = append(rows, "("+strconv.Itoa(i+1)+",'"+e+"')")
	}
	dump := stopHeader + "CREATE TABLE `wp_acme_docs` (`id` int, `note` text);\n" +
		"INSERT INTO `wp_acme_docs` VALUES " + strings.Join(rows, ",") + ";\n"
	r := runCLI(t, []string{"anonymize"}, strings.NewReader(dump), testutil.SeededReader("docs never"))
	mustExit(t, r, 0)
	for _, e := range entries {
		if bytes.Contains(r.stdout, []byte(e)) {
			t.Errorf("the sweep keeps the never example %q of docs/packs.md without the list: it shows no effect", e)
		}
	}
}
