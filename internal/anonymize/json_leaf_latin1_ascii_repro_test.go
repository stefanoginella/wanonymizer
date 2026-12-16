package anonymize_test

import (
	"bytes"
	"fmt"
	"strings"
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/anonymize"
	"github.com/stefanoginella/wanonymizer/internal/pseudo"
	"github.com/stefanoginella/wanonymizer/internal/testutil"
)

// Under SET NAMES latin1, a name in a JSON leaf must be written with \u
// escapes, so the JSON text holds only ASCII bytes (M-010.AC-03).
func TestJSONLeafNameLatin1IsASCIIEscaped(t *testing.T) {
	for _, locale := range []pseudo.Locale{pseudo.LocaleFR, pseudo.LocaleES} {
		t.Run(string(locale), func(t *testing.T) {
			var b strings.Builder
			b.WriteString("SET NAMES latin1;\n")
			b.WriteString("CREATE TABLE `wp_forms_entries` (`id` bigint NOT NULL, `payload` longtext NOT NULL, PRIMARY KEY (`id`));\n")
			b.WriteString("INSERT INTO `wp_forms_entries` VALUES ")
			for i := 1; i <= jsonNameRows; i++ {
				if i > 1 {
					b.WriteString(",")
				}
				fmt.Fprintf(&b, `(%d,'{"first_name":"Rcnry Json %d"}')`, i, i)
			}
			b.WriteString(";\n")
			var out, errb bytes.Buffer
			opts := anonymize.Options{Version: "test", Locale: locale}
			if err := anonymize.Run(opts, strings.NewReader(b.String()), &out, &errb, testutil.SeededReader("json leaf latin1")); err != nil {
				t.Fatalf("run failed: %v", err)
			}
			escaped, raw := 0, []string{}
			for _, m := range jsonPayloadOut.FindAllStringSubmatch(out.String(), -1) {
				p := m[1]
				for i := 0; i < len(p); i++ {
					if p[i] >= 0x80 {
						raw = append(raw, p)
						break
					}
				}
				if strings.Contains(p, `\\u00`) {
					escaped++
				}
			}
			if len(raw) > 0 {
				t.Errorf("%d payloads hold raw non-ASCII bytes under latin1, e.g. %q", len(raw), raw[0])
			}
			if escaped == 0 {
				t.Errorf("no payload holds a \\u escape of an accented letter")
			}
			t.Logf("%s: %d escaped, %d raw", locale, escaped, len(raw))
		})
	}
}
