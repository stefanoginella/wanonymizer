package anonymize_test

import (
	"bytes"
	"encoding/json"
	"strconv"
	"strings"
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/anonymize"
	"github.com/stefanoginella/wanonymizer/internal/testutil"
	"github.com/stefanoginella/wanonymizer/packs"
)

// M-007 D-07, F-23 (risk: a rewritten value breaks the dump: a
// serialized length, a charset): in a latin1 dump, a literal rule's text
// with a letter beyond ASCII is written in its cp1252 bytes in a column
// and in a serialized field, whose s: length counts the text's UTF-8
// bytes, as WordPress reads a latin1 table over a UTF-8 connection; in a
// JSON field it stays UTF-8 behind \u escapes, so the value decodes to
// the text.
func TestTheLiteralRuleWritesItsCP1252FormInALatin1Dump(t *testing.T) {
	p, err := packs.Load([]byte(literalPack))
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	data := `a:1:{s:4:"site";a:2:{s:3:"url";s:22:"https://orig-shop.test";s:4:"name";s:4:"Shop";}}`
	payload := `{"site":{"url":"https:\/\/orig-shop.test","name":"Shop"}}`
	in := "SET NAMES latin1;\n" +
		"CREATE TABLE `wp_acme_items` (`id` bigint, `lock` varchar(100), `data` longtext, `payload` longtext) DEFAULT CHARSET=latin1;\n" +
		"INSERT INTO `wp_acme_items` VALUES (1,'https://orig-shop.test','" + sqlQuote.Replace(data) + "','" + sqlQuote.Replace(payload) + "');\n"
	var stdout, stderr bytes.Buffer
	opts := anonymize.Options{Version: "test", Pack: p}
	if err := anonymize.Run(opts, strings.NewReader(in), &stdout, &stderr, testutil.SeededReader("literal latin1")); err != nil {
		t.Fatalf("run: %v\n%s", err, stderr.String())
	}
	m := literalRow.FindStringSubmatch(stdout.String())
	if m == nil {
		t.Fatalf("no row of acme_items in the output:\n%q", stdout.String())
	}
	cp1252 := strings.ReplaceAll(literalText, "é", "\xe9")
	if got := sqlUnquote.Replace(m[2]); got != "'"+cp1252+"'" {
		t.Errorf("lock: %q, want %q", got, "'"+cp1252+"'")
	}
	wantData := `a:1:{s:4:"site";a:2:{s:3:"url";s:` + strconv.Itoa(len(literalText)) + `:"` + cp1252 + `";s:4:"name";s:4:"Shop";}}`
	if got := sqlUnquote.Replace(m[3]); got != wantData {
		t.Errorf("data: %q, want %q", got, wantData)
	}
	got := sqlUnquote.Replace(m[4])
	if strings.ContainsFunc(got, func(r rune) bool { return r >= 0x80 }) {
		t.Errorf("payload %q holds a byte beyond ASCII, want \\u escapes", got)
	}
	var decoded struct {
		Site struct{ URL, Name string }
	}
	if err := json.Unmarshal([]byte(got), &decoded); err != nil || decoded.Site.URL != literalText {
		t.Errorf("payload %q decodes to %+v (%v), want the url %q", got, decoded.Site, err, literalText)
	}
}
