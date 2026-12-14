package anonymize_test

import (
	"bytes"
	"strings"
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/anonymize"
	"github.com/stefanoginella/wanonymizer/internal/testutil"
	"github.com/stefanoginella/wanonymizer/packs"
)

// M-007 F-11, F-24 (D-07: a literal is never cut; constitution: partial
// output is never presented as complete): a literal rule's text that its
// column cannot hold stops the run with an error that quotes no part of
// it, in the column itself and in a field of a serialized or JSON value,
// where the value with the text does not fit the column either; the
// field is not emptied in its place.
func TestALiteralTooLongForItsColumnStopsTheRun(t *testing.T) {
	const text = "https://a-very-long-fixed-url.example.invalid/path"
	const pack = `format: 1
tables:
  - suffix: acme_items
    match: [id, lock, data, payload]
    columns:
      id: keep
      lock: {value: '` + text + `'}
      data:
        serialized:
          url: {value: '` + text + `'}
      payload:
        json:
          url: {value: '` + text + `'}
`
	p, err := packs.Load([]byte(pack))
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	for _, c := range []struct{ name, columns, row string }{
		{"column", "`lock` varchar(40), `data` longtext, `payload` longtext",
			`(1,'https://shop.test','','')`},
		{"serialized field", "`lock` longtext, `data` varchar(40), `payload` longtext",
			`(1,'','a:1:{s:3:"url";s:5:"x.com";}','')`},
		{"JSON field", "`lock` longtext, `data` longtext, `payload` varchar(40)",
			`(1,'','','{"url":"x.com"}')`},
	} {
		t.Run(c.name, func(t *testing.T) {
			in := "SET NAMES utf8mb4;\n" +
				"CREATE TABLE `wp_acme_items` (`id` bigint, " + c.columns + ");\n" +
				"INSERT INTO `wp_acme_items` VALUES " + c.row + ";\n"
			var stdout, stderr bytes.Buffer
			opts := anonymize.Options{Version: "test", Pack: p}
			err := anonymize.Run(opts, strings.NewReader(in), &stdout, &stderr, testutil.SeededReader("literal fit"))
			if err == nil {
				t.Fatalf("the run went on; output:\n%s", stdout.String())
			}
			for _, b := range []string{err.Error(), stderr.String()} {
				if strings.Contains(b, "a-very-long") {
					t.Errorf("the error quotes the rule's text: %s", b)
				}
			}
		})
	}
}
