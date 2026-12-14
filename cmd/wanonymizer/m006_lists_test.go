package main

import (
	"bytes"
	"fmt"
	"math/rand/v2"
	"net/netip"
	"slices"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/stefanoginella/wanonymizer/internal/testutil"
)

// alwaysPlaces returns each value of the fixture that holds an always
// entry or must stay as it is beside one, by place, from a dump of the
// fixture: siteurl, home, and blogname; the serialized option
// acme_banner; both rows of the keep table wp_acme_log; the plain bodies
// of wp_acme_notes; and the strings of its JSON value, decoded, so that
// the phrase written with a JSON escape of its É is read as its letter.
func alwaysPlaces(t *testing.T, dump []byte) map[string]string {
	t.Helper()
	out := map[string]string{}
	opts := keyValues(t, dump, "wp_options", 1, 2)
	for _, k := range []string{"siteurl", "home", "blogname", "acme_banner"} {
		out["wp_options "+k] = opts[k]
	}
	for i, r := range wooRows(t, dump, "wp_acme_log") {
		out[fmt.Sprintf("wp_acme_log row %d", i+1)] = r[2]
	}
	notes := wooRows(t, dump, "wp_acme_notes")
	if len(notes) != 3 {
		t.Fatalf("wp_acme_notes has %d rows, want 3", len(notes))
	}
	out["wp_acme_notes row 1"], out["wp_acme_notes row 2"] = notes[0][1], notes[1][1]
	for path, s := range jsonStrings(t, notes[2][2]) {
		out["wp_acme_notes row 3 JSON "+path] = s
	}
	return out
}

// fixtureAlways is the number of always entries in the fixture's values,
// as whole words or phrases: siteurl, home, blogname, acme_banner, the
// keep table's row 2, notes row 1 (Zorblex once, beside zorblexcorp and
// zorblex_x), row 2 (the phrase three times), and the JSON value (the
// phrase with a JSON escape of its É, and ZORBLEX).
const fixtureAlways = 11

// alwaysRun runs the fixture with the local file of config beside it and
// checks every always entry of alwaysPlaces: each occurrence, in any ASCII
// case, is its entry's filler, the same in every place, every other byte
// kept, the serialized option still reads with its s: lengths, and the
// report counts the occurrences. It returns the fillers by entry.
func alwaysRun(t *testing.T, cfg, seed string) map[int]string {
	t.Helper()
	in := readTestdata(t, configFixture)
	r, rep := wooRun(t, in, testutil.Realistic, testutil.FileInput, seed, "--config", cfg)
	mustExit(t, r, 0)
	before, after := alwaysPlaces(t, in), alwaysPlaces(t, r.stdout)
	fillers := map[int]string{}
	n := 0
	for _, place := range sortedKeys(before) {
		n += checkAlways(t, place, before[place], after[place], fillers)
	}
	if n != fixtureAlways {
		t.Fatalf("the fixture holds %d always entries, want %d", n, fixtureAlways)
	}
	if len(fillers) != len(alwaysEntries) {
		t.Fatalf("fillers of %d entries, want %d", len(fillers), len(alwaysEntries))
	}
	mustPHP(t, "acme_banner", after["wp_options acme_banner"])
	testutil.CheckSerializedValues(t, r.stdout)
	j := decodeReport(t, rep)
	if j.AlwaysReplaced == nil || *j.AlwaysReplaced != fixtureAlways {
		t.Errorf("always_replaced %v, want %d", j.AlwaysReplaced, fixtureAlways)
	}
	if !slices.ContainsFunc(reportLines(r.stderr, "always"), word(fmt.Sprint(fixtureAlways)).MatchString) {
		t.Errorf("no line of the text report counts %d always replacements:\n%s", fixtureAlways, r.stderr)
	}
	return fillers
}

// M-006.AC-05, D-06, D-07, D-20 (risks: a rewritten value breaks the
// dump, a replacement reversed): with the local file beside the config,
// each whole-word or whole-phrase occurrence of an always entry, in any
// ASCII case, becomes one filler of the entry's shape (its byte length,
// its length in characters, a non-ASCII letter where the É of Maison
// Éclat is) in the whole run:
// in plain values, inside a serialized value (its s: lengths right),
// inside a JSON value (also where the phrase has a JSON escape of its
// É), in a keep table, and in siteurl; zorblexcorp and zorblex_x stay;
// the report
// counts the replacements; a second run gives other fillers. The local
// file of a config named site.yml is site.local.yml (D-05).
func TestAlwaysEntriesBecomeOneFillerOfTheirLengthThroughoutTheRun(t *testing.T) {
	first := alwaysRun(t, fixtureConfig, "always one")
	second := alwaysRun(t, fixtureConfig, "always two")
	for e, entry := range alwaysEntries {
		if first[e] == second[e] {
			t.Errorf("two runs gave the always entry %q the same filler %q", entry, first[e])
		}
	}

	t.Run("site.yml and site.local.yml", func(t *testing.T) {
		dir := t.TempDir()
		cfg := writeFile(t, dir, "site.yml", readTestdata(t, configDir+"/wanonymizer.yaml"))
		local := writeFile(t, dir, "site.local.yml", readTestdata(t, configDir+"/wanonymizer.local.yaml"))
		r, rep := wooRun(t, readTestdata(t, configFixture), testutil.Realistic, testutil.FileInput, "always yml", "--config", cfg)
		mustExit(t, r, 0)
		name := keyValues(t, r.stdout, "wp_options", 1, 2)["blogname"]
		checkAlways(t, "wp_options blogname", "Zorblex Shop", name, map[int]string{})
		if files := decodeReport(t, rep).ConfigFiles; !slices.Equal(files, []string{cfg, local}) {
			t.Errorf("config_files %q, want %q", files, []string{cfg, local})
		}
	})
}

// generatedAlwaysValues returns rows values of random words in which
// the always entries sit in random ASCII case, each between a word
// boundary or a word byte on either side, drawn from a fixed seed, and
// how many of their occurrences are whole words or phrases and how many
// sit inside a longer word.
func generatedAlwaysValues(rows int) (values []string, whole, inside int) {
	rng := rand.New(rand.NewPCG(6, 5)) //nolint:gosec // G404: test values drawn from a seed, no secret
	words := []string{"lorem", "ipsum", "shop", "order", "x", "42", "2026", "café"}
	bounds := []string{" ", "-", ".", ",", "/", "(", ")", ":", "!", "€", " – "}
	joins := []string{"a", "Q", "7", "_", "é", "ß"}
	// edge writes a boundary or a word byte; at an end of the value
	// (atEnd), sometimes nothing, so that an entry starts or ends it.
	edge := func(b *strings.Builder, atEnd bool) {
		switch {
		case atEnd && rng.IntN(3) == 0:
		case rng.IntN(2) == 0:
			b.WriteString(bounds[rng.IntN(len(bounds))])
		default:
			b.WriteString(joins[rng.IntN(len(joins))])
		}
	}
	values = make([]string, rows)
	for i := range values {
		var b strings.Builder
		for k := rng.IntN(6) + 1; k > 0; k-- {
			if rng.IntN(3) > 0 {
				b.WriteString(words[rng.IntN(len(words))])
			}
			edge(&b, b.Len() == 0)
			entry := []byte(foldASCII(alwaysEntries[rng.IntN(len(alwaysEntries))]))
			for j, c := range entry {
				if 'a' <= c && c <= 'z' && rng.IntN(2) == 0 {
					entry[j] = c - 'a' + 'A'
				}
			}
			b.Write(entry)
			edge(&b, k == 1)
		}
		values[i] = b.String()
		n := len(alwaysSpans(values[i]))
		whole += n
		for _, e := range alwaysEntries {
			inside += strings.Count(foldASCII(values[i]), foldASCII(e))
		}
		inside -= n
	}
	return values, whole, inside
}

// M-006.AC-05, D-07 (risk: a rewritten value breaks the dump): property
// test on generated values of a keep table, so that nothing but the
// always list changes them: entries in random ASCII case, next to word
// boundaries (spaces, punctuation, €, the value's ends) and to word
// bytes (letters, digits, _, é, ß), come out with every value's length
// in bytes kept, each whole-word occurrence its entry's one filler, every
// other byte kept, and no entry left as a whole word.
func TestAlwaysEntriesInGeneratedValuesKeepEveryOtherByte(t *testing.T) {
	const rows = 300
	values, whole, inside := generatedAlwaysValues(rows)
	if whole < rows/2 || inside < rows/2 {
		t.Fatalf("the generated values hold %d whole-word and %d inner occurrences: too few to test", whole, inside)
	}

	var dump bytes.Buffer
	dump.WriteString("/*!50503 SET NAMES utf8mb4 */;\n")
	dump.WriteString(ddl("wp_acme_blob", []string{"`id` int NOT NULL", "`body` text NOT NULL"}))
	dump.WriteString("INSERT INTO `wp_acme_blob` VALUES ")
	for i, v := range values {
		if i > 0 {
			dump.WriteString(",")
		}
		fmt.Fprintf(&dump, "(%d,'%s')", i+1, v)
	}
	dump.WriteString(";\n")
	dir := t.TempDir()
	cfg := writeFile(t, dir, "wanonymizer.yaml", []byte("format: 1\ntables:\n  - suffix: acme_blob\n    action: keep\n"))
	writeFile(t, dir, "wanonymizer.local.yaml", []byte("format: 1\nalways:\n  - Zorblex\n  - Maison Éclat\n"))

	r := runCLI(t, []string{"anonymize", "--config", cfg}, bytes.NewReader(dump.Bytes()), testutil.SeededReader("always property"))
	mustExit(t, r, 0)
	got := rowCells(t, r.stdout, "wp_acme_blob")
	if len(got) != rows {
		t.Fatalf("the output has %d rows of wp_acme_blob, want %d", len(got), rows)
	}
	fillers := map[int]string{}
	for i, v := range values {
		checkAlways(t, fmt.Sprintf("row %d", i+1), v, got[i][1].val, fillers)
	}
}

// alwaysOnlyConfig writes a committed config that names no table and a
// local file beside it with the always entries of the fixture, and
// returns the committed file's path.
func alwaysOnlyConfig(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	cfg := writeFile(t, dir, "wanonymizer.yaml", []byte("format: 1\n"))
	writeFile(t, dir, "wanonymizer.local.yaml", []byte("format: 1\nalways:\n  - Zorblex\n  - Maison Éclat\n"))
	return cfg
}

// M-006.AC-05, D-20 (review finding F-01; risk: a rewritten value breaks
// the dump): the lists match in the statement's charset, so Maison Éclat
// and Zorblex are replaced also where the statement reads its strings as
// latin1, by a _latin1 introducer under SET NAMES utf8mb4 and under SET
// NAMES latin1, with the same filler text as in the UTF-8 value of the
// run, written in cp1252 bytes: each value keeps its length in bytes in
// its charset, and every other byte.
func TestAnAlwaysEntryHasOneFillerInUTF8AndInLatin1(t *testing.T) {
	const text = "Visit Maison Éclat, by Zorblex."
	latin1 := strings.ReplaceAll(text, "É", "\xc9")
	table := func(name string) string {
		return ddl(name, []string{"`id` bigint unsigned NOT NULL", "`body` text NOT NULL"})
	}
	dump := "-- MySQL dump 10.13  Distrib 8.4.3, for Linux (x86_64)\n" +
		"/*!40101 SET NAMES utf8mb4 */;\n" +
		table("wp_acme_notes") + insert("wp_acme_notes", "(1,'"+text+"')", "(2,_latin1'"+latin1+"')") +
		"/*!40101 SET NAMES latin1 */;\n" +
		table("wp_acme_more") + insert("wp_acme_more", "(1,'"+latin1+"')")
	r := runCLI(t, []string{"anonymize", "--config", alwaysOnlyConfig(t), writeFile(t, t.TempDir(), "dump.sql", []byte(dump))},
		nil, testutil.SeededReader("always latin1"))
	mustExit(t, r, 0)

	notes, more := rowCells(t, r.stdout, "wp_acme_notes"), rowCells(t, r.stdout, "wp_acme_more")
	if len(notes) != 2 || len(more) != 1 || len(notes[0]) != 2 || len(notes[1]) != 2 || len(more[0]) != 2 {
		t.Fatalf("the output rows of wp_acme_notes %v and wp_acme_more %v, want 2 and 1 of 2 values", notes, more)
	}
	fillers := map[int]string{}
	if n := checkAlways(t, "utf8mb4 value", text, notes[0][1].val, fillers); n != 2 {
		t.Fatalf("the utf8mb4 value holds %d always entries, want 2", n)
	}
	for _, c := range []struct {
		where string
		got   cell
	}{{"_latin1 value", notes[1][1]}, {"SET NAMES latin1 value", more[0][1]}} {
		if len(c.got.val) != len(latin1) {
			t.Errorf("%s: %d bytes in cp1252 became %d: %q", c.where, len(latin1), len(c.got.val), c.got.val)
			continue
		}
		got, ok := fromCP1252(c.got.val)
		if !ok {
			t.Errorf("%s: %q is not cp1252 text", c.where, c.got.val)
			continue
		}
		checkAlways(t, c.where+", read as cp1252", text, got, fillers)
	}
}

// M-006.AC-05, D-06, D-20 (review finding F-18): a varchar(24) value at
// its full 24 characters, which holds Maison Éclat, keeps its length in
// bytes and comes out within the 24 characters of its column.
func TestAnAlwaysFillerFitsTheColumnOfItsValue(t *testing.T) {
	const value = "Visit Maison Éclat today"
	if utf8.RuneCountInString(value) != 24 {
		t.Fatalf("the value has %d characters, want 24", utf8.RuneCountInString(value))
	}
	dump := "/*!40101 SET NAMES utf8mb4 */;\n" +
		ddl("wp_acme_titles", []string{"`id` bigint unsigned NOT NULL", "`title` varchar(24) NOT NULL"}) +
		insert("wp_acme_titles", "(1,'"+value+"')")
	r := runCLI(t, []string{"anonymize", "--config", alwaysOnlyConfig(t)}, strings.NewReader(dump), testutil.SeededReader("always column"))
	mustExit(t, r, 0)
	rows := rowCells(t, r.stdout, "wp_acme_titles")
	if len(rows) != 1 || len(rows[0]) != 2 {
		t.Fatalf("the output rows of wp_acme_titles %v, want 1 of 2 values", rows)
	}
	got := rows[0][1].val
	if n := utf8.RuneCountInString(got); n > 24 || len(got) != len(value) {
		t.Errorf("title %q: %d characters and %d bytes, want within the 24 characters of varchar(24) and %d bytes", got, n, len(got), len(value))
	}
	checkAlways(t, "wp_acme_titles title", value, got, map[int]string{})
}

// M-006.AC-06, D-08: with the local file beside the config, the never
// entries, written in another case in the dump, stay where the sweep
// would replace them: the support email inside a text (the other email
// beside it replaced), the same email as the whole value of a hinted
// column (support_email), a known user's display name as a whole value,
// a phone number (the other one beside it replaced), and an IP address
// (the other one beside it replaced); the same email and phone number
// are still replaced by the rules of wp_users (user_email and the config
// rule of acme_phone), and the user's display name by its rule; the
// report counts the 5 kept values.
func TestNeverEntriesStayWhereTheSweepWouldReplaceThem(t *testing.T) {
	in := readTestdata(t, configFixture)
	r, rep := wooRun(t, in, testutil.Realistic, testutil.FileInput, "never", "--config", fixtureConfig)
	mustExit(t, r, 0)
	tickets := wooRows(t, r.stdout, "wp_acme_tickets")
	if len(tickets) != 2 {
		t.Fatalf("wp_acme_tickets has %d rows, want 2", len(tickets))
	}
	email := reAnyEmail[testutil.Realistic]
	if other, ok := strings.CutPrefix(tickets[0][1], "Write to Help@Acme-Shop.it, or "); !ok || !email.MatchString(other) {
		t.Errorf("ticket 1 message %q: want the never-listed email kept and the other email replaced", tickets[0][1])
	}
	if tickets[0][2] != "HELP@ACME-SHOP.IT" {
		t.Errorf("ticket 1 support_email %q: want the never-listed email kept in the hinted column", tickets[0][2])
	}
	if tickets[0][3] != "HELPDESK TEAM" {
		t.Errorf("ticket 1 note %q: want the never-listed known user's name kept", tickets[0][3])
	}
	phone, ok := strings.CutPrefix(tickets[1][1], "Call +1 202-555-0100 now, not ")
	if !ok || phone == "+1 202-555-0199" || len(phone) != len("+1 202-555-0199") {
		t.Errorf("ticket 2 message %q: want the never-listed phone kept and the other phone replaced", tickets[1][1])
	}
	ip, ok := strings.CutPrefix(tickets[1][3], "Seen from 93.184.216.34 and ")
	if a, err := netip.ParseAddr(ip); !ok || err != nil || !netip.MustParsePrefix("2001:db8::/32").Contains(a) {
		t.Errorf("ticket 2 note %q: want the never-listed IP kept and the other IP replaced in 2001:db8::/32", tickets[1][3])
	}

	users := wooRows(t, r.stdout, "wp_users")
	if len(users) != 2 {
		t.Fatalf("wp_users has %d rows, want 2", len(users))
	}
	if u := users[1]; strings.EqualFold(u[4], "help@acme-shop.it") || !email.MatchString(u[4]) {
		t.Errorf("wp_users 2 user_email %q: want the email rule's replacement of a never-listed email", u[4])
	}
	if u := users[1]; u[10] == "+1 202-555-0100" || len(u[10]) != len("+1 202-555-0100") {
		t.Errorf("wp_users 2 acme_phone %q: want the config phone rule's replacement of a never-listed phone", u[10])
	}
	if u := users[1]; strings.EqualFold(u[9], "Helpdesk Team") {
		t.Errorf("wp_users 2 display_name %q: want the display-name rule's replacement of a never-listed name", u[9])
	}

	j := decodeReport(t, rep)
	if j.NeverKept == nil || *j.NeverKept != 5 {
		t.Errorf("never_kept %v, want 5", j.NeverKept)
	}
	if !slices.ContainsFunc(reportLines(r.stderr, "never"), word("5").MatchString) {
		t.Errorf("no line of the text report counts 5 values kept by the never list:\n%s", r.stderr)
	}
	if files := j.ConfigFiles; !slices.Equal(files, []string{fixtureConfig, fixtureLocal}) {
		t.Errorf("config_files %q, want %q", files, []string{fixtureConfig, fixtureLocal})
	}
}
