package main

import (
	"bytes"
	"fmt"
	"regexp"
	"testing"
	"unicode/utf8"

	"github.com/stefanoginella/wanonymizer/internal/testutil"
)

// A swept name-hint value with a _utf8mb4 introducer, under SET NAMES
// latin1 and --locale fr, must stay valid utf8mb4 inside its introducer.
func TestReproIntroducedNameKeepsIntroducerCharset(t *testing.T) {
	var rows []string
	for id := 1; id <= 300; id++ {
		rows = append(rows, fmt.Sprintf("(%d,_utf8mb4'Rcnry%d')", id, id))
	}
	dump := "SET NAMES latin1;\n" + ddl("wp_plugin_people", []string{
		"`id` bigint unsigned NOT NULL AUTO_INCREMENT",
		"`first_name` varchar(100) NOT NULL DEFAULT ''",
	}) + insert("wp_plugin_people", rows...)
	r := runCLI(t, []string{"anonymize", "--locale", "fr", writeFile(t, t.TempDir(), "dump.sql", []byte(dump))}, nil, testutil.SeededReader("repro"))
	mustExit(t, r, 0)
	re := regexp.MustCompile(`_utf8mb4'([^']*)'`)
	ms := re.FindAllSubmatch(r.stdout, -1)
	if len(ms) == 0 {
		t.Fatalf("no _utf8mb4 literal in the output:\n%s", r.stdout)
	}
	bad, changed := 0, 0
	for _, m := range ms {
		if !bytes.HasPrefix(m[1], []byte("Rcnry")) {
			changed++
		}
		if !utf8.Valid(m[1]) {
			bad++
			if bad <= 3 {
				t.Errorf("invalid utf8mb4 inside _utf8mb4 introducer: %q", m[0])
			}
		}
	}
	t.Logf("%d introduced literals, %d replaced, %d invalid utf8mb4", len(ms), changed, bad)
}
