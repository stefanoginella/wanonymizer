package report

import (
	"cmp"
	"fmt"
	"strconv"
	"strings"
)

// The codes that start a color on a terminal, and the one that ends it.
const (
	red    = "\x1b[31m"
	green  = "\x1b[32m"
	yellow = "\x1b[33m"
	plain  = ""
	end    = "\x1b[0m"
)

func colored(color, line string, colors bool) string {
	if !colors || color == plain {
		return line + "\n"
	}
	return color + line + end + "\n"
}

// ErrorText returns the line about the error of a run.
func ErrorText(err error, colors bool) string {
	return colored(red, "wanonymizer: "+err.Error(), colors)
}

// Text returns the report for people. What they must check is yellow, and
// stands at the end.
func (r *Report) Text(colors bool) string {
	var text strings.Builder
	line := func(color, format string, arguments ...any) {
		text.WriteString(colored(color, fmt.Sprintf(format, arguments...), colors))
	}
	for _, t := range r.Tables {
		switch {
		case t.Removed > 0:
			line(green, "changed: %s (%s, %d removed)", named(t.Database, t.Name), number(t.Rows, "row"), t.Removed)
		case t.changed:
			line(green, "changed: %s (%s)", named(t.Database, t.Name), number(t.Rows, "row"))
		}
	}
	tablesOf := map[string]int{} // by the kind of the table
	for _, t := range r.Tables {
		tablesOf[t.kind]++
		if !t.changed {
			line(plain, "kept by its rules: %s (%s)", named(t.Database, t.Name), number(t.Rows, "row"))
		}
	}
	for _, t := range r.EmptiedTables {
		line(plain, "emptied, no rule: %s (%s removed)", named(t.Database, t.Name), number(t.Rows, "row"))
	}
	for _, c := range r.ColumnsWithoutRule {
		line(yellow, "not changed, no rule: column %s.%s", named(c.Database, c.Table), printable(c.Name))
	}

	// place returns the kind and the name of a key, and its table when the
	// dump has two tables of this kind.
	place := func(kind, name, database, table string) string {
		name = cmp.Or(name, `""`)
		if tablesOf[kind] > 1 {
			name += " in " + named(database, table)
		}
		if kind == "options" {
			return "option " + name
		}
		return kind + " key " + name
	}
	options := 0
	for _, k := range r.KeysWithoutRule {
		if k.kind != "options" {
			continue
		}
		options++
		if k.Rows == 1 {
			line(yellow, "not changed, no rule: %s", place(k.kind, k.Name, k.Database, k.Table))
		} else {
			line(yellow, "not changed, no rule: %s (%d rows)", place(k.kind, k.Name, k.Database, k.Table), k.Rows)
		}
	}
	for _, k := range r.KeysWithoutRule {
		if k.kind != "options" {
			line(yellow, "not changed, no rule: %s (%s)", place(k.kind, k.Name, k.Database, k.Table), number(k.Rows, "row"))
		}
	}
	for _, o := range r.Objects {
		line(yellow, "not changed: %s %s", o.Kind, named(o.Database, o.Name))
	}
	for _, v := range r.NotReadable {
		line(yellow, "emptied, not readable: %s (%s)", place(v.kind, v.Key, v.Database, v.Table), number(v.Values, "value"))
	}
	for _, warning := range r.Warnings {
		line(yellow, "warning: %s", warning)
	}
	if check := r.toCheck(options); check != "" {
		line(yellow, "check: %s", check)
	}
	return text.String()
}

// toCheck counts the things that the user must check, in the order of their
// lines.
func (r *Report) toCheck(options int) string {
	var counts []string
	count := func(n int, thing string) {
		if n > 0 {
			counts = append(counts, number(n, thing))
		}
	}
	count(len(r.ColumnsWithoutRule), "column")
	count(options, "option")
	count(len(r.KeysWithoutRule)-options, "key")

	var kinds []string
	objects := map[string]int{}
	for _, o := range r.Objects {
		if objects[o.Kind]++; objects[o.Kind] == 1 {
			kinds = append(kinds, o.Kind)
		}
	}
	for _, kind := range kinds {
		count(objects[kind], kind)
	}

	values := 0
	for _, v := range r.NotReadable {
		values += v.Values
	}
	switch {
	case values == 1:
		counts = append(counts, "1 value that was not readable")
	case values > 1:
		counts = append(counts, fmt.Sprintf("%d values that were not readable", values))
	}
	return strings.Join(counts, ", ")
}

func number(n int, thing string) string {
	if n == 1 {
		return "1 " + thing
	}
	return fmt.Sprintf("%d %ss", n, thing)
}

// named returns the name of a table or another object, with its database in
// front when the report has one.
func named(database, name string) string {
	if database != "" {
		name = database + "." + name
	}
	return printable(name)
}

// printable returns a name with escapes for all that could change the screen
// of a terminal, or look like another line.
func printable(name string) string {
	quoted := strconv.Quote(name)
	return quoted[1 : len(quoted)-1]
}
