//go:build sites

package main

import (
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
)

// checkLine fails when no line of the report fits the pattern.
func checkLine(t *testing.T, r result, pattern string) {
	t.Helper()
	if !regexp.MustCompile(`(?m)` + pattern).MatchString(r.stdout) {
		t.Errorf("no line fits %s:\n%s%s", pattern, r.stdout, r.stderr)
	}
}

// Rows that are missing look like values that are gone. The client of the
// database runs the last statement also when it has no end.
//
// M-002.AC-09
func TestExportThatEndsTooEarlyIsAFailedImport(t *testing.T) {
	t.Run("after a row", func(t *testing.T) {
		t.Parallel()
		changed := editExport(t, "mariadb-adminer")
		changed.text = changed.text[:changed.rows("users")[2].end]

		r := checkSite(t, coreSite, "mariadb-adminer", changed.save())

		checkFailed(t, parseReport(t, "changed.sql", r), r, "import")
	})
	t.Run("before the last table", func(t *testing.T) {
		t.Parallel()
		changed := editExport(t, "mysql-mysqldump")
		text, _, ok := strings.Cut(changed.text, "\nDROP TABLE IF EXISTS `wp_users`;")
		if !ok {
			t.Fatal("the export does not drop the table wp_users")
		}
		changed.text = text

		r := checkSite(t, coreSite, "mysql-mysqldump", changed.save())

		checkFailed(t, parseReport(t, "changed.sql", r).besides("expected changes"), r, "import", "structure")
		checkLine(t, r, `^failed: structure: .*\bwp_users\b`)
		checkLine(t, r, `^not measured: duplicate users: \S`)
	})
}

// The server repeats a part of the statement in its error, and the client
// of MariaDB prints all of it. checkSite looks for the values.
//
// M-002.AC-09
func TestFailedImportNamesTheLineAndTheErrorWithoutTheStatement(t *testing.T) {
	t.Parallel()
	const export = "mariadb-mariadb-dump"
	changed := editExport(t, export)
	for _, v := range readPlanted(t, coreSite, buildOf(export)) {
		if v.Name == "user.zoe.email" {
			changed.text += "\nINSERT INTO `wp_options` VALUES (" + quoted(v.Value) + " " + quoted(v.Value) + " x);\n"
		}
	}

	r := checkSite(t, coreSite, export, changed.save())

	checkFailed(t, parseReport(t, "changed.sql", r), r, "import")
	checkLine(t, r, `^failed: import: .*\bline \d+\b.*\b1064\b`)
}

// M-002.AC-11
func TestUnchangedExportThatDoesNotImportIsNotMeasured(t *testing.T) {
	t.Parallel()
	const export = "mariadb-adminer"
	site := copySite(t, coreSite)
	broken := readExport(t, export) + "\nINSERT INTO `wp_options` VALUES (;\n"
	packed := readFile(t, writeGzip(t, "broken.sql.gz", broken))
	if err := os.WriteFile(exportPath(site, export), []byte(packed), 0o600); err != nil {
		t.Fatal(err)
	}

	r := checkSite(t, site, export, exportPath(coreSite, export))

	got := parseReport(t, export+".sql.gz", r)
	checkCode(t, r, 2)
	checkFailed(t, got, r)
	if got.found != "not measured" || got.stay != "not measured" || got.open != "not measured" || got.failed != "not measured" {
		t.Errorf("found %q, stay %q, open %q, failed %q; want not measured", got.found, got.stay, got.open, got.failed)
	}
	checkLine(t, r, `^not measured: planted values found in the unchanged export: common words: .*unchanged export`)
}

// A place that is not in the unchanged export is a mistake of the list. In
// the changed export, it looks like a value that is gone.
//
// M-002.AC-11
func TestPlaceThatTheUnchangedExportLacksIsNotMeasured(t *testing.T) {
	const export = "mariadb-mariadb-dump"
	check := func(t *testing.T, file, old, changed string) (report, result) {
		t.Helper()
		site := copySite(t, coreSite)
		path := filepath.Join(site, file)
		list := readFile(t, path)
		if strings.Count(list, old) != 1 {
			t.Fatalf("%s does not hold %s once", file, old)
		}
		if err := os.WriteFile(path, []byte(strings.Replace(list, old, changed, 1)), 0o600); err != nil {
			t.Fatal(err)
		}
		r := checkSite(t, site, export, exportPath(site, export))
		checkCode(t, r, 2)
		return parseReport(t, export+".sql.gz", r), r
	}
	t.Run("common word", func(t *testing.T) {
		t.Parallel()
		got, r := check(t, "planted.json",
			`"where": { "user_id": "5", "meta_key": "first_name" }`,
			`"where": { "user_id": "9999", "meta_key": "first_name" }`)

		if got.stay != "not measured" || got.open != "not measured" || got.failed != "not measured" {
			t.Errorf("stay %q, open %q, failed %q; want not measured", got.stay, got.open, got.failed)
		}
		checkLine(t, r, `^not measured: planted values that stay: .*\buser\.mail\.first_name \(usermeta\.meta_value\)$`)
	})
	t.Run("harmless value", func(t *testing.T) {
		t.Parallel()
		got, r := check(t, "harmless.json", `"where": { "ID": "10" }`, `"where": { "ID": "9999" }`)

		checkFailed(t, got, r)
		checkLine(t, r, `^not measured: harmless values: .*\bpost\.title \(posts\.post_title\)$`)
	})
}

// One run for all cases, because a run is expensive.
//
// M-002.AC-05, M-002.AC-09 (F-15)
func TestDatabaseChecksNameEachDifference(t *testing.T) {
	t.Parallel()
	const export = "mariadb-adminer"
	changed := editExport(t, export)
	values := map[string]planted{}
	for _, v := range readPlanted(t, coreSite, buildOf(export)) {
		values[v.Name] = v
	}

	start := strings.Index(changed.text, "DROP TABLE IF EXISTS `wp_links`;")
	end := strings.Index(changed.text, "DROP TABLE IF EXISTS `wp_options`;")
	if start < 0 || end < start {
		t.Fatal("the export does not make wp_links just before wp_options")
	}
	changed.text = changed.text[:start] + changed.text[end:]
	changed.replace("`comment_agent` varchar(255)", "`comment_agent` varchar(250)")
	changed.replace("  KEY `slug` (`slug`(191)),\n", "  KEY `slug` (`slug`(100)),\n")
	table := func(name, old, new string) {
		t.Helper()
		start := strings.Index(changed.text, "\nCREATE TABLE `"+name+"`")
		size := strings.Index(changed.text[start:], ";\n")
		create := changed.text[start : start+size]
		if !strings.Contains(create, old) {
			t.Fatalf("the table %s has no %s", name, old)
		}
		changed.text = changed.text[:start] + strings.Replace(create, old, new, 1) + changed.text[start+size:]
	}
	table("wp_termmeta", "ENGINE=InnoDB", "ENGINE=MyISAM")
	table("wp_commentmeta", "COLLATE=utf8mb4_unicode_520_ci", "COLLATE=utf8mb4_general_ci")
	// The same email for the database, and so for WordPress, and the same
	// address of the page of the author.
	other := changed.find("users", map[string]string{"user_email": values["user.rose2.email"].Value})[0]
	changed.change("users", map[string]string{"user_email": values["user.japan.email"].Value}, "user_nicename",
		func(string) string { return other.cells["user_nicename"].value })
	changed.change("users", map[string]string{"user_email": values["user.japan.email"].Value}, "user_email",
		func(string) string { return strings.ToUpper(values["user.rose2.email"].Value) })
	// The cell still holds the letters of the value.
	changed.change("options", map[string]string{"option_name": "email"}, "option_value",
		func(old string) string { return old + "body@example.com" })
	// Only the JSON still holds the name, as Zo\u00eb.
	for _, p := range values["user.zoe.first_name"].Places {
		if p.Where["meta_key"] != "contact_json" {
			changed.change(p.Table, p.Where, p.Column,
				func(old string) string { return strings.ReplaceAll(old, "Zoë", "Anna") })
		}
	}

	r := checkSite(t, coreSite, export, changed.save())

	got := parseReport(t, "changed.sql", r)
	for _, want := range []string{
		`^failed: structure: .*\bwp_links\b.*missing`,
		`^failed: structure: wp_comments: .*\bcolumn comment_agent\b`,
		`^failed: structure: wp_terms: .*\bkey slug\b`,
		`^failed: structure: wp_termmeta: .*\bengine\b`,
		`^failed: structure: wp_commentmeta: .*\bcharacter set\b`,
		`^failed: duplicate users: .*\buser_email\b.*\b4\b.*\b6\b`,
		`^failed: duplicate users: .*\buser_nicename\b.*\b4\b.*\b6\b`,
		`^failed: harmless values: setting\.email \(options\.option_value\)`,
		`^(stays|open): user\.zoe\.first_name \(postmeta\.meta_value\)`,
	} {
		checkLine(t, r, want)
	}
	tables := slices.DeleteFunc(got.detailsOf("failed"), func(line string) bool {
		return !strings.HasPrefix(line, "failed: structure: ")
	})
	if len(tables) != 5 {
		t.Errorf("%d tables are different, want 5:\n%s", len(tables), r.stdout)
	}
}
