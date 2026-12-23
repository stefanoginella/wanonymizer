package main

import (
	"bytes"
	"testing"
)

// olderKeyRows are the rows that the output of an older-version dump
// holds in the core tables of keys and in wp_links. A default run
// removes the rows of session_tokens, _application_passwords, auth_key,
// mailserver_pass, and the transient with its timeout. --strict also
// removes the rows of the plugin's own keys (acme_*), which have no
// rule.
var olderKeyRows = map[string]map[string]int{
	defaultMode: {
		"wp_usermeta": 12, "wp_postmeta": 4, "wp_commentmeta": 2, "wp_termmeta": 1,
		"wp_links": 1, "wp_options": 9,
	},
	strictMode: {
		"wp_usermeta": 10, "wp_postmeta": 2, "wp_commentmeta": 1, "wp_termmeta": 0,
		"wp_links": 1, "wp_options": 7,
	},
}

// Q-012.AC-01: a default and a --strict run on a dump of an older
// version leave neither the IP address of a login session nor the last
// one of an application password in the output, stderr, or the JSON
// report, and keep each row of the tables of keys and of wp_links that
// no rule removes.
func TestQ012ADumpOfAnOlderVersionKeepsItsKeyRowsAndNoLoginAddress(t *testing.T) {
	addresses := []string{"10.0.0.1", "10.0.0.2"}
	for _, v := range olderVersions {
		for _, mode := range []string{defaultMode, strictMode} {
			t.Run(v.fixture+"/"+mode, func(t *testing.T) {
				in := readTestdata(t, v.fixture+".sql")
				for _, a := range addresses {
					if !bytes.Contains(in, []byte(a)) {
						t.Fatalf("%s.sql does not hold %q, which this test looks for", v.fixture, a)
					}
				}

				var args []string
				if mode == strictMode {
					args = append(args, "--strict")
				}
				r, _, report := anonymizeDump(t, string(in), args...)
				assertNoValue(t, "stdout", r.stdout, addresses)
				assertNoValue(t, "stderr", r.stderr, addresses)
				assertNoValue(t, "the JSON report", report, addresses)
				for table, want := range olderKeyRows[mode] {
					if got := len(rowCells(t, r.stdout, table)); got != want {
						t.Errorf("the output holds %d rows of %s, want %d", got, table, want)
					}
				}
			})
		}
	}
}
