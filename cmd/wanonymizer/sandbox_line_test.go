package main_test

import (
	"strings"
	"testing"
)

// mariadb-dump 10.11.8 writes its first line without the letter M. Later
// versions write the letter.
//
// M-004.AC-02 (M-003 F-03)
func TestFirstLineOfMariadbDumpAboutTheSandboxModeCanStandWithoutTheLetterM(t *testing.T) {
	const with, without = `/*M!999999\- enable the sandbox mode */`, `/*!999999\- enable the sandbox mode */`
	rest, ok := strings.CutPrefix(readDump(t, oldDump("mariadb-dump-10.11")), with)
	if !ok {
		t.Fatal("the dump does not start with the line about the sandbox mode")
	}
	dump := without + rest

	copied, _ := anonymize(t, dump)

	checkUsers(t, dump, copied, "wp_users (3 rows)")
	checkRest(t, dump, copied)
}
