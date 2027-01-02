//go:build sites

// These tests need Docker and the network: make sites-test.

package main

import (
	"crypto/sha256"
	"fmt"
	"io/fs"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
)

// Each run starts a database server and a WordPress. More than four at a
// time are slower on GitHub, and can fail for lack of memory.
var slots = make(chan struct{}, 4)

// takeSlot waits until one of the slots is free, and gives it back at the
// end of the test.
func takeSlot(t *testing.T) {
	slots <- struct{}{}
	t.Cleanup(func() { <-slots })
}

// checkSite makes both counts of an export.
func checkSite(t *testing.T, site, export, changed string) result {
	t.Helper()
	takeSlot(t)
	r := sitecheck(t, "-build", buildOf(export), site, exportPath(site, export), changed)
	checkHidesValues(t, readPlanted(t, site, buildOf(export)), r)
	return r
}

// One run for each export, because a run is expensive. The count of the
// found values includes the common words, which only the database can tell
// (AC-03), such as the login info at its place (AC-05). A run ends with the
// checks only when the copy reached no outside address (AC-10).
//
// M-002.AC-03, M-002.AC-05, M-002.AC-08, M-002.AC-10, M-004.AC-11
func TestUnchangedExportHasEachPlantedValueAndNoFailedCheck(t *testing.T) {
	for _, export := range exports {
		t.Run(export, func(t *testing.T) {
			t.Parallel()
			values := readPlanted(t, coreSite, buildOf(export))
			unmarked := 0
			for _, v := range values {
				if v.Open == "" {
					unmarked++
				}
			}
			code := 0
			if unmarked > 0 {
				code = 1
			}

			r := checkSite(t, coreSite, export, exportPath(coreSite, export))

			got := parseReport(t, export+".sql.gz", r)
			want := report{
				found:  fmt.Sprintf("%d of %d", len(values), len(values)),
				stay:   fmt.Sprint(unmarked),
				open:   fmt.Sprint(len(values) - unmarked),
				failed: "0",
			}
			if got.found != want.found || got.stay != want.stay || got.open != want.open || got.failed != want.failed {
				t.Errorf("found %q, stay %q, open %q, failed %q; want %q, %q, %q, %q\n%s",
					got.found, got.stay, got.open, got.failed, want.found, want.stay, want.open, want.failed, r.stdout)
			}
			if !staysOrOpen(got, "user.rose.login") {
				t.Errorf("the login info is at its place, but no line names user.rose.login:\n%s", r.stdout)
			}
			checkCode(t, r, code)
		})
	}
}

// staysOrOpen tells if the report counts this value as one that stays, with
// or without an open mark.
func staysOrOpen(r report, name string) bool {
	return slices.ContainsFunc(r.detailsOf("stays", "open"), func(line string) bool {
		return strings.Contains(line, ": "+name+" (")
	})
}

// One run for all cases, because a run is expensive.
//
// M-002.AC-05
func TestCommonWordCountsOnlyWhenItsPlaceHoldsIt(t *testing.T) {
	t.Parallel()
	const export = "mariadb-mariadb-dump"
	places := map[string][]place{}
	for _, v := range readPlanted(t, coreSite, buildOf(export)) {
		places[v.Name] = v.Places
	}
	changed := editExport(t, export)
	at := func(name string, change func(place)) {
		if len(places[name]) == 0 {
			t.Fatalf("the planted list has no place of %s", name)
		}
		for _, p := range places[name] {
			change(p)
		}
	}
	at("user.rose.login", func(p place) { // info is only a part of a longer word
		changed.change(p.Table, p.Where, p.Column, func(string) string { return "informatica" })
	})
	at("user.rose.last_name", func(p place) { // the same word in other letter case
		changed.change(p.Table, p.Where, p.Column, strings.ToUpper)
	})
	removed := map[string]bool{}
	at("user.zoe.login", func(p place) { // two places can be in one row
		if row := fmt.Sprint(p.Table, p.Where); !removed[row] {
			changed.remove(p.Table, p.Where)
			removed[row] = true
		}
	})
	word := regexp.MustCompile(`(?i)\binfo\b`)
	if !slices.ContainsFunc(changed.rows("posts"), func(r row) bool {
		return word.MatchString(r.cells["post_title"].value)
	}) {
		t.Fatal("no title in the export holds the word info")
	}

	r := checkSite(t, coreSite, export, changed.save())

	got := parseReport(t, "changed.sql", r)
	for name, want := range map[string]bool{
		"user.rose.login":      false,
		"user.zoe.login":       false,
		"user.rose.last_name":  true,
		"user.rose.first_name": true, // not changed
	} {
		if staysOrOpen(got, name) != want {
			t.Errorf("the output counts %s: %t, want %t\n%s", name, !want, want, r.stdout)
		}
	}
}

// A defect changes one thing in an export, so that one check must fail. When
// the list of expected changes does not name the place, the check of this
// list fails too. The values are those of the planted list, by name.
type defect struct {
	name, export, check string
	unexpected          bool
	change              func(e *exportText, value map[string]string)
}

var defects = []defect{
	{
		// At the end, so that the copy still has all its tables.
		"a statement that does not import", "mariadb-adminer", "import", false,
		func(e *exportText, _ map[string]string) {
			e.text += "\nINSERT INTO `wp_options` VALUES (;\n"
		},
	},
	{
		"a missing key", "mysql-mysqldump", "structure", false,
		func(e *exportText, _ map[string]string) {
			const key = "  PRIMARY KEY (`meta_id`),\n  KEY `comment_id` (`comment_id`),\n"
			e.replace(key, "  PRIMARY KEY (`meta_id`),\n")
		},
	},
	{
		"a cut serialized value", "mariadb-wp-cli", "readable values", true,
		func(e *exportText, _ map[string]string) {
			e.change("postmeta", map[string]string{"meta_key": "contact_serialized"}, "meta_value",
				func(old string) string { return old[:len(old)-2] })
		},
	},
	{
		"a changed role", "mysql-phpmyadmin", "harmless values", true,
		func(e *exportText, value map[string]string) {
			zoe := e.find("users", map[string]string{"user_email": value["user.zoe.email"]})[0]
			e.change("usermeta",
				map[string]string{"user_id": zoe.cells["ID"].value, "meta_key": "wp_capabilities"}, "meta_value",
				func(old string) string {
					if strings.Contains(old, `"contributor"`) {
						return `a:1:{s:10:"subscriber";b:1;}`
					}
					return `a:1:{s:11:"contributor";b:1;}`
				})
		},
	},
	{
		"two users with the same login", "mariadb-mariadb-dump", "duplicate users", false,
		func(e *exportText, value map[string]string) {
			other := e.find("users", map[string]string{"user_email": value["user.rose2.email"]})[0]
			e.change("users", map[string]string{"user_email": value["user.japan.email"]}, "user_login",
				func(string) string { return other.cells["user_login"].value })
		},
	},
	{
		"a changed harmless value", "mysql-adminer", "harmless values", true,
		func(e *exportText, _ map[string]string) {
			e.replace("1234567.89", "1234567.98")
		},
	},
	{
		// Only in the texts, so the list of the harmless values, which
		// holds the names of the images, still fits.
		"a wrong image path", "mariadb-phpmyadmin", "links and images", true,
		func(e *exportText, _ map[string]string) {
			const folder = "/wp-content/uploads/"
			changed := 0
			for _, r := range e.rows("posts") {
				if strings.Contains(r.cells["post_content"].value, folder) {
					e.change("posts", map[string]string{"ID": r.cells["ID"].value}, "post_content",
						func(old string) string {
							return strings.ReplaceAll(old, folder, "/wp-content/upload/")
						})
					changed++
				}
			}
			if changed == 0 {
				e.t.Fatal("no post of the export holds an image path")
			}
		},
	},
	{
		// WordPress no longer sees the start of the first block, and
		// reads it as text.
		"a broken block", "latin1-phpmyadmin", "blocks", true,
		func(e *exportText, _ map[string]string) {
			const block = "<!-- wp:paragraph -->"
			for _, r := range e.find("posts", map[string]string{"post_type": "post", "post_status": "publish"}) {
				if strings.Contains(r.cells["post_content"].value, block) {
					e.change("posts", map[string]string{"ID": r.cells["ID"].value}, "post_content",
						func(old string) string {
							return strings.Replace(old, block, "<!-- wp-paragraph -->", 1)
						})
					return
				}
			}
			e.t.Fatal("no published post of the export holds a paragraph block")
		},
	},
	{
		// The settings page prints this value as a text. With a list
		// there, PHP writes a warning to its log, and the page still opens.
		"a setting that causes a PHP error", "mysql-mysqldump", "php log", false,
		func(e *exportText, _ map[string]string) {
			e.change("options", map[string]string{"option_name": "new_admin_email"}, "option_value",
				func(string) string { return `a:1:{i:0;s:4:"list";}` })
		},
	},
}

// M-002.AC-09, M-004.AC-11
func TestDefectInTheDumpFailsTheCheckThatIsMadeForIt(t *testing.T) {
	for _, c := range defects {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			value := map[string]string{}
			for _, v := range readPlanted(t, coreSite, buildOf(c.export)) {
				value[v.Name] = v.Value
			}
			changed := editExport(t, c.export)
			c.change(changed, value)

			r := checkSite(t, coreSite, c.export, changed.save())

			got := parseReport(t, "changed.sql", r)
			want := []string{c.check}
			if c.unexpected {
				want = append(want, "expected changes")
			}
			checkFailed(t, got, r, want...)
			// After a failed import, other checks may be not measured.
			if c.check != "import" && got.failed != fmt.Sprint(len(want)) {
				t.Errorf("failed checks: %s, want %d", got.failed, len(want))
			}
			if r.code == 0 {
				t.Error("exit code = 0, want another one")
			}
		})
	}
}

// checkFailed compares the names of the failed checks, in any order. Each
// needs a reason.
func checkFailed(t *testing.T, got report, r result, want ...string) {
	t.Helper()
	line := regexp.MustCompile(`^failed: ([a-z ]+): \S`)
	names := map[string]bool{}
	for _, detail := range got.detailsOf("failed") {
		match := line.FindStringSubmatch(detail)
		if match == nil {
			t.Errorf("the line %q has no check with a reason", detail)
			continue
		}
		names[match[1]] = true
	}
	slices.Sort(want)
	if failed := slices.Sorted(maps.Keys(names)); !slices.Equal(failed, want) {
		t.Errorf("failed checks = %q, want %q\n%s%s", failed, want, r.stdout, r.stderr)
	}
}

// M-002.AC-07
func TestMakeSitesPrintsBothCountsForEachExportAndFailsForABadOne(t *testing.T) {
	const bad, good = "mariadb-adminer", "mysql-mysqldump" // the order of the run
	cases := []struct {
		name    string
		exports []string
	}{
		{"one good export", []string{good}},
		{"a bad export before a good one", []string{bad, good}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			site := copySite(t, coreSite)
			for _, export := range exports {
				if !slices.Contains(c.exports, export) {
					if err := os.Remove(exportPath(site, export)); err != nil {
						t.Fatal(err)
					}
				}
			}
			if slices.Contains(c.exports, bad) {
				changed := editExport(t, bad)
				changed.replace("1234567.89", "1234567.98")
				packed := readFile(t, writeGzip(t, "bad.sql.gz", changed.text))
				if err := os.WriteFile(exportPath(site, bad), []byte(packed), 0o600); err != nil {
					t.Fatal(err)
				}
			}
			takeSlot(t)

			r := makeSites(t, site)

			reports := parseReports(t, r)
			for _, export := range c.exports {
				got, ok := reports[export+".sql.gz"]
				if !ok {
					t.Fatalf("no report of %s:\n%s%s", export, r.stdout, r.stderr)
				}
				values := readPlanted(t, coreSite, buildOf(export))
				checkHidesValues(t, values, r)
				if want := fmt.Sprintf("%d of %d", len(values), len(values)); got.found != want {
					t.Errorf("%s: found %s, want %s", export, got.found, want)
				}
				if !regexp.MustCompile(`^\d+$`).MatchString(got.open) || got.stay != "0" {
					t.Errorf("%s: %s values and %s open values stay, want 0 and a number", export, got.stay, got.open)
				}
				if export == bad {
					checkFailed(t, got, r, "harmless values")
				} else if got.failed != "0" {
					t.Errorf("%s: failed checks: %s, want 0", export, got.failed)
				}
			}
			if len(reports) != len(c.exports) {
				t.Errorf("the output has %d reports, want %d", len(reports), len(c.exports))
			}
			if wantRed := slices.Contains(c.exports, bad); (r.code != 0) != wantRed {
				t.Errorf("exit code = %d, want another one than 0: %t\n%s%s", r.code, wantRed, r.stdout, r.stderr)
			}
		})
	}
}

// The case of the normal copy is in the test of the unchanged exports.
//
// M-002.AC-10
func TestCopyWithAWayOutStopsTheRunBeforeTheChecks(t *testing.T) {
	t.Parallel()
	const export = "mariadb-mariadb-dump"
	site := copySite(t, coreSite)
	editCompose(t, site, regexp.MustCompile(`(?m)^ *internal: true *(#.*)?\n`), func(string) string { return "" })

	r := checkSite(t, site, export, exportPath(site, export))

	got := parseReport(t, export+".sql.gz", r)
	checkCode(t, r, 2)
	checkFailed(t, got, r)
	if got.failed != "not measured" {
		t.Errorf("failed checks: %s, want not measured\n%s", got.failed, r.stdout)
	}
	if !regexp.MustCompile(`(?i)outside|internet|network`).MatchString(strings.Join(got.detailsOf("not measured"), "\n") + r.stderr) {
		t.Errorf("the output does not say that the copy has a way out:\n%s%s", r.stdout, r.stderr)
	}
}

// M-002.AC-11
func TestWordPressThatDoesNotStartIsNotMeasured(t *testing.T) {
	t.Parallel()
	const export = "mariadb-mariadb-dump"
	site := copySite(t, coreSite)
	takeAwayImage(t, site, "wordpress")

	r := checkSite(t, site, export, exportPath(site, export))

	got := parseReport(t, export+".sql.gz", r)
	checkCode(t, r, 2)
	checkFailed(t, got, r)
	if got.failed != "not measured" {
		t.Errorf("failed checks: %s, want not measured\n%s", got.failed, r.stdout)
	}
	// Either the whole count is named, or each check that did not run.
	reason := regexp.MustCompile(`(?m)^not measured: (pages|failed checks): \S`)
	if !reason.MatchString(strings.Join(got.details, "\n")) {
		t.Errorf("the output does not say that the pages are not measured:\n%s", r.stdout)
	}
}

// The build itself takes minutes and replaces committed files, so a person
// runs it. Here a step of it fails, because an image does not exist.
//
// M-002.AC-01
func TestFailedBuildStopsWithAnErrorAndKeepsTheOldFiles(t *testing.T) {
	t.Parallel()
	site := copySite(t, coreSite)
	takeAwayImage(t, site, "adminer")
	before := contents(t, site)
	takeSlot(t)

	r := run(t, exec.Command("sh", filepath.Join(site, "build.sh")))

	if r.code == 0 {
		t.Errorf("exit code = 0, want another one\n%s%s", r.stdout, r.stderr)
	}
	if !strings.Contains(r.stdout+r.stderr, missingVersion) {
		t.Errorf("the output does not name the image that is missing:\n%s%s", r.stdout, r.stderr)
	}
	after := contents(t, site)
	for _, path := range slices.Sorted(maps.Keys(before)) {
		if after[path] != before[path] {
			t.Errorf("the failed build changed or deleted %s", path)
		}
	}
	for _, path := range slices.Sorted(maps.Keys(after)) {
		if _, old := before[path]; !old {
			t.Errorf("the failed build left the new file %s", path)
		}
	}
}

// contents returns a hash of each file below a folder, by its path.
func contents(t *testing.T, folder string) map[string]string {
	t.Helper()
	files := map[string]string{}
	err := filepath.WalkDir(folder, func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if entry.IsDir() {
			files[path] = "folder"
			return nil
		}
		files[path] = fmt.Sprintf("%x", sha256.Sum256([]byte(readFile(t, path))))
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return files
}

// besides returns the report without the lines about a check. After a failed
// import, it is open if this check has a result.
func (r report) besides(check string) report {
	r.details = slices.DeleteFunc(slices.Clone(r.details), func(line string) bool {
		return strings.Contains(line, ": "+check+": ")
	})
	return r
}

const missingVersion = "0.0.0-missing"

// takeAwayImage gives an image in compose.yaml a version that does not
// exist. The image of WP-CLI has the name wordpress too, and stays.
func takeAwayImage(t *testing.T, site, image string) {
	t.Helper()
	version := regexp.MustCompile(`(?m)^( *image: *["']?(?:[\w./-]+/)?` + image + `:)([\w.-]+)(@sha256:\w+)?`)
	editCompose(t, site, version, func(line string) string {
		parts := version.FindStringSubmatch(line)
		if strings.HasPrefix(parts[2], "cli") {
			return line
		}
		return parts[1] + missingVersion
	})
}

func editCompose(t *testing.T, site string, pattern *regexp.Regexp, change func(string) string) {
	t.Helper()
	path := filepath.Join(site, "compose.yaml")
	old := readFile(t, path)
	changed := pattern.ReplaceAllStringFunc(old, change)
	if changed == old {
		t.Fatalf("compose.yaml has nothing that fits %s", pattern)
	}
	if err := os.WriteFile(path, []byte(changed), 0o600); err != nil {
		t.Fatal(err)
	}
}
