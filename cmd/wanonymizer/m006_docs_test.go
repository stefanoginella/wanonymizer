package main

import (
	"bytes"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/testutil"
)

// packFormatKeys are the keys of the pack format, format 1, that the
// committed config file shares (M-003 D-06, M-005, packs.go), with the
// whole-table choice of M-006 D-01; localFileKeys are the keys of the
// local file (D-06, D-08).
var (
	packFormatKeys = []string{
		"format", "tables", "suffix", "match", "columns", "user", "order", "customer",
		"address", "country", "country-state", "state", "city", "postcode",
		"keys", "key", "value", "rules", "serialized", "json", "else",
		"when", "column", "locations", "role", "id", "code", "type", "action",
	}
	localFileKeys = []string{"format", "always", "never"}
)

// reYAMLExample is a fenced YAML block of the docs whose info string names
// the file it is: ```yaml wanonymizer.yaml or ```yaml wanonymizer.local.yaml.
var reYAMLExample = regexp.MustCompile("(?ms)^```ya?ml[ \t]+([^\\s`]+\\.ya?ml)[ \t]*\n(.*?)^```[ \t]*$")

// readDoc reads a file of the repository by its path from the root.
func readDoc(t *testing.T, path ...string) string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(append([]string{"..", ".."}, path...)...))
	if err != nil {
		t.Fatalf("%v", err)
	}
	return string(b)
}

// M-006.AC-08, D-04, D-09: docs/packs.md documents every key of the pack
// format and of the local file (as `key` or key:), gives the .gitignore
// line *.local.yaml on a line of its own, and each fenced YAML example
// marked as a config or a local file by its file name loads with
// --config (a local file beside a committed file that names no table);
// the README links to docs/packs.md, and anonymize --help names --config.
func TestThePackDocsDocumentEveryKeyAndTheirExamplesLoad(t *testing.T) {
	docs := readDoc(t, "docs", "packs.md")
	for _, key := range append(append([]string(nil), packFormatKeys...), localFileKeys...) {
		if !strings.Contains(docs, "`"+key+"`") && !regexp.MustCompile(`(?m)^\s*-?\s*`+regexp.QuoteMeta(key)+`:`).MatchString(docs) {
			t.Errorf("docs/packs.md does not document the key %s", key)
		}
	}
	if !regexp.MustCompile(`(?m)^\s*\*\.local\.yaml\s*$`).MatchString(docs) {
		t.Errorf("docs/packs.md has no line *.local.yaml for .gitignore")
	}

	dump := readTestdata(t, configFixture)
	var configs, locals int
	for _, m := range reYAMLExample.FindAllStringSubmatch(docs, -1) {
		name, body := m[1], m[2]
		dir := t.TempDir()
		cfg := filepath.Join(dir, "wanonymizer.yaml")
		if strings.Contains(name, ".local.") {
			locals++
			writeFile(t, dir, "wanonymizer.yaml", []byte("format: 1\n"))
			writeFile(t, dir, "wanonymizer.local.yaml", []byte(body))
		} else {
			configs++
			writeFile(t, dir, "wanonymizer.yaml", []byte(body))
		}
		r := runCLI(t, []string{"anonymize", "--config", cfg}, bytes.NewReader(dump), testutil.SeededReader("docs example"))
		if r.code != 0 {
			t.Errorf("the example %s of docs/packs.md does not load with --config: exit %d, stderr %s\n%s", name, r.code, r.stderr, body)
		}
	}
	if configs == 0 || locals == 0 {
		t.Errorf("docs/packs.md has %d config and %d local file examples marked by their file name, want one of each at least", configs, locals)
	}

	if !regexp.MustCompile(`\]\(docs/packs\.md(#[^)]*)?\)`).MatchString(readDoc(t, "README.md")) {
		t.Errorf("README.md does not link to docs/packs.md")
	}
	help := runCLI(t, []string{"anonymize", "--help"}, nil, nil)
	mustExit(t, help, 0)
	if !bytes.Contains(help.stdout, []byte("--config")) {
		t.Errorf("anonymize --help does not name --config:\n%s", help.stdout)
	}
}
