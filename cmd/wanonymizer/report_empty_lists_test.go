package main_test

import (
	"encoding/json"
	"testing"
)

// A program that reads the report goes through its lists, and null is no
// list.
//
// M-004.AC-08 (F-25)
func TestListWithoutAnEntryIsAnEmptyListInTheReport(t *testing.T) {
	_, _, text := anonymizeWithReport(t, smallDump)

	var report map[string]json.RawMessage
	var tables []map[string]json.RawMessage
	if err := json.Unmarshal([]byte(text), &report); err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(report["tables"], &tables); err != nil || len(tables) != 1 {
		t.Fatalf("the report has %d tables and the error %v, want wp_users", len(tables), err)
	}
	report["keys"] = tables[0]["keys"]
	for _, name := range []string{"emptied_tables", "columns_without_rule", "keys_without_rule", "not_readable", "objects", "keys"} {
		if got := string(report[name]); got != "[]" {
			t.Errorf("%s is %q, want []", name, got)
		}
	}
}
