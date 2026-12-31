package dump

import (
	"maps"
	"strconv"
	"strings"
)

// A key finds a table or another object. A view and a sequence have the kind
// of a table here, because the three share their names.
type key struct{ kind, database, name string }

// A table is what the reader knows from a CREATE TABLE.
type table struct {
	width   int      // the number of columns
	columns []Column // only for a table with a rule, as changes
	changes []Change
	place   int // in report.Objects
}

// dump reads the whole dump.
func (r *reader) dump() {
	started, completed := false, false
	for !r.atEnd() {
		if !isSpace(r.peek()) {
			started = started || r.has("-- MySQL dump ") || r.has("-- MariaDB dump ")
			completed = r.has("-- Dump completed")
		}
		r.at = r.line
		if !r.gap() || r.conditional {
			r.statement()
		}
	}
	r.report.Cut = started && !completed
}

func (r *reader) statement() {
	r.ended, r.depth, r.size, r.keep = false, 0, 0, true
	switch t := r.token(); {
	case t.kind == end:
	case t.is("SET"):
		r.set()
	case t.is("USE"):
		r.database = r.name()
		r.wantEnd()
	case t.is("DELIMITER"):
		r.setDelimiter()
	case t.is("LOCK"):
		r.want("TABLES")
		r.toEnd()
	case t.is("UNLOCK"):
		r.want("TABLES")
		r.wantEnd()
	case t.is("START"):
		r.want("TRANSACTION")
		r.wantEnd()
	case t.is("BEGIN", "COMMIT"):
		r.wantEnd()
	case t.is("CREATE", "ALTER", "DROP"):
		r.define(t)
	case t.is("TRUNCATE"):
		r.want("TABLE")
		r.toEnd()
	case t.is("INSERT", "REPLACE"):
		r.insert()
	default:
		r.stop(errUnknown)
	}
	r.keep = false
}

func (r *reader) toEnd() {
	for r.token().kind != end {
	}
}

// setDelimiter reads the rest of a DELIMITER line. This is a command of the
// client, and has no delimiter itself.
func (r *reader) setDelimiter() {
	r.raw = r.raw[:0]
	r.run(func(c byte) bool { return c != '\n' })
	delimiter := strings.TrimSpace(string(r.raw))
	// Other signs can be a part of a word, a text, or a comment.
	if r.conditional || delimiter == "" || delimiter == "/" || len(delimiter) > 16 ||
		strings.Trim(delimiter, ";$|/") != "" {
		r.stop(errUnknown)
	}
	r.delimiter = delimiter
}

// The character sets in which no byte of a letter looks like a quote.
var charsets = map[string]bool{
	"utf8": true, "utf8mb3": true, "utf8mb4": true, "latin1": true, "ascii": true, "binary": true,
}

// The variables in which the five tools keep a setting, to set it back
// later. Another variable could hold any value.
var savedSettings = map[string]string{
	"@old_character_set_client":  "character_set_client",
	"@old_character_set_results": "character_set_results",
	"@old_collation_connection":  "collation_connection",
	"@old_sql_mode":              "sql_mode",
	"@saved_cs_client":           "character_set_client",
	"@saved_cs_results":          "character_set_results",
	"@saved_col_connection":      "collation_connection",
	"@saved_sql_mode":            "sql_mode",
}

// set reads the settings of a SET. Each value is one token.
func (r *reader) set() {
	for {
		target := r.token()
		var next token
		if target.is("NAMES") {
			if !charsets[strings.ToLower(r.token().text)] {
				r.stop(errCharset)
			}
			if next = r.token(); next.is("COLLATE") {
				r.token()
				next = r.token()
			}
		} else {
			r.want("=")
			value := r.token()
			if next = r.token(); next.kind == text { // GTID_PURGED=/*!80000 '+'*/ '...'
				value.text += next.text
				next = r.token()
			}
			r.checkSetting(target, value)
		}
		if next.kind == end {
			return
		}
		if !next.is(",") {
			r.stop(errUnknown)
		}
	}
}

// checkSetting stops at a character set or SQL mode with which the reader
// could lose its place.
func (r *reader) checkSetting(target, value token) {
	if target.kind == text || target.kind == sign || value.kind == name || value.kind == sign || value.kind == end {
		r.stop(errUnknown)
	}
	setting, newValue := strings.ToLower(target.text), strings.ToLower(value.text)
	if saved := savedSettings[setting]; saved != "" {
		if newValue != "@@"+saved {
			r.stop(errUnknown)
		}
		return
	}
	if target.kind == variable && !strings.HasPrefix(setting, "@@") {
		return
	}
	setting = setting[strings.LastIndexAny(setting, "@.")+1:] // without @@SESSION.
	ok, reason := false, errCharset
	switch {
	case setting == "sql_mode":
		ok, reason = isReadableMode(newValue), errSQLMode
	case strings.HasPrefix(setting, "character_set_"):
		ok = charsets[newValue] || setting == "character_set_results" && newValue == "null"
	case strings.HasPrefix(setting, "collation_"):
		charset, _, _ := strings.Cut(newValue, "_")
		ok = charsets[charset]
	default:
		return
	}
	if value.kind == variable {
		ok = savedSettings[newValue] == setting
	}
	if !ok {
		r.stop(reason)
	}
}

// isReadableMode reports whether a list of SQL modes in small letters keeps
// the meaning of quotes and backslashes. A number can stand for any modes.
func isReadableMode(modes string) bool {
	for mode := range strings.SplitSeq(modes, ",") {
		switch mode = strings.TrimSpace(mode); mode {
		case "ansi_quotes", "no_backslash_escapes",
			"ansi", "db2", "maxdb", "mssql", "oracle", "postgresql": // These turn on ansi_quotes.
			return false
		}
		if mode != "" && isDigit(mode[0]) {
			return false
		}
	}
	return true
}

// define reads the rest of a CREATE, ALTER, or DROP.
func (r *reader) define(verb token) {
	replace := false
	kind := r.token()
	for ; !kind.is("DATABASE", "TABLE", "VIEW", "TRIGGER", "FUNCTION", "PROCEDURE", "EVENT", "SEQUENCE"); kind = r.token() {
		switch {
		case kind.is("OR"):
			r.want("REPLACE")
			replace = true
		case kind.is("ALGORITHM"):
			r.want("=")
			r.token()
		case kind.is("SQL"):
			r.want("SECURITY")
			r.token()
		case kind.is("DEFINER"):
			r.want("=")
			r.token()
			if r.token().kind != variable { // the @`localhost` of `root`@`localhost`
				r.stop(errUnknown)
			}
		default:
			r.stop(errUnknown)
		}
	}
	switch {
	case verb.is("CREATE") && kind.is("TABLE"):
		r.createTable(replace)
	case verb.is("CREATE") && !kind.is("DATABASE"):
		r.add(strings.ToLower(kind.text), r.object(kind))
	case verb.is("ALTER") && kind.is("TABLE"):
		r.alterTable()
	case verb.is("DROP") && kind.is("TABLE"):
		delete(r.tables, r.object(kind))
		for r.token().is(",") {
			delete(r.tables, r.object(kind))
		}
	case verb.is("DROP") && kind.is("DATABASE"):
		database := r.object(kind).name
		maps.DeleteFunc(r.tables, func(k key, _ *table) bool { return k.database == database })
	}
	r.toEnd()
}

// object reads the name of an object, also with IF EXISTS or IF NOT EXISTS
// and a database before it.
func (r *reader) object(kind token) key {
	first := r.token()
	if first.is("IF") {
		if first = r.token(); first.is("NOT") {
			first = r.token()
		}
		if !first.is("EXISTS") {
			r.stop(errUnknown)
		}
		first = r.token()
	}
	found := key{strings.ToLower(kind.text), r.database, r.nameIn(first)}
	if found.kind == "view" || found.kind == "sequence" {
		found.kind = "table"
	}
	r.gaps()
	if r.peek() == '.' {
		r.token()
		found.database, found.name = found.name, r.name()
	}
	return found
}

// add puts a new object into the report, and returns its place there.
func (r *reader) add(kind string, k key) int {
	place, ok := r.places[k]
	if !ok {
		r.remember(1)
		place = len(r.report.Objects)
		r.places[k] = place
		r.report.Objects = append(r.report.Objects, Object{})
	}
	r.report.Objects[place] = Object{Kind: kind, Name: k.name}
	return place
}

// remember counts the names that stay in memory for the whole dump.
func (r *reader) remember(names int) {
	if r.names += names; r.names > maxNames {
		r.stop(errUnknown)
	}
}

// The words that start a part of a table that is no column.
var noColumn = []string{
	"PRIMARY", "UNIQUE", "KEY", "INDEX", "FULLTEXT", "SPATIAL", "CONSTRAINT", "FOREIGN", "CHECK", "PERIOD", "PARTITION",
}

func (r *reader) createTable(replace bool) {
	k := r.object(token{word, "table"})
	columns := r.columns()
	for t := r.token(); t.kind != end; t = r.token() {
		// The rows of another table, or rows that are no INSERT. A partition
		// has VALUES LESS THAN or VALUES IN.
		if t.is("SELECT", "TABLE") || t.is("VALUES") && !r.token().is("LESS", "IN") {
			r.stop(errUnknown)
		}
	}
	if replace {
		delete(r.tables, k)
	}
	if _, ok := r.tables[k]; ok {
		return // The server keeps the first one too.
	}
	made := &table{width: len(columns), place: r.add("table", k)}
	if r.rules != nil {
		if made.changes = r.rules(columns); made.changes != nil {
			r.remember(len(columns))
			made.columns = columns
			r.report.Objects[made.place].HasRule = true
		}
	}
	r.tables[k] = made
}

// columns reads the part of a CREATE TABLE in brackets. The five tools put
// each column name in quotes, so a word there is no column.
func (r *reader) columns() []Column {
	var columns []Column
	r.want("(")
	for r.depth > 0 {
		t := r.token()
		switch {
		case t.kind == name && len(columns) < maxColumns:
			columns = append(columns, Column{r.nameIn(t), r.length()})
		case !t.is(noColumn...):
			r.stop(errUnknown)
		}
		for t = r.token(); r.depth > 1 || r.depth == 1 && !t.is(","); t = r.token() {
			// the rest of this part
		}
	}
	return columns
}

// length reads the type of a column up to its length.
func (r *reader) length() int {
	if r.token().kind != word {
		r.stop(errUnknown)
	}
	r.gaps()
	if r.peek() != '(' {
		return 0
	}
	r.token()
	t := r.token()
	if t.kind != word { // such as enum('a','b')
		return 0
	}
	length, err := strconv.Atoi(t.text)
	if err != nil {
		r.stop(errUnknown)
	}
	return length
}

// alterTable stops at a change of the columns or of the name, when the rows
// of the table can still follow.
func (r *reader) alterTable() {
	k := r.object(token{word, "table"})
	changed := false
	for t := r.token(); t.kind != end; t = r.token() {
		// FIRST and AFTER move the column of a MODIFY.
		if t.is("CHANGE", "FIRST", "AFTER") || t.is("ADD", "DROP", "RENAME") && !r.token().is(noColumn...) {
			changed = true
		}
	}
	if known := r.tables[k]; changed && known != nil {
		if r.report.Objects[known.place].Rows == 0 {
			r.stop(errUnknown)
		}
		r.tables[k] = nil
	}
}
