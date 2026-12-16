package main

import (
	"bytes"
	"strings"
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/testutil"
)

func TestReproAlwaysEntryInKeyName(t *testing.T) {
	dump := string(readTestdata(t, configFixture))
	old := "(7,\x27acme_banner\x27"
	if !strings.Contains(dump, old) {
		t.Fatal("fixture changed")
	}
	dump = strings.Replace(dump, old, "(8,\x27zorblex-banner\x27,\x27hello\x27,\x27on\x27),"+old, 1)
	r, rep := wooRun(t, []byte(dump), testutil.Realistic, testutil.FileInput, "repro", "--config", fixtureConfig)
	mustExit(t, r, 0)
	t.Logf("stdout has zorblex-banner: %v", bytes.Contains(bytes.ToLower(r.stdout), []byte("zorblex-banner")))
	for _, l := range strings.Split(string(r.stderr), "\n") {
		if strings.Contains(strings.ToLower(l), "zorblex") {
			t.Logf("stderr line: %q", l)
		}
	}
	i := bytes.Index(bytes.ToLower(rep), []byte("zorblex"))
	if i >= 0 {
		t.Logf("json: %s", rep[max(0, i-120):min(len(rep), i+60)])
	}
	assertNoListWord(t, "stderr", r.stderr, alwaysEntries)
	assertNoListWord(t, "the --report JSON", rep, alwaysEntries)
}
