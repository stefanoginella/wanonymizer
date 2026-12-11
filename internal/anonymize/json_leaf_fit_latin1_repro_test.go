package anonymize_test

import (
	"bytes"
	"fmt"
	"regexp"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/stefanoginella/wanonymizer/internal/anonymize"
	"github.com/stefanoginella/wanonymizer/internal/pseudo"
	"github.com/stefanoginella/wanonymizer/internal/testutil"
)

var fitPayloadOut = regexp.MustCompile(`'(\{(?:[^'\\]|\\.)*\}|a:(?:[^'\\]|\\.)*\})'`)

// fitCase is a plugin table whose payload column declares limit
// characters, each row of which holds row(i), a value of exactly that
// many characters with a name hint in it, under SET NAMES charset.
type fitCase struct {
	charset string
	limit   int
	row     func(i int) string
}

// The finding: under SET NAMES latin1, a JSON value in a varchar(22)
// column whose first_name leaf the sweep fills with an accented name
// comes out longer than 22 characters (each accented letter is a 6
// character \u escape), where M-010.AC-03 says every value fits its
// column's declared length counted in characters. The same holds under
// utf8mb4 for a leaf whose old string writes \u escapes, and for the s:
// length of a serialized leaf that an accented name makes longer.
func TestJSONLeafNameFitsColumnUnderLatin1(t *testing.T) {
	jsonRow := func(i int) string { return fmt.Sprintf(`{"first_name":"R%04d"}`, i) }
	cases := map[string]fitCase{
		"json utf8mb4":       {"utf8mb4", 22, jsonRow},
		"json latin1":        {"latin1", 22, jsonRow},
		"json utf8mb4 \\u":   {"utf8mb4", 27, func(i int) string { return fmt.Sprintf(`{"first_name":"R\\u00e9%03d"}`, i%1000) }},
		"serialized utf8mb4": {"utf8mb4", 38, func(i int) string { return fmt.Sprintf(`a:1:{s:9:"full_name";s:9:"Rcnry%04d";}`, i) }},
		"serialized latin1":  {"latin1", 38, func(i int) string { return fmt.Sprintf(`a:1:{s:9:"full_name";s:9:"Rcnry%04d";}`, i) }},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			var b strings.Builder
			b.WriteString("SET NAMES " + c.charset + ";\n")
			fmt.Fprintf(&b, strings.ReplaceAll("CREATE TABLE ~wp_forms_entries~ (~id~ bigint NOT NULL, ~payload~ varchar(%d) NOT NULL, PRIMARY KEY (~id~));\n", "~", "\x60"), c.limit)
			b.WriteString(strings.ReplaceAll("INSERT INTO ~wp_forms_entries~ VALUES ", "~", "\x60"))
			for i := 1; i <= 200; i++ {
				if i > 1 {
					b.WriteString(",")
				}
				fmt.Fprintf(&b, `(%d,'%s')`, i, c.row(i))
			}
			b.WriteString(";\n")
			var out, errb bytes.Buffer
			opts := anonymize.Options{Version: "test", Locale: pseudo.LocaleFR}
			if err := anonymize.Run(opts, strings.NewReader(b.String()), &out, &errb, testutil.SeededReader("json leaf fit latin1")); err != nil {
				t.Fatalf("run failed: %v\nstderr:\n%s", err, errb.String())
			}
			ms := fitPayloadOut.FindAllStringSubmatch(out.String(), -1)
			if len(ms) != 200 {
				t.Fatalf("found %d payloads, want 200", len(ms))
			}
			over, longest, show := 0, 0, ""
			for _, m := range ms {
				raw := strings.NewReplacer(`\\`, `\`, `\'`, `'`, `\"`, `"`).Replace(m[1])
				n := utf8.RuneCountInString(raw)
				if c.charset == "latin1" {
					n = len(raw)
				}
				if n > c.limit {
					over++
					if n > longest {
						longest, show = n, raw
					}
				}
			}
			t.Logf("%s: %d of 200 payloads over %d characters, longest %d %q", name, over, c.limit, longest, show)
			if over > 0 {
				t.Errorf("%d payloads are longer than varchar(%d), longest %d: %q", over, c.limit, longest, show)
			}
		})
	}
}
