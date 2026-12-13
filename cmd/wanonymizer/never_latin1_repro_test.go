package main

import (
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/testutil"
)

// M-006.AC-06, D-08, D-16 (review finding F-19): a never entry with a
// non-ASCII letter, written in UTF-8 in the local file, also stays where
// the statement reads its strings as latin1, in its cp1252 bytes: a
// value of a full-name column (a name hint) equal to it, in another ASCII
// case, is kept, and the report counts it; the utf8mb4 run is the
// control.
func TestANeverEntryWithAnAccentStaysInALatin1Value(t *testing.T) {
	dir := t.TempDir()
	cfg := writeFile(t, dir, "wanonymizer.yaml", []byte("format: 1\n"))
	writeFile(t, dir, "wanonymizer.local.yaml", []byte("format: 1\nnever:\n  - Zoë Ångström\n"))
	table := ddl("wp_acme_contacts", []string{"`id` bigint unsigned NOT NULL", "`full_name` varchar(100) NOT NULL"})
	for _, c := range []struct{ names, name string }{
		{"utf8mb4", "ZOë ÅNGSTRöM"},
		{"latin1", "ZO\xeb \xc5NGSTR\xf6M"},
	} {
		t.Run(c.names, func(t *testing.T) {
			dump := "/*!40101 SET NAMES " + c.names + " */;\n" + table + insert("wp_acme_contacts", "(1,'"+c.name+"')")
			r, rep := wooRun(t, []byte(dump), testutil.Realistic, testutil.FileInput, "never latin1", "--config", cfg)
			mustExit(t, r, 0)
			if got := wooRows(t, r.stdout, "wp_acme_contacts")[0][1]; got != c.name {
				t.Errorf("SET NAMES %s: full_name %q, want the never entry kept as %q", c.names, got, c.name)
			}
			if j := decodeReport(t, rep); j.NeverKept == nil || *j.NeverKept != 1 {
				t.Errorf("SET NAMES %s: never_kept %v, want 1", c.names, derefInt(j.NeverKept))
			}
		})
	}
}
