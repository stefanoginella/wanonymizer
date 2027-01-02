package main_test

import (
	"fmt"
	"maps"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// A packRule is one rule of the pack that changes or removes a value. The
// other rule, keep, needs no planted value.
type packRule struct{ table, column, key, field, when, rule string }

func (r packRule) String() string {
	name := r.table + "." + r.column
	for _, part := range []struct{ word, text string }{{" of ", r.key}, {", field ", r.field}, {" of a ", r.when}} {
		if part.text != "" {
			name += part.word + part.text
		}
	}
	return name + ": " + r.rule
}

// A packTable is the part of a pack about one table.
type packTable struct {
	columns  map[string]any
	key      string
	value    string
	rules    map[string]any // by the key
	when     string         // the column that decides
	is       string
	whenRule map[string]any // by the column
}

func packTables(t *testing.T) map[string]packTable {
	t.Helper()
	pack := readPack(t, readDump(t, filepath.Join("..", "..", "packs", "wordpress.yaml")))
	tables := map[string]packTable{}
	list, _ := pack["tables"].([]any)
	for _, entry := range list {
		fields, _ := entry.(map[string]any)
		name, _ := fields["table"].(string)
		table := packTable{}
		table.columns, _ = fields["columns"].(map[string]any)
		if keys, ok := fields["keys"].(map[string]any); ok {
			table.key, _ = keys["name"].(string)
			table.value, _ = keys["value"].(string)
			table.rules, _ = keys["rules"].(map[string]any)
		}
		if conditions, ok := fields["when"].([]any); ok {
			if len(conditions) != 1 {
				t.Fatalf("the table %s has %d conditions, and this test knows one", name, len(conditions))
			}
			condition, _ := conditions[0].(map[string]any)
			table.when, _ = condition["column"].(string)
			table.is, _ = condition["is"].(string)
			table.whenRule, _ = condition["columns"].(map[string]any)
		}
		tables[name] = table
	}
	if len(tables) != 12 {
		t.Fatalf("the pack has rules for %d tables, want the 12 of a single site", len(tables))
	}
	return tables
}

// rulesOf returns the rules of a table that change or remove a value.
func (table packTable) rulesOf(name string) []packRule {
	var rules []packRule
	add := func(rule packRule) {
		if rule.rule != "keep" {
			rules = append(rules, rule)
		}
	}
	for column, rule := range table.columns {
		add(packRule{table: name, column: column, rule: fmt.Sprint(rule)})
	}
	for column, rule := range table.whenRule {
		add(packRule{table: name, column: column, when: table.is, rule: fmt.Sprint(rule)})
	}
	for key, rule := range table.rules {
		if parts, ok := rule.(map[string]any); ok {
			fields, _ := parts["serialized"].(map[string]any)
			for field, rule := range fields {
				add(packRule{table: name, column: table.value, key: key, field: field, rule: fmt.Sprint(rule)})
			}
			continue
		}
		add(packRule{table: name, column: table.value, key: key, rule: fmt.Sprint(rule)})
	}
	return rules
}

// rulesAt returns the rules that act on a planted value in this cell.
func (table packTable) rulesAt(t *testing.T, name string, row map[string]cell, column, value string) []packRule {
	t.Helper()
	if table.key != "" {
		var names []usedRule
		for key := range table.rules {
			names = append(names, usedRule{Name: key})
		}
		best := bestRule(names, row[table.key].value(t))
		if best >= 0 {
			key := names[best].Name
			rule := table.rules[key]
			if rule == "remove" || column == table.value && rule != nil {
				parts, ok := rule.(map[string]any)
				if !ok {
					return []packRule{{table: name, column: table.value, key: key, rule: fmt.Sprint(rule)}}
				}
				fields, _ := parts["serialized"].(map[string]any)
				return fieldsWith(t, packRule{table: name, column: table.value, key: key}, fields, row[column].value(t), value)
			}
		}
	}
	if rule, ok := table.whenRule[column]; ok && row[table.when].value(t) == table.is {
		return []packRule{{table: name, column: column, when: table.is, rule: fmt.Sprint(rule)}}
	}
	return []packRule{{table: name, column: column, rule: fmt.Sprint(table.columns[column])}}
}

// fieldsWith returns the rules for the fields of a serialized cell that hold
// the value.
func fieldsWith(t *testing.T, rule packRule, fields map[string]any, serialized, value string) []packRule {
	t.Helper()
	leaves, err := leavesOf(serialized, false)
	if err != nil {
		t.Fatalf("the unchanged export has a value of %s that cannot be read: %v", rule.key, err)
	}
	var rules []packRule
	for field, name := range fields {
		only := map[string]change{field: emptied}
		if slices.ContainsFunc(leaves, func(l leaf) bool {
			return changeOfField(only, l.path) == emptied && strings.Contains(l.text, value)
		}) {
			rule.field, rule.rule = field, fmt.Sprint(name)
			rules = append(rules, rule)
		}
	}
	return rules
}

// The other tests of this criterion are the run of `make sites`, which gives
// both counts for each export, and the test of the open marks. A value with an
// open mark can stay in the output without a failed run, so it tests no rule.
//
// M-004.AC-12
func TestEachRuleThatChangesOrRemovesAValueHasAPlantedValue(t *testing.T) {
	tables := packTables(t)
	planted := map[packRule]bool{}
	export := tablesIn(t, readDump(t, export("mysql-mysqldump")))
	for _, v := range readPlanted(t, "mysql") {
		if v.Open != "" {
			continue
		}
		for _, p := range v.Places {
			i := slices.IndexFunc(export, func(table *table) bool { return table.name == "wp_"+p.Table })
			if i < 0 {
				t.Fatalf("%s names the table %s, which the export does not have", v.Name, p.Table)
			}
			for _, row := range export[i].rows {
				here := true
				for column, want := range p.Where {
					here = here && row[column].value(t) == want
				}
				if here {
					for _, rule := range tables[p.Table].rulesAt(t, p.Table, row, p.Column, v.Value) {
						planted[rule] = true
					}
				}
			}
		}
	}
	all := 0
	for _, name := range slices.Sorted(maps.Keys(tables)) {
		for _, rule := range tables[name].rulesOf(name) {
			all++
			if !planted[rule] {
				t.Errorf("no planted value tests the rule %s", rule)
			}
		}
	}
	// The seven columns of the users table alone are seven rules.
	if all < 50 {
		t.Errorf("the test finds %d rules in the pack, want more", all)
	}
}
