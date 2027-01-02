package main

import (
	"fmt"
	"path/filepath"
	"strings"
	"testing"
)

// More forms that a dump can hold: only some of the characters have an
// escape, an escape has one or two others around it, or a line break has
// another form.
func TestValueWithMixedOrNestedEscapesIsFound(t *testing.T) {
	cases := []struct {
		form string
		text string // as the dump file holds it
		want string
	}{
		{"only the ampersand is escaped", `https://zoe.example.net/café?a=1&amp;b=\"x\"`, urlStays},
		{"double quote in a block attribute", `https://zoe.example.net/café?a=1\\u0026b=\\u0022x\\u0022`, urlStays},
		{"HTML twice", `Zoë Müller-O&amp;#039;Connor`, nameStays},
		{"HTML number with more zeros", `Zoë Müller-O&#x0027;Connor`, nameStays},
		{"HTML number with zeros in a URL", `Zo%C3%AB%20M%C3%BCller-O%26%23x0027%3BConnor`, nameStays},
		{"JSON twice in a URL", `Zo%5C%5Cu00eb+M%5C%5Cu00fcller-O%27Connor`, nameStays},
		{"URL twice", `Zo%25C3%25AB%2520M%25C3%25BCller-O%2527Connor`, nameStays},
		{"latin1 in JSON", `Zo\\u00c3\\u00ab M\\u00c3\\u00bcller-O\'Connor`, nameStays},
		{"line break of Windows", `Via Esempio 1\r\n00100 Roma`, addressStays},
		{"line break without an escape", "Via Esempio 1\r\n00100 Roma", addressStays},
		{"line break in HTML", `Via Esempio 1<br />\n00100 Roma`, addressStays},
	}
	for _, c := range cases {
		t.Run(c.form, func(t *testing.T) {
			t.Parallel()
			r := sitecheck(t, "-only", "planted", "-build", "mysql", formsSite,
				filepath.Join(formsSite, "unchanged.sql"), writeFile(t, "changed.sql", dumpWith(c.text)))

			checkPlanted(t, parseReport(t, "changed.sql", r), "7 of 7", "1", "0", c.want)
			checkCode(t, r, 1)
		})
	}
}

// The search keeps what it has learned about the text, up to a limit
// (maxBytes). At the limit, it forgets all of it and learns again. With so
// many values, that happens about five times in this text, and no value may
// get lost.
func TestEachOfVeryManyValuesIsFound(t *testing.T) {
	var values []planted
	var want []string
	var dump strings.Builder
	for i := range 3000 {
		// The numbers are at both ends, so the values share no start.
		value := fmt.Sprintf("%04d Zoë Müller-O'Connor, Via Esempio %04d", i, i)
		name := fmt.Sprintf("person.%04d", i)
		values = append(values, planted{
			Name: name, Value: value, Product: "wordpress", Kind: "unique",
			Places: []place{{"users", "display_name", map[string]string{"ID": fmt.Sprint(i)}}},
		})
		want = append(want, "stays: "+name+" (users.display_name)")
		fmt.Fprintf(&dump, "INSERT INTO `wp_users` VALUES (%d,'%s');\n", i, strings.ReplaceAll(value, "'", `\'`))
	}
	path := writeFile(t, "changed.sql", dump.String())

	r := sitecheck(t, "-only", "planted", "-build", "mysql", writeSite(t, values), path, path)

	checkPlanted(t, parseReport(t, "changed.sql", r), "3000 of 3000", "3000", "0", want...)
	checkCode(t, r, 1)
}

// An export without data holds no planted value, so it would look like a
// good result.
func TestExportWithoutDataStopsTheRun(t *testing.T) {
	good := filepath.Join(marksSite, "unchanged.sql")
	empty := writeFile(t, "empty.sql", "")
	emptyGzip := writeGzip(t, "empty.sql.gz", "")
	structure := writeFile(t, "structure.sql", "-- MySQL dump\nCREATE TABLE `wp_users` (\n  `ID` bigint\n);\n")
	cases := []struct {
		name, unchanged, changed, wantStderr string
	}{
		{"unchanged export is empty", empty, good, "empty.sql"},
		{"changed export is empty", good, empty, "empty.sql"},
		{"changed gzip export is empty", good, emptyGzip, "empty.sql.gz"},
		{"changed export has only the structure", good, structure, "structure.sql"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			r := sitecheck(t, "-only", "planted", "-build", "mysql", marksSite, c.unchanged, c.changed)

			checkCode(t, r, 2)
			checkNothingIsZero(t, r)
			if !strings.Contains(r.stderr, c.wantStderr) {
				t.Errorf("stderr = %q, want it to name %s", r.stderr, c.wantStderr)
			}
		})
	}
}
