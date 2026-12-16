package anonymize_test

import (
	"bytes"
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/anonymize"
	"github.com/stefanoginella/wanonymizer/internal/pseudo"
	"github.com/stefanoginella/wanonymizer/internal/testutil"
)

// serialPayloadOut finds each serialized payload of the output rows.
var serialPayloadOut = regexp.MustCompile(`'(a:(?:[^'\\]|\\.)*\})'`)

// cp1252Rune are the characters of the bytes 0x80 to 0x9F of MySQL's
// latin1, which is cp1252, as MySQL converts them to UTF-8.
var cp1252Rune = [32]rune{
	0x20AC, 0x0081, 0x201A, 0x0192, 0x201E, 0x2026, 0x2020, 0x2021,
	0x02C6, 0x2030, 0x0160, 0x2039, 0x0152, 0x008D, 0x017D, 0x008F,
	0x0090, 0x2018, 0x2019, 0x201C, 0x201D, 0x2022, 0x2013, 0x2014,
	0x02DC, 0x2122, 0x0161, 0x203A, 0x0153, 0x009D, 0x017E, 0x0178,
}

// fromCP1252 returns b, latin1 bytes as MySQL reads them, in UTF-8: what
// a WordPress whose connection is UTF-8 reads from a latin1 table.
func fromCP1252(b []byte) []byte {
	var out []byte
	for _, c := range b {
		switch {
		case c < 0x80:
			out = append(out, c)
		case c < 0xA0:
			out = append(out, string(cp1252Rune[c-0x80])...)
		default:
			out = append(out, string(rune(c))...)
		}
	}
	return out
}

// readPHP reads one value of the PHP-serialized v from at, as PHP's
// unserialize() does for the tokens s, i, and a, with each s: length in
// bytes, and a string that starts with a: read as a value of its own.
// It returns the offset after the value, or an error.
func readPHP(v []byte, at int) (int, error) {
	num := func(end byte) (int, error) {
		i := bytes.IndexByte(v[at:], end)
		if i < 0 {
			return 0, fmt.Errorf("no %q after offset %d", end, at)
		}
		n, err := strconv.Atoi(string(v[at : at+i]))
		at += i + 1
		return n, err
	}
	if at+2 > len(v) || v[at+1] != ':' {
		return 0, fmt.Errorf("no token at offset %d", at)
	}
	tok := v[at]
	at += 2
	switch tok {
	case 'i':
		_, err := num(';')
		return at, err
	case 's':
		n, err := num(':')
		if err != nil {
			return 0, err
		}
		if at+n+3 > len(v) || v[at] != '"' || string(v[at+1+n:at+3+n]) != `";` {
			return 0, fmt.Errorf("s:%d at offset %d does not end at its length", n, at)
		}
		if s := v[at+1 : at+1+n]; bytes.HasPrefix(s, []byte("a:")) {
			end, err := readPHP(s, 0)
			if err != nil {
				return 0, fmt.Errorf("inner value at offset %d: %w", at, err)
			}
			if end != len(s) {
				return 0, fmt.Errorf("inner value at offset %d ends before its string", at)
			}
		}
		return at + n + 3, nil
	case 'a':
		n, err := num(':')
		if err != nil {
			return 0, err
		}
		if at >= len(v) || v[at] != '{' {
			return 0, fmt.Errorf("no { at offset %d", at)
		}
		at++
		for range 2 * n {
			if at, err = readPHP(v, at); err != nil {
				return 0, err
			}
		}
		if at >= len(v) || v[at] != '}' {
			return 0, fmt.Errorf("no } at offset %d", at)
		}
		return at + 1, nil
	}
	return 0, fmt.Errorf("unknown token %q at offset %d", tok, at-2)
}

// M-010 D-22 (report F-06): under SET NAMES latin1, a name that the
// sweep writes inside a PHP-serialized value keeps its accents as
// cp1252 bytes, and the s: length of the name, and of the serialized
// string around it, counts the name's UTF-8 bytes, so that a WordPress
// reading the latin1 table over a UTF-8 connection reads the value.
func TestSerializedNameUnderLatin1CountsItsUTF8Bytes(t *testing.T) {
	const rows = 200
	var b strings.Builder
	b.WriteString("SET NAMES latin1;\n")
	b.WriteString("CREATE TABLE `wp_forms_entries` (`id` bigint NOT NULL, `payload` longtext NOT NULL, PRIMARY KEY (`id`));\n")
	b.WriteString("INSERT INTO `wp_forms_entries` VALUES ")
	for i := 1; i <= rows; i++ {
		if i > 1 {
			b.WriteString(",")
		}
		inner := fmt.Sprintf(`a:1:{s:9:"full_name";s:13:"Rcnry Js %04d";}`, i)
		fmt.Fprintf(&b, `(%d,'a:2:{s:9:"full_name";s:13:"Rcnry Js %04d";s:4:"form";s:%d:"%s";}')`,
			i, i, len(inner), strings.ReplaceAll(inner, `"`, `\"`))
	}
	b.WriteString(";\n")
	var out, errb bytes.Buffer
	opts := anonymize.Options{Version: "test", Locale: pseudo.LocaleFR}
	if err := anonymize.Run(opts, strings.NewReader(b.String()), &out, &errb, testutil.SeededReader("serialized latin1 names")); err != nil {
		t.Fatalf("run failed: %v\nstderr:\n%s", err, errb.String())
	}
	ms := serialPayloadOut.FindAllSubmatch(out.Bytes(), -1)
	if len(ms) != rows {
		t.Fatalf("found %d payloads, want %d", len(ms), rows)
	}
	accented, bad := 0, 0
	for _, m := range ms {
		raw := bytes.ReplaceAll(bytes.ReplaceAll(bytes.ReplaceAll(m[1], []byte(`\\`), []byte(`\`)), []byte(`\'`), []byte(`'`)), []byte(`\"`), []byte(`"`))
		if bytes.ContainsFunc(raw, func(r rune) bool { return r >= 0x80 }) {
			accented++
		}
		if bytes.Contains(raw, []byte("Rcnry")) {
			t.Fatalf("payload %q keeps an original name", raw)
		}
		u := fromCP1252(raw)
		if end, err := readPHP(u, 0); err != nil || end != len(u) {
			bad++
			if bad <= 3 {
				t.Errorf("payload %q, read over a UTF-8 connection as %q, is unreadable: %v", raw, u, err)
			}
		}
	}
	t.Logf("%d of %d payloads hold an accented name, %d unreadable over UTF-8", accented, rows, bad)
	if accented == 0 {
		t.Errorf("no payload of %d holds an accented name in cp1252 bytes", rows)
	}
	if bad > 0 {
		t.Errorf("%d of %d payloads are unreadable over a UTF-8 connection", bad, rows)
	}
}
