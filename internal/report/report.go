// Package report says what a run did to a dump, and what it left as it was:
// as a text for people, and as JSON for programs. Neither holds a value of the
// dump.
package report

import (
	"encoding/json"
	"fmt"
	"slices"
	"strconv"
	"unicode/utf16"
	"unicode/utf8"

	"github.com/stefanoginella/wanonymizer/internal/dump"
	"github.com/stefanoginella/wanonymizer/internal/packs"
)

// A Report has the fields of the JSON file. The text comes from them too, so
// both give the same facts. Each list has the order of the dump. An entry names
// its database only when the dump has more than one.
type Report struct {
	Format             int           `json:"format"`
	Version            string        `json:"version"` // of the tool
	Tables             []table       `json:"tables"`  // with rules
	EmptiedTables      []emptied     `json:"emptied_tables"`
	ColumnsWithoutRule []column      `json:"columns_without_rule"`
	KeysWithoutRule    []key         `json:"keys_without_rule"`
	NotReadable        []notReadable `json:"not_readable"`
	Objects            []object      `json:"objects"` // that are no tables
	Warnings           []string      `json:"warnings"`
}

type table struct {
	Database string       `json:"database,omitempty"`
	Name     string       `json:"name"`
	Rows     int          `json:"rows"` // in the dump, also the removed ones
	Removed  int          `json:"removed"`
	Columns  []columnRule `json:"columns"`
	Keys     []keyRule    `json:"keys"`
	kind     string       // the name of the table in the pack, such as options
	changed  bool
}

type columnRule struct {
	Name    string `json:"name"`
	Rule    string `json:"rule"`
	Changed int    `json:"changed"`
}

type keyRule struct {
	Name    string `json:"name"` // in the pack
	Rule    string `json:"rule"`
	Rows    int    `json:"rows"` // in the dump, also the removed ones
	Changed int    `json:"changed"`
}

type emptied struct {
	Database string `json:"database,omitempty"`
	Name     string `json:"name"`
	Rows     int    `json:"rows"`
}

type column struct {
	Database string `json:"database,omitempty"`
	Table    string `json:"table"`
	Name     string `json:"name"`
}

type key struct {
	Database string `json:"database,omitempty"`
	Table    string `json:"table"`
	Name     string `json:"name"` // in the form of ShownKey
	Rows     int    `json:"rows"`
	kind     string // as in table
}

type notReadable struct {
	Database string `json:"database,omitempty"`
	Table    string `json:"table"`
	Key      string `json:"key"` // in the pack
	Values   int    `json:"values"`
	kind     string // as in table
}

type object struct {
	Database string `json:"database,omitempty"`
	Kind     string `json:"kind"`
	Name     string `json:"name"`
}

// New returns the report about a complete output. The run must show the names
// of keys with ShownKey.
func New(version string, copied dump.Report, run *packs.Run) *Report {
	r := &Report{ // In JSON, an empty list is [] and not null.
		Format: 1, Version: version, Tables: []table{}, EmptiedTables: []emptied{}, ColumnsWithoutRule: []column{},
		KeysWithoutRule: []key{}, NotReadable: []notReadable{}, Objects: []object{},
	}
	several := slices.ContainsFunc(copied.Objects, func(o dump.Object) bool { return o.Database != copied.Objects[0].Database })
	for _, o := range copied.Objects {
		if !several {
			o.Database = ""
		}
		switch {
		case o.Rules != nil:
			r.addTable(o, run.Table(o.Rules))
		case o.Kind == "table":
			r.EmptiedTables = append(r.EmptiedTables, emptied{o.Database, o.Name, o.Removed})
		default:
			r.Objects = append(r.Objects, object{o.Database, o.Kind, o.Name})
		}
	}
	if copied.Cut {
		r.Warnings = append(r.Warnings, `the dump looks cut, because its last line "-- Dump completed" is missing`)
	}
	r.Warnings = append(r.Warnings,
		"names and emails inside texts, and data without a rule, can still be in the output. Do not share it.")
	return r
}

func (r *Report) addTable(o dump.Object, used *packs.Table) {
	t := table{
		Database: o.Database, Name: o.Name, Rows: o.Rows, Removed: o.Removed, Columns: []columnRule{}, Keys: []keyRule{},
		kind: used.Kind, changed: o.Removed > 0 || used.Changed(),
	}
	for _, c := range used.Columns {
		t.Columns = append(t.Columns, columnRule{c.Name, c.Rule, c.Changed})
	}
	for _, name := range used.ColumnsWithoutRule {
		r.ColumnsWithoutRule = append(r.ColumnsWithoutRule, column{o.Database, o.Name, name})
	}
	for _, k := range used.Keys {
		t.Keys = append(t.Keys, keyRule{k.Name, k.Rule, k.Rows, k.Changed})
		if k.NotReadable > 0 {
			r.NotReadable = append(r.NotReadable, notReadable{o.Database, o.Name, k.Name, k.NotReadable, used.Kind})
		}
	}
	for _, k := range used.KeysWithoutRule {
		r.KeysWithoutRule = append(r.KeysWithoutRule, key{o.Database, o.Name, k.Name, k.Rows, used.Kind})
	}
	r.Tables = append(r.Tables, t)
}

// JSON returns the text of the report file. The name of a table or column can
// hold any character. Here, each one that could change a web page or the
// screen of a terminal has an escape.
func (r *Report) JSON() ([]byte, error) {
	text, err := json.MarshalIndent(r, "", "  ") // It writes escapes for <, >, &, and the characters below the space.
	if err != nil {
		return nil, err
	}
	safe := make([]byte, 0, len(text)+1)
	for _, c := range string(text) {
		if c < 0x7f || strconv.IsPrint(c) {
			safe = utf8.AppendRune(safe, c)
			continue
		}
		for _, unit := range utf16.Encode([]rune{c}) {
			safe = fmt.Appendf(safe, `\u%04x`, unit)
		}
	}
	return append(safe, '\n'), nil
}
