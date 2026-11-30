package main

import (
	"bytes"
	"compress/gzip"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"testing"
)

// The canary markers of the fixtures (glossary: canary value). Every
// value that the test must never see again carries one of them.
const (
	// ruledCanary marks each original value of a users column that a
	// rule replaces or empties (M-002 D-10).
	ruledCanary = "rcnry"
	// keptCanary marks the values of the users columns that the pack
	// does not name: they stay in the dump (D-09), never in a report.
	keptCanary = "kcnry"
	// removedCanary marks the rows of the tables without a rule.
	removedCanary = "xcnry"
)

// The column classes of every users table (D-10), as both reports list
// them (AC-03).
var (
	replacedColumns = []string{"user_login", "user_nicename", "user_email", "user_url", "display_name", "user_pass"}
	emptiedColumns  = []string{"user_activation_key"}
	keptColumns     = []string{"ID", "user_registered", "user_status"}
	multisiteKept   = []string{"spam", "deleted"}
)

type usersTable struct {
	name       string
	rows       int
	multisite  bool     // has the spam and deleted columns
	notChecked []string // the columns that the pack does not name (D-09)
}

type tableWithoutRule struct {
	name        string
	rowsRemoved int
}

// fixture is one synthetic dump in testdata/, written by hand from
// R-003: <name>.sql is the input, <name>.want.sql the expected template
// of the default run (D-12).
type fixture struct {
	name string
	// secondMember is where the gzip input starts its second gzip
	// member (UpdraftPlus); empty for one member.
	secondMember string
	users        []usersTable
	withoutRule  []tableWithoutRule
}

// fixtures holds one dump per input of D-06. Each has a second users
// table with another prefix, a plugin column in one users table, and a
// table without a rule.
var fixtures = []fixture{
	{
		// mysqldump 8.4: _binary, LOCK TABLES, DISABLE KEYS, a trigger in
		// DELIMITER ;;, -- Dump completed; a kept value with every escape;
		// an empty and a NULL user_url; a login in both users tables with
		// two emails; one email in two rows in different case.
		name: "mysqldump-8.4",
		users: []usersTable{
			{name: "wp2_users", rows: 3},
			{name: "wp_users", rows: 4, notChecked: []string{"acme_note"}},
		},
		withoutRule: []tableWithoutRule{{name: "wp_acme_visits", rowsRemoved: 3}},
	},
	{
		// mariadb-dump 11.8: the sandbox line, a 0x... BIT, multisite
		// columns, an empty user_email, a users-named table without the
		// core columns.
		name: "mariadb-dump-11.8",
		users: []usersTable{
			{name: "blog_users", rows: 2},
			{name: "wp_users", rows: 3, multisite: true, notChecked: []string{"acme_flags"}},
		},
		withoutRule: []tableWithoutRule{{name: "wp_acme_users", rowsRemoved: 2}},
	},
	{
		// phpMyAdmin 5.2: column lists, one row per line, b'...',
		// START TRANSACTION and COMMIT, CRLF line ends.
		name: "phpmyadmin-5.2",
		users: []usersTable{
			{name: "site2_users", rows: 2},
			{name: "wp_users", rows: 3, notChecked: []string{"acme_bits"}},
		},
		withoutRule: []tableWithoutRule{{name: "wp_acme_log", rowsRemoved: 4}},
	},
	{
		// Adminer: tabs between values, X'...', INSERT+UPDATE with
		// col = VALUES(col), a trigger in DELIMITER ;;.
		name: "adminer-6.3",
		users: []usersTable{
			{name: "shop_users", rows: 2},
			{name: "wp_users", rows: 3, notChecked: []string{"acme_token"}},
		},
		withoutRule: []tableWithoutRule{{name: "wp_acme_queue", rowsRemoved: 2}},
	},
	{
		// UpdraftPlus: # comments, " ;", two gzip members.
		name:         "updraftplus-1.26",
		secondMember: "# Table: `wp_acme_stats`",
		users: []usersTable{
			{name: "wp_users", rows: 3, notChecked: []string{"acme_avatar"}},
			{name: "old_users", rows: 2},
		},
		withoutRule: []tableWithoutRule{{name: "wp_acme_stats", rowsRemoved: 2}},
	},
	{
		// REPLACE INTO and INSERT IGNORE, latin1 with high bytes, and
		// shorter declared lengths in wp_users.
		name: "mysqldump-replace-latin1",
		users: []usersTable{
			{name: "wp_users", rows: 3, notChecked: []string{"acme_city"}},
			{name: "wpx_users", rows: 2},
		},
		withoutRule: []tableWithoutRule{{name: "wp_acme_cache", rowsRemoved: 2}},
	},
}

// result is what one run of the CLI gave.
type result struct {
	code   int
	stdout []byte
	stderr []byte
}

// runCLI calls run as main does, with args as os.Args[1:], and returns
// its exit code and output. A nil stdin reads as empty.
func runCLI(t *testing.T, args []string, stdin, random io.Reader) result {
	t.Helper()
	if stdin == nil {
		stdin = bytes.NewReader(nil)
	}
	var stdout, stderr bytes.Buffer
	code := run(args, stdin, &stdout, &stderr, random)
	return result{code: code, stdout: stdout.Bytes(), stderr: stderr.Bytes()}
}

func mustExit(t *testing.T, r result, code int) {
	t.Helper()
	if r.code != code {
		t.Fatalf("exit code %d, want %d; stderr:\n%s", r.code, code, r.stderr)
	}
}

func readTestdata(t *testing.T, name string) []byte {
	t.Helper()
	b, err := os.ReadFile(filepath.Join("testdata", name)) //nolint:gosec // G304: a fixture of testdata/
	if err != nil {
		t.Fatal(err)
	}
	return b
}

func writeFile(t *testing.T, dir, name string, data []byte) string {
	t.Helper()
	path := filepath.Join(dir, name)
	if err := os.WriteFile(path, data, 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

func readFile(t *testing.T, path string) []byte {
	t.Helper()
	b, err := os.ReadFile(path) //nolint:gosec // G304: a file that the test itself wrote or named
	if err != nil {
		t.Fatal(err)
	}
	return b
}

// gzipMembers compresses data as one gzip member, or as two when split
// names the text at which the second one starts.
func gzipMembers(t *testing.T, data []byte, split string) []byte {
	t.Helper()
	parts := [][]byte{data}
	if split != "" {
		i := bytes.Index(data, []byte(split))
		if i <= 0 {
			t.Fatalf("gzip split %q is not inside the dump", split)
		}
		parts = [][]byte{data[:i], data[i:]}
	}
	var buf bytes.Buffer
	for _, p := range parts {
		zw := gzip.NewWriter(&buf)
		if _, err := zw.Write(p); err != nil {
			t.Fatal(err)
		}
		if err := zw.Close(); err != nil {
			t.Fatal(err)
		}
	}
	return buf.Bytes()
}

// assertNoCanary fails when b holds one of the canary markers, in any
// case.
func assertNoCanary(t *testing.T, what string, b []byte, canaries ...string) {
	t.Helper()
	lower := bytes.ToLower(b)
	for _, c := range canaries {
		if i := bytes.Index(lower, []byte(c)); i >= 0 {
			start := max(0, i-40)
			end := min(len(b), i+40)
			t.Errorf("%s holds the canary %q: %q", what, c, b[start:end])
		}
	}
}

// assertNoValue fails when b holds one of the values.
func assertNoValue(t *testing.T, what string, b []byte, values []string) {
	t.Helper()
	for _, v := range values {
		if bytes.Contains(b, []byte(v)) {
			t.Errorf("%s holds the dump value %q", what, v)
		}
	}
}

var reDateValue = regexp.MustCompile(`'([0-9]{4}-[0-9]{2}-[0-9]{2} [0-9]{2}:[0-9]{2}:[0-9]{2})'`)

// dateValues returns the quoted datetime values of a dump, its zero
// default left out: the user_registered values and the dates of the
// rows without a rule.
func dateValues(dump []byte) []string {
	var out []string
	for _, m := range reDateValue.FindAllSubmatch(dump, -1) {
		if v := string(m[1]); !strings.HasPrefix(v, "0000") {
			out = append(out, v)
		}
	}
	return out
}

// assertSameBytes fails when got differs from want, and names the first
// byte that differs.
func assertSameBytes(t *testing.T, what string, want, got []byte) {
	t.Helper()
	if bytes.Equal(want, got) {
		return
	}
	i := 0
	for i < len(want) && i < len(got) && want[i] == got[i] {
		i++
	}
	t.Errorf("%s: output differs from the first run at byte %d (line %d), %d bytes vs %d:\nfirst %q\nthis  %q",
		what, i, bytes.Count(want[:i], []byte("\n"))+1, len(want), len(got),
		want[i:min(len(want), i+80)], got[i:min(len(got), i+80)])
}

// jsonReport is the --report JSON of M-002 D-13, with the keys that
// M-003 adds under "format": 1 (AC-07): ruled_tables, key_tables, and
// unreadable_values.
type jsonReport struct {
	Format            int                    `json:"format"`
	Version           string                 `json:"version"`
	Style             string                 `json:"style"`
	UsersTables       []jsonUsersTable       `json:"users_tables"`
	RuledTables       []jsonUsersTable       `json:"ruled_tables"`
	KeyTables         []jsonKeyTable         `json:"key_tables"`
	UnreadableValues  []jsonUnreadable       `json:"unreadable_values"`
	TablesWithoutRule []jsonTableWithoutRule `json:"tables_without_rule"`
	NotChecked        []string               `json:"not_checked"`
}

// jsonKeyTable is a table of keys (usermeta, options, postmeta, ...):
// its rows, and how many of them a run kept (a keep rule), rewrote (a
// rule that replaces, empties, or rewrites inside the value, an empty
// or NULL value included), removed by a remove rule (M-003 D-08), and
// removed without a rule. keys_without_rule names each key without a
// rule as D-12 shows it, with its rows; other_keys_without_rule counts
// the keys that D-12 does not name.
type jsonKeyTable struct {
	Name                   string           `json:"name"`
	Rows                   int              `json:"rows"`
	RowsKept               int              `json:"rows_kept"`
	RowsRewritten          int              `json:"rows_rewritten"`
	RowsRemovedByRule      int              `json:"rows_removed_by_rule"`
	RowsRemovedWithoutRule int              `json:"rows_removed_without_rule"`
	KeysWithoutRule        []jsonKeyCount   `json:"keys_without_rule"`
	OtherKeysWithoutRule   jsonOtherKeyRows `json:"other_keys_without_rule"`
}

type jsonKeyCount struct {
	Name string `json:"name"`
	Rows int    `json:"rows"`
}

type jsonOtherKeyRows struct {
	Keys int `json:"keys"`
	Rows int `json:"rows"`
}

// jsonUnreadable counts the values of one table and key that a rule
// rewrites inside and that could not be read, so were emptied (D-05).
type jsonUnreadable struct {
	Table  string `json:"table"`
	Key    string `json:"key"`
	Values int    `json:"values"`
}

type jsonUsersTable struct {
	Name       string   `json:"name"`
	Rows       int      `json:"rows"`
	Replaced   []string `json:"replaced"`
	Emptied    []string `json:"emptied"`
	Kept       []string `json:"kept"`
	NotChecked []string `json:"not_checked"`
}

type jsonTableWithoutRule struct {
	Name        string `json:"name"`
	RowsRemoved int    `json:"rows_removed"`
}

// decodeReport decodes the --report file with the keys of D-13 and of
// M-003.AC-07 only.
func decodeReport(t *testing.T, data []byte) jsonReport {
	t.Helper()
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.DisallowUnknownFields()
	var r jsonReport
	if err := dec.Decode(&r); err != nil {
		t.Fatalf("the --report file is not the JSON of D-13: %v\n%s", err, data)
	}
	if dec.More() {
		t.Fatalf("the --report file holds more than one JSON value:\n%s", data)
	}
	return r
}

func keptOf(u usersTable) []string {
	kept := append([]string(nil), keptColumns...)
	if u.multisite {
		kept = append(kept, multisiteKept...)
	}
	return kept
}

// sameSet reports whether a and b hold the same strings, in any order.
func sameSet(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	x := append([]string(nil), a...)
	y := append([]string(nil), b...)
	sort.Strings(x)
	sort.Strings(y)
	for i := range x {
		if x[i] != y[i] {
			return false
		}
	}
	return true
}

// word matches s as a whole identifier or number.
func word(s string) *regexp.Regexp {
	return regexp.MustCompile(`(^|[^0-9A-Za-z_])` + regexp.QuoteMeta(s) + `([^0-9A-Za-z_]|$)`)
}

// versionOf returns the version that wanonymizer --version prints.
func versionOf(t *testing.T) string {
	t.Helper()
	r := runCLI(t, []string{"--version"}, nil, nil)
	mustExit(t, r, 0)
	v, ok := strings.CutPrefix(string(r.stdout), "wanonymizer ")
	if !ok || !strings.HasSuffix(v, "\n") {
		t.Fatalf("--version printed %q", r.stdout)
	}
	return strings.TrimSuffix(v, "\n")
}

func styleFlag(style string) []string {
	if style == "synthetic" {
		return []string{"--style", "synthetic"}
	}
	return nil
}

func describe(args []string) string {
	return fmt.Sprintf("wanonymizer %s", strings.Join(args, " "))
}
