package main

import (
	"bufio"
	"compress/gzip"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"slices"
)

// inserts are the starts of the statements that hold the rows of a dump.
var inserts = []string{"INSERT INTO", "INSERT IGNORE INTO", "REPLACE INTO"}

// A valueSearch finds the same values in one export after the other.
type valueSearch struct {
	values int
	graph  *graph
}

func newValueSearch(values []string) valueSearch {
	return valueSearch{len(values), newGraph(slices.Concat(values, inserts))}
}

// in tells for each value if the export holds it. An export without any
// row is an error: it holds no value, and that would look like a good
// count.
func (v valueSearch) in(path string) ([]bool, error) {
	s := newSearch(v.graph)
	if err := copyExport(s, path); err != nil {
		if inner := (*fs.PathError)(nil); errors.As(err, &inner) {
			err = inner.Err
		}
		return nil, fmt.Errorf("cannot read the export %s: %w", path, err)
	}
	if !slices.Contains(s.found[v.values:], true) {
		return nil, fmt.Errorf("the export %s holds no data", path)
	}
	return s.found[:v.values], nil
}

// copyExport writes the text of an export, plain or gzip, to the search. It
// reads up to the end, so it also finds a gzip file that is cut.
func copyExport(to io.Writer, path string) error {
	file, err := os.Open(path) //nolint:gosec // the user names the file
	if err != nil {
		return err
	}
	defer file.Close() //nolint:errcheck // the file was only read
	packed := bufio.NewReaderSize(file, 1<<16)
	var text io.Reader = packed
	if start, _ := packed.Peek(2); string(start) == "\x1f\x8b" {
		if text, err = gzip.NewReader(packed); err != nil {
			return err
		}
	}
	_, err = io.Copy(to, text) //nolint:gosec // a search keeps no text
	return err
}
