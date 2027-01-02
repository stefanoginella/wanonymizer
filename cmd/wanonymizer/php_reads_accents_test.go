//go:build sites

// This test needs Docker: make sites-test.

package main_test

import (
	"encoding/json"
	"strings"
	"testing"
)

// The title of an RSS widget stays, and its value gets a new web address. In
// a latin1 table, WordPress stores the bytes of UTF-8, and each one is a
// character of the dump. PHP gets these bytes, and reads the title of before.
//
// M-004.AC-04 (F-43)
func TestPHPReadsTheAccentsOfAFieldThatStays(t *testing.T) {
	const title = "Nové zprávy €"
	widget := php(2, php("title", title, "url", "https://odehnal.test/feed?token=abc", "items", 10))
	var toCharacters, toBytes []string
	for i := range 256 {
		stored, character := string([]byte{byte(i)}), string(rune(i))
		if special, ok := windows1252[byte(i)]; ok {
			character = string(special)
		}
		toCharacters = append(toCharacters, stored, character)
		toBytes = append(toBytes, character, stored)
	}
	same := strings.NewReplacer()
	for _, c := range []struct {
		charset         string
		inDump, inTable *strings.Replacer
	}{
		{"utf8mb4", same, same},
		{"latin1", strings.NewReplacer(toCharacters...), strings.NewReplacer(toBytes...)},
	} {
		t.Run(c.charset, func(t *testing.T) {
			create := strings.Replace(createCore("options", "wp_options"), "CHARSET=utf8mb4", "CHARSET="+c.charset, 1)
			insert := insertCore("options", "wp_options", option("widget_rss", c.inDump.Replace(string(widget))))

			copied, _ := anonymize(t, withUsers(create, insert))

			after := c.inTable.Replace(tablesIn(t, copied)[1].rows[0]["option_value"].value(t))
			read := readWithPHP(t, []string{after})[0]
			var widgets map[string]struct{ Title, URL string }
			if err := json.Unmarshal([]byte(read), &widgets); err != nil {
				t.Fatalf("PHP cannot read the new value %q", after)
			}
			if got := widgets["2"]; got.Title != title || !inventedAddress.MatchString(got.URL) {
				t.Errorf("PHP reads the title %q and the address %q, want %q and an address under example.com", got.Title, got.URL, title)
			}
		})
	}
}
