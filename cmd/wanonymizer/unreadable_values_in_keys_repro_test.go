package main

import "testing"

// Q-016.AC-01, Q-016.AC-03 (Q-016 F-01): different values that look
// PHP-serialized and cannot be read whole, as their s: lengths are wrong,
// come out as different fillers in a swept column that a UNIQUE key holds,
// in the CREATE TABLE or added after the rows. Where the key holds only
// the first 12 characters, the fillers differ within these. The output
// imports into MariaDB.
func TestMariaDBImportUnreadableValuesInAUniqueKeyStayDistinct(t *testing.T) {
	const (
		table  = "wp_acme_notes"
		id     = "PRIMARY KEY (`id`)"
		whole  = "UNIQUE KEY `note` (`note`)"
		prefix = "UNIQUE KEY `note` (`note`(12))"
	)
	rows := []string{
		`(1, 'a:1:{s:3:"one";s:5:"scnry-a";}')`,
		`(2, 'a:1:{s:3:"two";s:5:"scnry-b";}')`,
		`(3, 'a:1:{s:3:"six";s:5:"scnry-c";}')`,
	}
	for _, c := range []struct {
		name        string
		keys, added []string // in the CREATE TABLE, and after the rows
		held        int      // the characters of a filler that the key holds
	}{
		{"unique key after the rows", nil, []string{"ADD " + id, "ADD " + whole}, fillerLength},
		{"unique key in the CREATE TABLE", []string{id, whole}, nil, fillerLength},
		{"prefix key after the rows", nil, []string{"ADD " + id, "ADD " + prefix}, 12},
		{"prefix key in the CREATE TABLE", []string{id, prefix}, nil, 12},
	} {
		t.Run(c.name, func(t *testing.T) {
			defs := append([]string{"`id` int(11) NOT NULL", "`note` varchar(191) NOT NULL"}, c.keys...)
			in := stopHeader + keylessTable(table, defs...) + insertColumns(table, []string{"id", "note"}, rows...)
			if len(c.added) > 0 {
				in += alterTable(table, c.added...)
			}
			r, _, _ := anonymizeDump(t, in)
			assertNoCanary(t, "stdout", r.stdout, sweptCanary)
			checkFillerPrefixes(t, "note", columnCells(t, r.stdout, table, 1, len(rows)), c.held)
			checkImports(t, importDefault, r.stdout)
		})
	}
}
