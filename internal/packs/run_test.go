package packs_test

import (
	"fmt"
	"regexp"
	"strings"
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/dump"
	"github.com/stefanoginella/wanonymizer/internal/packs"
	"github.com/stefanoginella/wanonymizer/internal/replace"
)

// settingsPack has one table of keys, with these lines as its rules.
func settingsPack(rules ...string) string {
	return "format: 1\nname: Made-up plugin\ntables:\n" +
		"  - table: settings\n    match: [name, value]\n    columns: {name: keep}\n" +
		"    keys:\n      name: name\n      value: value\n      rules:\n        " + strings.Join(rules, "\n        ") + "\n"
}

// settings is a table with these rows, and a value of this type.
func settings(valueType string, rows ...string) string {
	return "CREATE TABLE `settings` (\n  `name` varchar(191) NOT NULL,\n  `value` " + valueType + " NOT NULL\n);\n" +
		"INSERT INTO `settings` VALUES (" + strings.Join(rows, "),(") + ");\n"
}

// apply copies a dump with the rules of a pack.
func apply(t *testing.T, pack, text string, show func(string) string) (copied string, tables []*packs.Table, err error) {
	t.Helper()
	p, err := packs.Load("made-up.yaml", []byte(pack))
	if err != nil {
		t.Fatal(err)
	}
	run := p.NewRun(replace.New(), show)
	var out strings.Builder
	report, err := dump.Copy(&out, strings.NewReader(text), run.Rules)
	for _, object := range report.Objects {
		tables = append(tables, run.Table(object.Rules))
	}
	return out.String(), tables, err
}

func same(name string) string { return name }

// checkRows compares the rows of the output with a pattern.
func checkRows(t *testing.T, copied, pattern string) {
	t.Helper()
	_, rows, _ := strings.Cut(copied, " VALUES ")
	if !regexp.MustCompile("^" + pattern + ";\n$").MatchString(rows) {
		t.Errorf("the rows are %s, want the form %s", rows, pattern)
	}
}

// For the database, spaces at the end of a name make no difference. So
// WordPress finds such a row, and its value is as secret as the usual one.
//
// M-004.AC-01
func TestKeyWithSpacesAtItsEndHasTheRuleOfTheKey(t *testing.T) {
	pack := settingsPack("secret: empty", `"cache_*_time": remove`)

	copied, _, err := apply(t, pack, settings("longtext", "'secret ','made-up'", "'cache_a_time  ','made-up'", "'SECRET','made-up'"), same)

	if err != nil {
		t.Fatal(err)
	}
	checkRows(t, copied, `\('secret ',''\),\('SECRET',''\)`)
}

// M-004.AC-01
func TestExactKeyWinsOverAPatternAndALongerPatternOverAShorterOne(t *testing.T) {
	pack := settingsPack(`"acme_*": empty`, `"acme_*_color": keep`, `"acme_*_user_*_color": remove`, "acme_site_color: email")

	copied, tables, err := apply(t, pack, settings("longtext", "'acme_key','a'", "'acme_page_color','b'",
		"'acme_1_user_2_color','c'", "'acme_site_color','d@post.test'", "'acme_color','e'", "'acm','f'"), same)

	if err != nil {
		t.Fatal(err)
	}
	checkRows(t, copied, `\('acme_key',''\),\('acme_page_color','b'\),\('acme_site_color','[a-z]+@example\.com'\),`+
		`\('acme_color',''\),\('acm','f'\)`)
	got := fmt.Sprintf("%+v", tables[0].Keys)
	want := "[{Name:acme_* Rule:empty Rows:2 Changed:2 NotReadable:0} {Name:acme_*_color Rule:keep Rows:1 Changed:0 NotReadable:0} " +
		"{Name:acme_*_user_*_color Rule:remove Rows:1 Changed:0 NotReadable:0} {Name:acme_site_color Rule:email Rows:1 Changed:1 NotReadable:0}]"
	if got != want {
		t.Errorf("the counts are\n%s\nwant\n%s", got, want)
	}
}

// M-004.AC-01
func TestEachConditionThatARowFitsGivesItsRules(t *testing.T) {
	const pack = `format: 1
name: Made-up plugin
tables:
  - table: leads
    match: [name, note, kind, state]
    columns: {name: keep, note: keep, kind: keep, state: keep}
    when:
      - column: kind
        is: person
        columns: {name: empty, note: empty}
      - column: state
        is: old
        columns: {note: email}
`
	const text = "CREATE TABLE `leads` (\n  `name` text,\n  `note` text,\n  `kind` text,\n  `state` text\n);\n" +
		"INSERT INTO `leads` VALUES ('a','b@post.test','Person ','new'),('a','b@post.test','person','old')," +
		"('a','b@post.test','firm','old'),('a','b@post.test','firm',NULL);\n"

	copied, _, err := apply(t, pack, text, same)

	if err != nil {
		t.Fatal(err)
	}
	checkRows(t, copied, `\('','','Person ','new'\),\('','[a-z]+@example\.com','person','old'\),`+
		`\('a','[a-z]+@example\.com','firm','old'\),\('a','b@post\.test','firm',NULL\)`)
}

// M-004.AC-01
func TestTableThatFitsTwoEntriesBelongsToTheOneWithAllColumnsOrLosesItsRows(t *testing.T) {
	const pack = `format: 1
name: Made-up plugin
tables:
  - {table: small, match: [id], columns: {id: keep}}
  - {table: large, match: [id, mail], columns: {id: keep, mail: empty}}
  - {table: other, match: [id, phone], columns: {id: keep, phone: empty}}
`
	cases := []struct{ name, columns, want string }{
		{"one list holds the other one", "`id` int, `mail` text, `city` text", `\(1,'','b'\)`},
		{"no list holds the other one", "`id` int, `mail` text, `phone` text", ""},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			copied, _, err := apply(t, pack, "CREATE TABLE `t` ("+c.columns+");\nINSERT INTO `t` VALUES (1,'a','b');\n", same)

			if err != nil {
				t.Fatal(err)
			}
			if c.want == "" {
				if strings.Contains(copied, "INSERT") {
					t.Errorf("the output has rows:\n%s", copied)
				}
				return
			}
			checkRows(t, copied, c.want)
		})
	}
}

// A text that is serialized two times has the fields of its inner value. Any
// other text has no field, so the value could stay without a notice.
//
// M-004.AC-04
func TestSerializedTextWithoutFieldsBecomesEmpty(t *testing.T) {
	serialize := func(text string) string { return fmt.Sprintf(`s:%d:"%s";`, len(text), text) }
	const inner = `a:1:{s:4:"name";s:6:"Vlasta";}`
	pack := settingsPack("data: {serialized: {name: empty}}")

	copied, tables, err := apply(t, pack, settings("longtext", "'data','"+serialize(inner)+"'",
		"'data','"+serialize("Vlasta")+"'", "'data','"+serialize(serialize(inner))+"'"), same)

	if err != nil {
		t.Fatal(err)
	}
	checkRows(t, copied, regexp.QuoteMeta(`('data','`+serialize(`a:1:{s:4:"name";s:0:"";}`)+`'),('data',''),('data','')`))
	if got := tables[0].Keys[0]; got.Changed != 3 || got.NotReadable != 2 {
		t.Errorf("the counts are %+v, want 3 changed values, and 2 that were not readable", got)
	}
}

// PHP cannot read a value that the database has cut.
//
// M-004.AC-04
func TestSerializedValueThatBecomesTooLongForItsColumnStopsTheRun(t *testing.T) {
	pack := settingsPack("data: {serialized: {url: url}}")
	const value = `'data','a:1:{s:3:"url";s:6:"//a.bc";}'`

	for valueType, stops := range map[string]bool{"varchar(40)": true, "varchar(90)": false, "tinytext": false} {
		_, _, err := apply(t, pack, settings(valueType, value), same)

		if stops && (err == nil || err.Error() != "line 5: a changed serialized value does not fit its column") || !stops && err != nil {
			t.Errorf("%s: the error is %v", valueType, err)
		}
	}
}

// M-004.AC-10
func TestTooManyNamesWithoutARuleStopTheRun(t *testing.T) {
	long := strings.Repeat("a", 1<<20)
	rows := make([]string, 70)
	for i := range rows {
		rows[i] = fmt.Sprintf("'name%d','made-up'", i)
	}
	text := settings("longtext", rows...)

	_, _, err := apply(t, settingsPack("data: keep"), text, func(name string) string { return name + long })

	if err == nil || err.Error() != "line 5: too many names of options and keys without a rule" {
		t.Errorf("the error is %v", err)
	}
	// The same name needs its memory only one time.
	_, tables, err := apply(t, settingsPack("data: keep"), text, func(string) string { return long })
	if err != nil {
		t.Fatal(err)
	}
	if got := tables[0].KeysWithoutRule; len(got) != 1 || got[0].Rows != 70 {
		t.Errorf("the run counts %d names, want one with 70 rows", len(got))
	}
}
