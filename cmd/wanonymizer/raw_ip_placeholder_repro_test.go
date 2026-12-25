package main

import (
	"testing"
)

// Q-019.AC-02 (Q-019 F-06): an IPv4 address stored as 4 raw bytes is
// replaced under an IP hint, also when its bytes have the form of a
// placeholder: 123.97.98.125 is stored as {ab}.
func TestAnonymizeReplacesARawIPv4AddressInTheFormOfAPlaceholder(t *testing.T) {
	raw := []string{"\x5d\xb8\xd8\x22", "\x7b\x61\x62\x7d", "\x7b\x5a\x39\x7d"}
	dump := stopHeader + ddl("wp_acme_log", []string{"`id` int NOT NULL", "`ip` varbinary(16) NOT NULL"}) +
		insert("wp_acme_log", "(1,_binary "+sqlStr(raw[0])+")", "(2,_binary "+sqlStr(raw[1])+")", "(3,_binary "+sqlStr(raw[2])+")")
	r, _, _ := anonymizeDump(t, dump)
	got := rowCells(t, r.stdout, "wp_acme_log")
	if len(got) != len(raw) {
		t.Fatalf("wp_acme_log: %d rows, want %d", len(got), len(raw))
	}
	for i, row := range got {
		if why := hintedWrong("IP", "", row[1].val); why != "" {
			t.Errorf("ip, the raw bytes %x: %q is %s, want an address of the IP rule", raw[i], row[1].val, why)
		}
	}
}
