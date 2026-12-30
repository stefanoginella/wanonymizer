package main

import (
	"compress/gzip"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// The values of the forms site and the places that the output names.
const (
	nameStays     = "stays: person.name (users.display_name)"
	emailStays    = "stays: person.email (users.user_email)"
	urlStays      = "stays: person.url (users.user_url)"
	addressStays  = "stays: person.address (usermeta.meta_value)"
	japanStays    = "stays: person.japan (users.display_name)"
	passwordStays = "stays: setting.password (options.option_value)"
	secretStays   = "stays: secret.session (usermeta.meta_value)"
)

// M-002.AC-04
func TestValueInAnotherWrittenFormCountsAsOneThatStays(t *testing.T) {
	cases := []struct {
		form string
		text string // as the dump file holds it
		want string
	}{
		{"no escape", `made-up-session-token-of-zoe`, secretStays},

		{"SQL: quote", `Zoë Müller-O\'Connor`, nameStays},
		{"SQL: doubled quote", `Zoë Müller-O''Connor`, nameStays},
		{"SQL: line break", `Via Esempio 1\n00100 Roma`, addressStays},
		{"SQL: backslash and double quote", `Blue\\Horse\"7\'`, passwordStays},
		{"SQL: directly after an escaped line break", `Contact:\nzoe.mueller@example.net`, emailStays},

		// A dump with the SQL mode NO_BACKSLASH_ESCAPES holds JSON like this.
		{"JSON: \\u and lower case", `{"name":"Zo\u00eb M\u00fcller-O\u0027Connor"}`, nameStays},
		{"JSON: \\u and upper case", `{"name":"Zo\u00EB M\u00FCller-O'Connor"}`, nameStays},
		{"JSON: slash and double quote", `{"url":"https:\/\/zoe.example.net\/caf\u00e9?a=1&b=\"x\""}`, urlStays},
		{"JSON: Japanese", `{"name":"\u5c71\u7530 \u3042\u304d\u3089"}`, japanStays},

		{"HTML: quote as WordPress writes it", `Zoë Müller-O&#039;Connor`, nameStays},
		{"HTML: quote without the zero", `Zoë Müller-O&#39;Connor`, nameStays},
		{"HTML: quote as a hex number", `Zoë Müller-O&#x27;Connor`, nameStays},
		{"HTML: names of letters", `Zo&euml; M&uuml;ller-O&#039;Connor`, nameStays},
		{"HTML: numbers of letters", `Zo&#235; M&#252;ller-O&#039;Connor`, nameStays},
		{"HTML: ampersand and double quote", `https://zoe.example.net/café?a=1&amp;b=&quot;x&quot;`, urlStays},
		{"HTML: ampersand as WordPress writes it in a link", `https://zoe.example.net/café?a=1&#038;b=&quot;x&quot;`, urlStays},

		{"URL: upper case", `Zo%C3%AB%20M%C3%BCller-O%27Connor`, nameStays},
		{"URL: lower case and plus", `Zo%c3%ab+M%c3%bcller-O%27Connor`, nameStays},
		{"URL: at sign", `?email=zoe.mueller%40example.net`, emailStays},
		{"URL: whole address", `?to=https%3A%2F%2Fzoe.example.net%2Fcaf%C3%A9%3Fa%3D1%26b%3D%22x%22`, urlStays},

		// UTF-8 bytes that the server reads as latin1 and writes as UTF-8.
		{"latin1: accents", `ZoÃ« MÃ¼ller-O\'Connor`, nameStays},
		{"latin1: bytes without a character in latin1", "å±±ç\u201d° ã\u0081\u201aã\u0081\u008dã\u201a\u2030", japanStays},

		{"letter case: ASCII", `ZOE.Mueller@Example.NET`, emailStays},
		{"letter case: accents", `ZOË MÜLLER-O\'CONNOR`, nameStays},

		{"JSON in SQL: letters", `{\"name\":\"Zo\\u00eb M\\u00fcller-O\'Connor\"}`, nameStays},
		{"JSON in SQL: slash and double quote", `{\"url\":\"https:\\/\\/zoe.example.net\\/caf\\u00e9?a=1&b=\\\"x\\\"\"}`, urlStays},
		{"JSON in SQL: line break", `{\"address\":\"Via Esempio 1\\n00100 Roma\"}`, addressStays},
		{"HTML in a block attribute", `{\"text\":\"Zoë Müller-O\\u0026#039;Connor\"}`, nameStays},
	}
	for _, c := range cases {
		t.Run(c.form, func(t *testing.T) {
			t.Parallel()
			changed := writeFile(t, "changed.sql", dumpWith(c.text))

			r := sitecheck(t, "-only", "planted", "-build", "mysql", formsSite,
				filepath.Join(formsSite, "unchanged.sql"), changed)

			checkPlanted(t, parseReport(t, "changed.sql", r), "7 of 7", "1", "0", c.want)
			checkCode(t, r, 1)
			checkHidesValues(t, readPlanted(t, formsSite, "mysql"), r)
		})
	}
}

// M-002.AC-04
func TestLongerWordWithOnlyAPartOfAValueIsNoMatch(t *testing.T) {
	changed := writeFile(t, "changed.sql", dumpWith(
		`Zoë Müller, Zoë Müller-O\'Connell, zoe.muellerova@example.net, `+
			`https://zoe.example.net/cafeteria, Via Esempio 1\n00101 Roma, 山田 あかり`))

	r := sitecheck(t, "-only", "planted", "-build", "mysql", formsSite,
		filepath.Join(formsSite, "unchanged.sql"), changed)

	checkPlanted(t, parseReport(t, "changed.sql", r), "7 of 7", "0", "0")
	checkCode(t, r, 0)
}

// M-002.AC-04
func TestGzipExportGivesTheSameCountsAsAPlainOne(t *testing.T) {
	unchanged := writeGzip(t, "unchanged.sql.gz", readFile(t, filepath.Join(formsSite, "unchanged.sql")))
	changed := writeGzip(t, "changed.sql.gz", dumpWith(`{\"name\":\"Zo\\u00eb M\\u00fcller-O\'Connor\"}`))

	r := sitecheck(t, "-only", "planted", "-build", "mysql", formsSite, unchanged, changed)

	checkPlanted(t, parseReport(t, "changed.sql.gz", r), "7 of 7", "1", "0", nameStays)
	checkCode(t, r, 1)
}

// A dump holds a table with much text in one line.
//
// M-002.AC-04
func TestValueAtTheEndOfAVeryLongLineIsFound(t *testing.T) {
	changed := writeFile(t, "changed.sql", dumpWith(strings.Repeat("harmless text ", 17<<20/14)+`Zoë Müller-O\'Connor`))

	r := sitecheck(t, "-only", "planted", "-build", "mysql", formsSite,
		filepath.Join(formsSite, "unchanged.sql"), changed)

	checkPlanted(t, parseReport(t, "changed.sql", r), "7 of 7", "1", "0", nameStays)
	checkCode(t, r, 1)
}

// The program reads a dump in blocks of a size that this test does not
// know. So a value of its own lies across each multiple of the usual sizes,
// each one cut at another place. The written form is longer than the value.
//
// M-002.AC-04
func TestValueAcrossTheBorderOfTwoReadBlocksIsFound(t *testing.T) {
	var borders []int
	for at := 4 << 10; at < 64<<10; at += 4 << 10 {
		borders = append(borders, at)
	}
	for at := 64 << 10; at < 1<<20; at += 64 << 10 {
		borders = append(borders, at)
	}
	for at := 1 << 20; at <= 4<<20; at += 1 << 20 {
		borders = append(borders, at)
	}
	var values []planted
	var unchanged, changed strings.Builder
	var want []string
	start, end, _ := strings.Cut(dumpWith("|"), "|")
	changed.WriteString(start)
	for i, border := range borders {
		number := fmt.Sprintf("%04d", i)
		name := "person." + number
		values = append(values, planted{
			Name: name, Value: "Zoë Müller-O'Connor " + number, Product: "wordpress", Kind: "unique",
			Places: []place{{"users", "display_name", map[string]string{"ID": number}}},
		})
		want = append(want, "stays: "+name+" (users.display_name)")
		fmt.Fprintf(&unchanged, "INSERT INTO `wp_users` VALUES (%s,'Zoë Müller-O\\'Connor %s');\n", number, number)
		form := `Zo\\u00eb M\\u00fcller-O\\u0027Connor ` + number
		before := 1 + i*7%(len(form)-1)
		changed.WriteString(strings.Repeat(".", border-before-changed.Len()))
		changed.WriteString(form)
	}
	changed.WriteString(end)
	site := writeSite(t, values)

	r := sitecheck(t, "-only", "planted", "-build", "mysql", site,
		writeFile(t, "unchanged.sql", unchanged.String()), writeFile(t, "changed.sql", changed.String()))

	count := fmt.Sprint(len(values))
	checkPlanted(t, parseReport(t, "changed.sql", r), count+" of "+count, count, "0", want...)
	checkCode(t, r, 1)
}

// dumpWith returns a small dump with this text in a cell.
func dumpWith(text string) string {
	return "-- MySQL dump 10.13  Distrib 8.4.13, for Linux (x86_64)\n" +
		"INSERT INTO `wp_usermeta` VALUES (31,2,'note','" + text + "');\n" +
		"-- Dump completed on 2026-12-30 10:00:00\n"
}

func writeGzip(t *testing.T, name, content string) string {
	t.Helper()
	var packed strings.Builder
	w := gzip.NewWriter(&packed)
	if _, err := w.Write([]byte(content)); err != nil {
		t.Fatal(err)
	}
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}
	return writeFile(t, name, packed.String())
}

// writeSite writes a site folder for the build mysql with these values. The
// last one goes into the list of secrets.
func writeSite(t *testing.T, values []planted) string {
	t.Helper()
	site := t.TempDir()
	last := len(values) - 1
	for name, content := range map[string]any{
		"planted.json":       map[string]any{"values": values[:last]},
		"secrets-mysql.json": map[string]any{"values": values[last:]},
		"harmless.json":      map[string]any{"values": []harmless{}},
	} {
		text, err := json.Marshal(content)
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(site, name), text, 0o600); err != nil {
			t.Fatal(err)
		}
	}
	return site
}
