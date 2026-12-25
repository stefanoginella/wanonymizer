package main

import (
	"fmt"
	"strings"
	"testing"
)

// checkPlaces checks the values of inEveryPlace: kept ones as they are,
// and each other one with the replacement of its hint's kind.
func checkPlaces(t *testing.T, kind string, v namedValue, kept bool, places ...map[string]string) {
	t.Helper()
	for _, m := range places {
		for place, got := range m {
			switch {
			case kept && got != v.value:
				t.Errorf("%s = %q in %s (%s hint): %q, want it as it is", v.name, v.value, place, kind, got)
			case !kept:
				if why := hintedWrong(kind, v.value, got); why != "" {
					t.Errorf("%s = %q in %s (%s hint): %q is %s, want the hint's replacement", v.name, v.value, place, kind, got, why)
				}
			}
		}
	}
}

// Q-019.AC-01 (supersedes M-004.AC-04; D-01, D-02, D-05, D-06): as a
// column, a key, a field and a list of a serialized and of a JSON value,
// and in a field under an outer name with the hint, each flag stays under
// each kind of name hint, and a setting word, a number of 1 to 5 digits,
// and a placeholder stay under an email and an IP hint; a flag in another
// case, a longer number, a longer text, a name, and a setting form under
// a hint of another kind get the replacement of their hint.
func TestAnonymizeKeepsTheFormsOfASettingUnderNameHints(t *testing.T) {
	type hintedValue struct {
		kind string
		kept bool
	}
	var values []namedValue
	var want []hintedValue
	add := func(kind, name string, kept bool, vals ...string) {
		for _, v := range vals {
			values, want = append(values, namedValue{name, v}), append(want, hintedValue{kind, kept})
		}
	}
	for _, h := range hintNames {
		kind, name := h[0], h[1]
		add(kind, name, true, "yes", "no", "on", "off", "true", "false", "0", "1")
		switch kind {
		case "email", "IP":
			add(kind, name, true, "weekly", "none", "7", "10234", "{admin_email}", "{{admin_email}}")
			add(kind, name, false, "Yes", " yes", "123456", "weekly, to Scnry", "Mail {admin_email}", "{Scnry Mario}",
				"{jo@scnry-mail.it}", "Scnry Mario", "5f4dcc3b5aa765d61d8327deb882cf99")
		case "phone":
			add(kind, name, false, "10234")
		default:
			add(kind, name, false, "No", " yes", "weekly", "10234", "{admin_email}")
		}
	}
	out, own, under := inEveryPlace(t, "", values)
	assertNoCanary(t, "stdout", out, sweptCanary)
	for i, v := range values {
		checkPlaces(t, want[i].kind, v, want[i].kept, own[i], under[i])
	}
}

// Q-019.AC-02: as a column, a key, and a serialized or JSON field, the
// name of a server variable or a request header that carries the
// visitor's address stays as it is under an IP hint; a readable IPv4 or
// IPv6 address, such a name next to other text, and a word that is no
// such name get an address of the IP rule, and so does an address stored
// as 4 or 16 raw bytes, with _binary or not.
func TestAnonymizeKeepsTheNameOfAnAddressHeaderUnderAnIPHint(t *testing.T) {
	kept := []string{"REMOTE_ADDR", "HTTP_X_FORWARDED_FOR", "HTTP_CLIENT_IP", "HTTP_CF_CONNECTING_IP", "X-Real-IP", "X-Forwarded-For"}
	replaced := []string{"93.184.216.34", "2a00:1450:4001:82a::200e", "REMOTE_ADDR of Scnry", "scnryhost", "Scnry-Maria"}
	var values []namedValue
	for _, name := range []string{"ip_header", "client_ip"} {
		for _, v := range append(append([]string{}, kept...), replaced...) {
			values = append(values, namedValue{name, v})
		}
	}
	// 93.184.216.34 and 2a00:1450:4001:82a::200e, as inet_pton() gives them.
	raw := []string{"\x5d\xb8\xd8\x22", "\x2a\x00\x14\x50\x40\x01\x08\x2a\x00\x00\x00\x00\x00\x00\x20\x0e"}
	var rows []string
	for i, v := range raw {
		lit := strings.ReplaceAll(sqlStr(v), "\x00", `\0`)
		rows = append(rows, fmt.Sprintf("(%d,_binary %s)", 2*i+1, lit), fmt.Sprintf("(%d,%s)", 2*i+2, lit))
	}
	log := ddl("wp_acme_log", []string{"`id` int NOT NULL", "`ip` varbinary(16) NOT NULL"}) + insert("wp_acme_log", rows...)

	out, own, under := inEveryPlace(t, log, values)
	assertNoCanary(t, "stdout", out, sweptCanary)
	for i, v := range values {
		checkPlaces(t, "IP", v, i%(len(kept)+len(replaced)) < len(kept), own[i], under[i])
	}
	got := rowCells(t, out, "wp_acme_log")
	if len(got) != len(rows) {
		t.Fatalf("wp_acme_log: %d rows, want %d", len(got), len(rows))
	}
	for i, row := range got {
		if why := hintedWrong("IP", "", row[1].val); why != "" {
			t.Errorf("ip, the raw bytes %x (row %d): %q is %s, want an address of the IP rule", raw[i/2], i+1, row[1].val, why)
		}
	}
}
