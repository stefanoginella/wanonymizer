package main

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"encoding/hex"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// pinnedTarball is the committed tarball of the pinned version.
var pinnedTarball = filepath.Join("testdata", "postcode-validator-"+Version+".tgz")

// committed is the committed output of the generator.
var committed = filepath.Join("..", "..", "internal", "wcloc", "patterns.go")

// M-005 D-10: the generator run twice on the pinned tarball writes the
// same bytes, and they are the committed internal/wcloc/patterns.go.
func TestGenPostcodesRerunWritesTheCommittedPatterns(t *testing.T) {
	want, err := os.ReadFile(committed) //nolint:gosec // G304: a committed file of the repository
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	for _, name := range []string{"first.go", "second.go"} {
		out := filepath.Join(dir, name)
		var stderr bytes.Buffer
		if code := run([]string{"-o", out, pinnedTarball}, &stderr); code != exitOK {
			t.Fatalf("%s: exit %d: %s", name, code, stderr.String())
		}
		got, err := os.ReadFile(out) //nolint:gosec // G304: a file in the test's own temporary folder
		if err != nil {
			t.Fatal(err)
		}
		if !bytes.Equal(got, want) {
			t.Errorf("%s differs from the committed %s: run the generator again and commit its output", name, committed)
		}
	}
}

// M-005 D-10: a pattern that Go's regexp (RE2) does not compile stops
// the generator, and its error names the country; a pattern RE2 takes,
// with the i flag, is written with (?i).
func TestGenPostcodesFailsOnAPatternRE2DoesNotAccept(t *testing.T) {
	good := map[string]string{"AT": `/^(?!0)\d{4}$/`, "GB": `/^[A-Z]{2}\d$/i`}
	src := fakeTarball(t, good)
	got, err := generate(src, sumOf(src))
	if err != nil {
		t.Fatalf("the RE2 patterns fail: %v", err)
	}
	if !strings.Contains(string(got), "\"GB\": `(?i)^[A-Z]{2}\\d$`") {
		t.Errorf("no GB pattern with (?i) in:\n%s", got)
	}

	bad := map[string]string{"AT": `/^(?!0)\d{4}$/`, "GB": `/^[A-Z]{2}\d$/i`, "NL": `/^(?<=\d)[A-Z]{2}$/`}
	src = fakeTarball(t, bad)
	if _, err := generate(src, sumOf(src)); err == nil || !strings.Contains(err.Error(), "NL: not RE2") {
		t.Errorf("a lookbehind in NL gives error %v, want one that names NL", err)
	}
}

func sumOf(b []byte) string {
	s := sha256.Sum256(b)
	return hex.EncodeToString(s[:])
}

// fakeTarball returns a gzipped tar laid out as the package, with the map
// of patterns (code to a JavaScript regular expression literal).
func fakeTarball(t *testing.T, patterns map[string]string) []byte {
	t.Helper()
	var regexes, types strings.Builder
	regexes.WriteString("import { CountryCode } from './postcode-types';\nexport const POSTCODE_REGEXES = new Map([\n")
	types.WriteString("export var CountryCode;\n(function (CountryCode) {\n")
	for _, code := range []string{"AT", "GB", "NL"} {
		lit, ok := patterns[code]
		if !ok {
			continue
		}
		regexes.WriteString("    [CountryCode." + code + ", " + lit + "],\n")
		types.WriteString("    CountryCode[\"" + code + "\"] = \"" + code + "\";\n")
	}
	regexes.WriteString("]);\n")
	types.WriteString("})(CountryCode || (CountryCode = {}));\n")
	var buf bytes.Buffer
	zw := gzip.NewWriter(&buf)
	tw := tar.NewWriter(zw)
	for name, body := range map[string]string{regexesFile: regexes.String(), typesFile: types.String()} {
		if err := tw.WriteHeader(&tar.Header{Name: name, Mode: 0o644, Size: int64(len(body))}); err != nil {
			t.Fatal(err)
		}
		if _, err := tw.Write([]byte(body)); err != nil {
			t.Fatal(err)
		}
	}
	if err := tw.Close(); err != nil {
		t.Fatal(err)
	}
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}
