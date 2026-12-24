package main

import (
	"fmt"
	"strings"
	"testing"
)

// Q-018.AC-01: a plain decimal number, and a list of them, stays in post
// meta (a key of WooCommerce and a plugin's), in a plugin table, and in a
// field of a serialized and of a JSON value, and the report counts
// nothing.
func TestAnonymizeKeepsPlainDecimalNumbers(t *testing.T) {
	vals := []string{
		"0.703279", "120.491803", "-122.4194155", "0.95238095238095", "612.345678",
		"43.3625659,13.3453276", "43.3625659, 13.3453276",
	}
	var rates []string
	var fields []phpElem
	var props []string
	for i, v := range vals {
		rates = append(rates, fmt.Sprintf("(%d,%s)", i+1, sqlStr(v)))
		fields = append(fields, phpElem{fmt.Sprintf("rate_%d", i), phpStr(v)})
		props = append(props, fmt.Sprintf(`"rate_%d":"%s"`, i, v))
	}
	in := stopHeader +
		metaDDL("wp_postmeta", "meta_id", "post_id") + insert("wp_postmeta",
		"(1,7,'_order_tax','0.703279')", "(2,7,'acme_total','120.491803')", "(3,7,'acme_point','43.3625659,13.3453276')") +
		ddl("wp_acme_rates", []string{"`id` int NOT NULL", "`amount` varchar(64) NOT NULL"}) + insert("wp_acme_rates", rates...) +
		optionsDDL("wp_options") + insert("wp_options",
		"(1,'acme_rates',"+sqlStr(phpArr(fields))+",'no')",
		"(2,'acme_map',"+sqlStr("{"+strings.Join(props, ",")+"}")+",'no')")
	r, rep, _ := anonymizeDump(t, in)
	tables := []string{"wp_postmeta", "wp_acme_rates", "wp_options"}
	assertRowsKept(t, in, r.stdout, tables...)
	assertNothingSwept(t, rep, tables...)
}

// Q-018.AC-01 (D-01, D-02): the phone form with one point is replaced,
// alone and in a list whose other number stays, and the report counts
// each. A decimal in a column whose name holds a phone hint is replaced.
func TestAnonymizeReplacesTheOnePointPhoneFormAndAHintedDecimal(t *testing.T) {
	const phone, kept = "333.1234567", "43.3625659,"
	in := stopHeader +
		ddl("wp_acme_calls", []string{"`id` int NOT NULL", "`note` varchar(64) NOT NULL"}) +
		insert("wp_acme_calls", "(1,'"+phone+"')", "(2,'"+kept+phone+"')") +
		ddl("wp_acme_people", []string{"`id` int NOT NULL", "`billing_phone` varchar(64) NOT NULL"}) +
		insert("wp_acme_people", "(1,'0.703279')")
	r, rep, _ := anonymizeDump(t, in)
	calls, people := rowCells(t, r.stdout, "wp_acme_calls"), rowCells(t, r.stdout, "wp_acme_people")
	if len(calls) != 2 || len(people) != 1 {
		t.Fatalf("%d rows of wp_acme_calls and %d of wp_acme_people, want 2 and 1", len(calls), len(people))
	}
	if why := samePhoneForm(calls[0][1].val, phone); why != "" {
		t.Errorf("%s became %q: %s; want a phone replacement", phone, calls[0][1].val, why)
	}
	if got, ok := strings.CutPrefix(calls[1][1].val, kept); !ok {
		t.Errorf("%s became %q, want %s at its start as it is", kept+phone, calls[1][1].val, kept)
	} else if why := samePhoneForm(got, phone); why != "" {
		t.Errorf("%s in a list became %q: %s; want a phone replacement", phone, got, why)
	}
	if why := samePhoneForm(people[0][1].val, "0.703279"); why != "" {
		t.Errorf("billing_phone 0.703279 became %q: %s; want other digits", people[0][1].val, why)
	}
	s, _ := reportTable(rep.SweptTables, func(s jsonSweptTable) string { return s.Name }, "wp_acme_calls")
	if want := (jsonSweptTable{Name: "wp_acme_calls", Rows: 2, ValuesChanged: jsonCounts{Phone: 2}}); s != want {
		t.Errorf("swept_tables: %+v, want %+v", s, want)
	}
}
