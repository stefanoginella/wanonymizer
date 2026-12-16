package main

import (
	"bytes"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/testutil"
)

// plantedLocal is a valid local file whose entries are planted beside a
// load error of the committed file: none may be on stderr.
const plantedLocal = "format: 1\nalways:\n  - Plantedalways\nnever:\n  - planted never phrase\n"

// The forms of a load error's file and line (M-006.AC-07): the line is
// required, optional, or absent.
const (
	withLine = iota
	anyLine
	noLine
)

// configLoadFails runs anonymize on the fixture with --config cfg, -o,
// and --report, and checks that the run stops before any output: exit 1,
// nothing on stdout, no -o or --report file (and no other file) in the
// output folder, and one stderr line "wanonymizer: <file>:<line>: <reason>",
// or "wanonymizer: <file>: <reason>", as form says; line, when not 0, is
// the line that it must name. No word that holds "planted", which marks
// every entry of the local files of these tests, may be on stderr.
func configLoadFails(t *testing.T, cfg, file string, form, line int) {
	t.Helper()
	outDir := t.TempDir()
	dump := writeFile(t, t.TempDir(), "site.sql", readTestdata(t, configFixture))
	out, rep := filepath.Join(outDir, "out.sql"), filepath.Join(outDir, "report.json")
	r := runCLI(t, []string{"anonymize", "--config", cfg, "-o", out, "--report", rep, dump}, nil, testutil.SeededReader("config error"))
	mustExit(t, r, 1)
	if len(r.stdout) != 0 {
		t.Errorf("a failed config load wrote %d bytes on stdout", len(r.stdout))
	}
	if entries, err := os.ReadDir(outDir); err != nil || len(entries) != 0 {
		t.Errorf("a failed config load left files in the output folder: %v %v", entries, err)
	}
	prefix := "^wanonymizer: " + regexp.QuoteMeta(file)
	pattern := map[int]string{
		withLine: prefix + `:([0-9]+): \S[^\n]*\n$`,
		anyLine:  prefix + `(?::([0-9]+))?: \S[^\n]*\n$`,
		noLine:   prefix + `: \S[^\n]*\n$`,
	}[form]
	m := regexp.MustCompile(pattern).FindSubmatch(r.stderr)
	switch {
	case m == nil:
		t.Errorf("stderr %q is not one line of the form %s", r.stderr, pattern)
	case line > 0 && string(m[1]) != strconv.Itoa(line):
		t.Errorf("stderr %q names line %s, want line %d", r.stderr, m[1], line)
	}
	if bytes.Contains(bytes.ToLower(r.stderr), []byte("planted")) {
		t.Errorf("stderr holds an entry of the local file: %q", r.stderr)
	}
}

// M-006.AC-07 (risk: an original in a log or error), and the load cases
// of M-006.AC-03 (D-01): a committed file or a local file that fails to
// load stops the run with exit 1, no output written, and one line that
// names the file, with its line where the file has one; no entry of the
// local file is on stderr, neither beside an error of the committed file
// nor in an error of the local file itself.
func TestAConfigThatFailsToLoadStopsTheRunBeforeAnyOutput(t *testing.T) {
	for _, c := range []struct {
		name             string
		committed, local string // "" for no file
		inLocal          bool   // the error is the local file's
		form, line       int
	}{
		{name: "committed: unreadable YAML", committed: "format: 1\ntables:\n  - suffix: [acme_log\n", local: plantedLocal, form: withLine},
		{name: "committed: unknown key", committed: "format: 1\ntables:\n  - suffix: acme_log\n    acton: keep\n", local: plantedLocal, form: withLine, line: 4},
		{name: "committed: unknown rule", committed: "format: 1\ntables:\n  - suffix: acme_orders\n    match: [id]\n    columns:\n      id: scramble\n", local: plantedLocal, form: anyLine},
		{name: "committed: format 2", committed: "format: 2\n", local: plantedLocal, form: anyLine},
		{name: "committed: unknown action", committed: "format: 1\ntables:\n  - suffix: acme_log\n    action: shred\n", local: plantedLocal, form: anyLine},
		{name: "local: unreadable YAML", committed: "format: 1\n", local: "format: 1\nalways:\n  - Plantedalways\n  - [Plantedbroken\n", inLocal: true, form: withLine},
		{name: "local: unknown key", committed: "format: 1\n", local: "format: 1\nalways:\n  - Plantedalways\nalwayz:\n  - Plantedtypo\n", inLocal: true, form: withLine, line: 4},
		{name: "local: format 2", committed: "format: 1\n", local: "format: 2\nalways:\n  - Plantedalways\n", inLocal: true, form: anyLine},
		{name: "local: an entry in both lists", committed: "format: 1\n", local: "format: 1\nalways:\n  - Plantedalways\n  - Planted Shared\nnever:\n  - planted shared\n", inLocal: true, form: withLine},
		{name: "local: an empty entry", committed: "format: 1\n", local: "format: 1\nalways:\n  - Plantedalways\n  - \"\"\n", inLocal: true, form: anyLine},
	} {
		t.Run(c.name, func(t *testing.T) {
			dir := t.TempDir()
			cfg := writeFile(t, dir, "wanonymizer.yaml", []byte(c.committed))
			file := cfg
			if c.local != "" {
				local := writeFile(t, dir, "wanonymizer.local.yaml", []byte(c.local))
				if c.inLocal {
					file = local
				}
			}
			configLoadFails(t, cfg, file, c.form, c.line)
		})
	}

	t.Run("a missing --config file", func(t *testing.T) {
		cfg := filepath.Join(t.TempDir(), "wanonymizer.yaml")
		configLoadFails(t, cfg, cfg, noLine, 0)
	})
}

// M-006.AC-03, D-01: a table with keep takes no column rule and one with
// empty no key rule, so a config that gives one fails to load as AC-07
// says, while the same file without the action line loads.
func TestAKeepOrEmptyTableWithRulesFailsToLoad(t *testing.T) {
	for _, c := range []struct{ name, committed, action string }{
		{"keep with a column rule",
			"format: 1\ntables:\n  - suffix: acme_log\nACTION    match: [message]\n    columns:\n      id: keep\n      message: empty\n",
			"    action: keep\n"},
		{"empty with a key rule",
			"format: 1\ntables:\n  - suffix: acme_cache\nACTION    match: [cache_key, cache_value]\n    columns:\n      cache_key: keep\n    keys:\n      key: cache_key\n      value: cache_value\n      rules:\n        acme_rates: keep\n",
			"    action: empty\n"},
	} {
		t.Run(c.name, func(t *testing.T) {
			dir := t.TempDir()
			cfg := writeFile(t, dir, "wanonymizer.yaml", []byte(strings.Replace(c.committed, "ACTION", c.action, 1)))
			writeFile(t, dir, "wanonymizer.local.yaml", []byte(plantedLocal))
			configLoadFails(t, cfg, cfg, anyLine, 0)

			without := writeFile(t, t.TempDir(), "wanonymizer.yaml", []byte(strings.Replace(c.committed, "ACTION", "", 1)))
			r := runCLI(t, []string{"anonymize", "--config", without}, bytes.NewReader(readTestdata(t, configFixture)), testutil.SeededReader("no action"))
			mustExit(t, r, 0)
		})
	}
}

// M-006.AC-07, D-05: a committed file without a local file beside it
// loads, with no lists, and the report names the committed file alone; a
// committed file that names no table is valid.
func TestAConfigWithoutALocalFileLoads(t *testing.T) {
	cfg := writeFile(t, t.TempDir(), "wanonymizer.yaml", []byte("format: 1\n"))
	r, rep := wooRun(t, readTestdata(t, configFixture), testutil.Realistic, testutil.FileInput, "no local", "--config", cfg)
	mustExit(t, r, 0)
	j := decodeReport(t, rep)
	if len(j.ConfigFiles) != 1 || j.ConfigFiles[0] != cfg {
		t.Errorf("config_files %q, want the committed file alone %q", j.ConfigFiles, cfg)
	}
	if j.AlwaysReplaced == nil || *j.AlwaysReplaced != 0 || j.NeverKept == nil || *j.NeverKept != 0 {
		t.Errorf("always_replaced %v and never_kept %v, want 0 and 0 without a local file", j.AlwaysReplaced, j.NeverKept)
	}
	if blogname := keyValues(t, r.stdout, "wp_options", 1, 2)["blogname"]; blogname != "Zorblex Shop" {
		t.Errorf("blogname %q: without a local file no always entry applies", blogname)
	}
}

// M-006.AC-07 (risk: an original in a log or error): a run with both
// lists, whose stdout keeps the never entries by design, writes no entry
// of the local file on stderr or in the --report JSON, as a FILE and on
// stdin.
func TestNoListEntryReachesStderrOrTheReport(t *testing.T) {
	entries := append(append([]string(nil), alwaysEntries...), neverEntries...)
	for _, input := range []string{testutil.FileInput, testutil.StdinInput} {
		t.Run(input, func(t *testing.T) {
			r, rep := wooRun(t, readTestdata(t, configFixture), testutil.Realistic, input, "lists "+input, "--config", fixtureConfig)
			mustExit(t, r, 0)
			assertNoListWord(t, "stderr", r.stderr, entries)
			assertNoListWord(t, "the --report JSON", rep, entries)
		})
	}
}

// M-006.AC-07, M-002 D-02: -o naming the committed file or --report
// naming the local file is a usage error, exit 2, and the file stays as
// it is.
func TestAnOutputThatNamesAConfigFileIsAUsageError(t *testing.T) {
	dump := writeFile(t, t.TempDir(), "site.sql", readTestdata(t, configFixture))
	for _, flag := range []string{"-o", "--report"} {
		t.Run(flag, func(t *testing.T) {
			cfg := configCopy(t, true)
			target := cfg
			if flag == "--report" {
				target = filepath.Join(filepath.Dir(cfg), "wanonymizer.local.yaml")
			}
			before := readFile(t, target)
			r := runCLI(t, []string{"anonymize", "--config", cfg, flag, target, dump}, nil, testutil.SeededReader("usage"))
			mustExit(t, r, 2)
			if !bytes.Equal(readFile(t, target), before) {
				t.Errorf("%s %s changed the config file", flag, target)
			}
		})
	}
}
