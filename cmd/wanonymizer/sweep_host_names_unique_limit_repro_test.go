package main

import (
	"testing"
	"unicode/utf8"
)

// Q-021.AC-05 (Q-021 F-17, D-17; M-004 D-29): different host names of a UNIQUE column stay
// different when the column's length leaves no room for a new address.
func TestAnonymizeKeepsHostNamesOfAFullUniqueColumnDistinct(t *testing.T) {
	const limit = 21
	hosts := []string{"h-8-8-4-4.example.net", "h-8-8-4-5.example.net", "h-8-8-8-8.example.net"}
	rows := []string{
		"(1," + sqlStr(hosts[0]) + ")",
		"(2," + sqlStr(hosts[1]) + ")",
		"(3," + sqlStr(hosts[2]) + ")",
	}
	r, _, _ := anonymizeDump(t, stopHeader+
		ddl("wp_acme_hosts", []string{"`id` int NOT NULL", "`host` varchar(21) NOT NULL"}, "UNIQUE KEY `host` (`host`)")+
		insert("wp_acme_hosts", rows...))
	got := rowCells(t, r.stdout, "wp_acme_hosts")
	if len(got) != len(hosts) {
		t.Fatalf("wp_acme_hosts: %d rows, want %d", len(got), len(hosts))
	}
	seen := map[string]string{}
	for i, row := range got {
		v := row[1].val
		if n := utf8.RuneCountInString(v); n > limit {
			t.Errorf("%q became %q: %d characters, want %d at most", hosts[i], v, n, limit)
		}
		if prev, ok := seen[v]; ok {
			t.Errorf("%q and %q both became %q in a UNIQUE column", prev, hosts[i], v)
		}
		seen[v] = hosts[i]
	}
}
