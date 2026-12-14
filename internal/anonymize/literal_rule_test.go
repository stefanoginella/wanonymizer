package anonymize_test

import (
	"bytes"
	"encoding/json"
	"regexp"
	"strconv"
	"strings"
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/anonymize"
	"github.com/stefanoginella/wanonymizer/internal/testutil"
	"github.com/stefanoginella/wanonymizer/packs"
)

// literalText is the text of the literal rules of literalPack: UTF-8 with
// a quote and a slash, which a JSON string escapes and an s: length
// counts in bytes.
const literalText = `https://example.invalid/"é"`

// literalRule is the literal rule of literalText in YAML, single-quoted,
// as literalText holds no single quote.
const literalRule = `{value: '` + literalText + `'}`

const literalPack = `format: 1
tables:
  - suffix: acme_items
    match: [id, lock, data, payload]
    columns:
      id: keep
      lock: ` + literalRule + `
      data:
        serialized:
          site.url: ` + literalRule + `
      payload:
        json:
          site.url: ` + literalRule + `
  - suffix: acme_meta
    match: [meta_id, meta_key, meta_value]
    columns: {meta_id: keep, meta_key: keep}
    keys:
      key: meta_key
      value: meta_value
      rules:
        lock: ` + literalRule + `
`

// literalRow reads a row of acme_items in the output: the ID, then the
// lock, data, and payload values, SQL escapes undone ("NULL" for NULL).
var literalRow = regexp.MustCompile(`\((\d+),(NULL|'(?:[^'\\]|\\.)*'),'((?:[^'\\]|\\.)*)','((?:[^'\\]|\\.)*)'\)`)

// M-007 D-07, AC-04, AC-05 (risk: a rewritten value breaks the dump): the
// literal rule writes its text in a column, a key's value, a serialized
// field with its s: length in bytes, and a JSON field escaped, so the
// value still decodes to its text; an empty or NULL original stays as it
// is, and the original is gone.
func TestTheLiteralRuleWritesItsTextInAColumnAKeyAndAField(t *testing.T) {
	p, err := packs.Load([]byte(literalPack))
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	data := `a:1:{s:4:"site";a:2:{s:3:"url";s:22:"https://orig-shop.test";s:4:"name";s:4:"Shop";}}`
	payload := `{"site":{"url":"https:\/\/orig-shop.test","name":"Shop"}}`
	in := "SET NAMES utf8mb4;\n" +
		"CREATE TABLE `wp_acme_items` (`id` bigint, `lock` varchar(100), `data` longtext, `payload` longtext);\n" +
		"INSERT INTO `wp_acme_items` VALUES (1,'https://orig-shop.test','" + sqlQuote.Replace(data) + "','" + sqlQuote.Replace(payload) + "')," +
		"(2,'','',''),(3,NULL,'','');\n" +
		"CREATE TABLE `wp_acme_meta` (`meta_id` bigint, `meta_key` varchar(255), `meta_value` longtext);\n" +
		"INSERT INTO `wp_acme_meta` VALUES (1,'lock','https://orig-shop.test'),(2,'lock','');\n"
	var stdout, stderr bytes.Buffer
	opts := anonymize.Options{Version: "test", Pack: p}
	if err := anonymize.Run(opts, strings.NewReader(in), &stdout, &stderr, testutil.SeededReader("literal")); err != nil {
		t.Fatalf("run: %v\n%s", err, stderr.String())
	}
	out := stdout.String()
	if strings.Contains(out, "orig-shop") {
		t.Errorf("the output holds the original URL:\n%s", out)
	}
	rows := map[string][]string{}
	for _, m := range literalRow.FindAllStringSubmatch(out, -1) {
		rows[m[1]] = []string{sqlUnquote.Replace(m[2]), sqlUnquote.Replace(m[3]), sqlUnquote.Replace(m[4])}
	}
	quoted := "'" + literalText + "'"
	if got := rows["1"]; len(got) != 3 || got[0] != quoted {
		t.Fatalf("row 1 of acme_items: %q, want the lock %s", got, quoted)
	}
	wantData := `a:1:{s:4:"site";a:2:{s:3:"url";s:` + strconv.Itoa(len(literalText)) + `:"` + literalText + `";s:4:"name";s:4:"Shop";}}`
	if rows["1"][1] != wantData {
		t.Errorf("data: %s, want %s", rows["1"][1], wantData)
	}
	var decoded struct {
		Site struct{ URL, Name string }
	}
	if err := json.Unmarshal([]byte(rows["1"][2]), &decoded); err != nil {
		t.Errorf("payload %s is no JSON: %v", rows["1"][2], err)
	}
	if decoded.Site.URL != literalText || decoded.Site.Name != "Shop" {
		t.Errorf("payload decodes to %+v, want the url %q and the name Shop", decoded.Site, literalText)
	}
	for id, want := range map[string][]string{"2": {"''", "", ""}, "3": {"NULL", "", ""}} {
		if got := rows[id]; len(got) != 3 || got[0] != want[0] || got[1] != "" || got[2] != "" {
			t.Errorf("row %s of acme_items: %q, want %q", id, got, want)
		}
	}
	for _, want := range []string{"(1,'lock'," + quoted + ")", "(2,'lock','')"} {
		if !strings.Contains(sqlUnquote.Replace(out), want) {
			t.Errorf("the output has no acme_meta row %s:\n%s", want, out)
		}
	}
}
