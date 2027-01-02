//go:build sites

// This test needs Docker: make sites-test.

package main_test

import (
	"fmt"
	"strings"
	"testing"
)

// Each old dump has a table without a rule, and some have a trigger, a view,
// or partitions. The test also imports the dump itself: a server of today
// could refuse it, and then the test would say nothing about the output.
//
// M-004.AC-05
func TestOutputWithEmptiedTablesImportsIntoBothServers(t *testing.T) {
	cases := []struct {
		dump    string
		servers []string
	}{
		{"mysqldump-5.7", []string{"mysql", "mariadb"}},
		{"mysqldump-8.0", []string{"mysql", "mariadb"}},
		{"mysqldump-8.4", []string{"mysql", "mariadb"}},
		{"mysqldump-replace-latin1", []string{"mysql", "mariadb"}},
		{"mariadb-dump-10.6", []string{"mariadb"}},
		{"mariadb-dump-10.11", []string{"mariadb"}},
		{"mariadb-dump-11.8", []string{"mysql", "mariadb"}},
		{"adminer-6.3", []string{"mysql", "mariadb"}},
		{"phpmyadmin-5.2", []string{"mysql", "mariadb"}},
		{"wp-multisite-7.1", []string{"mysql", "mariadb"}},
		{"wp-single-7.1", []string{"mysql", "mariadb"}},
	}
	// What must be the same after both imports: the columns, the keys, the
	// partitions, the triggers, and the views.
	const structure = `
SELECT 'column', TABLE_NAME, COLUMN_NAME, COLUMN_TYPE, EXTRA FROM information_schema.COLUMNS
	WHERE TABLE_SCHEMA = DATABASE() ORDER BY TABLE_NAME, ORDINAL_POSITION;
SELECT 'key', TABLE_NAME, INDEX_NAME, NON_UNIQUE, COLUMN_NAME, SUB_PART FROM information_schema.STATISTICS
	WHERE TABLE_SCHEMA = DATABASE() ORDER BY TABLE_NAME, INDEX_NAME, SEQ_IN_INDEX;
SELECT 'partition', TABLE_NAME, PARTITION_NAME, SUBPARTITION_NAME FROM information_schema.PARTITIONS
	WHERE TABLE_SCHEMA = DATABASE() AND PARTITION_NAME IS NOT NULL ORDER BY TABLE_NAME, PARTITION_NAME, SUBPARTITION_NAME;
SELECT 'trigger', TRIGGER_NAME, EVENT_OBJECT_TABLE FROM information_schema.TRIGGERS
	WHERE TRIGGER_SCHEMA = DATABASE() ORDER BY TRIGGER_NAME;
SELECT 'view', TABLE_NAME FROM information_schema.VIEWS WHERE TABLE_SCHEMA = DATABASE() ORDER BY TABLE_NAME;
`
	copies := map[string]string{}
	for _, c := range cases {
		copies[c.dump], _ = anonymize(t, readDump(t, oldDump(c.dump)))
	}
	compose := startServers(t)

	for _, c := range cases {
		for _, server := range c.servers {
			t.Run(c.dump+" "+server, func(t *testing.T) {
				client := databaseClient(compose, server)
				database := strings.NewReplacer("-", "_", ".", "_").Replace(c.dump)
				client(t, "", "--execute", "CREATE DATABASE "+database+"; CREATE DATABASE "+database+"_copy")

				client(t, readDump(t, oldDump(c.dump)), database)
				client(t, copies[c.dump], database+"_copy")

				before, after := client(t, structure, database), client(t, structure, database+"_copy")
				if after != before {
					t.Errorf("the structure after the import is\n%s\nwant\n%s", after, before)
				}
				for _, table := range tablesIn(t, readDump(t, oldDump(c.dump))) {
					want := 0
					if core := coreTableOf(table.columns); core != nil {
						for _, row := range table.rows {
							if !core.removes(t, row) {
								want++
							}
						}
					}
					rows := client(t, "", database+"_copy", "--execute", "SELECT COUNT(*) FROM `"+table.name+"`")
					if rows != fmt.Sprintf("%d\n", want) {
						t.Errorf("%s has %s rows after the import, want %d", table.name, strings.TrimSpace(rows), want)
					}
				}
			})
		}
	}
}
