package main_test

import "testing"

// M-004.AC-02
func TestEachByteOutsideTheChangesOfTheSpecStaysTheSame(t *testing.T) {
	for _, f := range fixtures {
		t.Run(f.name(), func(t *testing.T) {
			t.Parallel()
			dump := readDump(t, f.path)

			copied, _ := anonymize(t, dump)

			checkRest(t, dump, copied)
		})
	}
}
