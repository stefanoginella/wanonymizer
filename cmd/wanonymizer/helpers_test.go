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
	"slices"
	"sort"
	"strconv"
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
	// removedCanary marks the rows that a rule removes, and the rows of
	// the tables and keys without a rule, which M-004 keeps and sweeps
	// (D-01) and --strict removes (D-02).
	removedCanary = "xcnry"
	// sweptCanary marks the values that a detector of the sweep must
	// replace, empty, or cut out (M-004): emails, tokens, and name-hinted
	// values. Phone numbers and IP addresses hold no marker: tests name
	// them in sweptValues.
	sweptCanary = "scnry"
)

// sweptValues are the phone numbers and public IP addresses of the core
// fixtures, which the sweep replaces: none may be in the output or a
// report.
var sweptValues = []string{
	"+39 312 345 6789", "020 7946 0123", "0044 20 7946 0123", "+44 20 7946 0123", "312 345 6789",
	"(201) 555-0123", "+1 201-555-0123", "5550100",
	"93.184.216.34", "2a00:1450:4001:82a::200e", "151.101.1.69", "8.8.4.4",
}

// fixtureTokens are the keys of the token markers of the fixtures: each
// marker is replaced by a synthetic key of its provider's shape (M-004
// D-08, D-11) when a test reads the fixture, so that no whole key sits
// in the repository.
var fixtureTokens = map[string]string{
	"@@token-stripe@@": "sk_" + "test_" + "FakeScnryEq9K1lT2VNjfYGvf0ho82ReC",
	"@@token-github@@": "ghp_" + "FakeScnrymvK9Q6A7QEWqayCOv4cxGjEXw1n",
	"@@token-aws@@":    "AKIA" + "SCNRYFAKEQD2U3BP",
}

// The column classes of every users table (D-10), as both reports list
// them (M-004.AC-07).
var (
	replacedColumns = []string{"user_login", "user_nicename", "user_email", "user_url", "display_name", "user_pass"}
	emptiedColumns  = []string{"user_activation_key"}
	keptColumns     = []string{"ID", "user_registered", "user_status"}
	multisiteKept   = []string{"spam", "deleted"}
)

type usersTable struct {
	name      string
	rows      int
	multisite bool     // has the spam and deleted columns
	swept     []string // the columns that the pack does not name: swept (M-004 D-01, D-12)
	// changed is what the sweep changed in each swept column, by
	// detector; a column that it does not list is not pinned.
	changed map[string]jsonCounts
}

// tableWithoutRule is a table that no pack names: in the default mode
// its rows rows are kept and swept (M-004 D-01); with --strict they are
// removed (D-02).
type tableWithoutRule struct {
	name string
	rows int
	// changed is what the sweep changed in its rows, by detector; nil
	// when no AC pins it (a column whose name a hint may hold).
	changed *jsonCounts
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
			{name: "wp_users", rows: 4, swept: []string{"acme_note"}, changed: map[string]jsonCounts{"acme_note": {}}},
		},
		withoutRule: []tableWithoutRule{{name: "wp_acme_visits", rows: 3, changed: &jsonCounts{NameHint: 3}}},
	},
	{
		// mariadb-dump 11.8: the sandbox line, a 0x... BIT, multisite
		// columns, an empty user_email, a users-named table without the
		// core columns.
		name: "mariadb-dump-11.8",
		users: []usersTable{
			{name: "blog_users", rows: 2},
			{name: "wp_users", rows: 3, multisite: true, swept: []string{"acme_flags"}, changed: map[string]jsonCounts{"acme_flags": {}}},
		},
		withoutRule: []tableWithoutRule{{name: "wp_acme_users", rows: 2, changed: &jsonCounts{NameHint: 2}}},
	},
	{
		// phpMyAdmin 5.2: column lists, one row per line, b'...',
		// START TRANSACTION and COMMIT, CRLF line ends.
		name: "phpmyadmin-5.2",
		users: []usersTable{
			{name: "site2_users", rows: 2},
			{name: "wp_users", rows: 3, swept: []string{"acme_bits"}, changed: map[string]jsonCounts{"acme_bits": {}}},
		},
		withoutRule: []tableWithoutRule{{name: "wp_acme_log", rows: 4, changed: &jsonCounts{}}},
	},
	{
		// Adminer: tabs between values, X'...', INSERT+UPDATE with
		// col = VALUES(col), a trigger in DELIMITER ;;.
		name: "adminer-6.3",
		users: []usersTable{
			{name: "shop_users", rows: 2},
			{name: "wp_users", rows: 3, swept: []string{"acme_token"}, changed: map[string]jsonCounts{"acme_token": {NameHint: 1}}},
		},
		withoutRule: []tableWithoutRule{{name: "wp_acme_queue", rows: 2, changed: &jsonCounts{}}},
	},
	{
		// UpdraftPlus: # comments, " ;", two gzip members.
		name:         "updraftplus-1.26",
		secondMember: "# Table: `wp_acme_stats`",
		users: []usersTable{
			{name: "wp_users", rows: 3, swept: []string{"acme_avatar"}, changed: map[string]jsonCounts{"acme_avatar": {}}},
			{name: "old_users", rows: 2},
		},
		withoutRule: []tableWithoutRule{{name: "wp_acme_stats", rows: 2, changed: &jsonCounts{NameHint: 2}}},
	},
	{
		// REPLACE INTO and INSERT IGNORE, latin1 with high bytes, and
		// shorter declared lengths in wp_users.
		name: "mysqldump-replace-latin1",
		users: []usersTable{
			{name: "wp_users", rows: 3, swept: []string{"acme_city"}, changed: map[string]jsonCounts{"acme_city": {NameHint: 2}}},
			{name: "wpx_users", rows: 2},
		},
		// cache_key and cache_value hold no name hint: key alone is no
		// word of the list (M-004 D-04 names an API key).
		withoutRule: []tableWithoutRule{{name: "wp_acme_cache", rows: 2, changed: &jsonCounts{}}},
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

// runDump runs the command line args with dump as its FILE, named after
// args: anonymize reads a dump only from a regular file (M-011).
func runDump(t *testing.T, args []string, dump []byte, random io.Reader) result {
	t.Helper()
	return runCLI(t, append(slices.Clone(args), dumpFile(t, dump)), nil, random)
}

// dumpFile writes dump to dump.sql in a new temporary folder and returns
// its path.
func dumpFile(t *testing.T, dump []byte) string {
	t.Helper()
	return writeFile(t, t.TempDir(), "dump.sql", dump)
}

// readerFile writes what r gives, a generated dump, to dump.sql in a new
// temporary folder and returns its path.
func readerFile(t *testing.T, r io.Reader) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "dump.sql")
	f, err := os.Create(path) //nolint:gosec // G304: a file of the test's temporary folder
	if err != nil {
		t.Fatal(err)
	}
	if _, err := io.Copy(f, r); err != nil {
		_ = f.Close()
		t.Fatal(err)
	}
	if err := f.Close(); err != nil {
		t.Fatal(err)
	}
	return path
}

func mustExit(t *testing.T, r result, code int) {
	t.Helper()
	if r.code != code {
		t.Fatalf("exit code %d, want %d; stderr:\n%s", r.code, code, r.stderr)
	}
}

// readTestdata reads a fixture of testdata/, with each token marker
// replaced by its synthetic key (fixtureTokens).
func readTestdata(t *testing.T, name string) []byte {
	t.Helper()
	b, err := os.ReadFile(filepath.Join("testdata", name)) //nolint:gosec // G304: a fixture of testdata/
	if err != nil {
		t.Fatal(err)
	}
	for marker, token := range fixtureTokens {
		b = bytes.ReplaceAll(b, []byte(marker), []byte(token))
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
// M-003 adds under "format": 1 (ruled_tables, key_tables, and
// unreadable_values) and those of the sweep (M-004.AC-07, D-12):
// swept_tables, swept_columns, the values_changed of the tables of keys
// and their keys, the column of an unreadable value, and the column
// class swept in place of not_checked.
type jsonReport struct {
	Format            int                    `json:"format"`
	Version           string                 `json:"version"`
	Style             string                 `json:"style"`
	UsersTables       []jsonUsersTable       `json:"users_tables"`
	RuledTables       []jsonUsersTable       `json:"ruled_tables"`
	KeyTables         []jsonKeyTable         `json:"key_tables"`
	UnreadableValues  []jsonUnreadable       `json:"unreadable_values"`
	TablesWithoutRule []jsonTableWithoutRule `json:"tables_without_rule"`
	SweptTables       []jsonSweptTable       `json:"swept_tables"`
	SweptColumns      []jsonSweptColumn      `json:"swept_columns"`
	NotChecked        []string               `json:"not_checked"`
	// The counter of the WooCommerce pack (M-005.AC-05): the addresses
	// whose postcode or city a rule kept (D-12). A new key does not raise
	// "format"; nil when the report has none. AddressesReplacedBeforeRules
	// is the key of a one-pass read that M-011.AC-04 removes: decoded so
	// that a test sees it is not there.
	AddressesKeptByRule          *int `json:"addresses_kept_by_rule"`
	AddressesReplacedBeforeRules *int `json:"addresses_replaced_before_rules"`
	// The keys of the project config (M-006), on a run with --config: the
	// config files read, as given and derived (D-05); each dump table with
	// a whole-table choice (D-01); each built-in rule that the config
	// replaced (D-02); and the counts of the always and never lists (D-06,
	// D-08). nil when the report has none.
	ConfigFiles     []string             `json:"config_files"`
	TableActions    []jsonTableAction    `json:"table_actions"`
	ConfigOverrides []jsonConfigOverride `json:"config_overrides"`
	AlwaysReplaced  *int                 `json:"always_replaced"`
	NeverKept       *int                 `json:"never_kept"`
	// The counter of the forms packs (M-008.AC-04): the entry values
	// filled with no known field type (D-12), there, 0 included, when the
	// run met an entry value of a form pack, and not there when it met
	// none; a new key does not raise "format".
	// FormValuesFilledBeforeDefinition is the key of a one-pass read that
	// M-011.AC-04 removes: decoded so that a test sees it is not there.
	FormValuesFilledBeforeDefinition *int `json:"form_values_filled_before_definition"`
	FormValuesWithoutType            *int `json:"form_values_without_type"`
}

// jsonTableAction is a dump table whose config table sets a whole-table
// choice: keep, sweep, or empty (M-006 D-01).
type jsonTableAction struct {
	Name   string `json:"name"`
	Action string `json:"action"`
}

// jsonConfigOverride is a built-in rule that a config rule replaced
// (M-006 D-02): the pack table's suffix, and what it rules, as "column
// X", "key Y", or "field Y.a.b".
type jsonConfigOverride struct {
	Suffix string `json:"suffix"`
	What   string `json:"what"`
}

// jsonCounts is what the sweep changed, per detector of M-004.AC-07:
// the values (SQL values: a value that holds two emails, or a serialized
// value with an email in two fields, counts once) whose bytes the
// detector changed.
type jsonCounts struct {
	Email     int `json:"email"`
	Phone     int `json:"phone"`
	IP        int `json:"ip"`
	Token     int `json:"token"`
	KnownUser int `json:"known_user"`
	NameHint  int `json:"name_hint"`
}

// jsonSweptTable is a table without a rule whose rows the default mode
// kept and swept (M-004 D-01): its rows, and what the sweep changed.
type jsonSweptTable struct {
	Name          string     `json:"name"`
	Rows          int        `json:"rows"`
	ValuesChanged jsonCounts `json:"values_changed"`
}

// jsonSweptColumn is a column of a users table or a ruled table whose
// values the sweep checked: a column that the pack does not name (not
// with --strict), or one whose rule keeps its values, such as
// post_content (D-01). rows are the rows whose value of the column the
// sweep checked.
type jsonSweptColumn struct {
	Table         string     `json:"table"`
	Column        string     `json:"column"`
	Rows          int        `json:"rows"`
	ValuesChanged jsonCounts `json:"values_changed"`
}

// jsonKeyTable is a table of keys (usermeta, options, postmeta, ...):
// its rows, and how many of them a run kept (a keep rule), rewrote (a
// rule that replaces, empties, or rewrites inside the value, an empty
// or NULL value included), removed by a remove rule (M-003 D-08), and
// removed without a rule (--strict only, M-004 D-02).
// keys_removed_by_rule names each key rule that removed rows of an
// entry table of a form pack, with those rows, and is absent when there
// is none (Q-022 D-10).
// keys_without_rule names each key without a rule as D-12 shows it,
// with its rows and what the sweep changed in them (default mode);
// other_keys_without_rule counts the keys that D-12 does not name.
// values_changed is what the sweep changed in the table: in the rows of
// keys without a rule and of keys that a rule keeps (M-004 D-01).
type jsonKeyTable struct {
	Name                   string           `json:"name"`
	Rows                   int              `json:"rows"`
	RowsKept               int              `json:"rows_kept"`
	RowsRewritten          int              `json:"rows_rewritten"`
	RowsRemovedByRule      int              `json:"rows_removed_by_rule"`
	RowsRemovedWithoutRule int              `json:"rows_removed_without_rule"`
	KeysRemovedByRule      []jsonRuleRows   `json:"keys_removed_by_rule"`
	KeysWithoutRule        []jsonKeyCount   `json:"keys_without_rule"`
	OtherKeysWithoutRule   jsonOtherKeyRows `json:"other_keys_without_rule"`
	ValuesChanged          jsonCounts       `json:"values_changed"`
}

type jsonRuleRows struct {
	Name string `json:"name"`
	Rows int    `json:"rows"`
}

type jsonKeyCount struct {
	Name          string     `json:"name"`
	Rows          int        `json:"rows"`
	ValuesChanged jsonCounts `json:"values_changed"`
}

type jsonOtherKeyRows struct {
	Keys          int        `json:"keys"`
	Rows          int        `json:"rows"`
	ValuesChanged jsonCounts `json:"values_changed"`
}

// jsonUnreadable counts the values of one table and key (a table of
// keys) or column (any other table) that could not be read, so were
// emptied: inside a rule's serialized value (M-003 D-05), or a swept
// value that starts like a serialized one (M-004 D-09).
type jsonUnreadable struct {
	Table  string `json:"table"`
	Key    string `json:"key"`
	Column string `json:"column"`
	Values int    `json:"values"`
}

type jsonUsersTable struct {
	Name     string   `json:"name"`
	Rows     int      `json:"rows"`
	Replaced []string `json:"replaced"`
	Emptied  []string `json:"emptied"`
	Kept     []string `json:"kept"`
	Swept    []string `json:"swept"`
}

type jsonTableWithoutRule struct {
	Name        string `json:"name"`
	RowsRemoved int    `json:"rows_removed"`
}

// decodeReport decodes the --report file with the keys of D-13, of
// M-003, of M-004.AC-07, of M-005.AC-05 and AC-07, and of M-006 only.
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

// detectors are the detectors of M-004.AC-07, by the words that the
// text report gives them.
var detectors = []struct {
	word string
	of   func(jsonCounts) int
}{
	{"email", func(c jsonCounts) int { return c.Email }},
	{"phone", func(c jsonCounts) int { return c.Phone }},
	{"IP", func(c jsonCounts) int { return c.IP }},
	{"token", func(c jsonCounts) int { return c.Token }},
	{"known user", func(c jsonCounts) int { return c.KnownUser }},
	{"name hint", func(c jsonCounts) int { return c.NameHint }},
}

// detectorCount matches the count n of a detector in a line of the text
// report: "n word" or "word: n", the word in any case and maybe plural.
func detectorCount(n int, word string) *regexp.Regexp {
	num, w := strconv.Itoa(n), regexp.QuoteMeta(word)
	return regexp.MustCompile(`(?i)(^|[^0-9])` + num + ` ` + w + `(s|es)?\b|\b` + w + `(s|es)?: ` + num + `([^0-9]|$)`)
}

// countsOn reports whether line holds each count of c by its detector.
func countsOn(line string, c jsonCounts) bool {
	for _, d := range detectors {
		if !detectorCount(d.of(c), d.word).MatchString(line) {
			return false
		}
	}
	return true
}

// countsLine reports whether one of lines names each of names as a
// word, holds each of parts, holds rows as a number when rows >= 0, and
// holds the count of each detector of c when c is not nil: the line of
// a swept table, column, or key in the text report (M-004.AC-07).
func countsLine(lines []string, names, parts []string, rows int, c *jsonCounts) bool {
	for _, l := range lines {
		ok := rows < 0 || word(strconv.Itoa(rows)).MatchString(l)
		for _, n := range names {
			ok = ok && word(n).MatchString(l)
		}
		for _, p := range parts {
			ok = ok && strings.Contains(strings.ToLower(l), p)
		}
		if ok && (c == nil || countsOn(l, *c)) {
			return true
		}
	}
	return false
}

// sweepLimits are the words of the not-checked lines of M-004.AC-07 on
// what the sweep does not find: names, addresses, and other text without
// a pattern; words of known users inside text; values in base64,
// compressed, URL-encoded, or \u-escaped form.
var sweepLimits = []string{"names", "addresses", "known user", "base64", "compressed", "url-encoded", `\u`}

// checkSweepLimits checks the not-checked lines of a run that swept: they
// say what the sweep does not find, and no longer say that rows without
// a rule were removed or that columns without a rule and post content
// were kept unchecked (M-004.AC-07).
func checkSweepLimits(t *testing.T, lines []string, strict bool) {
	t.Helper()
	text := strings.ToLower(strings.Join(lines, "\n"))
	for _, s := range sweepLimits {
		if !strings.Contains(text, s) {
			t.Errorf("no not_checked line says %q: %q", s, lines)
		}
	}
	if !slices.ContainsFunc(lines, func(l string) bool {
		l = strings.ToLower(l)
		return strings.Contains(l, "names") && strings.Contains(l, "addresses")
	}) {
		t.Errorf("no not_checked line says that the sweep does not find names and addresses: %q", lines)
	}
	for _, l := range lines {
		l = strings.ToLower(l)
		switch {
		case !strict && strings.Contains(l, "were removed"):
			t.Errorf("a not_checked line says that rows were removed: %q", l)
		case strings.Contains(l, "post content") && strings.Contains(l, "not checked"):
			t.Errorf("a not_checked line says that post content was not checked: %q", l)
		case strings.Contains(l, "column") && strings.Contains(l, "not checked"):
			t.Errorf("a not_checked line says that columns were not checked: %q", l)
		}
	}
}
