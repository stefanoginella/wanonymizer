package main

import (
	"compress/gzip"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
)

// The exports of the core site. The part before the first "-" is the build.
var exports = []string{
	"latin1-phpmyadmin",
	"mariadb-adminer",
	"mariadb-mariadb-dump",
	"mariadb-phpmyadmin",
	"mariadb-wp-cli",
	"mysql-adminer",
	"mysql-mysqldump",
	"mysql-phpmyadmin",
}

func exportPath(site, export string) string {
	return filepath.Join(site, "exports", export+".sql.gz")
}

func buildOf(export string) string {
	build, _, _ := strings.Cut(export, "-")
	return build
}

// readExport returns the text of an export, and fails on damaged gzip data.
func readExport(t *testing.T, export string) string {
	t.Helper()
	file, err := os.Open(exportPath(coreSite, export))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close() //nolint:errcheck // the file was only read
	unpacked, err := gzip.NewReader(file)
	if err != nil {
		t.Fatalf("%s: %v", export, err)
	}
	text, err := io.ReadAll(unpacked)
	if err != nil {
		t.Fatalf("%s: %v", export, err)
	}
	return string(text)
}

// M-002.AC-02
func TestExportsAreGzipFilesThatNameTheirToolAndServer(t *testing.T) {
	files, err := filepath.Glob(exportPath(coreSite, "*"))
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, file := range files {
		names = append(names, strings.TrimSuffix(filepath.Base(file), ".sql.gz"))
	}
	if !slices.Equal(names, exports) {
		t.Errorf("exports = %q, want %q", names, exports)
	}

	const mysql, mariadb = `8\.4\.\d+`, `11\.8\.\d+-MariaDB`
	starts := map[string]string{
		"latin1-phpmyadmin":    `(?s)^-- phpMyAdmin SQL Dump\n.*\n-- Server version: ` + mariadb,
		"mariadb-adminer":      `^-- Adminer [\d.]+ MariaDB ` + mariadb + `\S* dump\n`,
		"mariadb-mariadb-dump": `(?s)^/\*M!999999\\- enable the sandbox mode \*/ *\n-- MariaDB dump .*\n-- Server version\t` + mariadb,
		"mariadb-phpmyadmin":   `(?s)^-- phpMyAdmin SQL Dump\n.*\n-- Server version: ` + mariadb,
		"mariadb-wp-cli":       `(?s)^/\*M!999999\\- enable the sandbox mode \*/ *\n-- MariaDB dump .*\n-- Server version\t` + mariadb,
		"mysql-adminer":        `^-- Adminer [\d.]+ MySQL ` + mysql + ` dump\n`,
		"mysql-mysqldump":      `(?s)^-- MySQL dump .*\n-- Server version\t` + mysql + `\n`,
		"mysql-phpmyadmin":     `(?s)^-- phpMyAdmin SQL Dump\n.*\n-- Server version: ` + mysql + `\n`,
	}
	for _, export := range exports {
		t.Run(export, func(t *testing.T) {
			lines := strings.SplitAfterN(readExport(t, export), "\n", 21)
			start := strings.Join(lines[:len(lines)-1], "")
			if !regexp.MustCompile(starts[export]).MatchString(start) {
				t.Errorf("the start does not match %s:\n%s", starts[export], start)
			}
		})
	}
}

// M-002.AC-02
func TestLatin1ExportHasLatin1TablesWithUTF8Text(t *testing.T) {
	text := readExport(t, "latin1-phpmyadmin")

	tables := regexp.MustCompile("(?s)\nCREATE TABLE `(\\w+)` \\(\n.*?\n\\)([^\n]*);").FindAllStringSubmatch(text, -1)
	if len(tables) < 12 {
		t.Errorf("the export has %d tables, want at least the 12 of WordPress", len(tables))
	}
	for _, table := range tables {
		if !strings.Contains(table[2], " CHARSET=latin1") {
			t.Errorf("the table %s has the options %q, want the character set latin1", table[1], table[2])
		}
	}
	if !strings.Contains(text, "MÃ¼ller") {
		t.Error("the export does not hold the UTF-8 bytes of Müller as latin1 text")
	}
}

// M-002.AC-03
func TestEachUniquePlantedValueIsInEachUnchangedExport(t *testing.T) {
	for _, export := range exports {
		t.Run(export, func(t *testing.T) {
			t.Parallel()
			values := readPlanted(t, coreSite, buildOf(export))
			unique := 0
			for _, v := range values {
				if v.Kind == "unique" {
					unique++
				}
			}
			path := exportPath(coreSite, export)

			r := sitecheck(t, "-only", "planted", "-build", buildOf(export), coreSite, path, path)

			got := parseReport(t, export+".sql.gz", r)
			if want := fmt.Sprintf("%d of %d", unique, unique); got.found != want {
				t.Errorf("planted values found in the unchanged export: %s, want %s\n%s", got.found, want, r.stdout)
			}
			checkHidesValues(t, values, r)
		})
	}
}

// M-002.AC-07
func TestMakeSitesFailsForAFolderWithoutAnExport(t *testing.T) {
	site := copySite(t, marksSite)
	if err := os.Mkdir(filepath.Join(site, "exports"), 0o700); err != nil {
		t.Fatal(err)
	}

	r := makeSites(t, site)

	if r.code == 0 {
		t.Errorf("exit code = 0, want another one\n%s%s", r.stdout, r.stderr)
	}
	// Make itself names no export when it does not know the target.
	if !regexp.MustCompile(`(?i)\bexports?\b`).MatchString(strings.ReplaceAll(r.stdout+r.stderr, site, "")) {
		t.Errorf("the output does not say that an export is missing:\n%s%s", r.stdout, r.stderr)
	}
}

func makeSites(t *testing.T, site string) result {
	t.Helper()
	cmd := exec.Command("make", "sites", "SITE="+site)
	cmd.Dir = filepath.Join("..", "..")
	return run(t, cmd)
}
