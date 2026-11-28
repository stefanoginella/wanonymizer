// Package report counts what a run did and writes the run report (M-002
// D-03): as text for stderr, and as the JSON of D-13 for --report.
//
// Its API takes table names, column names, and counts only, never a
// value of the dump, so neither form of the report can hold one.
package report

import (
	"encoding/json"
	"io"
	"strconv"
	"strings"
)

// Format is the format number of the JSON report.
const Format = 1

// Class is what a run did with the values of a users-table column.
type Class uint8

// The column classes of a users table.
const (
	Replaced   Class = iota // a rule replaces each non-empty value
	Emptied                 // a rule empties each non-empty value
	Kept                    // a rule keeps each value as it is
	NotChecked              // no rule names the column: kept as it is (D-09)
	classes
)

// The lines on what a run did not check. They are fixed text.
const (
	lineOtherTables = "Only the users tables have rules yet: every other table, " +
		"WordPress core tables such as usermeta, posts, comments, and options included, " +
		"is a table without a rule."
	lineRemoved = "The rows of the tables without a rule were removed, not checked; " +
		"their other statements were kept as they are."
	lineNotChecked = "The users-table columns that no rule names were kept as they are, " +
		"not checked: they can still hold personal data."
	lineSerialized = "Values inside PHP-serialized or JSON data were not rewritten."
	lineStatements = "Statements without rows, such as table definitions, triggers, " +
		"and views, were kept as they are, not checked."
	lineLinked = "The ID and user_registered of each users row were kept: they can link the row " +
		"to the live site's public author data, such as /?author=<ID> and /wp-json/wp/v2/users/<ID>."
	lineDisplayName = "Each realistic display_name is a name from a list of common names, never its row's own " +
		"original, but it can equal another row's original display_name by chance."
)

// Report is the report of one run.
type Report struct {
	version string
	style   string
	users   []*usersTable
	without []*tableWithoutRule
	usersOf map[string]*usersTable
	withOf  map[string]*tableWithoutRule
}

type usersTable struct {
	name    string
	rows    int
	columns [classes][]string
	seen    map[string]bool // the columns so far, in lower case
}

type tableWithoutRule struct {
	name    string
	removed int
}

// New returns the empty report of a run of the tool's version in the
// style, "realistic" or "synthetic".
func New(version, style string) *Report {
	return &Report{
		version: version,
		style:   style,
		usersOf: map[string]*usersTable{},
		withOf:  map[string]*tableWithoutRule{},
	}
}

// UsersTable lists a users table, once per name.
func (r *Report) UsersTable(name string) {
	r.usersTable(name)
}

func (r *Report) usersTable(name string) *usersTable {
	if u, ok := r.usersOf[name]; ok {
		return u
	}
	u := &usersTable{name: name, seen: map[string]bool{}}
	r.usersOf[name] = u
	r.users = append(r.users, u)
	return u
}

// Column lists a column of a users table in its class, once per column
// name compared without case.
func (r *Report) Column(table, column string, c Class) {
	if c >= classes {
		c = NotChecked
	}
	u := r.usersTable(table)
	key := strings.ToLower(column)
	if u.seen[key] {
		return
	}
	u.seen[key] = true
	u.columns[c] = append(u.columns[c], column)
}

// Rows adds n rows to a users table.
func (r *Report) Rows(table string, n int) {
	r.usersTable(table).rows += n
}

// TableWithoutRule lists a table without a rule, once per name.
func (r *Report) TableWithoutRule(name string) {
	r.tableWithoutRule(name)
}

func (r *Report) tableWithoutRule(name string) *tableWithoutRule {
	if w, ok := r.withOf[name]; ok {
		return w
	}
	w := &tableWithoutRule{name: name}
	r.withOf[name] = w
	r.without = append(r.without, w)
	return w
}

// Listed reports whether the report lists a table of the name, as a
// users table or as a table without a rule.
func (r *Report) Listed(name string) bool {
	_, users := r.usersOf[name]
	_, without := r.withOf[name]
	return users || without
}

// RowsRemoved adds n removed rows to a table without a rule.
func (r *Report) RowsRemoved(table string, n int) {
	r.tableWithoutRule(table).removed += n
}

// notChecked returns the lines on what the run did not check.
func (r *Report) notChecked() []string {
	lines := []string{lineOtherTables}
	if len(r.users) > 0 {
		lines = append(lines, lineLinked)
		if r.style == "realistic" {
			lines = append(lines, lineDisplayName)
		}
	}
	if len(r.without) > 0 {
		lines = append(lines, lineRemoved)
	}
	for _, u := range r.users {
		if len(u.columns[NotChecked]) > 0 {
			lines = append(lines, lineNotChecked)
			break
		}
	}
	return append(lines, lineSerialized, lineStatements)
}

// The JSON report of D-13.
type jsonReport struct {
	Format            int                    `json:"format"`
	Version           string                 `json:"version"`
	Style             string                 `json:"style"`
	UsersTables       []jsonUsersTable       `json:"users_tables"`
	TablesWithoutRule []jsonTableWithoutRule `json:"tables_without_rule"`
	NotChecked        []string               `json:"not_checked"`
}

type jsonUsersTable struct {
	Name       string   `json:"name"`
	Rows       int      `json:"rows"`
	Replaced   []string `json:"replaced"`
	Emptied    []string `json:"emptied"`
	Kept       []string `json:"kept"`
	NotChecked []string `json:"not_checked"`
}

type jsonTableWithoutRule struct {
	Name        string `json:"name"`
	RowsRemoved int    `json:"rows_removed"`
}

// WriteJSON writes the report as the JSON of D-13, with a line end.
func (r *Report) WriteJSON(w io.Writer) error {
	j := jsonReport{
		Format:            Format,
		Version:           r.version,
		Style:             r.style,
		UsersTables:       []jsonUsersTable{},
		TablesWithoutRule: []jsonTableWithoutRule{},
		NotChecked:        r.notChecked(),
	}
	for _, u := range r.users {
		j.UsersTables = append(j.UsersTables, jsonUsersTable{
			Name:       u.name,
			Rows:       u.rows,
			Replaced:   list(u.columns[Replaced]),
			Emptied:    list(u.columns[Emptied]),
			Kept:       list(u.columns[Kept]),
			NotChecked: list(u.columns[NotChecked]),
		})
	}
	for _, t := range r.without {
		j.TablesWithoutRule = append(j.TablesWithoutRule, jsonTableWithoutRule{Name: t.name, RowsRemoved: t.removed})
	}
	b, err := json.MarshalIndent(j, "", "  ")
	if err != nil {
		return err
	}
	_, err = w.Write(append(b, '\n'))
	return err
}

// list returns names, or an empty list for none, so that the JSON holds
// [] and never null.
func list(names []string) []string {
	if names == nil {
		return []string{}
	}
	return names
}

// classLabels are the labels of the column classes in the text report.
var classLabels = [classes]string{
	Replaced:   "replaced",
	Emptied:    "emptied",
	Kept:       "kept",
	NotChecked: "not checked",
}

// WriteText writes the report as text: a line per table with its rows,
// a line per column class of each users table, and the lines on what the
// run did not check.
func (r *Report) WriteText(w io.Writer) error {
	var b strings.Builder
	b.WriteString("wanonymizer " + printable(r.version) + " report, " + r.style + " style\n")
	if len(r.users) == 0 {
		b.WriteString("users tables: none\n")
	}
	for _, u := range r.users {
		b.WriteString("users table " + printable(u.name) + ": " + count(u.rows, "row", "rows") + "\n")
		for c := range classes {
			b.WriteString("  " + classLabels[c] + ": ")
			if len(u.columns[c]) == 0 {
				b.WriteString("none")
			}
			for i, col := range u.columns[c] {
				if i > 0 {
					b.WriteString(", ")
				}
				b.WriteString(printable(col))
			}
			b.WriteString("\n")
		}
	}
	for _, t := range r.without {
		b.WriteString("table without a rule " + printable(t.name) + ": " +
			count(t.removed, "row removed", "rows removed") + "\n")
	}
	b.WriteString("not checked by this run:\n")
	for _, l := range r.notChecked() {
		b.WriteString("  - " + l + "\n")
	}
	_, err := io.WriteString(w, b.String())
	return err
}

func count(n int, one, many string) string {
	if n == 1 {
		return "1 " + one
	}
	return strconv.Itoa(n) + " " + many
}

// printable returns a name with each control character as '?', C0,
// DEL, and C1 (U+0080 to U+009F), so that a name cannot move the cursor
// or end a line of the text report.
func printable(s string) string {
	return strings.Map(func(r rune) rune {
		if r < 0x20 || r >= 0x7f && r <= 0x9f {
			return '?'
		}
		return r
	}, s)
}
