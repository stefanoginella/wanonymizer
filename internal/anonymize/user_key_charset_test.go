package anonymize_test

import (
	"bytes"
	"encoding/json"
	"fmt"
	"regexp"
	"strings"
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/anonymize"
	"github.com/stefanoginella/wanonymizer/internal/cp1252"
	"github.com/stefanoginella/wanonymizer/internal/pseudo"
	"github.com/stefanoginella/wanonymizer/internal/testutil"
)

// userKeyRows is how many users the tests of this file hold: enough that
// the fr lists give accented names, also when they are cut.
const userKeyRows = 200

// phpText is s as PHP serializes it, with its length in UTF-8 bytes.
func phpText(s string) string { return fmt.Sprintf(`s:%d:"%s";`, len(s), s) }

// userKeyShapes are the values that hold a name as a key, as a WordPress
// with a UTF-8 connection reads them.
var userKeyShapes = []struct {
	name string
	of   func(key string) string
}{
	{"serialized array", func(k string) string { return `a:1:{` + phpText(k) + `i:3;}` }},
	{"serialized array inside a serialized string", func(k string) string {
		return `a:1:{s:4:"data";` + phpText(`a:1:{`+phpText(k)+`i:3;}`) + `}`
	}},
	{"JSON object", func(k string) string { return `{"` + k + `":3}` }},
	{"JSON object with escapes", func(k string) string { return `{"` + jsonASCII(k) + `":3}` }},
	{"JSON object inside a JSON string", func(k string) string { return `{"data":"{\"` + jsonASCII(jsonASCII(k)) + `\":3}"}` }},
	{"serialized array inside a JSON string", func(k string) string {
		return `{"data":"` + jsonASCII(`a:1:{`+phpText(k)+`i:3;}`) + `"}`
	}},
}

// jsonASCII is s inside a JSON string, with \u for each character from
// U+0080.
func jsonASCII(s string) string {
	var b strings.Builder
	for _, r := range s {
		switch {
		case r >= 0x80:
			fmt.Fprintf(&b, `\u%04x`, r)
		case r == '"' || r == '\\':
			b.WriteRune('\\')
			b.WriteRune(r)
		default:
			b.WriteRune(r)
		}
	}
	return b.String()
}

// runUserKeys anonymizes, with --locale fr and under SET NAMES charset, a
// column author_stats of the type typ with a value per name, which shape
// gives for the name as the key, and a users table with these display
// names. It returns the values and the display names of the output, as a
// UTF-8 connection reads them, and the values as they are written.
func runUserKeys(t *testing.T, charset, typ string, names []string, shape func(string) string) (values, display, raw []string) {
	t.Helper()
	bytesOf := func(s string) string {
		if charset != "latin1" {
			return s
		}
		b, ok := cp1252.Encode(s)
		if !ok {
			t.Fatalf("latin1 does not hold %q", s)
		}
		return b
	}
	read := func(s string) string {
		if charset != "latin1" {
			return s
		}
		return string(fromCP1252([]byte(s)))
	}
	var b strings.Builder
	b.WriteString("SET NAMES " + charset + ";\nCREATE TABLE `wp_acme` (`id` bigint NOT NULL, `author_stats` " + typ + " NOT NULL);\n")
	for i, n := range names {
		fmt.Fprintf(&b, "INSERT INTO `wp_acme` VALUES (%d,'%s');\n", i+1, sqlQuote.Replace(bytesOf(shape(n))))
	}
	b.WriteString(caseCreate("wp_users"))
	for i, n := range names {
		fmt.Fprintf(&b, "INSERT INTO `wp_users` VALUES (%d,'rcnry_%d','$P$hash','rcnry-nice-%d','rcnry.%d@corp.test','','2020-01-01 00:00:00','',0,'%s');\n",
			i+1, i, i, i, sqlQuote.Replace(bytesOf(n)))
	}
	var out, errb bytes.Buffer
	opts := anonymize.Options{Version: "test", Locale: pseudo.LocaleFR}
	if err := runDump(t, opts, b.String(), &out, &errb, testutil.SeededReader("user keys")); err != nil {
		t.Fatalf("run failed: %v\nstderr:\n%s", err, errb.String())
	}
	for _, m := range userKeyOut.FindAllStringSubmatch(out.String(), -1) {
		v := sqlUnquote.Replace(m[2])
		if m[1] == "wp_acme" {
			raw, values = append(raw, v), append(values, read(v))
		} else {
			display = append(display, read(v))
		}
	}
	if len(values) != len(names) || len(display) != len(names) {
		t.Fatalf("found %d values and %d users, want %d of each", len(values), len(display), len(names))
	}
	return values, display, raw
}

// userKeyOut finds the last string of each row of the output of
// runUserKeys, with its table.
var userKeyOut = regexp.MustCompile("INSERT INTO `(wp_acme|wp_users)` VALUES \\(.*'((?:[^'\\\\]|\\\\.)*)'\\);\n")

// isASCII reports whether s holds only characters below U+0080.
func isASCII(s string) bool {
	return !strings.ContainsFunc(s, func(r rune) bool { return r >= 0x80 })
}

// Q-021.AC-04 (risk: a rewritten value breaks the dump): a display name
// with an accent that is a key under the name of a user gets the user's
// new name with its accents, in UTF-8 and in latin1, and the value reads
// whole over a UTF-8 connection: each s: counts UTF-8 bytes, and a JSON
// value in latin1 holds an accent only as a \u escape.
func TestAKeyThatIsADisplayNameGetsTheNewNameWithItsAccents(t *testing.T) {
	for _, charset := range []string{"utf8mb4", "latin1"} {
		for _, shape := range userKeyShapes {
			t.Run(charset+" "+shape.name, func(t *testing.T) {
				names := make([]string, userKeyRows)
				for i := range names {
					names[i] = fmt.Sprintf("Rcnry Person %d", i)
					// An accent in a serialized value of a latin1 dump, whose
					// s: does not count the bytes of the dump, does not read.
					if charset == "utf8mb4" || strings.HasPrefix(shape.name, "JSON object with") {
						names[i] = fmt.Sprintf("Rcnry Renée %d", i)
					}
				}
				values, display, raw := runUserKeys(t, charset, "longtext", names, shape.of)
				accented := 0
				for i, v := range values {
					if !isASCII(display[i]) {
						accented++
					}
					want := shape.of(display[i])
					if strings.HasPrefix(want, "{") {
						v, want = jsonForm(t, v), jsonForm(t, want)
						if charset == "latin1" && !isASCII(string(fromCP1252([]byte(raw[i])))) {
							t.Errorf("value %d = %q, want only ASCII in JSON under latin1", i, raw[i])
						}
					}
					if v != want {
						t.Fatalf("value %d = %q, want %q", i, v, want)
					}
				}
				if accented == 0 {
					t.Errorf("no new display name of %d has an accent", len(names))
				}
			})
		}
	}
}

// jsonForm is the JSON text v with its strings written in one style.
func jsonForm(t *testing.T, v string) string {
	t.Helper()
	var doc any
	if err := json.Unmarshal([]byte(v), &doc); err != nil {
		t.Fatalf("%q is no JSON: %v", v, err)
	}
	if m, ok := doc.(map[string]any); ok {
		if s, ok := m["data"].(string); ok && strings.HasPrefix(s, "{") {
			m["data"] = jsonForm(t, s)
		}
	}
	b, err := json.Marshal(doc)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

// Q-021.AC-04 (risk: a rewritten value breaks the dump): in a column that
// is as long as the value, a display name that is a key is cut, so that
// the value with its s: lengths and its escapes still fits the column.
// The names have 9 characters: one more byte gives their s: a digit.
// The key is the start of the user's new name (Q-021 F-26).
func TestAKeyThatIsADisplayNameIsCutToFitTheColumnOfItsValue(t *testing.T) {
	names := make([]string, userKeyRows)
	for i := range names {
		names[i] = fmt.Sprintf("Rcn %05d", i)
	}
	for _, charset := range []string{"utf8mb4", "latin1"} {
		for _, shape := range userKeyShapes {
			t.Run(charset+" "+shape.name, func(t *testing.T) {
				limit := len(shape.of(names[0]))
				values, display, raw := runUserKeys(t, charset, fmt.Sprintf("varchar(%d)", limit), names, shape.of)
				accented := 0
				for i, v := range raw {
					checkReadsWhole(t, values[i])
					key := keyOfName(t, values[i], display[i], shape.of)
					if !isASCII(key) {
						accented++
					}
					// An ASCII name takes all the characters of the old one.
					start := []rune(display[i])
					start = start[:min(len(start), len(names[i]))]
					if want := strings.TrimRight(string(start), " "); isASCII(want) && key != want {
						t.Fatalf("value %d = %q has the key %q, want %q, the start of the new name %q", i, v, key, want, display[i])
					}
					if strings.Contains(v, names[i]) {
						t.Fatalf("value %d = %q holds the old name", i, v)
					}
					if n := written(charset, v); n > limit {
						t.Fatalf("value %d = %q has %d characters, want at most %d", i, v, n, limit)
					}
				}
				if accented == 0 {
					t.Errorf("no cut name of %d has an accent", len(names))
				}
			})
		}
	}
}

// keyOfName returns the key of v, a value that shape gives, and fails when
// it is no start of name, with one character or more.
func keyOfName(t *testing.T, v, name string, shape func(string) string) string {
	t.Helper()
	form := func(s string) string {
		if strings.HasPrefix(s, "{") {
			return jsonForm(t, s)
		}
		return s
	}
	got := form(v)
	for start := []rune(name); len(start) > 0; start = start[:len(start)-1] {
		if got == form(shape(string(start))) {
			return string(start)
		}
	}
	t.Fatalf("%q has a key that is no start of the new name %q", v, name)
	return ""
}

// checkReadsWhole fails when v, or the value in the property data of a
// JSON object v, does not read whole as PHP reads it.
func checkReadsWhole(t *testing.T, v string) {
	t.Helper()
	if strings.HasPrefix(v, "{") {
		var doc map[string]any
		if err := json.Unmarshal([]byte(v), &doc); err != nil {
			t.Fatalf("%q is no JSON object: %v", v, err)
		}
		if inner, ok := doc["data"].(string); ok {
			checkReadsWhole(t, inner)
		}
		return
	}
	if end, err := readPHP([]byte(v), 0); err != nil || end != len(v) {
		t.Fatalf("%q does not read whole: %v", v, err)
	}
}
