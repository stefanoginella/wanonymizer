package anonymize_test

import (
	"bytes"
	"encoding/json"
	"fmt"
	"regexp"
	"strings"
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/anonymize"
	"github.com/stefanoginella/wanonymizer/internal/pseudo"
	"github.com/stefanoginella/wanonymizer/internal/testutil"
)

// jsonNameRows is how many rows the plugin table holds: enough that the
// fr and es lists give accented first names.
const jsonNameRows = 200

// jsonPayloadOut finds each JSON payload of the output rows.
var jsonPayloadOut = regexp.MustCompile(`'(\{(?:[^'\\]|\\.)*\})'`)

// runJSONNames anonymizes a plugin table without a rule, each row of
// which holds a JSON value with a first_name property (a name hint),
// under SET NAMES charset and locale, and returns the first_name of each
// payload of the output.
func runJSONNames(t *testing.T, charset string, locale pseudo.Locale) []string {
	t.Helper()
	var b strings.Builder
	b.WriteString("SET NAMES " + charset + ";\n")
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
		t.Fatalf("run failed: %v\nstderr:\n%s", err, errb.String())
	}
	var names []string
	for _, m := range jsonPayloadOut.FindAllStringSubmatch(out.String(), -1) {
		raw := strings.NewReplacer(`\\`, `\`, `\'`, `'`, `\"`, `"`).Replace(m[1])
		var v map[string]string
		if err := json.Unmarshal([]byte(raw), &v); err != nil {
			t.Fatalf("payload %q is no JSON object of strings: %v", raw, err)
		}
		names = append(names, v["first_name"])
	}
	if len(names) != jsonNameRows {
		t.Fatalf("found %d payloads, want %d:\n%s", len(names), jsonNameRows, out.String())
	}
	return names
}

// The finding: under SET NAMES latin1, a first name that the sweep
// writes into a JSON leaf loses each accented letter to U+FFFD, where
// M-010.AC-03 keeps it as a character of the dump's charset. The
// utf8mb4 runs show the same lists give accented names in that leaf.
func TestJSONLeafNameKeepsAccentsUnderLatin1(t *testing.T) {
	for _, locale := range []pseudo.Locale{pseudo.LocaleFR, pseudo.LocaleES} {
		for _, charset := range []string{"utf8mb4", "latin1"} {
			t.Run(string(locale)+" "+charset, func(t *testing.T) {
				names := runJSONNames(t, charset, locale)
				accented, broken := 0, []string{}
				for _, n := range names {
					if strings.ContainsRune(n, '\uFFFD') {
						broken = append(broken, n)
						continue
					}
					for _, r := range n {
						if r >= 0x80 {
							accented++
							break
						}
					}
				}
				t.Logf("%s %s: %d of %d names accented, %d with U+FFFD", locale, charset, accented, len(names), len(broken))
				if len(broken) > 0 {
					show := broken
					if len(show) > 5 {
						show = show[:5]
					}
					t.Errorf("%d first names of JSON leaves hold U+FFFD for an accented letter, e.g. %q", len(broken), show)
				}
				if accented == 0 {
					t.Errorf("no first name of %d JSON leaves keeps an accented letter", len(names))
				}
			})
		}
	}
}
