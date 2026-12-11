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
// latin1 and --locale fr, must stay valid utf8mb4 inside its introducer,
// and keep its accented letters there (report F-42): the introducer's
// charset holds them, where the ASCII form would drop them.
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
	bad, changed, accented := 0, 0, 0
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
		if bytes.ContainsFunc(m[1], func(r rune) bool { return r >= 0x80 }) {
			accented++
		}
	}
	t.Logf("%d introduced literals, %d replaced, %d invalid utf8mb4, %d accented", len(ms), changed, bad, accented)
	if changed != len(ms) {
		t.Errorf("%d of %d introduced names were not replaced", len(ms)-changed, len(ms))
	}
	if accented == 0 {
		t.Errorf("no replaced name of %d inside _utf8mb4 holds an accented letter", changed)
	}
}
