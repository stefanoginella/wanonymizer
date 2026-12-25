package main

import (
	"fmt"
	"net/netip"
	"strings"
	"testing"
)

// hostTexts are the places of one host name in the row of a table without
// a rule: alone, inside longer texts, at the end of a sentence, and in a
// string of a serialized and of a JSON value.
var hostTexts = []struct {
	column string
	of     func(host string) string
}{
	{"host", func(h string) string { return h }},
	{"note", func(h string) string { return "Kcnry visit from " + h + " (kcnry), then https://" + h + "/kcnry?x=1" }},
	{"sentence", func(h string) string { return "Kcnry login from " + h + "." }},
	{"data", func(h string) string {
		return phpArr([]phpElem{{"host", phpStr(h)}, {"count", "i:3;"}, {"text", phpStr("Kcnry " + h)}})
	}},
	{"doc", func(h string) string { return `{"host":"` + h + `","count":3,"text":"Kcnry ` + h + `"}` }},
}

// hostTable is wp_acme_hosts with a row for each of hosts, and in column
// plain the plain address of the same index.
func hostTable(hosts, plain []string) string {
	cols := []string{"`id` int NOT NULL", "`plain` varchar(60) NOT NULL"}
	for _, h := range hostTexts {
		cols = append(cols, "`"+h.column+"` text NOT NULL")
	}
	rows := make([]string, len(hosts))
	for i, host := range hosts {
		cells := []string{fmt.Sprint(i + 1), sqlStr(plain[i])}
		for _, h := range hostTexts {
			cells = append(cells, sqlStr(h.of(host)))
		}
		rows[i] = "(" + strings.Join(cells, ",") + ")"
	}
	return ddl("wp_acme_hosts", cols) + insert("wp_acme_hosts", rows...)
}

// Q-021.AC-05 (D-05, D-06): a public IPv4 or IPv6 address that a host
// name holds with a hyphen between its parts holds the replacement that
// the plain address gets in the same run, also with hyphens. The words
// before it, also one that ends in a digit (ec2-), and the domain stay,
// in a column, inside longer text, and inside a serialized and a JSON
// value. The two addresses are compared as addresses, as an IPv6 address
// can be written in more than one way.
func TestAnonymizeReplacesThePublicAddressInAHostName(t *testing.T) {
	const four, six = "81.2.69.142", "2a00:1450:4001:82a::200e"
	hosts := []struct{ before, addr, after, plain string }{
		{"host-", "81-2-69-142", ".example.net", four},
		{"", "81-2-69-142", ".dyn.example.net", four},
		{"ec2-", "81-2-69-142", ".eu-west-1.compute.example.net", four},
		{"kcnry-static-", "93-184-216-34", ".kcnry-isp.co.uk", "93.184.216.34"},
		{"", "2a00-1450-4001-82a-0-0-0-200e", ".v6.example.net", six},
		{"host-", "2a00-1450-4001-082a-0000-0000-0000-200e", ".example.net", six},
		{"", "2a00-1450-4001-82a--200e", ".example.net", six},
	}
	var names, plain []string
	for _, h := range hosts {
		names, plain = append(names, h.before+h.addr+h.after), append(plain, h.plain)
	}
	r, _, _ := anonymizeDump(t, stopHeader+hostTable(names, plain))
	rows := rowCells(t, r.stdout, "wp_acme_hosts")
	if len(rows) != len(hosts) {
		t.Fatalf("wp_acme_hosts: %d rows, want %d", len(rows), len(hosts))
	}
	for i, h := range hosts {
		want, err := netip.ParseAddr(rows[i][1].val)
		if err != nil || !inPrefixes(rows[i][1].val, replacementPrefixes) {
			t.Fatalf("the plain address %s became %q, want an address of the replacements", h.plain, rows[i][1].val)
		}
		host := rows[i][2].val
		rest, ok1 := strings.CutPrefix(host, h.before)
		mid, ok2 := strings.CutSuffix(rest, h.after)
		if !ok1 || !ok2 {
			t.Errorf("host %q became %q, want %q and %q around the new address", names[i], host, h.before, h.after)
			continue
		}
		sep := "."
		if want.Is6() {
			sep = ":"
		}
		got, err := netip.ParseAddr(strings.ReplaceAll(mid, "-", sep))
		if err != nil || got != want || strings.ContainsAny(mid, ".:") {
			t.Errorf("host %q became %q: %q is not %s, the replacement of %s, with hyphens", names[i], host, mid, want, h.plain)
			continue
		}
		for j, p := range hostTexts {
			if v := rows[i][2+j].val; v != p.of(host) {
				t.Errorf("%s of host %q = %q, want %q", p.column, names[i], v, p.of(host))
			}
		}
	}
}

// Q-021.AC-05 (D-06): what is no public address in a host name stays: a
// private address or one of the documentation ranges, which the sweep
// keeps everywhere, a file name, also one with public numbers or two
// dots, four numbers with no domain or a domain of one label after them,
// a number over 255, and other counts of numbers.
func TestAnonymizeKeepsNumbersWithHyphensThatAreNoPublicAddressInAHostName(t *testing.T) {
	kept := []string{
		"host-10-12-20-24.example.net",
		"ip-172-31-4-7.eu-west-1.compute.example.net",
		"host-192-0-2-7.example.net",
		"fd00-0-0-0-0-0-0-1.example.net",
		"photo-10-12-20-24.jpg",
		"photo-81-2-69-142.jpg",
		"81-2-69-142.png",
		"photo-81-2-69-142.min.webp",
		"kcnry-81-2-69-142.tar.gz",
		"kcnry-icon-81-2-69-142.svg",
		"host-81-2-69-142",
		"81-2-69-142",
		"host-81-2-69-142.lan",
		"host-81-2-69-342.example.net",
		"host-81-2-69.example.net",
	}
	plain := make([]string, len(kept))
	r, _, _ := anonymizeDump(t, stopHeader+hostTable(kept, plain))
	rows := rowCells(t, r.stdout, "wp_acme_hosts")
	if len(rows) != len(kept) {
		t.Fatalf("wp_acme_hosts: %d rows, want %d", len(rows), len(kept))
	}
	for i, h := range kept {
		for j, p := range hostTexts {
			if v := rows[i][2+j].val; v != p.of(h) {
				t.Errorf("%s = %q, want %q as it is", p.column, v, p.of(h))
			}
		}
	}
}
