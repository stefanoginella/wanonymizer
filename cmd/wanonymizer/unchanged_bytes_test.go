package main_test

import "testing"

// M-003.AC-02
func TestEachByteOutsideTheSevenColumnsStaysTheSame(t *testing.T) {
	for _, f := range fixtures {
		t.Run(f.name(), func(t *testing.T) {
			t.Parallel()
			dump := readDump(t, f.path)

			copied, _ := anonymize(t, dump)

			checkRest(t, dump, copied)
		})
	}
}
