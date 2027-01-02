package dump

import (
	"cmp"
	"crypto/sha256"
	"fmt"
	"maps"
	"slices"
	"strconv"
	"strings"
)

// A key finds a table or another object. A view and a sequence have the kind
// of a table here, because the three share their names.
type key struct{ kind, database, name string }

// A table is what the reader knows from a CREATE TABLE.
type table struct {
	width   int               // the number of columns
	rules   *TableRules       // nil for a table without a rule
	columns []Column          // only for a table with rules
	place   int               // in report.Objects
	hash    [sha256.Size]byte // of all columns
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
		if r.rules != nil && (r.has("/*!") || r.has("/*M!")) { // This can be the start of an INSERT.
			r.to = toHeld
		}
		if !r.gap() || r.conditional {
			r.statement()
		}
		r.release()
	}
	r.report.Cut = started && !completed
}

func (r *reader) statement() {
	r.ended, r.depth, r.program, r.size, r.keep = false, 0, false, 0, true
	if r.rules != nil {
		r.to = toHeld
	}
	t := r.token()
	if !t.is("INSERT", "REPLACE") {
		r.release()
	}
	switch {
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
	case t.is("TRUNCATE"): // Adminer leaves out the word TABLE.
		r.toEnd()
	case t.is("INSERT", "REPLACE"):
		r.insert()
	case t.is("DO"): // mariadb-dump: the next number of a sequence
		r.want("SETVAL", "(")
		r.name()
		for range 2 {
			r.want(",")
			r.gaps()
			r.number()
		}
		r.want(")")
		r.wantEnd()
	case t.is("ANALYZE"): // mysqldump: a histogram, without its values
		r.want("TABLE")
		r.name()
		r.want("UPDATE", "HISTOGRAM", "ON")
		r.name()
		r.want("WITH")
		r.name()
		r.want("BUCKETS")
		r.wantEnd()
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

// The character sets in which each letter has one byte, without binary: there,
// the server changes no byte of a text.
var oneByteCharsets = map[string]bool{
	"armscii8": true, "ascii": true, "cp1250": true, "cp1251": true, "cp1256": true, "cp1257": true, "cp850": true,
	"cp852": true, "cp866": true, "dec8": true, "geostd8": true, "greek": true, "hebrew": true, "hp8": true,
	"keybcs2": true, "koi8r": true, "koi8u": true, "latin1": true, "latin2": true, "latin5": true, "latin7": true,
	"macce": true, "macroman": true, "swe7": true, "tis620": true,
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
			if r.client = strings.ToLower(r.token().text); !charsets[r.client] {
				r.stop(errCharset)
			}
			if next = r.token(); next.is("COLLATE") {
				r.token()
				next = r.token()
			}
		} else {
			r.want("=")
			value := r.token()
			r.checkSetting(target, value)
			if next = r.token(); next.kind == text && value.text == "+" { // GTID_PURGED=/*!80000 '+'*/ '...'
				next = r.token()
			}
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
		if saved == "character_set_client" {
			r.clients[setting] = r.client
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
		ok, reason = value.kind == text && isReadableMode(newValue), errSQLMode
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
	if setting == "character_set_client" {
		if value.kind == variable { // The server refuses an empty one, and keeps the last set.
			newValue = cmp.Or(r.clients[newValue], r.client)
		}
		r.client = newValue
	}
}

// The SQL modes of MySQL from 5.7 and MariaDB from 10.6 that keep the meaning
// of quotes and backslashes. The others are ANSI_QUOTES and
// NO_BACKSLASH_ESCAPES, and ANSI, DB2, MAXDB, MSSQL, ORACLE, and POSTGRESQL,
// which turn on ANSI_QUOTES.
var readableModes = strings.Fields(`
	allow_invalid_dates empty_string_is_null error_for_division_by_zero
	high_not_precedence ignore_bad_table_options ignore_space
	interpret_utf8_as_utf8mb4 mysql323 mysql40 no_auto_create_user
	no_auto_value_on_zero no_dir_in_create no_engine_substitution
	no_field_options no_key_options no_table_options no_unsigned_subtraction
	no_zero_date no_zero_in_date only_full_group_by pad_char_to_full_length
	pipes_as_concat real_as_float simultaneous_assignment strict_all_tables
	strict_trans_tables time_round_fractional time_truncate_fractional
	traditional
`)

// isReadableMode reports whether the reader knows each SQL mode of a list in
// small letters.
func isReadableMode(modes string) bool {
	for mode := range strings.SplitSeq(modes, ",") {
		if mode != "" && !slices.Contains(readableModes, mode) {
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
		r.program = kind.is("TRIGGER", "FUNCTION", "PROCEDURE", "EVENT")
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

// add puts a new object into the report, and returns its place there. A view
// can have a placeholder before it: another view, or a table without rows that
// the dump drops again, as in an export of phpMyAdmin. The view takes its place.
func (r *reader) add(kind string, k key) int {
	place, again := r.places[k]
	if again && r.report.Objects[place].Kind == "table" {
		_, stays := r.tables[k]
		again = !stays && r.report.Objects[place].Rows == 0
	}
	if !again || kind == "table" {
		r.remember(1)
		place = len(r.report.Objects)
		r.places[k] = place
		r.report.Objects = append(r.report.Objects, Object{})
	}
	r.report.Objects[place] = Object{Kind: kind, Database: k.database, Name: k.name}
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
	"PRIMARY", "UNIQUE", "KEY", "INDEX", "FULLTEXT", "SPATIAL", "VECTOR", "CONSTRAINT", "FOREIGN", "CHECK", "PERIOD", "PARTITION",
}

func (r *reader) createTable(replace bool) {
	k := r.object(token{word, "table"})
	columns := r.columns()
	charset := ""
	for t := r.token(); t.kind != end; t = r.token() {
		if charset == "" && r.depth == 0 { // not in the brackets of a partition
			charset = r.charset(t)
		}
		// The rows of another table, or rows that are no INSERT. A partition
		// has VALUES LESS THAN or VALUES IN.
		if t.is("SELECT", "TABLE") || t.is("VALUES") && !r.token().is("LESS", "IN") {
			r.stop(errUnknown)
		}
	}
	if replace {
		delete(r.tables, k)
	}
	for i := range columns {
		columns[i].charset = cmp.Or(columns[i].charset, charset)
	}
	hash := sha256.Sum256(fmt.Appendf(nil, "%#v", columns))
	if first, ok := r.tables[k]; ok {
		// The server keeps the first one too. But it can be another table: of
		// another database, or in a comment that the server skips.
		if first != nil && first.hash != hash {
			r.stop(errUnknown)
		}
		return
	}
	made := &table{width: len(columns), place: r.add("table", k), hash: hash}
	if r.rules != nil {
		if made.rules = r.rules(columns); made.rules != nil {
			r.remember(len(columns))
			made.columns = columns
			r.report.Objects[made.place].Rules = made.rules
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
		charset := ""
		switch {
		case t.kind == name && len(columns) < maxColumns:
			columns = append(columns, r.column(r.nameIn(t)))
			charset = columns[len(columns)-1].charset
		case t.is(noColumn...):
			charset = "binary" // A key has none.
		default:
			r.stop(errUnknown)
		}
		// the rest of this part
		for t = r.token(); r.depth > 1 || r.depth == 1 && !t.is(","); t = r.token() {
			if charset == "" && r.depth == 1 { // not in the brackets of a generated column
				charset = r.charset(t)
				columns[len(columns)-1].charset = charset
			}
		}
	}
	return columns
}

// The bytes that a type without a number can hold.
var typeBytes = map[string]int{
	"tinytext": 1<<8 - 1, "text": 1<<16 - 1, "mediumtext": 1<<24 - 1,
	"tinyblob": 1<<8 - 1, "blob": 1<<16 - 1, "mediumblob": 1<<24 - 1,
}

// column reads the type of a column up to its length.
func (r *reader) column(name string) Column {
	t := r.token()
	if t.kind != word {
		r.stop(errUnknown)
	}
	kind := strings.ToLower(t.text)
	c := Column{Name: name, Bytes: typeBytes[kind]}
	if !strings.HasSuffix(kind, "char") && !strings.HasSuffix(kind, "text") {
		c.charset = "binary"
	}
	r.gaps()
	if r.peek() != '(' {
		return c
	}
	r.token()
	if t = r.token(); t.kind != word { // such as enum('a','b')
		return c
	}
	length, err := strconv.Atoi(t.text)
	if err != nil {
		r.stop(errUnknown)
	}
	c.Length = length
	return c
}

// charset reads the name behind CHARSET, CHARACTER SET, or COLLATE, and
// returns its character set. It returns an empty one for another word.
func (r *reader) charset(t token) string {
	if !t.is("CHARSET", "CHARACTER", "COLLATE") {
		return ""
	}
	for t = r.token(); t.is("SET", "="); t = r.token() {
	}
	if t.kind == sign || t.kind == end {
		r.stop(errUnknown)
	}
	charset, _, _ := strings.Cut(strings.ToLower(t.text), "_")
	return charset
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
