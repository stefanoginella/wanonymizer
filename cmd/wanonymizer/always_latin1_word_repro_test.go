package main

import (
	"bytes"
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/testutil"
)

// M-006.AC-05: an always entry inside a longer word stays, also when the
// letter that joins it is a latin1 byte in a SET NAMES latin1 dump.
func TestAlwaysEntryInsideALatin1WordStays(t *testing.T) {
	for _, tc := range []struct {
		names string
		body  string
	}{
		{"utf8mb4", "Z\xc3\xbcrich office Zorblex\xc3\xa9 x"},
		{"latin1", "Z\xfcrich office Zorblex\xe9 x"},
	} {
		t.Run(tc.names, func(t *testing.T) {
			in := readTestdata(t, configFixture)
			in = bytes.Replace(in, []byte("SET NAMES utf8mb4"), []byte("SET NAMES "+tc.names), 1)
			old := []byte("'Thanks for choosing Zorblex! zorblexcorp and zorblex_x stay.'")
			if !bytes.Contains(in, old) {
				t.Fatal("fixture row not found")
			}
			in = bytes.Replace(in, old, []byte("'"+tc.body+"'"), 1)
			dir := t.TempDir()
			cfg := writeFile(t, dir, "wanonymizer.yaml", readTestdata(t, configDir+"/wanonymizer.yaml"))
			writeFile(t, dir, "wanonymizer.local.yaml", []byte("format: 1\nalways:\n  - rich\n  - Zorblex\n"))
			r, _ := wooRun(t, in, testutil.Realistic, testutil.FileInput, "latin1 repro", "--config", cfg)
			mustExit(t, r, 0)
			got := wooRows(t, r.stdout, "wp_acme_notes")[0][1]
			if got != tc.body {
				t.Errorf("SET NAMES %s: body %q, want it unchanged %q", tc.names, got, tc.body)
			}
		})
	}
}
