package main_test

import (
	"maps"
	"strconv"
	"testing"
)

// The name of such a row can hold a token, as the name of a transient does.
// So the row goes also when its value is empty or NULL. A row with the rule
// keep and an empty value stays.
//
// M-004.AC-01 (F-20)
func TestRowToRemoveGoesAlsoWithAnEmptyValueOrNull(t *testing.T) {
	cases := []coreCase{
		userField("admin_color", "", nothing),
		postField("_edit_lock", "", nothing),
		setting("blogname", "", nothing),
	}
	for _, c := range coreCases() {
		if c.form != gone {
			continue
		}
		for _, value := range []string{"", sql + "NULL"} {
			row := maps.Clone(c.row)
			row[c.column] = value
			cases = append(cases, coreCase{c.kind, row, c.column, gone})
		}
	}

	copied, _ := anonymize(t, withUsers(inTables(cases, "wp_%s")))

	after := map[string]*table{}
	for _, table := range tablesIn(t, copied) {
		after[table.name] = table
	}
	rows := map[string]int{} // by kind
	for _, c := range cases {
		rows[c.kind]++
		id := strconv.Itoa(rows[c.kind])
		t.Run(c.name()+" in row "+id, func(t *testing.T) {
			c.check(t, after["wp_"+c.kind], id)
		})
	}
}
