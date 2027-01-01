package main_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"unicode"
)

// The name of a table or column can hold any character. A page that shows the
// report, and a terminal, must see only a name.
//
// M-004.AC-08
func TestNameInTheReportCannotChangeAPageOrATerminal(t *testing.T) {
	const name = "wp_</script>\x1b[2J\x7f\u009b2J\u202e\U000e0041é"
	dump := dumpStart + createUsers("wp_users", "`"+name+"` text") +
		"INSERT INTO `wp_users` (`ID`, `user_login`) VALUES (1,'vlasta');\n" +
		"CREATE TABLE `" + name + "` (\n  `id` int NOT NULL\n) ENGINE=InnoDB;\n" + dumpEnd

	_, _, text := anonymizeWithReport(t, dump)

	report := readReport(t, text)
	if len(report.EmptiedTables) != 1 || report.EmptiedTables[0].Name != name {
		t.Errorf("the emptied tables are %+v, want %q", report.EmptiedTables, name)
	}
	if len(report.ColumnsWithoutRule) != 1 || report.ColumnsWithoutRule[0].Name != name {
		t.Errorf("the columns without a rule are %+v, want %q", report.ColumnsWithoutRule, name)
	}
	if strings.ContainsFunc(text, func(c rune) bool { return c == '<' || c != '\n' && !unicode.IsPrint(c) }) {
		t.Errorf("the report holds a < or an unprintable character: %+q", text)
	}
}

// Neither file exists before the run, so only their names can tell.
//
// M-004.AC-08
func TestReportWithTheNameOfANewOutputInAnotherFormStopsTheRun(t *testing.T) {
	for _, name := range []string{"NEW.sql", "link/new.sql", "link/../site/new.sql"} {
		t.Run(name, func(t *testing.T) {
			folder := filepath.Join(newFolder(t, nil), "site")
			if err := os.Mkdir(folder, 0o700); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(filepath.Join(folder, "dump.sql"), []byte(unreadable), 0o600); err != nil {
				t.Fatal(err)
			}
			if err := os.Symlink(".", filepath.Join(folder, "link")); err != nil {
				t.Fatal(err)
			}
			before := filesIn(t, folder)

			r := wanonymizer(t, folder, "dump.sql", "-o", "new.sql", "--report", name)

			checkStopped(t, r, "the report is the output file")
			checkFiles(t, folder, before)
		})
	}
}

// A key can be NULL, and an option can have an empty name.
//
// M-004.AC-06
func TestKeyWithoutANameIsShownAsTwoQuotes(t *testing.T) {
	dump := withUsers(createCore("postmeta", "wp_postmeta"), insertCore("postmeta", "wp_postmeta",
		rowOf{"meta_key": sql + "NULL", "meta_value": "a note"}, meta("", "a note")),
		createCore("options", "wp_options"), insertCore("options", "wp_options", option("", "a note")))

	_, printed := anonymize(t, dump)

	checkText(t, printed, "changed: wp_users (2 rows)\n"+
		"kept by its rules: wp_postmeta (2 rows)\n"+
		"kept by its rules: wp_options (1 row)\n"+
		"not changed, no rule: option \"\"\n"+
		"not changed, no rule: postmeta key \"\" (2 rows)\n"+
		endWarning+"check: 1 option, 1 key\n")
}
