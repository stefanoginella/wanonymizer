package main

import (
	"cmp"
	"encoding/json/jsontext"
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
)

// changesFile is the list of expected changes in a site folder.
const changesFile = "changes.json"

// An expectedChanges says what wanonymizer changes in a site. Each other
// difference between the two exports is a mistake.
type expectedChanges struct {
	Changes []expectedChange `json:"changes"` // the cells that can have another value
	Removed []expectedChange `json:"removed"` // the rows that can go
	file    string           // the text of the file, or nothing when the site has none
}

// An expectedChange names cells, or rows when it has no column. The table has
// no prefix. Without where, it is for each row.
type expectedChange struct {
	Table  string     `json:"table"`
	Column string     `json:"column"`
	Where  conditions `json:"where"`
}

// The conditions say which text a row has in each of these columns.
type conditions map[string]pattern

// UnmarshalJSONFrom refuses null, which would look like a missing where. The
// JSON library reads each other value itself.
func (*conditions) UnmarshalJSONFrom(in *jsontext.Decoder) error {
	if in.PeekKind() == jsontext.KindNull {
		return errors.New("where is null")
	}
	return errors.ErrUnsupported
}

// A pattern fits a text in any letter case. A * in it stands for any text.
type pattern struct{ *regexp.Regexp }

// UnmarshalText reads a pattern of the list.
func (p *pattern) UnmarshalText(text []byte) error {
	parts := strings.Split(string(text), "*")
	for i, part := range parts {
		parts[i] = regexp.QuoteMeta(part)
	}
	var err error
	p.Regexp, err = regexp.Compile("(?is)^" + strings.Join(parts, ".*") + "$")
	return err
}

// readExpectedChanges reads the list of a site. It accepts no mistake,
// because an entry with one could be for more rows than it should. A site
// without the file is no mistake here: the check is then not measured.
func readExpectedChanges(site string) (expectedChanges, error) {
	var list expectedChanges
	path := filepath.Join(site, changesFile)
	text, err := decodeFile(path, &list)
	if errors.Is(err, fs.ErrNotExist) {
		return expectedChanges{}, nil
	} else if err != nil {
		return expectedChanges{}, err
	}
	for name, entries := range map[string][]expectedChange{"changes": list.Changes, "removed": list.Removed} {
		for i, e := range entries {
			if mistake := e.mistake(name == "removed"); mistake != "" {
				return expectedChanges{}, fmt.Errorf("%s: %s, entry %d: %s", path, name, i+1, mistake)
			}
		}
	}
	list.file = string(text)
	return list, nil
}

// mistake says what is wrong with an entry, or nothing.
func (e expectedChange) mistake(isRow bool) string {
	switch {
	case e.Table == "" || strings.HasPrefix(e.Table, prefix):
		return "the table is missing, or has the prefix " + prefix
	case isRow && e.Column != "":
		return "a row that can go has no column"
	case !isRow && e.Column == "":
		return "the column is missing"
	case e.Where != nil && len(e.Where) == 0:
		return "where names no column"
	}
	for _, p := range e.Where {
		if p.Regexp == nil {
			return "a column in where has no text"
		}
	}
	return ""
}

// needs tells if an entry finds its rows by this column.
func (e expectedChanges) needs(table, column string) bool {
	return slices.ContainsFunc(slices.Concat(e.Changes, e.Removed), func(e expectedChange) bool {
		_, ok := e.Where[column]
		return ok && prefix+e.Table == table
	})
}

// names tells if an entry is for this cell, or for this row when there is no
// column. The row is that of the unchanged export.
func names(entries []expectedChange, table, column string, c *content, row []string) bool {
	return slices.ContainsFunc(entries, func(e expectedChange) bool {
		if prefix+e.Table != table || e.Column != column {
			return false
		}
		for name, p := range e.Where {
			if text, ok := c.text(row, name); !ok || !p.MatchString(text) {
				return false
			}
		}
		return true
	})
}

// A difference is how often the list does not name something, and the ID of
// the first row with it.
type difference struct {
	count int
	first string
}

// An unlisted holds the differences by their place and kind, as the output
// names them.
type unlisted map[string]*difference

func (d unlisted) add(place string, c *content, row []string) {
	if d[place] == nil {
		d[place] = &difference{first: c.idOf(row)}
	}
	d[place].count++
}

// reasons returns a text for each difference. It holds no value.
func (d unlisted) reasons() []string {
	var all []string
	for _, place := range slices.Sorted(maps.Keys(d)) {
		reason := fmt.Sprintf("%s: %d", place, d[place].count)
		if first := d[place].first; first != "" {
			reason += ", first ID: " + first
		}
		all = append(all, reason)
	}
	return all
}

// checkChanges compares each cell and each row of the two databases. Only
// what the list names can be different.
func checkChanges(expected expectedChanges, unchanged, changed imported) outcome {
	if expected.file == "" {
		return without("the site folder has no " + changesFile)
	}
	if err := cmp.Or(unchanged.unread, changed.unread); err != nil {
		return without(err.Error())
	}
	var problems, noKey []string
	found := unlisted{}
	looked := 0
	for _, name := range namesOf(unchanged.contents, changed.contents) {
		old, now := unchanged.contents[name], changed.contents[name]
		table := strings.TrimPrefix(name, prefix)
		switch {
		case old == nil:
			problems = append(problems, table+": the table is new")
			continue
		case now == nil:
			problems = append(problems, table+": the table is missing")
			continue
		}
		problems = append(problems, compareColumns(table, old, now)...)
		looked += len(old.rows)
		canGo := func(row []string) bool { return names(expected.Removed, name, "", old, row) }
		if len(old.key) == 0 {
			// Nothing tells which rows belong together.
			if len(now.rows) > 0 || slices.ContainsFunc(old.rows, func(row []string) bool { return !canGo(row) }) {
				noKey = append(noKey, table)
			}
			continue
		}

		// A key can be there twice, when the changed table has lost it.
		left := map[string][][]string{}
		for _, row := range now.rows {
			key := now.keyOf(row, old.key)
			left[key] = append(left[key], row)
		}
		for _, row := range old.rows {
			key := old.keyOf(row, old.key)
			if len(left[key]) == 0 {
				if !canGo(row) {
					found.add(table+old.nameOf(row)+": missing rows", old, row)
				}
				continue
			}
			other := left[key][0]
			left[key] = left[key][1:]
			for column, at := range old.hashes {
				nowAt, ok := now.hashes[column]
				if ok && row[at] != other[nowAt] && !names(expected.Changes, name, column, old, row) {
					found.add(table+"."+column+old.nameOf(row)+": different cells", old, row)
				}
			}
		}
		for _, row := range now.rows {
			if key := now.keyOf(row, old.key); len(left[key]) > 0 {
				found.add(table+now.nameOf(row)+": new rows", now, left[key][0])
				left[key] = left[key][1:]
			}
		}
	}

	result := finding{Looked: looked, Problems: append(problems, found.reasons()...)}
	if noKey != nil {
		result.Skipped = "sitecheck cannot compare the rows of these tables, because they have no primary key: " +
			strings.Join(noKey, ", ")
	}
	return result.outcome()
}

// compareColumns names each column that only one of the two tables has.
func compareColumns(table string, old, now *content) []string {
	var problems []string
	for _, column := range namesOf(old.hashes, now.hashes) {
		if _, ok := now.hashes[column]; !ok {
			problems = append(problems, table+"."+column+": the column is missing")
		} else if _, ok := old.hashes[column]; !ok {
			problems = append(problems, table+"."+column+": the column is new")
		}
	}
	return problems
}
