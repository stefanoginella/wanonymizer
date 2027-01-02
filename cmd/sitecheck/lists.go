package main

import (
	"bytes"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

// An entry is one value of planted.json or secrets-<build>.json.
type entry struct {
	Name    string  `json:"name"`
	Value   string  `json:"value"`
	Product string  `json:"product"`
	Kind    string  `json:"kind"`
	Open    *string `json:"open"` // the milestone that will remove it, or nil
	Places  []spot  `json:"places"`
}

// A spot is a cell of the database. The table has no prefix.
type spot struct {
	Table  string            `json:"table"`
	Column string            `json:"column"`
	Where  map[string]string `json:"where"`
}

// The kinds of a planted value.
const (
	unique = "unique" // searched in the whole dump
	common = "common" // read from its places in the database
)

// A harmlessValue is one value of harmless.json. Its cell must keep it.
type harmlessValue struct {
	Name  string `json:"name"`
	Value string `json:"value"`
	Place spot   `json:"place"`
}

// label names a value and one of its places in the output. The value itself
// is never shown.
func label(name string, p spot) string {
	return fmt.Sprintf("%s (%s.%s)", name, p.Table, p.Column)
}

// key is the same text for the same cell.
func (p spot) key() string {
	return fmt.Sprintf("%s.%s %q", p.Table, p.Column, p.Where)
}

// readEntries reads both lists of planted values. It accepts no mistake,
// because a value that is not searched looks like one that is gone.
func readEntries(site, build string) ([]entry, error) {
	var all []entry
	names := map[string]bool{}
	for _, file := range []string{"planted.json", "secrets-" + build + ".json"} {
		path := filepath.Join(site, file)
		entries, err := readList[entry](path)
		if err != nil {
			return nil, err
		}
		if len(entries) == 0 {
			return nil, fmt.Errorf("%s: the list holds no value", path)
		}
		for i, e := range entries {
			mistake := e.mistake()
			if mistake == "" && names[e.Name] {
				mistake = "the name is used twice"
			}
			if mistake != "" {
				return nil, fmt.Errorf("%s: value %d: %s", path, i+1, mistake)
			}
			names[e.Name] = true
		}
		all = append(all, entries...)
	}
	return all, nil
}

// readHarmless reads the list of the harmless values. An empty list is no
// mistake here: the check of these values is then not measured.
func readHarmless(site string) ([]harmlessValue, error) {
	path := filepath.Join(site, "harmless.json")
	values, err := readList[harmlessValue](path)
	if err != nil {
		return nil, err
	}
	for i, v := range values {
		mistake := v.Place.mistake()
		switch {
		case !validName.MatchString(v.Name):
			mistake = "the name is missing or not valid"
		case v.Value == "":
			mistake = "the value is missing or empty"
		}
		if mistake != "" {
			return nil, fmt.Errorf("%s: value %d: %s", path, i+1, mistake)
		}
	}
	return values, nil
}

var (
	validName = regexp.MustCompile(`^[a-z0-9_-]+(\.[a-z0-9_-]+)*$`)
	validMark = regexp.MustCompile(`^M-\d{3}$`)
	validSQL  = regexp.MustCompile(`^\w+$`)
)

// mistake says what is wrong with an entry, or nothing. It repeats no text
// of the entry, because a value can be in the wrong field.
func (e entry) mistake() string {
	switch {
	case !validName.MatchString(e.Name):
		return "the name is missing or not valid"
	case e.Value == "":
		return "the value is missing or empty"
	case e.Product == "":
		return "the product is missing"
	case e.Kind != unique && e.Kind != common:
		return "the kind is not unique or common"
	case e.Open != nil && !validMark.MatchString(*e.Open):
		return "the open mark is not a milestone, such as M-003"
	case len(e.Places) == 0:
		return "it has no place"
	}
	for _, p := range e.Places {
		if mistake := p.mistake(); mistake != "" {
			return mistake
		}
	}
	return ""
}

func (p spot) mistake() string {
	switch {
	case !validSQL.MatchString(p.Table) || strings.HasPrefix(p.Table, prefix):
		return "a table is missing, not valid, or has the prefix " + prefix
	case !validSQL.MatchString(p.Column):
		return "a column is missing or not valid"
	case len(p.Where) == 0:
		return "a place names no row"
	}
	for column := range p.Where {
		if !validSQL.MatchString(column) {
			return "a place names its row by a column that is not valid"
		}
	}
	return ""
}

// readList reads the values of a list.
func readList[T any](path string) ([]T, error) {
	var list struct {
		Values []T `json:"values"`
	}
	_, err := decodeFile(path, &list)
	return list.Values, err
}

// decodeFile reads a JSON file, and returns its text too. The errors of the
// JSON library can quote the file, so they are not passed on.
func decodeFile(path string, into any) ([]byte, error) {
	text, err := os.ReadFile(path) //nolint:gosec // the user names the folder
	if err != nil {
		return nil, err
	}
	if err := json.Unmarshal(text, into, json.RejectUnknownMembers(true)); err != nil {
		reason, offset := "this is no JSON, or it is cut", int64(len(text))
		if syntax := (*jsontext.SyntacticError)(nil); errors.As(err, &syntax) {
			offset = syntax.ByteOffset
		}
		if meaning := (*json.SemanticError)(nil); errors.As(err, &meaning) {
			reason, offset = "a field has the wrong type", meaning.ByteOffset
		}
		switch {
		case errors.Is(err, json.ErrUnknownName):
			reason = "a field has an unknown name"
		case errors.Is(err, jsontext.ErrDuplicateName):
			reason = "a field is there twice"
		}
		line := 1 + bytes.Count(text[:min(offset, int64(len(text)))], []byte("\n"))
		return nil, fmt.Errorf("%s: near line %d: %s", path, line, reason)
	}
	return text, nil
}
