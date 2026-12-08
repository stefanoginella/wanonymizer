package sweep_test

import (
	"bufio"
	"compress/gzip"
	"encoding/json"
	"errors"
	"io"
	"os"
	"path/filepath"
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/pseudo"
	"github.com/stefanoginella/wanonymizer/internal/sweep"
)

// baseValuesFile holds the sweep.Value results of the tree before M-009
// (commit f9d5840), recorded once and never re-recorded: one JSON object
// per line, gzip-compressed, in the order of the run.
var baseValuesFile = filepath.Join("testdata", "m009-base-values.jsonl.gz")

// baseValuesSeed is the seed of the run key of the recorded run.
const baseValuesSeed = "m009 base values"

// baseValue is one recorded call: Value(Value, Name, 0) on one sweeper,
// in file order, gave Out and Counts.
type baseValue struct {
	Value  string       `json:"value"`
	Name   string       `json:"name"`
	Out    string       `json:"out"`
	Counts sweep.Counts `json:"counts"`
}

// readBaseValues reads the recorded calls.
func readBaseValues(t *testing.T) []baseValue {
	t.Helper()
	f, err := os.Open(baseValuesFile) //nolint:gosec // G304: a file of testdata/
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = f.Close() }()
	zr, err := gzip.NewReader(f)
	if err != nil {
		t.Fatal(err)
	}
	dec := json.NewDecoder(bufio.NewReader(zr))
	dec.DisallowUnknownFields()
	var out []baseValue
	for {
		var v baseValue
		if err := dec.Decode(&v); errors.Is(err, io.EOF) {
			break
		} else if err != nil {
			t.Fatalf("%s, record %d: %v", baseValuesFile, len(out)+1, err)
		}
		out = append(out, v)
	}
	return out
}

// M-010.AC-06 (supersedes M-009.AC-01) (D-04; risk: the patched phone library, the cache, or
// the parallel sweep finds other numbers, P×I 6): Value gives each of
// the recorded phone-like strings (testutil.PhoneLike: national and
// international numbers, extensions, digit groups, dates, time stamps,
// ZIP+4 codes, bare digit runs, and letters outside ASCII next to
// digits, alone and in text), in plain text and under the phone hint
// billing_phone, the value and the counts that the tree before M-009
// gave under the same seeded run key, call by call in the recorded
// order.
func TestSweepValueOfPhoneLikeStringsIsTheResultOfTheBaseTree(t *testing.T) {
	recs := readBaseValues(t)
	if len(recs) < 4000 {
		t.Fatalf("%s holds %d records, want the 4000 or more of the recorded run", baseValuesFile, len(recs))
	}
	s, _ := newSweeper(t, pseudo.Realistic, baseValuesSeed)
	differ, phones := 0, 0
	for i, r := range recs {
		out, c := s.Value(r.Value, r.Name, 0)
		phones += c.Phone
		if out != r.Out || c != r.Counts {
			differ++
			if differ <= 20 {
				t.Errorf("record %d: Value(%q, %q) = %q, %+v; the base tree gave %q, %+v",
					i+1, r.Value, r.Name, out, c, r.Out, r.Counts)
			}
		}
	}
	if differ > 20 {
		t.Errorf("and %d more records that differ", differ-20)
	}
	if phones == 0 {
		t.Error("no record counts a phone: the strings hold no number that the sweep finds")
	}
}
