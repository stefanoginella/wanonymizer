package main_test

import (
	"fmt"
	"strings"
	"testing"
)

// The reader holds a row of such a table until it is complete, so it cannot
// take the line from what it has written.
//
// M-003.AC-07, M-004.AC-07 (F-25)
func TestErrorAboutAWrongRowInATableWithRulesNamesTheLineOfTheRow(t *testing.T) {
	start := dumpStart + createUsers("wp_users") + "INSERT INTO `wp_users` VALUES\n" + userRow(1, vlasta) + ",\n"
	folder := newFolder(t, map[string]string{"dump.sql": start + "(2,'bozena'),\n" + userRow(3, ottokar) + ";\n" + dumpEnd})

	r := wanonymizer(t, folder, "dump.sql", "-o", "copy.sql")

	line := strings.Count(start, "\n") + 1
	checkResult(t, r, result{"", fmt.Sprintf("wanonymizer: dump.sql: line %d: a row does not have one value for each column\n", line), 1})
}
