package main

import "testing"

// Q-021.AC-06 (Q-021 F-12, D-17; M-004 D-29): two cut serialized values in
// a UNIQUE column get two fillers, so that the output imports, and both
// still count as unreadable. With no UNIQUE key, both are empty.
func TestAnonymizeKeepsCutSerializedValuesDistinctInAUniqueColumn(t *testing.T) {
	for name, cuts := range map[string][2]string{
		"cut in a string": {"a:2:{i:0;s:4:\"Cnr", "a:3:{i:0;s:4:\"Cnr"},
		"cut after ;":     {"a:2:{i:0;s:4:\"Cnry\";", "a:3:{i:0;s:4:\"Cnry\";"},
	} {
		t.Run(name, func(t *testing.T) {
			in := stopHeader + ddl("wp_acme_u", []string{"\x60id\x60 int NOT NULL", "\x60k\x60 varchar(191) NOT NULL"}, "UNIQUE KEY \x60k\x60 (\x60k\x60)") +
				insert("wp_acme_u", "(1,"+sqlStr(cuts[0])+")", "(2,"+sqlStr(cuts[1])+")")
			r, rep, _ := anonymizeDump(t, in)
			assertUnreadableReports(t, r, rep, jsonUnreadable{Table: "wp_acme_u", Column: "k", Values: 2})
			got := rowCells(t, r.stdout, "wp_acme_u")
			if len(got) != 2 {
				t.Fatalf("%d rows, want 2", len(got))
			}
			if a, b := got[0][1].val, got[1][1].val; a == b || a == "" || b == "" || a == cuts[0] || b == cuts[1] {
				t.Errorf("the rows of the UNIQUE column hold %q and %q, want two fillers", a, b)
			}
		})
	}
}
