package main

import (
	"bytes"
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/testutil"
)

// Repro: an always entry in a CREATE TABLE comment string stays in the
// output while the same entry in a row value is replaced.
func TestAlwaysEntryInCreateTableCommentRepro(t *testing.T) {
	in := readTestdata(t, configFixture)
	old := []byte("  `data` longtext,\n  PRIMARY KEY (`id`)\n) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_520_ci;")
	neu := []byte("  `data` longtext COMMENT 'Zorblex data',\n  PRIMARY KEY (`id`)\n) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_520_ci COMMENT='Zorblex leads';")
	if !bytes.Contains(in, old) {
		t.Fatal("fixture DDL not found")
	}
	in = bytes.Replace(in, old, neu, 1)
	r, _ := wooRun(t, in, testutil.Realistic, testutil.FileInput, "s1", "--config", configCopy(t, true))
	mustExit(t, r, 0)
	for _, s := range []string{"Zorblex leads", "Zorblex data"} {
		if bytes.Contains(r.stdout, []byte(s)) {
			t.Errorf("output keeps the always entry in the DDL string %q", s)
		}
	}
	if bytes.Contains(bytes.ToLower(r.stdout), []byte("call zorblex")) {
		t.Errorf("row value not replaced")
	}
}
