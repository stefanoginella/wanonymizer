// Command gen-postcodes writes internal/wcloc/patterns.go, the postcode
// pattern of each country (M-005 D-10), from the npm package
// postcode-validator. Run it from the repository's root as
//
//	go run ./scripts/gen-postcodes [-o FILE] TARBALL
//
// TARBALL is the package's tarball of the pinned version, Version below,
// checked against its pinned SHA-256: a tarball that differs stops the
// run. The tarball of the pinned version is committed as
// scripts/gen-postcodes/testdata/postcode-validator-<version>.tgz; for a
// newer version, fetch it from the npm registry (curl -fLO
// https://registry.npmjs.org/postcode-validator/-/postcode-validator-<version>.tgz),
// change Version and SHA256, and commit the tarball and the output. FILE
// is internal/wcloc/patterns.go by default. The command opens no
// connection, and a rerun writes the same bytes. It is not part of make
// check; its test checks that the committed output is what it writes.
//
// It reads lib/esm/postcode-regexes.js, the map from a country code
// name to a regular expression literal, and lib/esm/postcode-types.js,
// the code of each name. It leaves out the names that are no country
// code (leftOut), writes the i flag as (?i), and fails on any other flag,
// on an entry it cannot read, and on a pattern that Go's regexp (RE2
// syntax) does not compile. A pattern that RE2 does not take but has an
// equivalent that it does is written as that equivalent (rewrites), only
// while the source pattern is the one the rewrite names: a changed
// source pattern goes through the check as it is, and a rewrite that no
// longer applies stops the run.
//
// It exits 0 on success, 1 on a failure, and 2 on a usage error.
package main

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"flag"
	"fmt"
	"go/format"
	"io"
	"os"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

const (
	exitOK    = 0
	exitFail  = 1
	exitUsage = 2
)

// Version and SHA256 pin the source: the tarball of postcode-validator
// Version as the npm registry serves it, fetched on 2026-12-10.
const (
	Version = "3.13.3"
	SHA256  = "cbebafe926f19b3d68696b93f48f42ad5af852990ca08a5d3c44e6a67b8f6f34"
)

const (
	regexesFile = "package/lib/esm/postcode-regexes.js"
	typesFile   = "package/lib/esm/postcode-types.js"
	defaultOut  = "internal/wcloc/patterns.go"
)

const usage = `Usage: go run ./scripts/gen-postcodes [-o FILE] TARBALL

Writes the postcode patterns of postcode-validator ` + Version + ` (TARBALL, checked
against its pinned SHA-256) as Go source to FILE, by default
` + defaultOut + `. Run it from the repository's root.
`

// leftOut are the names of the source map that are no country code, each
// with why.
var leftOut = map[string]string{
	"UK":   "an alias of GB, not an ISO 3166 code",
	"INTL": "a fallback for any country, not a country",
}

// rewrite is an RE2 equivalent of a source pattern that RE2 does not take.
type rewrite struct{ from, to, why string }

// rewrites are by country code.
var rewrites = map[string]rewrite{
	"AT": {`^(?!0)\d{4}$`, `^[1-9]\d{3}$`, "4 digits, the first not 0, without the lookahead"},
}

func main() {
	os.Exit(run(os.Args[1:], os.Stderr))
}

// run is the command with its arguments; it writes errors to stderr.
func run(args []string, stderr io.Writer) int {
	fs := flag.NewFlagSet("gen-postcodes", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	out := fs.String("o", defaultOut, "")
	if err := fs.Parse(args); err != nil || fs.NArg() != 1 {
		if errors.Is(err, flag.ErrHelp) {
			_, _ = io.WriteString(os.Stdout, usage)
			return exitOK
		}
		_, _ = io.WriteString(stderr, usage)
		return exitUsage
	}
	tgz, err := os.ReadFile(fs.Arg(0))
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "gen-postcodes: %v\n", err)
		return exitFail
	}
	src, err := generate(tgz, SHA256)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "gen-postcodes: %s: %v\n", fs.Arg(0), err)
		return exitFail
	}
	if err := os.WriteFile(*out, src, 0o644); err != nil { //nolint:gosec // G306: a source file of the repository
		_, _ = fmt.Fprintf(stderr, "gen-postcodes: %v\n", err)
		return exitFail
	}
	return exitOK
}

// generate returns the Go source of the patterns of tgz, the package's
// tarball, whose SHA-256 must be wantSHA256.
func generate(tgz []byte, wantSHA256 string) ([]byte, error) {
	sum := sha256.Sum256(tgz)
	if got := hex.EncodeToString(sum[:]); got != wantSHA256 {
		return nil, fmt.Errorf("SHA-256 %s, want %s (https://registry.npmjs.org/postcode-validator/-/postcode-validator-%s.tgz)",
			got, wantSHA256, Version)
	}
	files, err := readTar(tgz, regexesFile, typesFile)
	if err != nil {
		return nil, err
	}
	codes, err := parseTypes(files[typesFile])
	if err != nil {
		return nil, err
	}
	entries, err := parseRegexes(files[regexesFile])
	if err != nil {
		return nil, err
	}
	patterns, notes, err := toPatterns(entries, codes)
	if err != nil {
		return nil, err
	}
	return render(patterns, notes, len(entries))
}

// readTar returns the files of names from the gzipped tar tgz.
func readTar(tgz []byte, names ...string) (map[string][]byte, error) {
	zr, err := gzip.NewReader(bytes.NewReader(tgz))
	if err != nil {
		return nil, err
	}
	tr := tar.NewReader(zr)
	out := map[string][]byte{}
	for {
		h, err := tr.Next()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return nil, err
		}
		if !slices.Contains(names, h.Name) {
			continue
		}
		b, err := io.ReadAll(io.LimitReader(tr, 1<<20))
		if err != nil {
			return nil, err
		}
		out[h.Name] = b
	}
	for _, n := range names {
		if _, ok := out[n]; !ok {
			return nil, fmt.Errorf("no %s in the tarball", n)
		}
	}
	return out, nil
}

// typeLine is one member of the CountryCode enum: CountryCode["GB"] = "GB";
var typeLine = regexp.MustCompile(`CountryCode\["([A-Za-z]+)"\] = "([A-Za-z]+)";`)

// parseTypes returns the code of each name of the CountryCode enum.
func parseTypes(js []byte) (map[string]string, error) {
	out := map[string]string{}
	for _, m := range typeLine.FindAllSubmatch(js, -1) {
		out[string(m[1])] = string(m[2])
	}
	if len(out) == 0 {
		return nil, errors.New(typesFile + ": no CountryCode member")
	}
	return out, nil
}

// entry is one entry of the source map: a CountryCode name and a regular
// expression literal's body and flags.
type entry struct{ name, body, flags string }

// entryRe reads one entry [CountryCode.NAME, /BODY/FLAGS]: the body is a
// JavaScript regular expression literal's, a run of escapes, character
// classes (which may hold a /), and other characters but / and newline.
var entryRe = regexp.MustCompile(`\[\s*CountryCode\.([A-Za-z]+)\s*,\s*/((?:\\.|\[(?:\\.|[^\]\\\n])*\]|[^/\\\[\n])+)/([A-Za-z]*)\s*,?\s*\]`)

// parseRegexes returns the entries of the map of postcode-regexes.js, in
// its order. Every CountryCode. after the map's start must start an entry
// that entryRe reads.
func parseRegexes(js []byte) ([]entry, error) {
	start := bytes.Index(js, []byte("new Map(["))
	if start < 0 {
		return nil, errors.New(regexesFile + ": no new Map([")
	}
	body := js[start:]
	var out []entry
	for _, m := range entryRe.FindAllSubmatch(body, -1) {
		out = append(out, entry{string(m[1]), string(m[2]), string(m[3])})
	}
	if n := bytes.Count(body, []byte("CountryCode.")); n != len(out) {
		return nil, fmt.Errorf("%s: %d entries read of %d", regexesFile, len(out), n)
	}
	return out, nil
}

// toPatterns returns the Go pattern of each country code, and the notes
// on what was left out or rewritten, sorted.
func toPatterns(entries []entry, codes map[string]string) (map[string]string, []string, error) {
	out := map[string]string{}
	var notes, errs []string
	used := map[string]bool{}
	for _, e := range entries {
		code, ok := codes[e.name]
		if !ok {
			return nil, nil, fmt.Errorf("CountryCode.%s is no member of the enum", e.name)
		}
		if why, ok := leftOut[code]; ok {
			notes = append(notes, fmt.Sprintf("%s left out: %s", code, why))
			continue
		}
		if _, dup := out[code]; dup {
			return nil, nil, fmt.Errorf("%s: two patterns", code)
		}
		p := e.body
		if rw, ok := rewrites[code]; ok && rw.from == p {
			used[code] = true
			p = rw.to
			notes = append(notes, fmt.Sprintf("%s rewritten for RE2: %s as %s (%s)", code, rw.from, rw.to, rw.why))
		}
		switch e.flags {
		case "":
		case "i":
			p = "(?i)" + p
		default:
			return nil, nil, fmt.Errorf("%s: flags %q, want none or i", code, e.flags)
		}
		if _, err := regexp.Compile(p); err != nil {
			errs = append(errs, fmt.Sprintf("%s: not RE2: %v", code, err))
			continue
		}
		out[code] = p
	}
	for code := range rewrites {
		if !used[code] {
			errs = append(errs, fmt.Sprintf("%s: the rewrite of %s no longer applies", code, rewrites[code].from))
		}
	}
	if len(errs) > 0 {
		slices.Sort(errs)
		return nil, nil, errors.New(strings.Join(errs, "; "))
	}
	slices.Sort(notes)
	return out, notes, nil
}

// render returns the gofmt-ed Go source of patterns.
func render(patterns map[string]string, notes []string, total int) ([]byte, error) {
	var b strings.Builder
	b.WriteString("// Code generated by scripts/gen-postcodes; DO NOT EDIT.\n\n")
	b.WriteString("// Source: lib/esm/postcode-regexes.js of the npm package\n")
	fmt.Fprintf(&b, "// postcode-validator %s (https://github.com/melwynfurtado/postcode-validator),\n", Version)
	b.WriteString("// Copyright (c) 2019 Melwyn Furtado, MIT License: see THIRD_PARTY_NOTICES.\n")
	fmt.Fprintf(&b, "// %d of its %d patterns, the i flag written as (?i).\n", len(patterns), total)
	for _, n := range notes {
		fmt.Fprintf(&b, "// %s.\n", n)
	}
	b.WriteString("\npackage wcloc\n\n")
	b.WriteString("// patterns are the postcode patterns by country code, each matched\n")
	b.WriteString("// against the whole postcode as written.\n")
	b.WriteString("var patterns = map[string]string{\n")
	codes := make([]string, 0, len(patterns))
	for c := range patterns {
		codes = append(codes, c)
	}
	slices.Sort(codes)
	for _, c := range codes {
		fmt.Fprintf(&b, "\t%q: %s,\n", c, goString(patterns[c]))
	}
	b.WriteString("}\n")
	return format.Source([]byte(b.String()))
}

// goString returns s as a Go string literal: raw where it can be.
func goString(s string) string {
	if !strings.ContainsAny(s, "`\r") {
		return "`" + s + "`"
	}
	return strconv.Quote(s)
}
