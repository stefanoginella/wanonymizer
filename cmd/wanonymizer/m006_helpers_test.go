package main

import (
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
	"unicode"
	"unicode/utf8"
)

// The project-config fixture of M-006, in testdata/config/: site.sql, a
// synthetic single site in mysqldump order, with
//
//   - wp_acme_cache, wp_acme_log, and wp_acme_queue, which the config
//     empties, keeps, and sweeps (D-01);
//   - wp_acme_notes, a table without a rule whose values hold the always
//     entries in plain, upper, and mixed case, inside longer words, and as
//     a \u escape of a JSON value (D-06, D-07);
//   - wp_acme_orders, a custom plugin table with a canary in every value
//     that its config rules replace: plain columns, a serialized and a
//     JSON column with field rules;
//   - wp_acme_postmeta, whose name ends in core's postmeta and in the
//     config's acme_postmeta (D-03);
//   - wp_acme_tickets, a table without a rule that holds the never entries
//     in another case, beside other emails, phones, and IPs, in a hinted
//     column, and as a known user's whole value (D-08);
//   - wp_options and wp_postmeta with a plugin key each, wp_options with
//     a key that core keeps and the config removes, siteurl and a
//     serialized option with an always entry;
//   - wp_users with a plugin column acme_phone and a core column that
//     core empties and the config keeps (D-02).
//
// wanonymizer.yaml is its committed config, wanonymizer.local.yaml its
// local file (D-05); site.want.sql and site.strict.want.sql are the
// templates of a run with the committed file alone, default and
// --strict.
const (
	configDir      = "config"
	configFixture  = configDir + "/site.sql"
	configTemplate = configDir + "/site.want.sql"
	configStrict   = configDir + "/site.strict.want.sql"
)

// fixtureConfig is the committed config of the fixture as a test passes
// it to --config: its local file is beside it.
var fixtureConfig = filepath.Join("testdata", configDir, "wanonymizer.yaml")

// fixtureLocal is the local file that a run with fixtureConfig reads.
var fixtureLocal = filepath.Join("testdata", configDir, "wanonymizer.local.yaml")

// configValues are the originals of the fixture without a canary marker
// that a run with the committed config alone replaces or empties: phone
// numbers and public IP addresses. None may be in the output or a
// report.
var configValues = []string{
	"+1 202-555-0151", "(202) 555-0152", "+1 202-555-0141", "+1 202-555-0131", "+1 202-555-0100", "+1 202-555-0199",
	"151.101.1.69", "2a00:1450:4001:82a::200e", "2a00:1450:4001:82a::200f", "93.184.216.34", "8.8.8.8",
}

// The entries of the fixture's local file (D-06, D-08).
var (
	alwaysEntries = []string{"Zorblex", "Maison Éclat"}
	neverEntries  = []string{"help@acme-shop.it", "+1 202-555-0100", "93.184.216.34", "helpdesk team"}
)

// configCopy copies the fixture's committed config into a new folder,
// with its local file when local is true, and returns the committed
// file's path.
func configCopy(t *testing.T, local bool) string {
	t.Helper()
	dir := t.TempDir()
	cfg := writeFile(t, dir, "wanonymizer.yaml", readTestdata(t, configDir+"/wanonymizer.yaml"))
	if local {
		writeFile(t, dir, "wanonymizer.local.yaml", readTestdata(t, configDir+"/wanonymizer.local.yaml"))
	}
	return cfg
}

// foldASCII maps A to Z to a to z and keeps every other byte: the case
// that the lists ignore (D-07, D-08).
func foldASCII(s string) string {
	b := []byte(s)
	for i, c := range b {
		if 'A' <= c && c <= 'Z' {
			b[i] = c + 'a' - 'A'
		}
	}
	return string(b)
}

// joinsWord reports whether the rune r, size bytes long, at the edge of
// an occurrence makes it part of a longer word (D-07): an ASCII letter,
// digit, or _, or a letter of a multibyte UTF-8 character.
func joinsWord(r rune, size int) bool {
	switch {
	case size == 0, r == utf8.RuneError && size == 1:
		return false
	case r < utf8.RuneSelf:
		return r == '_' || 'a' <= r && r <= 'z' || 'A' <= r && r <= 'Z' || '0' <= r && r <= '9'
	}
	return unicode.IsLetter(r)
}

// alwaysSpan is an occurrence of an always entry in a value: its bytes
// and the entry's index in alwaysEntries.
type alwaysSpan struct{ start, end, entry int }

// alwaysSpans returns the whole-word or whole-phrase occurrences of the
// always entries in v, in any ASCII case, left to right (D-07). It is the
// test's own reading of D-07, not the run's matcher.
func alwaysSpans(v string) []alwaysSpan {
	var out []alwaysSpan
	for i := 0; i < len(v); {
		found := false
		for e, entry := range alwaysEntries {
			end := i + len(entry)
			if end > len(v) || foldASCII(v[i:end]) != foldASCII(entry) {
				continue
			}
			before, bs := utf8.DecodeLastRuneInString(v[:i])
			after, as := utf8.DecodeRuneInString(v[end:])
			if joinsWord(before, bs) || joinsWord(after, as) {
				continue
			}
			out = append(out, alwaysSpan{i, end, e})
			i, found = end, true
			break
		}
		if !found {
			i++
		}
	}
	return out
}

var (
	reOneFillerWord = regexp.MustCompile(`^[A-Za-z]+$`)
	reFillerText    = regexp.MustCompile(`^[A-Za-z .,]*[A-Za-z][A-Za-z .,]*$`)
)

// checkAlways checks that out is in with each occurrence of an always
// entry (alwaysSpans) replaced by its entry's filler, and every other byte
// kept: the same length in bytes, the same filler for an entry in every
// place (fillers, by entry, filled on first sight), filler text of the
// entry's byte length that is not the entry (one word for a one-word
// entry), and no entry left as a whole word. It returns the occurrences.
func checkAlways(t *testing.T, where, in, out string, fillers map[int]string) int {
	t.Helper()
	spans := alwaysSpans(in)
	if len(out) != len(in) {
		t.Errorf("%s: %d bytes became %d: %q became %q", where, len(in), len(out), in, out)
		return len(spans)
	}
	at := 0
	for _, s := range spans {
		if out[at:s.start] != in[at:s.start] {
			t.Errorf("%s: %q became %q outside the always entries", where, in[at:s.start], out[at:s.start])
		}
		f, entry := out[s.start:s.end], alwaysEntries[s.entry]
		form := reFillerText
		if !strings.Contains(entry, " ") {
			form = reOneFillerWord
		}
		switch prev, ok := fillers[s.entry]; {
		case foldASCII(f) == foldASCII(entry):
			t.Errorf("%s: the always entry %q stays as %q", where, entry, f)
		case !form.MatchString(f):
			t.Errorf("%s: %q, the replacement of the always entry %q, is not filler text of its kind", where, f, entry)
		case ok && f != prev:
			t.Errorf("%s: the always entry %q became %q, but %q elsewhere in the run", where, entry, f, prev)
		case !ok:
			fillers[s.entry] = f
		}
		at = s.end
	}
	if out[at:] != in[at:] {
		t.Errorf("%s: %q became %q outside the always entries", where, in[at:], out[at:])
	}
	if left := alwaysSpans(out); len(left) > 0 {
		t.Errorf("%s: %q still holds the always entry %q as a whole word", where, out, out[left[0].start:left[0].end])
	}
	return len(spans)
}

// assertNoListWord fails when b holds an entry of the local file, in any
// ASCII case.
func assertNoListWord(t *testing.T, what string, b []byte, entries []string) {
	t.Helper()
	lower := foldASCII(string(b))
	for _, e := range entries {
		if strings.Contains(lower, foldASCII(e)) {
			t.Errorf("%s holds the local file's entry %q", what, e)
		}
	}
}

// tableActions returns the table_actions of a JSON report by table.
func tableActions(r jsonReport) map[string]string {
	out := map[string]string{}
	for _, a := range r.TableActions {
		out[a.Name] = a.Action
	}
	return out
}

// reportTable returns the entry named name of a report list, and false
// when it has none.
func reportTable[T any](list []T, name func(T) string, want string) (T, bool) {
	i := slices.IndexFunc(list, func(e T) bool { return name(e) == want })
	if i < 0 {
		var zero T
		return zero, false
	}
	return list[i], true
}
