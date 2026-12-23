package main

import "testing"

// Q-012.AC-03: a conditional comment that holds more than the partition
// rule, or an empty or unfinished rule, stops the run. No supported
// server runs these forms.
func TestQ012APartitionCommentHoldsOnlyTheRule(t *testing.T) {
	const table = "CREATE TABLE wp_acme_x (a int NOT NULL, b varchar(9) DEFAULT 'kcnry') ENGINE=InnoDB"
	for _, c := range []struct{ name, comment string }{
		{"a COMMENT after the rule", "/*!50100 PARTITION BY KEY (a) COMMENT='kcnry' */"},
		{"a TABLESPACE after the rule", "/*!50100 PARTITION BY KEY (a) TABLESPACE ts */"},
		{"a COMMENT after the number of partitions", "/*!50100 PARTITION BY HASH(a) PARTITIONS 2 COMMENT='kcnry' */"},
		{"a column after the rule", "/*!50100 PARTITION BY KEY (a) PARTITIONS 2, ADD COLUMN b int */"},
		{"a string after the rule", "/*!50100 PARTITION BY KEY (a) 'kcnry' */"},
		{"nothing after BY", "/*!50100 PARTITION BY */"},
		{"no parentheses", "/*!50100 PARTITION BY KEY PARTITIONS 2 */"},
		{"an open parenthesis", "/*!50100 PARTITION BY KEY (a */"},
		{"a second closing parenthesis", "/*!50100 PARTITION BY KEY (a)) */"},
	} {
		t.Run(c.name, func(t *testing.T) {
			checkConditionalCommentStops(t, table+" "+c.comment, "CREATE TABLE")
		})
	}
}
