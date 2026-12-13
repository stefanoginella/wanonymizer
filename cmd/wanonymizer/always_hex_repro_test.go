package main

import (
	"bytes"
	"encoding/hex"
	"strings"
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/testutil"
)

// M-006.AC-05, D-07, D-15 (review finding F-51): the always list reads
// string values only: a blob that the dump writes as a hex literal keeps
// its bytes, an entry in them included, while the same entry in a string
// of the row is replaced.
func TestAnAlwaysEntryInAHexLiteralKeepsItsBytes(t *testing.T) {
	dir := t.TempDir()
	cfg := writeFile(t, dir, "wanonymizer.yaml", []byte("format: 1\n"))
	writeFile(t, dir, "wanonymizer.local.yaml", []byte("format: 1\nalways:\n  - Zorblex\n"))
	blob := "0x" + strings.ToUpper(hex.EncodeToString([]byte("Zorblex blob")))
	table := ddl("wp_acme_files", []string{"`id` bigint unsigned NOT NULL", "`data` blob", "`title` text NOT NULL"})
	dump := "/*!40101 SET NAMES utf8mb4 */;\n" + table + insert("wp_acme_files", "(1,"+blob+",'Zorblex file')")
	r, _ := wooRun(t, []byte(dump), testutil.Realistic, testutil.FileInput, "always hex", "--config", cfg)
	mustExit(t, r, 0)
	if !bytes.Contains(r.stdout, []byte("(1,"+blob+",")) {
		t.Errorf("the hex literal %s is not in the output as it was:\n%s", blob, r.stdout)
	}
	if bytes.Contains(r.stdout, []byte("'Zorblex file'")) {
		t.Errorf("the always entry in the string stays:\n%s", r.stdout)
	}
}
