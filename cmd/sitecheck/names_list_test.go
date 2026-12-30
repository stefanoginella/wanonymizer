package main

import (
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
)

var (
	createTable = regexp.MustCompile("(?s)\nCREATE TABLE `wp_(\\w+)` \\(\n(.*?)\n\\)")
	column      = regexp.MustCompile("(?m)^  `(\\w+)`")
	// A text of SQL, or a number, a NULL, or a hex value.
	sqlCell = regexp.MustCompile(`'((?:[^'\\]|\\.|'')*)'|[^\s,()']+`)
	hash    = regexp.MustCompile(`[0-9a-f]{32,}`)
)

// Git shows a new place with personal data only when it is in names.txt. So
// this list must fit the exports.
//
// M-002.AC-01 (F-61)
func TestListOfNamesFitsTheExports(t *testing.T) {
	listed := strings.Split(strings.TrimSpace(readFile(t, filepath.Join(coreSite, "names.txt"))), "\n")
	for _, export := range exports {
		t.Run(export, func(t *testing.T) {
			t.Parallel()
			var names []string
			for _, table := range createTable.FindAllStringSubmatch(readExport(t, export), -1) {
				names = append(names, "table: "+table[1])
				for _, c := range column.FindAllStringSubmatch(table[2], -1) {
					names = append(names, "column: "+table[1]+"."+c[1])
				}
			}
			compareNames(t, names, slices.DeleteFunc(slices.Clone(listed), func(name string) bool {
				return !strings.HasPrefix(name, "table: ") && !strings.HasPrefix(name, "column: ")
			}))
		})
	}

	// This tool writes all rows of a table on one line, so they are easy to
	// read. The build stops when another site has other names.
	t.Run("the names in the rows", func(t *testing.T) {
		text := readExport(t, "mysql-mysqldump")
		kinds := map[string]string{ // by table and column
			"options.option_name":   "option: ",
			"usermeta.meta_key":     "usermeta: ",
			"postmeta.meta_key":     "postmeta: ",
			"commentmeta.meta_key":  "commentmeta: ",
			"termmeta.meta_key":     "termmeta: ",
			"comments.comment_type": "comment type: ",
			"posts.post_type":       "post type: ",
		}
		var names []string
		for _, table := range createTable.FindAllStringSubmatch(text, -1) {
			columns := column.FindAllStringSubmatch(table[2], -1)
			_, rows, _ := strings.Cut(text, "\nINSERT INTO `wp_"+table[1]+"` VALUES ")
			rows, _, _ = strings.Cut(rows, ";\n") // a line break in a value has an escape
			for i, cell := range sqlCell.FindAllStringSubmatch(rows, -1) {
				if kind := kinds[table[1]+"."+columns[i%len(columns)][1]]; kind != "" {
					names = append(names, kind+hash.ReplaceAllString(cell[1], "*"))
				}
			}
		}
		compareNames(t, names, slices.DeleteFunc(slices.Clone(listed), func(name string) bool {
			return strings.HasPrefix(name, "table: ") || strings.HasPrefix(name, "column: ")
		}))
	})
}

// compareNames compares two lists of names in any order.
func compareNames(t *testing.T, names, listed []string) {
	t.Helper()
	slices.Sort(names)
	names = slices.Compact(names)
	for _, name := range names {
		if !slices.Contains(listed, name) {
			t.Errorf("names.txt does not hold %q", name)
		}
	}
	for _, name := range listed {
		if !slices.Contains(names, name) {
			t.Errorf("names.txt holds %q, and the export does not", name)
		}
	}
}
