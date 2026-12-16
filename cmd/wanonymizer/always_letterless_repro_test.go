package main

import (
	"strings"
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/pseudo"
	"github.com/stefanoginella/wanonymizer/internal/testutil"
)

// Repro of the review finding at internal/pseudo/always.go:99
// (M-006.AC-05, D-06, D-07): an always entry with no letter gets itself
// as its filler, so it stays in the output in every run, the report
// counts each unchanged occurrence as replaced, and with the entry in
// siteurl the report says that the always list changed the site domain;
// an entry with few letters (an IBAN) keeps all its digits. Review
// finding F-64, M-006 D-24.
func TestAnAlwaysEntryWithoutLettersGetsDigitsOfItsOwn(t *testing.T) {
	const (
		q    = "\x27"
		id   = "40817-22"
		ip   = "203.0.113.7"
		iban = "DE44 5001 0517 5407 3249 31"
	)
	g, err := pseudo.New(testutil.SeededReader("letterless draws"), pseudo.Realistic, pseudo.LocaleEN)
	if err != nil {
		t.Fatalf("pseudo.New: %v", err)
	}
	for _, e := range []string{id, ip} {
		same := 0
		for n := range 256 {
			if g.Always(e, n) == e {
				same++
			}
		}
		if same > 0 {
			t.Errorf("Always(%q, n) is the entry itself for %d of 256 draws", e, same)
		}
	}

	body := "Order " + id + " from " + ip + ", IBAN " + iban
	options := "CREATE TABLE `wp_options` (\n" +
		"  `option_id` bigint unsigned NOT NULL AUTO_INCREMENT,\n" +
		"  `option_name` varchar(191) NOT NULL DEFAULT " + q + q + ",\n" +
		"  `option_value` longtext NOT NULL,\n" +
		"  `autoload` varchar(20) NOT NULL DEFAULT " + q + "yes" + q + ",\n" +
		"  PRIMARY KEY (`option_id`)\n" +
		") ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;\n"
	in := []byte(stopHeader + options +
		insert("wp_options", "(1,"+q+"siteurl"+q+","+q+"http://"+ip+q+","+q+"yes"+q+")") +
		ddl("wp_acme_log", []string{"`id` bigint unsigned NOT NULL", "`body` text NOT NULL"}) +
		insert("wp_acme_log", "(1,"+q+body+q+")"))
	dir := t.TempDir()
	cfg := writeFile(t, dir, "wanonymizer.yaml", []byte("format: 1\ntables:\n  - suffix: acme_log\n    action: keep\n"))
	writeFile(t, dir, "wanonymizer.local.yaml", []byte("format: 1\nalways:\n  - \""+id+"\"\n  - \""+ip+"\"\n  - \""+iban+"\"\n"))
	var idSpans []string
	for _, seed := range []string{"letterless one", "letterless two"} {
		r, rep := wooRun(t, in, testutil.Realistic, testutil.FileInput, seed, "--config", cfg)
		mustExit(t, r, 0)
		rows := rowCells(t, r.stdout, "wp_acme_log")
		if len(rows) != 1 || len(rows[0]) != 2 || len(rows[0][1].val) != len(body) {
			t.Fatalf("rows of wp_acme_log %v, want 1 of 2 values, the body of %d bytes", rows, len(body))
		}
		got := rows[0][1].val
		t.Logf("seed %q: keep table body %q -> %q", seed, body, got)
		idSpans = append(idSpans, got[len("Order "):len("Order ")+len(id)])
		for _, e := range []string{id, ip} {
			if strings.Contains(got, e) {
				t.Errorf("seed %q: the always entry %q is still in the keep table value %q", seed, e, got)
			}
		}
		if strings.Contains(got, "44 5001 0517 5407 3249 31") {
			t.Errorf("seed %q: the IBAN entry keeps all its digits: %q", seed, got)
		}
		site := keyValues(t, r.stdout, "wp_options", 1, 2)["siteurl"]
		t.Logf("seed %q: siteurl %q", seed, site)
		if site == "http://"+ip && strings.Contains(string(r.stderr), "changed the site domain") {
			t.Errorf("seed %q: siteurl %q is unchanged, but the report says that the always list changed the site domain", seed, site)
		}
		j := decodeReport(t, rep)
		// The occurrences that changed (D-24): each entry once in the keep
		// table's value, and the IP address once in siteurl.
		changed := 0
		for _, e := range []string{id, ip, iban} {
			if !strings.Contains(got, e) {
				changed++
			}
		}
		if !strings.Contains(site, ip) {
			changed++
		}
		if j.AlwaysReplaced == nil || *j.AlwaysReplaced != changed {
			t.Errorf("seed %q: always_replaced %v, but only %d occurrence changed", seed, deref(j.AlwaysReplaced), changed)
		}
	}
	if idSpans[0] == idSpans[1] {
		t.Errorf("two runs give the same filler %q for the entry %q", idSpans[0], id)
	}
}

func deref(p *int) any {
	if p == nil {
		return nil
	}
	return *p
}
