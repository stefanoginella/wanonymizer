package main

import (
	"fmt"
	"strings"
	"testing"
	"unicode/utf8"
)

// Q-021.AC-04 (Q-021 F-16 and F-57; docs/sweep.md: each replacement fits
// the declared length): spellings of one login, or of one email, in
// different case that are keys of one array or object get one new value
// and a suffix, and the value still fits its column. So does a login of
// digits that PHP stores as an integer key (F-04), whose new key is a
// string with quotes, which a JSON string around it escapes.
func TestAnonymizeFitsKeysThatAreOneUserInDifferentCase(t *testing.T) {
	object := func(keys ...string) string {
		var props []string
		for i, k := range keys {
			props = append(props, fmt.Sprintf("%q:%d", k, i+1))
		}
		return "{" + strings.Join(props, ",") + "}"
	}
	array := func(keys ...string) string {
		var elems []phpElem
		for i, k := range keys {
			elems = append(elems, phpElem{k, fmt.Sprintf("i:%d;", i+1)})
		}
		return phpArr(elems)
	}
	for _, c := range []struct {
		name, value string
		spare       int
	}{
		{"one login, JSON", object("ada.lovelace"), 0},
		{"two logins, JSON", object("ada.lovelace", "Ada.Lovelace"), 0},
		{"two logins, JSON, 1 spare", object("ada.lovelace", "Ada.Lovelace"), 1},
		{"two logins, JSON, 2 spare", object("ada.lovelace", "Ada.Lovelace"), 2},
		{"three logins, serialized", array("ada.lovelace", "Ada.Lovelace", "ADA.LOVELACE"), 0},
		{"two emails, JSON", object("rcnry.ada@corp.test", "Rcnry.Ada@corp.test"), 0},
		{"two emails, serialized", array("rcnry.ada@corp.test", "Rcnry.Ada@corp.test"), 0},
		{"two names, serialized", array("Rcnry Ada", "RCNRY ADA"), 0},
		{"an integer key", `a:1:{i:12025550143;i:1;}`, 0},
		{"an integer key in a JSON string", `{"data":"a:1:{i:12025550143;i:1;}"}`, 0},
	} {
		t.Run(c.name, func(t *testing.T) {
			limit := len(c.value) + c.spare
			in := stopHeader + ddl("wp_acme", []string{"`id` int NOT NULL", fmt.Sprintf("`user_hits` varchar(%d) NOT NULL", limit)}) +
				insert("wp_acme", "(1,"+sqlStr(c.value)+")") + stopUsersTable +
				insert("wp_users", "(1,"+strings.Join([]string{sqlStr("ada.lovelace"), sqlStr("x"), sqlStr("ada-nice"), sqlStr("rcnry.ada@corp.test"), sqlStr(""), sqlStr("2020-01-02 03:04:05"), sqlStr(""), "0", sqlStr("Rcnry Ada")}, ",")+")",
					"(2,"+strings.Join([]string{sqlStr("12025550143"), sqlStr("x"), sqlStr("phone-nice"), sqlStr("rcnry.bob@corp.test"), sqlStr(""), sqlStr("2020-01-02 03:04:05"), sqlStr(""), "0", sqlStr("Rcnry Bob")}, ",")+")")
			r, _, _ := anonymizeDump(t, in)
			got := rowCells(t, r.stdout, "wp_acme")[0][1].val
			for _, old := range []string{"ada.lovelace", "rcnry", "12025550143"} {
				if strings.Contains(strings.ToLower(got), old) {
					t.Errorf("user_hits = %q holds the old value %s", got, old)
				}
			}
			if n := utf8.RuneCountInString(got); n > limit {
				t.Errorf("user_hits = %q has %d characters, want at most %d", got, n, limit)
			}
		})
	}
}
