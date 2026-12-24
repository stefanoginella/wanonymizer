package dump_test

import (
	"slices"
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/dump"
)

// Q-016.AC-01: an ALTER TABLE names its table and the columns of the
// PRIMARY KEY and UNIQUE keys that it adds, in each form that the servers
// read, and those that a key holds by a prefix only, with its length for
// each key (AC-03); a plain KEY, a
// FOREIGN KEY, a CHECK, a dropped or renamed key, and a new column name
// none.
func TestReaderNamesTheColumnsOfTheUniqueKeysThatAnAlterTableAdds(t *testing.T) {
	for _, c := range []struct {
		stmt   string
		unique []string
		prefix []dump.KeyPrefix
	}{
		{"ALTER TABLE `wp_acme`\n  ADD PRIMARY KEY (`id`),\n  ADD UNIQUE KEY `ref` (`ref`),\n  ADD KEY `city` (`city`);", []string{"id", "ref"}, nil},
		{"ALTER TABLE wp_acme ADD UNIQUE (a, `b` DESC), ADD INDEX (c), ADD UNIQUE INDEX d USING BTREE (d) COMMENT 'x (y)';", []string{"a", "b", "d"}, nil},
		{"ALTER TABLE `wp_acme` ADD CONSTRAINT `u` UNIQUE KEY (`a`), ADD CONSTRAINT PRIMARY KEY (`b`);", []string{"a", "b"}, nil},
		{"ALTER TABLE `wp_acme` ADD UNIQUE KEY IF NOT EXISTS `u` (`a`);", []string{"a"}, nil},
		{"ALTER TABLE `wp_acme` ADD PRIMARY KEY (`id`, `a`(191)), ADD UNIQUE KEY `u` (`b`(4) ASC, `c`);", []string{"a", "b", "c", "id"},
			[]dump.KeyPrefix{{Column: "a", Length: 191}, {Column: "b", Length: 4}}},
		{"ALTER TABLE `wp_acme` ADD UNIQUE KEY `u` (`a`(8)), ADD UNIQUE KEY `v` (`a` (2));", []string{"a"},
			[]dump.KeyPrefix{{Column: "a", Length: 8}, {Column: "a", Length: 2}}},
		{"ALTER TABLE `db`.`wp_acme` ADD UNIQUE KEY (`a`);", []string{"a"}, nil},
		{"ALTER TABLE IF EXISTS `wp_acme` ADD UNIQUE KEY (`a`);", []string{"a"}, nil},
		{"ALTER TABLE `wp_acme` MODIFY COLUMN `a` varchar(8) NOT NULL UNIQUE, CHANGE `b` `b2` int(11) AUTO_INCREMENT PRIMARY KEY;", []string{"a", "b"}, nil},
		{"ALTER TABLE `wp_acme` MODIFY COLUMN IF EXISTS `a` varchar(8) UNIQUE;", []string{"a"}, nil},
		{"ALTER TABLE `wp_acme` MODIFY `id` int, ADD UNIQUE KEY (`a`);", []string{"a"}, nil},
		// None.
		{"ALTER TABLE `wp_acme` ADD CONSTRAINT `f` FOREIGN KEY (`a`) REFERENCES `o` (`b`), ADD CONSTRAINT CHECK (`c` > 0), ADD FULLTEXT KEY (`d`);", nil, nil},
		{"ALTER TABLE `wp_acme` DROP PRIMARY KEY, DROP INDEX `u`, RENAME KEY `v` TO `w`, ADD `unique` int, ADD COLUMN `n` int UNIQUE;", nil, nil},
		{"ALTER TABLE `wp_acme` MODIFY `a` varchar(8) COMMENT 'UNIQUE' AFTER `b`, AUTO_INCREMENT=4;", nil, nil},
	} {
		t.Run(c.stmt, func(t *testing.T) {
			st := lastStatement(t, c.stmt+"\n")
			unique := slices.Compact(slices.Sorted(slices.Values(st.Unique)))
			if st.Table != "wp_acme" || !slices.Equal(unique, c.unique) || !slices.Equal(st.Prefix, c.prefix) {
				t.Errorf("Table %q, Unique %q, Prefix %+v; want wp_acme, %q, %+v", st.Table, unique, st.Prefix, c.unique, c.prefix)
			}
		})
	}
}
