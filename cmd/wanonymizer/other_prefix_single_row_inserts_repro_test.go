package main

import (
	"strings"
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/testutil"
)

// Q-010.AC-01 (supersedes Q-004.AC-02), edge (review finding F-16):
// with --prefix wp_2_, the options table of another
// prefix written one row per INSERT (mysqldump --skip-extended-insert),
// and in several INSERTs of one table: an INSERT whose every row is a
// secret leaves no statement and no stray "VALUES ;", and the kept rows
// stay byte for byte, in each INSERT form of the D-06 tools.
func TestSecretRowsOfAnotherPrefixLeaveNoEmptyInsert(t *testing.T) {
	for _, f := range insertForms {
		t.Run(f.name, func(t *testing.T) {
			kept1 := f.row(2, "blogname", "Kcnry Blog")
			kept2 := f.row(3, "acme_flag", "kcnry-acme")
			kept3 := f.row(9, "acme_last", "kcnry-last")
			sec := func(id int, k string) string { return f.row(id, k, "xcnry-"+k) }
			in := stopHeader + optionsTable +
				f.insert([]string{sec(1, "auth_key")}) +
				f.insert([]string{kept1}) +
				f.insert([]string{sec(4, "mailserver_pass")}) +
				f.insert([]string{kept2}) +
				f.insert([]string{sec(5, "nonce_salt"), sec(6, "secret_key")}) +
				f.insert([]string{sec(7, "recovery_keys"), kept3, sec(8, "logged_in_key")}) +
				f.insert([]string{sec(10, "auth_salt")}) +
				"-- end\n"
			tail := f.end[strings.LastIndex(f.end, ";")+1:]
			want := stopHeader + optionsTable +
				tail +
				f.insert([]string{kept1}) +
				tail +
				f.insert([]string{kept2}) +
				tail +
				f.insert([]string{kept3}) +
				tail +
				"-- end\n"
			r := runDump(t, []string{"anonymize", "--prefix", "wp_2_"}, []byte(in), testutil.SeededReader("q004 one row "+f.name))
			mustExit(t, r, 0)
			assertNoCanary(t, "stdout", r.stdout, "xcnry")
			if strings.Contains(string(r.stdout), "VALUES ;") || strings.Contains(string(r.stdout), "VALUES\n;") {
				t.Errorf("a stray empty VALUES in the output:\n%q", r.stdout)
			}
			if string(r.stdout) != want {
				t.Errorf("output:\n%q\nwant:\n%q", r.stdout, want)
			}
			if s := testutil.OpenAtEnd(r.stdout); s != "" {
				t.Errorf("the output ends inside %s", s)
			}
		})
	}
}
