package rewrite_test

import (
	"bytes"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/rewrite"
)

// The public API that these tests define (M-003 plan, T-02):
//
//	type Rule struct {
//		Path    string                  // field path: keys joined by ".", "*" for each element
//		Replace func(old []byte) []byte // the new bytes of each s: string at the path
//	}
//	func Rewrite(value []byte, rules []Rule) ([]byte, error)
//	var ErrUnreadable error
//
// Rewrite reads a PHP-serialized value from its decoded bytes, calls
// Replace for each s: string that a rule's path names (reading a string
// that holds a serialized value again when a path goes through it), and
// writes the value again with each changed string's s: length in bytes;
// every other byte is copied as read. A value that it cannot read whole
// gives an error that errors.Is reports as ErrUnreadable.

// seedCase is one entry of testdata/cases.json, written by
// testdata/gen-seeds.php with PHP's serialize().
type seedCase struct {
	Name  string `json:"name"`
	Rules []struct {
		Path    string `json:"path"`
		Replace string `json:"replace"` // "empty", or "prefix"
		With    string `json:"with"`
	} `json:"rules"`
}

func loadCases(t testing.TB) []seedCase {
	t.Helper()
	data, err := os.ReadFile(filepath.Join("testdata", "cases.json"))
	if err != nil {
		t.Fatal(err)
	}
	var cases []seedCase
	if err := json.Unmarshal(data, &cases); err != nil {
		t.Fatal(err)
	}
	if len(cases) == 0 {
		t.Fatal("testdata/cases.json holds no case")
	}
	return cases
}

func readSeed(t testing.TB, parts ...string) []byte {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(append([]string{"testdata"}, parts...)...)) //nolint:gosec // G304: a seed of testdata/
	if err != nil {
		t.Fatal(err)
	}
	return b
}

// rulesOf turns the rules of a seed case into rewrite rules, with the
// replacement that gen-seeds.php applied in PHP.
func rulesOf(c seedCase) []rewrite.Rule {
	var rules []rewrite.Rule
	for _, r := range c.Rules {
		switch r.Replace {
		case "empty":
			rules = append(rules, rewrite.Rule{Path: r.Path, Replace: func([]byte) []byte { return []byte{} }})
		case "prefix":
			with := []byte(r.With)
			rules = append(rules, rewrite.Rule{Path: r.Path, Replace: func(old []byte) []byte {
				return append(append([]byte(nil), with...), old...)
			}})
		}
	}
	return rules
}

// M-003.AC-06: each serialized value that PHP 8 made, with a rule on its
// fields (site_admins, _wp_attachment_metadata's image_meta, a
// double-serialized form of either, nested arrays and objects, r: and
// R: references, S: strings, multibyte strings), comes out exactly as
// PHP serializes the structure with only the ruled fields changed: each
// changed string's s: length is its new byte count, an outer string of
// a double-serialized value gets its new length too, and every other
// byte is the input's.
func TestRewriteGivesWhatPHPSerializesWithOnlyTheRuledFieldsChanged(t *testing.T) {
	for _, c := range loadCases(t) {
		t.Run(c.Name, func(t *testing.T) {
			in := readSeed(t, "cases", c.Name+".in")
			want := readSeed(t, "cases", c.Name+".want")
			got, err := rewrite.Rewrite(in, rulesOf(c))
			if err != nil {
				t.Fatalf("Rewrite: %v", err)
			}
			if !bytes.Equal(got, want) {
				t.Errorf("Rewrite gave\n%q\nwant (PHP serialize of the changed structure)\n%q", got, want)
			}
		})
	}
}

// M-003.AC-06 (risk: a rewritten value breaks the dump): a value that
// it reads comes out byte for byte with no rule, and its input is never
// changed in place.
func TestRewriteWithNoRuleKeepsEveryByte(t *testing.T) {
	for _, c := range loadCases(t) {
		t.Run(c.Name, func(t *testing.T) {
			in := readSeed(t, "cases", c.Name+".in")
			orig := bytes.Clone(in)
			got, err := rewrite.Rewrite(in, nil)
			if err != nil {
				t.Fatalf("Rewrite: %v", err)
			}
			if !bytes.Equal(got, orig) {
				t.Errorf("Rewrite with no rule gave\n%q\nwant the input\n%q", got, orig)
			}
			if !bytes.Equal(in, orig) {
				t.Errorf("Rewrite changed its input in place")
			}
		})
	}
}

// M-003.AC-06: the strings that a path names are handed to Replace with
// their decoded bytes, in the order of the value, and the result reads
// back with each new string at its place: site_admins with a quote, a
// backslash, and a multibyte letter in its logins.
func TestRewriteHandsEachNamedStringToReplaceAndReadsBackTheNewOne(t *testing.T) {
	in := readSeed(t, "cases", "site-admins.in")
	var seen []string
	out, err := rewrite.Rewrite(in, []rewrite.Rule{{Path: "*", Replace: func(old []byte) []byte {
		seen = append(seen, string(old))
		return []byte("login-" + string(rune('a'+len(seen)-1)))
	}}})
	if err != nil {
		t.Fatalf("Rewrite: %v", err)
	}
	wantSeen := []string{"rcnry_admin", "rcnry_o'brien", `rcnry_back\slash`, "rcnry_zoë"}
	if strings.Join(seen, "|") != strings.Join(wantSeen, "|") {
		t.Errorf("Replace saw %q, want %q", seen, wantSeen)
	}
	want := `a:4:{i:0;s:7:"login-a";i:1;s:7:"login-b";i:2;s:7:"login-c";i:3;s:7:"login-d";}`
	if string(out) != want {
		t.Errorf("Rewrite gave %q, want %q", out, want)
	}

	var back []string
	again, err := rewrite.Rewrite(out, []rewrite.Rule{{Path: "*", Replace: func(old []byte) []byte {
		back = append(back, string(old))
		return old
	}}})
	if err != nil {
		t.Fatalf("Rewrite of its own output: %v", err)
	}
	if strings.Join(back, "|") != "login-a|login-b|login-c|login-d" {
		t.Errorf("the output reads back as %q", back)
	}
	if !bytes.Equal(again, out) {
		t.Errorf("Rewrite with Replace returning the old bytes gave %q, want %q", again, out)
	}
}

// M-003.AC-06 (D-05): a value that cannot be read whole is unreadable,
// with a rule and with none: a length in characters instead of bytes, a
// length past the string, an unknown token, a C: object, data after the
// end, a cut value, nesting deeper than PHP's 4096, and plain text. A
// double-serialized value with a wrong inner length is unreadable when
// a rule's path goes through its string, and reads as a plain string
// with no rule.
func TestRewriteReportsAValueThatCannotBeReadAsUnreadable(t *testing.T) {
	entries, err := os.ReadDir(filepath.Join("testdata", "unreadable"))
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) < 9 {
		t.Fatalf("testdata/unreadable holds %d values, want the 9 of gen-seeds.php", len(entries))
	}
	for _, e := range entries {
		t.Run(strings.TrimSuffix(e.Name(), ".ser"), func(t *testing.T) {
			in := readSeed(t, "unreadable", e.Name())
			for _, rules := range [][]rewrite.Rule{
				{{Path: "*", Replace: func([]byte) []byte { return []byte("x") }}},
				{{Path: "credit", Replace: func([]byte) []byte { return nil }}},
			} {
				if _, err := rewrite.Rewrite(in, rules); !errors.Is(err, rewrite.ErrUnreadable) {
					t.Errorf("with the rule %q: error %v, want ErrUnreadable", rules[0].Path, err)
				}
			}
			out, err := rewrite.Rewrite(in, nil)
			if e.Name() == "double-inner-length.ser" {
				if err != nil || !bytes.Equal(out, in) {
					t.Errorf("with no rule: %q, %v; want the value as it is", out, err)
				}
			} else if !errors.Is(err, rewrite.ErrUnreadable) {
				t.Errorf("with no rule: error %v, want ErrUnreadable", err)
			}
		})
	}
}
