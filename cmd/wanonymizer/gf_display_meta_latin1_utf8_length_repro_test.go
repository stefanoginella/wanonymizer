package main

import (
	"strings"
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/testutil"
)

// Q-022.AC-01 (Q-022 F-04): under SET NAMES latin1, a PHP-serialized
// display_meta of gf_form_meta with a non-ASCII character is read when
// its s: counts the bytes of the dump, and also when it counts the UTF-8
// bytes, as a WordPress that reads latin1 tables over a UTF-8 connection
// writes it (M-010 D-22): the address in a copy of a notification is
// replaced, and every other byte stays.
func TestALatin1SerializedDisplayMetaWithUTF8LengthsIsKept(t *testing.T) {
	const address = "rcnry.to@rcnry-mail.it"
	copied := func(to string) string {
		return `s:13:"notifications";a:1:{s:3:"5a1";a:1:{s:2:"to";` + phpStr(to) + `}}`
	}
	cases := []struct{ id, name, before, after string }{
		{"1", "s: counts the bytes of the dump, no copy", "a:2:{s:5:\"title\";s:4:\"Caf\xe9\";s:6:\"fields\";a:0:{}", "}"},
		{"2", "s: counts UTF-8 bytes, no copy", "a:2:{s:5:\"title\";s:5:\"Caf\xe9\";s:6:\"fields\";a:0:{}", "}"},
		{"3", "s: counts the bytes of the dump, an address in a copy", "a:3:{s:5:\"title\";s:4:\"Caf\xe9\";s:6:\"fields\";a:0:{}" + "%copy%", "}"},
		{"4", "s: counts UTF-8 bytes, an address in a copy", "a:3:{s:5:\"title\";s:5:\"Caf\xe9\";s:6:\"fields\";a:0:{}" + "%copy%", "}"},
	}
	form := func(i int, to string) string {
		return strings.Replace(cases[i].before, "%copy%", copied(to), 1) + cases[i].after
	}
	var rows []string
	for i, c := range cases {
		rows = append(rows, "("+c.id+","+sqlStr(form(i, address))+",NULL,'{}',"+sqlStr(`{"5a1":{"to":"`+address+`"}}`)+")")
	}
	golden := readTestdata(t, formsFixture+".sql")
	dump := []byte("SET NAMES latin1;\n" + createTableOf(t, golden, "wp_gf_form_meta") +
		"INSERT INTO `wp_gf_form_meta` VALUES " + strings.Join(rows, ",") + ";\n")

	r, _ := wooRun(t, dump, testutil.Realistic, testutil.FileInput, "q022 latin1 utf8 length")
	mustExit(t, r, 0)
	for i, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			row := wooRowByID(t, r.stdout, "wp_gf_form_meta", c.id)
			to := jsonStrings(t, row[4])["5a1/to"]
			if why := emailIn("", "")(to); why != "" {
				t.Fatalf("the notifications column holds %q: %s", to, why)
			}
			if want := form(i, to); row[1] != want {
				t.Errorf("display_meta: %q, want %q", row[1], want)
			}
		})
	}
	assertNoCanary(t, "the output", r.stdout, ruledCanary)
}
