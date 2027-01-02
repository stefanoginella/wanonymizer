package main_test

import (
	"encoding/json"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// The list of expected changes of a test site is changes.json in its folder:
//
//	{
//	  "changes": [
//	    { "table": "users", "column": "user_login" },
//	    { "table": "usermeta", "column": "meta_value", "where": { "meta_key": "first_name" } },
//	    { "table": "posts", "column": "post_title", "where": { "post_type": "user_request" } }
//	  ],
//	  "removed": [
//	    { "table": "options", "where": { "option_name": "_transient_*" } }
//	  ]
//	}
//
// changes names the cells that can have another value, and removed the rows
// that can go. A table has no prefix. Without where, an entry is for each row
// of the table. In where, each column must have this text, in any letter
// case, and a * stands for any text. Another field is a mistake of the list.
type expectedChanges struct {
	Changes []expectedChange `json:"changes"`
	Removed []expectedChange `json:"removed"`
}

type expectedChange struct {
	Table  string            `json:"table"`
	Column string            `json:"column,omitempty"`
	Where  map[string]string `json:"where,omitempty"`
}

// names tells if an entry of a list is for this cell, or for this row when it
// has no column.
func names(list []expectedChange, table, column string, value func(column string) string) bool {
	return slices.ContainsFunc(list, func(e expectedChange) bool {
		if e.Table != table || e.Column != column {
			return false
		}
		for column, pattern := range e.Where {
			if !fits(pattern, value(column)) {
				return false
			}
		}
		return true
	})
}

// A list with too much hides a wrong change, and one with too little makes a
// good output red. So the test compares it with the spec for each cell of an
// export, and for one row of each entry of the spec.
//
// M-004.AC-11
func TestListOfExpectedChangesOfTheCoreSiteNamesWhatTheSpecSays(t *testing.T) {
	var list expectedChanges
	decoder := json.NewDecoder(strings.NewReader(readDump(t, filepath.Join(coreSite, "changes.json"))))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&list); err != nil {
		t.Fatalf("changes.json: %v", err)
	}
	wrong := map[string]string{} // by place, so that each one is named only once
	check := func(table, place string, got, want bool) {
		if got && !want {
			wrong[table+place] = "the list names " + table + place + ", and the spec does not change it"
		} else if want && !got {
			wrong[table+place] = "the list does not name " + table + place
		}
	}
	rows := 0
	for _, table := range tablesIn(t, readDump(t, export("mysql-mysqldump"))+inTables(coreCases(), "made_%s")) {
		core := coreTableOf(table.columns)
		for _, row := range table.rows {
			rows++
			value := func(column string) string { return row[column].value(t) }
			key := ""
			if core.key != "" {
				key = " of " + value(core.key)
			}
			if core.name == "posts" {
				key = " of the type " + value("post_type")
			}
			removed := core.removes(t, row)
			check(core.name, key, names(list.Removed, core.name, "", value), removed)
			for column := range row {
				if !removed {
					check(core.name, "."+column+key, names(list.Changes, core.name, column, value), core.changeOf(t, row, column) != stays)
				}
			}
		}
	}
	if rows < 300 {
		t.Fatalf("the test compares %d rows, want more", rows)
	}
	for _, problem := range wrong {
		t.Error(problem)
	}
}
