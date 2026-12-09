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

// nestedFitRows is how many rows each nested fit table holds: enough
// that the fr lists give accented names in most shapes.
const nestedFitRows = 200

var (
	// nestedFitOut finds the payload of each output row: the last string
	// of its tuple.
	nestedFitOut = regexp.MustCompile(`,'((?:[^'\\]|\\.)*)'\)`)
	sqlQuote     = strings.NewReplacer(`\`, `\\`, `'`, `\'`)
	sqlUnquote   = strings.NewReplacer(`\\`, `\`, `\'`, `'`, `\"`, `"`)
)

// written returns the characters of v, a value of the output under SET
// NAMES charset: a byte each under latin1, as MySQL reads it, else a
// UTF-8 character each.
func written(charset, v string) int {
	if charset == "latin1" {
		return len(v)
	}
	return utf8.RuneCountInString(v)
}

// runNested anonymizes, with --locale fr, a plugin table without a rule
// under SET NAMES charset whose payload column declares the length of
// its longest row, counted as written, and returns the payloads of the
// output in row order, and that length.
func runNested(t *testing.T, table, charset string, rows []string) (payloads []string, limit int) {
	t.Helper()
	for _, r := range rows {
		limit = max(limit, written(charset, r))
	}
	var b strings.Builder
	b.WriteString("SET NAMES " + charset + ";\n")
	fmt.Fprintf(&b, "CREATE TABLE `%s` (`id` bigint NOT NULL, `payload` varchar(%d) NOT NULL, PRIMARY KEY (`id`));\n", table, limit)
	fmt.Fprintf(&b, "INSERT INTO `%s` VALUES ", table)
	for i, r := range rows {
		if i > 0 {
			b.WriteString(",")
		}
		fmt.Fprintf(&b, "(%d,'%s')", i+1, sqlQuote.Replace(r))
	}
	b.WriteString(";\n")
	var out, errb bytes.Buffer
	opts := anonymize.Options{Version: "test", Locale: pseudo.LocaleFR}
	if err := anonymize.Run(opts, strings.NewReader(b.String()), &out, &errb, testutil.SeededReader("nested fit")); err != nil {
		t.Fatalf("run failed: %v\nstderr:\n%s", err, errb.String())
	}
	for _, m := range nestedFitOut.FindAllStringSubmatch(out.String(), -1) {
		payloads = append(payloads, sqlUnquote.Replace(m[1]))
	}
	if len(payloads) != len(rows) {
		t.Fatalf("found %d payloads, want %d:\n%s", len(payloads), len(rows), out.String())
	}
	return payloads, limit
}

// checkNestedFit runs rows through runNested and fails for each payload
// that is longer than its column, and when the sweep changed none.
func checkNestedFit(t *testing.T, charset string, rows []string) {
	t.Helper()
	payloads, limit := runNested(t, "wp_forms_entries", charset, rows)
	over, changed, first := 0, 0, ""
	for i, p := range payloads {
		if p != rows[i] {
			changed++
		}
		if n := written(charset, p); n > limit {
			over++
			if first == "" {
				first = fmt.Sprintf("%d > %d: %q (was %q)", n, limit, p, rows[i])
			}
		}
	}
	if changed == 0 {
		t.Fatalf("the sweep changed no payload of %d", len(rows))
	}
	if over > 0 {
		t.Errorf("%d of %d payloads are longer than varchar(%d); first: %s", over, len(rows), limit, first)
	}
}

// makeRows returns nestedFitRows rows, row(1) to row(nestedFitRows).
func makeRows(row func(i int) string) []string {
	rows := make([]string, nestedFitRows)
	for i := range rows {
		rows[i] = row(i + 1)
	}
	return rows
}

// M-010.AC-03, F-43: under SET NAMES latin1, a name written into a JSON
// leaf turns the leaf's other accented text into 6-character \u escapes
// too, and a name in a JSON value inside a JSON string doubles the
// backslash of each of its escapes; every value must still fit its
// column.
func TestNameInLatin1JSONLeafFitsColumnWithItsOtherText(t *testing.T) {
	cases := map[string]func(i int) string{
		"serialized with accented text, short name": func(i int) string {
			return fmt.Sprintf(`{"data":"a:2:{s:9:\"full_name\";s:4:\"R%03d\";s:5:\"label\";s:8:\"Orléans\";}"}`, i%1000)
		},
		"serialized with accented text, long name": func(i int) string {
			return fmt.Sprintf(`{"data":"a:2:{s:9:\"full_name\";s:13:\"Rcnry Js %04d\";s:5:\"label\";s:8:\"Orléans\";}"}`, i)
		},
		"JSON inside a JSON string": func(i int) string {
			l := 8 + i%23
			return fmt.Sprintf(`{"data":"{\"full_name\":\"R%03d%s\"}","pad":"%s"}`, i, strings.Repeat("r", l-4), strings.Repeat("p", 31-l))
		},
	}
	for name, row := range cases {
		t.Run(name, func(t *testing.T) { checkNestedFit(t, "latin1", makeRows(row)) })
	}
}

// M-010.AC-03, F-43: under SET NAMES latin1 a column counts a byte per
// character, so a JSON value whose untouched leaf holds UTF-8 letters
// is longer than its character count, and a name written into another
// leaf must still keep it in its column.
func TestLatin1ValueFitsColumnCountedInBytes(t *testing.T) {
	checkNestedFit(t, "latin1", makeRows(func(i int) string {
		return fmt.Sprintf(`{"first_name":"Rcnry%04d","label":"éèêëàâ"}`, i)
	}))
}

// M-010.AC-03, F-43: under SET NAMES utf8mb4, an accented name in a
// serialized value inside a JSON string counts more bytes than
// characters in its s:, which must keep its digits, so that the value
// fits its column.
func TestSerializedNameInUTF8JSONStringFitsColumn(t *testing.T) {
	checkNestedFit(t, "utf8mb4", makeRows(func(i int) string {
		return fmt.Sprintf(`{"data":"a:1:{s:9:\"full_name\";s:9:\"Rcnry%04d\";}"}`, i)
	}))
}

// M-010.AC-03, F-44: an accented name in a serialized string inside a
// serialized value counts more bytes than characters (under latin1 its
// UTF-8 bytes, D-22), which must not give the outer s: one more digit,
// so that the value fits its column.
func TestNameInDoublySerializedValueFitsColumn(t *testing.T) {
	cases := map[string]func(i int) string{
		"outer s: at 99": func(i int) string {
			head := fmt.Sprintf(`a:2:{s:9:"full_name";s:13:"Rcnry Js %04d";s:4:"note";`, i)
			l := 99 - len(head) - len(`s:00:"";`) - 1
			inner := head + fmt.Sprintf(`s:%d:"%s";}`, l, strings.Repeat("x", l))
			return fmt.Sprintf(`a:1:{s:4:"form";s:%d:"%s";}`, len(inner), inner)
		},
		"short name": func(i int) string {
			inner := fmt.Sprintf(`a:2:{s:9:"full_name";s:4:"R%03d";s:3:"pad";s:48:"%s";}`, i%1000, strings.Repeat("lorem ", 8))
			return fmt.Sprintf(`a:1:{s:4:"data";s:%d:"%s";}`, len(inner), inner)
		},
	}
	for name, row := range cases {
		for _, charset := range []string{"latin1", "utf8mb4"} {
			t.Run(name+" "+charset, func(t *testing.T) { checkNestedFit(t, charset, makeRows(row)) })
		}
	}
}
