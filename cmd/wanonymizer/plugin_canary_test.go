package main

import (
	"bytes"
	"encoding/hex"
	"fmt"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/testutil"
)

// bits writes s as the digits of a b'…' literal.
func bits(s string) string {
	var b strings.Builder
	for i := 0; i < len(s); i++ {
		fmt.Fprintf(&b, "%08b", s[i])
	}
	return b.String()
}

// F-19, M-004.AC-07 (supersedes M-002.AC-03; risk: an original value in
// a report): the values of a users table's plugin columns, swept and
// kept in the dump since no detector changes them (M-004 D-01), reach
// neither stderr nor the --report file, in any literal form of R-003: as
// text, as hex in either case, or as the raw token.
func TestPluginColumnValuesInEachLiteralFormStayOutOfTheReports(t *testing.T) {
	canaries := map[string]string{
		"acme_str": "kcnry-plugin-string",
		"acme_hex": "kcnry-plugin-0x",
		"acme_x":   "kcnry-plugin-xquote",
		"acme_bit": "kcnry-plugin-bits",
		"acme_bin": "kcnry-plugin-binary",
	}
	tokens := map[string]string{
		"acme_str": "'" + canaries["acme_str"] + "'",
		"acme_hex": "0x" + hex.EncodeToString([]byte(canaries["acme_hex"])),
		"acme_x":   "X'" + strings.ToUpper(hex.EncodeToString([]byte(canaries["acme_x"]))) + "'",
		"acme_bit": "b'" + bits(canaries["acme_bit"]) + "'",
		"acme_bin": "_binary '" + canaries["acme_bin"] + "'",
	}
	order := []string{"acme_str", "acme_hex", "acme_x", "acme_bit", "acme_bin"}
	table := strings.Replace(stopUsersTable, "  PRIMARY KEY",
		"  `acme_str` text,\n  `acme_hex` blob,\n  `acme_x` blob,\n  `acme_bit` bit(160),\n  `acme_bin` varbinary(64),\n  PRIMARY KEY", 1)
	var values []string
	for _, c := range order {
		values = append(values, tokens[c])
	}
	row := strings.Replace(stopUsersRow, "'Rcnry Stop Display');", "'Rcnry Stop Display',"+strings.Join(values, ",")+");", 1)
	dump := stopHeader + table + row

	reportFile := filepath.Join(t.TempDir(), "report.json")
	r := runCLI(t, []string{"anonymize", "--report", reportFile}, bytes.NewReader([]byte(dump)), testutil.SeededReader("plugin canary"))
	mustExit(t, r, 0)
	for _, c := range order {
		if !bytes.Contains(r.stdout, []byte(tokens[c])) {
			t.Fatalf("the output does not keep the plugin value %s as it is (M-004 D-01)", tokens[c])
		}
	}
	report := readFile(t, reportFile)
	for what, b := range map[string][]byte{"stderr": r.stderr, "the --report file": report} {
		assertNoCanary(t, what, b, ruledCanary, keptCanary)
		for _, c := range order {
			h := hex.EncodeToString([]byte(canaries[c]))
			assertNoValue(t, what, b, []string{h, strings.ToUpper(h), tokens[c], bits(canaries[c])})
		}
	}
}
