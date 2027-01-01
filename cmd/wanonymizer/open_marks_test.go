package main_test

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

// The other half of the criterion is the run of `make sites`, which gives
// both counts for each export.
//
// M-003.AC-11, M-004.AC-12
func TestNoPlantedValueHasTheOpenMarkOfAFinishedMilestone(t *testing.T) {
	for _, name := range []string{
		"planted.json", "secrets-latin1.json", "secrets-mariadb.json", "secrets-mysql.json",
	} {
		t.Run(name, func(t *testing.T) {
			content, err := os.ReadFile(filepath.Join(coreSite, name)) //nolint:gosec // a list of the project
			if err != nil {
				t.Fatal(err)
			}
			var list struct {
				Values []struct{ Name, Open string }
			}
			if err := json.Unmarshal(content, &list); err != nil {
				t.Fatal(err)
			}
			if len(list.Values) == 0 {
				t.Fatal("the list holds no value")
			}
			for _, value := range list.Values {
				if value.Name == "" {
					t.Error("a value has no name")
				}
				if value.Open == "M-003" || value.Open == "M-004" {
					t.Errorf("%s has the open mark %s", value.Name, value.Open)
				}
			}
		})
	}
}
