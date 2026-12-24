package dump

import (
	"bytes"
	"errors"
	"io"
	"strconv"
	"strings"
)

// TokenType is the type of a token.
type TokenType uint8

// The token types. A token outside a statement is a space, a comment,
// a DELIMITER line, or a lone delimiter.
const (
	TokSpace            TokenType = iota + 1 // spaces, tabs, and line ends
	TokComment                               // a -- or # comment, a /* */ comment, or the MariaDB sandbox line
	TokCondOpen                              // the /*!NNNNN or /*M!NNNNNN that opens a conditional comment
	TokCondClose                             // the */ that closes a conditional comment
	TokDelimiterCommand                      // a DELIMITER line, without its line end
	TokDelimiter                             // the delimiter that ends a statement
	TokWord                                  // a keyword or an unquoted name
	TokName                                  // a `quoted` name
	TokString                                // a '…' or "…" string; as a row value, with its introducer
	TokNumber                                // a number; as a row value, with its sign
	TokHex                                   // a 0x… or X'…' literal
	TokBit                                   // a 0b… or b'…' literal
	TokNull                                  // NULL as a row value
	TokRowOpen                               // the ( that opens a row
	TokRowClose                              // the ) that closes a row
	TokPunct                                 // any other byte
)

// Class sorts the statements that the reader reads.
type Class uint8

// The statement classes.
const (
	ClassOther       Class = iota // a statement without rows, such as SET, LOCK TABLES, or a trigger
	ClassInsert                   // the INSERT family of D-11: its rows follow, value by value
	ClassCreateTable              // CREATE TABLE: its columns are in Defs
)

// KeyPrefix is a column that a key holds by the first Length characters
// of its values only, or bytes in a binary column. Length is 1, the
// shortest, for a length that is no number from 1, which a server refuses.
type KeyPrefix struct {
	Column string
	Length int
}

// Statement is a statement of the dump.
type Statement struct {
	Class Class
	// Kind is the statement's leading keywords, such as "INSERT",
	// "INSERT IGNORE", "REPLACE", "CREATE TABLE", or "SET NAMES". It
	// comes from a fixed list, never from the dump's bytes.
	Kind string
	// Line is the line on which the statement starts.
	Line int
	// Table is the table of an INSERT or a CREATE TABLE, and that of an
	// ALTER TABLE once the statement's TokDelimiter token is returned: its
	// name alone, also when it is written as db.table; "" when the reader
	// cannot read it.
	Table string
	// Columns is the column list of an INSERT, nil when it has none.
	Columns []string
	// Defs is the columns of a CREATE TABLE. It is complete when the
	// statement's TokDelimiter token is returned.
	Defs []Column
	// Unique names the columns that a PRIMARY KEY or a UNIQUE key of a
	// CREATE TABLE holds, on the column or as an item of the column list,
	// or one that an ALTER TABLE adds, in an ADD or on the column of a
	// MODIFY or a CHANGE (by its name before the statement), also as one
	// part of a key of several columns, as the dump writes them. It is
	// complete when the statement's TokDelimiter token is returned.
	Unique []string
	// Prefix holds the columns of Unique that a key holds by a prefix of
	// their values only, such as ref of UNIQUE KEY (`ref`(2)), one entry
	// for each key that does. It is complete when the statement's
	// TokDelimiter token is returned.
	Prefix []KeyPrefix
	// IfNotExists is set for a CREATE TABLE IF NOT EXISTS.
	IfNotExists bool
	// Like is set for a CREATE TABLE ... LIKE, whose columns are those of
	// LikeTable; LikeTable is "" when the source is in another database.
	Like      bool
	LikeTable string
	// Forget names the tables whose columns the statement may change in
	// number or order (D-25): the table of an ALTER TABLE that adds,
	// drops, renames, or moves a column, or that the reader cannot
	// classify, and the tables of a DROP TABLE. ForgetAll is set when the
	// reader cannot tell which tables. Both are complete when the
	// statement's TokDelimiter token is returned.
	Forget    []string
	ForgetAll bool
	// Drop names the tables of the current database that a DROP TABLE
	// removes (D-37); they are in Forget too. A table of another
	// database, or a DROP TEMPORARY TABLE, is only in Forget.
	Drop []string
	// Exists names the tables of the current database that the
	// statement shows to exist: the table of an ALTER TABLE, and the
	// view of a CREATE VIEW.
	Exists []string
	// NewNames is set when the statement may give a table a name that
	// the reader does not know, such as ALTER TABLE ... RENAME TO, so
	// that any table may now exist (D-37).
	NewNames bool
	// UseDatabase is set for a USE, which changes the current database.
	UseDatabase bool

	// charset is the connection charset that the statement is read in
	// (M-010 D-03): the one that the SETs before it declare.
	charset Charset
}

// Charset is the connection charset of a statement, as far as the run
// writes the letters of a name in it (M-010 D-03).
type Charset uint8

// The connection charsets of Charset.
const (
	CharsetOther  Charset = iota // none declared, or a charset other than those below
	CharsetLatin1                // latin1, which MySQL reads as cp1252
	CharsetUTF8                  // utf8mb4, utf8mb3, or utf8
)

// Charset returns the connection charset that the statement is read in:
// the one that the last SET NAMES, SET CHARACTER SET, SET CHARSET, or
// character_set_client before it declares, or CharsetOther when none
// does. A column's own charset is not read.
func (s *Statement) Charset() Charset {
	if s == nil {
		return CharsetOther
	}
	return s.charset
}

// Column is a column of a CREATE TABLE.
type Column struct {
	Name string
	// Type is the column's type in lower case, such as "varchar".
	Type string
	// Length is the first number in the type's parentheses, such as 60
	// for varchar(60), and 0 when the type has none.
	Length   int
	Nullable bool
	// Default is the raw text of the DEFAULT clause's value, such as
	// '' or NULL or current_timestamp(), and nil when there is none.
	Default []byte
}

// Token is a token of the dump.
type Token struct {
	Type TokenType
	// Raw is the token's exact bytes in the input. It is valid until
	// the next call to Next: copy it to keep it.
	Raw []byte
	// Stmt is the statement that the token belongs to, from its first
	// keyword (or the conditional comment before it) through its
	// TokDelimiter, and nil outside a statement. The tokens of a
	// statement share one Stmt.
	Stmt *Statement
	// Row is the 0-based index of the row that the token is in, from
	// its TokRowOpen through its TokRowClose, and -1 outside a row.
	Row int
	// Column is the 0-based position of a row value in its row, and -1
	// for every token that is not a row value.
	Column int
}

// Error is an error of the input. It holds no byte of the dump: its
// kind and reason are fixed text (D-15).
type Error struct {
	Input  string // the input as errors name it: the FILE as given
	Line   int    // the line on which the statement starts; 0 outside a statement
	Kind   string // the statement's leading keywords; "" outside a statement
	Reason string
	Err    error // the read or open error under it, if any
}

// Error reads <input>:<line>: <kind>: <reason>, or <input>: <reason>
// outside a statement.
func (e *Error) Error() string {
	var b strings.Builder
	b.WriteString(e.Input)
	if e.Line > 0 {
		b.WriteByte(':')
		b.WriteString(strconv.Itoa(e.Line))
	}
	b.WriteString(": ")
	if e.Kind != "" {
		b.WriteString(e.Kind)
		b.WriteString(": ")
	}
	b.WriteString(e.Reason)
	if e.Err != nil {
		b.WriteString(": ")
		b.WriteString(e.Err.Error())
	}
	return b.String()
}

func (e *Error) Unwrap() error { return e.Err }

// The reasons of the errors: fixed text, never a byte of the dump.
const (
	reasonTruncated     = "the input ends inside the statement"
	reasonString        = "the input ends inside a quoted string"
	reasonName          = "the input ends inside a quoted name"
	reasonComment       = "the input ends inside a comment"
	reasonNotRead       = "a statement of a kind that the run does not read"
	reasonForm          = "a form of the statement that the run does not read"
	reasonInsertSelect  = "an INSERT ... SELECT copies rows that the run cannot see"
	reasonInsertSet     = "an INSERT ... SET, whose values the run does not read"
	reasonCreateSelect  = "a CREATE TABLE ... SELECT copies rows that the run cannot see"
	reasonUpdateLiteral = "a literal value in its ON DUPLICATE KEY UPDATE clause"
	reasonUpdateForm    = "an ON DUPLICATE KEY UPDATE clause other than column = VALUES(column)"
	reasonNotLiteral    = "a row value that is not a literal"
	reasonRowEnd        = "the statement ends inside a row"
	reasonNoRow         = "a row that does not start with ("
	reasonRowLen        = "a row whose number of values differs from the first row's"
	reasonRowColumns    = "a row whose number of values differs from its column list"
	reasonCondInsert    = "an INSERT with a conditional comment"
	reasonCondEnd       = "the statement ends inside a conditional comment"
	reasonCondNested    = "a conditional comment inside another"
	reasonCondComment   = "a comment inside a conditional comment"
	reasonCondSplit     = "a conditional comment inside a statement that sets a mode, a charset, or a variable, or that changes a table"
	reasonCondSkipped   = "a conditional comment that some supported servers skip, around a statement that changes a table or the database"
	reasonCondPart      = "a conditional comment that some supported servers skip, around a part of a statement"
	reasonTemporary     = "a CREATE TEMPORARY TABLE, whose columns hide those of the table of its name"
	reasonSetStatement  = "a SET STATEMENT ... FOR, whose statement the run does not read"
	reasonBackslash     = "a backslash outside a string"
	reasonQualified     = "a table name with a database name"
	reasonColumns       = "more than 4096 columns"
	reasonKeyColumns    = "PRIMARY KEY and UNIQUE keys of more than 4096 columns in all"
	reasonKeyName       = "a column name of more than 256 bytes in a PRIMARY KEY or UNIQUE key, a MODIFY, or a CHANGE"
	reasonDefs          = "the statement ends inside its column list"
	reasonDelimiter     = "a DELIMITER line without one delimiter of plain characters"
	reasonIntroducer    = "a charset introducer that the run does not know"
	reasonChunk         = "a second statement before the delimiter"
	reasonBlockOpen     = "a body that ends at the delimiter with a compound block still open"
	reasonHandler       = "a handler condition that the run does not read"
	reasonHexDigits     = "a hex literal with an odd number of digits or a byte that is not a hex digit"
	reasonBitDigits     = "a bit literal with a byte other than 0 and 1"
)

// maxColumns is MySQL's limit of columns in a table.
const maxColumns = 4096

// maxKeyColumns is the limit of the columns that the PRIMARY KEY and UNIQUE
// keys of one statement name in all, so that they do not fill the memory
// (Q-016). A table takes 64 keys, of 16 columns each in MySQL and 32 in
// MariaDB.
const maxKeyColumns = 4096

// maxKeyName is the limit of the bytes of a column name that the reader
// keeps for a key: 64 characters, the most that a server takes, of 4 bytes
// each (Q-016).
const maxKeyName = 256

// reasonSwe7 is the stop on swe7, whose ctype table marks @ [ \ ] ^ `
// { | } ~ as letters, so that a server's word or variable name runs on
// across them where the reader ends it (F-90).
const reasonSwe7 = "the charset swe7 reads ASCII punctuation as letters, so the run cannot tell where a word or a name ends"

// deniedCharsets maps each charset of D-11, and swe7 (F-90), to the
// reason of its stop.
var deniedCharsets = func() map[string]string {
	m := map[string]string{"swe7": reasonSwe7}
	for _, cs := range []string{"big5", "cp932", "gb18030", "gbk", "sjis"} {
		m[cs] = "the charset " + cs + " can hold a backslash byte inside a character"
	}
	for _, cs := range []string{"ucs2", "utf16", "utf16le", "utf32"} {
		m[cs] = "the charset " + cs + " is not byte-based"
	}
	return m
}()

// statementKeywords are the leading keywords that name the kind of a
// statement that the reader stops on.
var statementKeywords = map[string]bool{
	"ANALYZE": true, "BEGIN": true, "BINLOG": true, "CACHE": true, "CALL": true, "CHANGE": true,
	"CHECK": true, "CHECKSUM": true, "CLONE": true, "DEALLOCATE": true, "DELETE": true, "DESC": true,
	"DESCRIBE": true, "DO": true, "EXECUTE": true, "EXPLAIN": true, "FLUSH": true, "GET": true,
	"GRANT": true, "HANDLER": true, "HELP": true, "IMPORT": true, "INSTALL": true, "KILL": true,
	"LOAD": true, "OPTIMIZE": true, "PREPARE": true, "PURGE": true, "RELEASE": true, "RENAME": true,
	"REPAIR": true, "RESET": true, "RESIGNAL": true, "RESTART": true, "REVOKE": true, "ROLLBACK": true,
	"SAVEPOINT": true, "SELECT": true, "SHOW": true, "SHUTDOWN": true, "SIGNAL": true, "SOURCE": true,
	"STOP": true, "TABLE": true, "UNINSTALL": true, "UPDATE": true, "VALUES": true, "WITH": true, "XA": true,
}

// objectKeywords are the objects of CREATE, ALTER, and DROP that name
// the kind of a statement.
var objectKeywords = map[string]bool{
	"DATABASE": true, "SCHEMA": true, "INDEX": true, "UNIQUE": true, "FULLTEXT": true, "SPATIAL": true,
	"USER": true, "ROLE": true, "SERVER": true, "TABLESPACE": true, "LOGFILE": true, "SEQUENCE": true,
	"RESOURCE": true, "INSTANCE": true, "PACKAGE": true, "TABLE": true, "VIEW": true, "TRIGGER": true,
	"PROCEDURE": true, "FUNCTION": true, "EVENT": true,
}

// constraintWords start an item of a CREATE TABLE that is not a column.
var constraintWords = map[string]bool{
	"PRIMARY": true, "KEY": true, "INDEX": true, "UNIQUE": true, "FULLTEXT": true, "SPATIAL": true,
	"CONSTRAINT": true, "FOREIGN": true, "CHECK": true, "PERIOD": true, "LIKE": true,
}

type state uint8

const (
	stBetween    state = iota // outside a statement
	stPass                    // in a statement without rows
	stRowOpen                 // before a row
	stValue                   // at a row value
	stAfterValue              // after a row value
	stAfterRow                // after a row
	stUpdateItem              // at an item of ON DUPLICATE KEY UPDATE
	stAfterItem               // after an item of ON DUPLICATE KEY UPDATE
)

type sub uint8

const (
	subNone   sub = iota
	subSet        // SET: the charset and sql_mode checks
	subCreate     // CREATE TABLE: the columns
	subAlter      // ALTER TABLE: whether it changes the columns
	subDrop       // DROP TABLE: its tables
	subUse        // USE: the current database
)

// Reader reads a dump as a stream of tokens. It keeps in memory the
// current token, the read buffer, and the head of the current
// statement up to its table and column list, never a whole statement
// or row.
type Reader struct {
	lx     *lexer
	name   string
	delim  string
	inCond bool // a conditional comment is open
	state  state
	sub    sub
	st     *Statement
	err    error

	// The tokens of a statement's head, held until its kind is known.
	queue []Token
	qi    int
	arena []byte

	row, col, rowLen int // INSERT: the current row and value, and the values of the first row

	set  setState
	ct   createState
	alt  alterState
	drp  dropState
	view viewState

	// A statement under a delimiter other than ";" (F-14, D-38): a
	// top-level ";" seen, and the body of a trigger, a routine, or an
	// event.
	semi bool
	body bodyState

	// The conditional comments of the current statement (D-35): how many
	// opened, whether the first opened at its head and whether some
	// supported server skips that one, and whether one closed.
	condOpens      int
	condHead       bool
	condHeadUnsure bool
	condClosed     bool

	// The SET @@GLOBAL.GTID_PURGED form of mysqldump (F-67): its phase,
	// and whether its conditional comment was taken.
	gtid     uint8
	gtidCond bool

	// The /*!80016 of a CREATE DATABASE (encryptionCond): open, and the
	// bytes in it so far.
	encryption     bool
	encryptionText []byte

	// The user variables that the SETs so far assigned (D-23, D-36), the
	// ones assigned where the reader cannot evaluate them, and whether
	// an assignment that the reader cannot name was seen.
	vars       map[string]savedValue
	tainted    map[string]bool
	varsUnsure bool
	bodyAts    int  // the @ just before the current token of a body
	bodySys    bool // the token before was the scope or name after a body's @@

	// csNext is the class of the connection charset after the current
	// SET, so far (F-81); the lexer holds the current one.
	csNext uint8

	// charset is the connection charset of the statements from the
	// current one on, and charsetNext the one after the current SET, so
	// far (M-010 D-03); they follow the SETs as cs and csNext do.
	charset, charsetNext Charset

	// setSaves are the user variables that the current SET assigns, with
	// their values from its end on (F-87).
	setSaves []varSave
}

// NewReader returns a Reader of the dump in r. name is how errors name
// the input: the FILE as given.
func NewReader(r io.Reader, name string) *Reader {
	return &Reader{lx: newLexer(r), name: name, delim: ";"}
}

// Delimiter returns the current delimiter: ";" until a DELIMITER line
// changes it.
func (r *Reader) Delimiter() string { return r.delim }

// Next returns the next token. It returns io.EOF after the last one,
// and an *Error when the input holds a statement that the run does not
// read (D-06, D-11) or cannot be read. After an error, every call
// returns the same error.
//
// The tokens' raw bytes concatenate to the input. A statement's tokens
// are returned only once its kind is known: for the INSERT family,
// with its Table and Columns; for a CREATE TABLE, with its Table.
func (r *Reader) Next() (Token, error) {
	if r.qi < len(r.queue) {
		t := r.queue[r.qi]
		r.qi++
		return t, nil
	}
	if r.err != nil {
		return Token{}, r.err
	}
	r.queue, r.qi, r.arena = r.queue[:0], 0, r.arena[:0]
	t, err := r.step()
	if err != nil {
		r.queue, r.qi = r.queue[:0], 0
		r.err = r.wrap(err)
		return Token{}, r.err
	}
	return t, nil
}

func (r *Reader) step() (Token, error) {
	switch r.state {
	case stBetween:
		return r.between()
	case stPass:
		return r.pass()
	case stRowOpen:
		return r.rowOpen()
	case stValue:
		return r.value()
	case stAfterValue:
		return r.afterValue()
	case stAfterRow:
		return r.afterRow()
	case stUpdateItem:
		return r.updateItem()
	default:
		return r.afterItem()
	}
}

// wrap turns an error of the lexer into an *Error.
func (r *Reader) wrap(err error) error {
	var re *readError
	if errors.As(err, &re) {
		return &Error{Input: r.name, Reason: "cannot read the input", Err: unwrapPath(re.err)}
	}
	var le *lexError
	if errors.As(err, &le) {
		e := &Error{Input: r.name, Reason: le.reason}
		if r.st != nil {
			e.Line, e.Kind = r.st.Line, r.st.Kind
		} else {
			e.Line, e.Kind = r.lx.start, le.kind
			if e.Kind == "" {
				e.Kind = "statement"
			}
		}
		return e
	}
	return err
}

// out returns the token that the lexer holds.
func (r *Reader) out(t TokenType) Token {
	b := r.lx.buf
	return Token{Type: t, Raw: b[:len(b):len(b)], Stmt: r.st, Row: -1, Column: -1}
}

// push holds the lexer's token in the queue.
func (r *Reader) push(t TokenType) {
	start := len(r.arena)
	r.arena = append(r.arena, r.lx.buf...)
	end := len(r.arena)
	r.queue = append(r.queue, Token{Type: t, Raw: r.arena[start:end:end], Stmt: r.st, Row: -1, Column: -1})
}

// pop returns the first token of the queue.
func (r *Reader) pop() Token {
	r.qi = 1
	return r.queue[0]
}

// last returns the raw bytes of the last token of the queue.
func (r *Reader) last() []byte { return r.queue[len(r.queue)-1].Raw }

// lex lexes the next token inside a statement.
func (r *Reader) lex() (TokenType, error) {
	t, err := r.lx.next(r.delim, r.inCond)
	if errors.Is(err, io.EOF) {
		return 0, stop(reasonTruncated)
	}
	if err != nil {
		return 0, err
	}
	return t, r.condTrack(t)
}

// condUnsure reports whether some supported server (MySQL 5.7, 8.0, 8.4,
// and 9.x, MariaDB 10.6, 10.11, 11.4, and 11.8) may skip the content of
// the conditional comment that raw opens, or read its version otherwise
// (D-35): a /*M! comment, which MySQL skips, and a /*! comment whose
// version is not five digits below 50700, as MariaDB runs a five-digit
// /*! only below 50700 and MySQL only from its version. A /*! without a
// version runs everywhere.
func condUnsure(raw []byte) bool {
	if len(raw) < 3 || raw[2] != '!' {
		return true
	}
	v := raw[3:]
	if len(v) == 0 {
		return false
	}
	n, err := strconv.Atoi(string(v))
	return len(v) != 5 || err != nil || n >= 50700
}

// encryptionCond is the conditional comment that mysqldump 8.0.16 and
// later writes in the CREATE DATABASE of --databases and
// --all-databases, after its /*!80016: MariaDB skips it, and it changes
// no table, so it passes (D-35).
var encryptionCond = [...]string{" DEFAULT ENCRYPTION='N' ", " DEFAULT ENCRYPTION='Y' "}

// encryptionTok follows a token inside the /*!80016 of a CREATE
// DATABASE, which must hold exactly encryptionCond.
func (r *Reader) encryptionTok(t TokenType, raw []byte) error {
	if t == TokCondClose {
		r.encryption = false
		for _, f := range encryptionCond {
			if string(r.encryptionText) == f {
				return nil
			}
		}
		return stop(reasonCondPart)
	}
	if len(r.encryptionText)+len(raw) > len(encryptionCond[0]) {
		return stop(reasonCondPart)
	}
	r.encryptionText = append(r.encryptionText, raw...)
	for _, f := range encryptionCond {
		if strings.HasPrefix(f, string(r.encryptionText)) {
			return nil
		}
	}
	return stop(reasonCondPart)
}

// partitionCond reports whether the conditional comment that raw opens
// may hold the partition rule of a CREATE TABLE, as mysqldump of MySQL
// writes it (Q-012 D-01): a /*!50100 or a /*!50500, which every
// supported server runs, after the column list, and the first
// conditional comment of the statement.
func (r *Reader) partitionCond(raw []byte) bool {
	if r.sub != subCreate || r.condOpens != 1 {
		return false
	}
	// Without a column of this statement, r.ct may still be the state of
	// the CREATE TABLE before it.
	if len(r.st.Defs) == 0 || r.ct.phase != ctAfter || r.ct.depth != 0 {
		return false
	}
	return string(raw) == "/*!50100" || string(raw) == "/*!50500"
}

// partitionTok follows a significant token at the start of the
// conditional comment of a partition rule, whose first words must be
// PARTITION BY. options checks the tokens after them, and condTrack that
// the rule is complete at the end of the comment and that only the
// delimiter follows it.
func (r *Reader) partitionTok(t TokenType, raw []byte) error {
	c := &r.ct
	switch {
	case c.rule == ruleWord && t == TokWord && isKeyword(raw, "PARTITION"):
		c.rule = ruleBy
	case c.rule == ruleBy && t == TokWord && isKeyword(raw, "BY"):
		c.rule = ruleGroup
	default:
		return stop(reasonCondSplit)
	}
	return nil
}

// condTrack follows the conditional comments of a statement after its
// first token (D-35). A comment that some supported server skips must
// hold the whole statement, so that each server runs all of it or none
// of it; in a statement that sets a mode, a charset, or a variable, or
// that changes a table (r.sub), no comment may open or close inside it,
// except the one of mysqldump's GTID_PURGED line (gtidTok) and the one
// that ends a CREATE TABLE with its partition rule (partitionCond). The
// INSERT family stops on any conditional comment on its own.
func (r *Reader) condTrack(t TokenType) error {
	if r.st == nil || r.st.Class == ClassInsert {
		return nil
	}
	if r.encryption {
		if err := r.encryptionTok(t, r.lx.buf); err != nil || t != TokCondClose {
			return err
		}
	}
	switch t {
	case TokSpace, TokComment, TokDelimiter:
		return nil
	}
	if r.gtid != gtidNone {
		if taken, err := r.gtidTok(t, r.lx.buf); taken || err != nil {
			return err
		}
	}
	if r.ct.rule == ruleWord || r.ct.rule == ruleBy {
		return r.partitionTok(t, r.lx.buf)
	}
	switch t {
	case TokCondOpen:
		r.condOpens++
		if r.st.Kind == "CREATE DATABASE" && string(r.lx.buf) == "/*!80016" {
			r.encryption, r.encryptionText = true, r.encryptionText[:0]
			return nil
		}
		if condUnsure(r.lx.buf) {
			return stop(reasonCondPart)
		}
		if r.partitionCond(r.lx.buf) {
			r.ct.rule = ruleWord
			return nil
		}
		if r.sub != subNone {
			return stop(reasonCondSplit)
		}
		return nil
	case TokCondClose:
		if r.ct.rule == ruleGroup || r.ct.rule == ruleRest && r.ct.depth != 0 {
			return stop(reasonCondSplit)
		}
		r.ct.rule = ruleNone
		r.condClosed = true
		return nil
	}
	if r.condClosed && r.condHeadUnsure {
		return stop(reasonCondPart)
	}
	if r.condClosed && r.sub != subNone {
		return stop(reasonCondSplit)
	}
	return nil
}

// condWhole checks, once a statement's kind shows that it sets a mode,
// a charset, or a variable, or that it changes a table or the database,
// that a conditional comment holds all of it or none of it (D-35). A
// comment that some supported server skips may hold a SET, whose
// assignments then take the rules of setAssigned, but no other such
// statement.
func (r *Reader) condWhole() error {
	if r.condOpens > 1 || r.condOpens == 1 && !r.condHead || r.condClosed {
		return stop(reasonCondSplit)
	}
	if r.condHeadUnsure && r.sub != subSet {
		return stop(reasonCondSkipped)
	}
	return nil
}

// sig lexes and queues tokens up to the next one that is not a space,
// a comment, or a conditional comment's bounds, and returns its type.
func (r *Reader) sig() (TokenType, error) {
	for {
		t, err := r.lex()
		if err != nil {
			return 0, err
		}
		r.push(t)
		switch t {
		case TokSpace, TokComment:
			continue
		case TokCondOpen:
			if r.st.Class == ClassInsert {
				return 0, stop(reasonCondInsert)
			}
			r.inCond = true
			continue
		case TokCondClose:
			r.inCond = false
			continue
		}
		return t, nil
	}
}

// sigWord queues tokens through the next significant one and reports
// whether it is one of the keywords.
func (r *Reader) sigWord(keywords ...string) (bool, error) {
	t, err := r.sig()
	if err != nil || t != TokWord {
		return false, err
	}
	return isKeyword(r.last(), keywords...), nil
}

// expect queues tokens through each of the keywords in turn.
func (r *Reader) expect(keywords ...string) error {
	for _, k := range keywords {
		ok, err := r.sigWord(k)
		if err != nil {
			return err
		}
		if !ok {
			return stop(reasonForm)
		}
	}
	return nil
}

// end ends the current statement.
func (r *Reader) end() {
	r.st, r.state, r.sub = nil, stBetween, subNone
	r.semi, r.body = false, bodyState{stack: r.body.stack[:0]}
	r.bodyAts, r.bodySys = 0, false
	r.condOpens, r.condHead, r.condHeadUnsure, r.condClosed = 0, false, false, false
	r.gtid, r.gtidCond = gtidNone, false
	r.encryption = false
}

func (r *Reader) between() (Token, error) {
	t, err := r.lx.next(r.delim, false)
	if err != nil {
		return Token{}, err
	}
	switch t {
	case TokSpace, TokComment, TokDelimiter:
		return r.out(t), nil
	case TokWord:
		if isKeyword(r.lx.buf, "DELIMITER") {
			if p := r.lx.peek(1); len(p) == 1 && (p[0] == ' ' || p[0] == '\t') {
				return r.delimiterCommand()
			}
		}
	}
	r.st = &Statement{Line: r.lx.start, Kind: "statement", charset: r.charset}
	r.push(t)
	if err := r.head(t); err != nil {
		return Token{}, err
	}
	return r.pop(), nil
}

// delimiterCommand reads the rest of a DELIMITER line, the mysql
// client's command that sets the delimiter.
func (r *Reader) delimiterCommand() (Token, error) {
	if err := r.lx.lineComment("DELIMITER"); err != nil {
		return Token{}, err
	}
	f := bytes.Fields(r.lx.buf[len("DELIMITER"):])
	if len(f) != 1 || !validDelimiter(f[0]) {
		return Token{}, &lexError{kind: "DELIMITER", reason: reasonDelimiter}
	}
	r.delim = string(f[0])
	return r.out(TokDelimiterCommand), nil
}

// validDelimiter reports whether d is printable ASCII that holds no
// quote, backslash, or comment bound, and is not the first byte of one,
// so that it cannot change how the lexer reads the bytes around it.
func validDelimiter(d []byte) bool {
	for _, c := range d {
		if c <= ' ' || c >= 0x7f || bytes.IndexByte([]byte("'\"`\\#"), c) >= 0 {
			return false
		}
	}
	for _, bound := range []string{"/*", "*/", "--"} {
		if bytes.Contains(d, []byte(bound)) || string(d) == bound[:1] {
			return false
		}
	}
	return true
}

// head reads a statement's head, from its first token t, which is
// queued, until its kind is known.
func (r *Reader) head(t TokenType) error {
	if t == TokCondOpen {
		r.inCond = true
		r.condOpens, r.condHead, r.condHeadUnsure = 1, true, condUnsure(r.last())
		var err error
		if t, err = r.sig(); err != nil {
			return err
		}
	}
	if t != TokWord {
		return stop(reasonNotRead)
	}
	w := upper(r.last())
	switch w {
	case "INSERT", "REPLACE":
		return r.insertHead(w)
	case "SET":
		return r.setHead()
	case "CREATE", "ALTER":
		return r.createHead(w)
	case "DROP":
		return r.dropHead()
	case "LOCK", "UNLOCK":
		r.st.Kind = w
		if err := r.expectAny("TABLES", "TABLE"); err != nil {
			return err
		}
		r.st.Kind = w + " TABLES"
		r.state = stPass
		return nil
	case "START":
		r.st.Kind = w
		if err := r.expect("TRANSACTION"); err != nil {
			return err
		}
		r.st.Kind = "START TRANSACTION"
		r.state = stPass
		return nil
	case "USE":
		r.st.Kind = w
		r.st.UseDatabase = true
		r.state, r.sub = stPass, subUse
		return r.condWhole()
	case "COMMIT", "TRUNCATE":
		r.st.Kind = w
		r.state = stPass
		return nil
	}
	if statementKeywords[w] {
		r.st.Kind = w
	}
	if w == "LOAD" {
		if t, err := r.sig(); err == nil && t == TokWord && isKeyword(r.last(), "DATA", "XML") {
			r.st.Kind = "LOAD " + upper(r.last())
		}
	}
	return stop(reasonNotRead)
}

// expectAny queues tokens through the next significant one, which must
// be one of the keywords.
func (r *Reader) expectAny(keywords ...string) error {
	ok, err := r.sigWord(keywords...)
	if err != nil {
		return err
	}
	if !ok {
		return stop(reasonForm)
	}
	return nil
}

// insertHead reads the head of the INSERT family of D-11 up to VALUES:
// INSERT [IGNORE] INTO or REPLACE INTO, the table, and its optional
// column list.
func (r *Reader) insertHead(w string) error {
	r.st.Class = ClassInsert
	r.st.Kind = w
	if r.inCond {
		return stop(reasonCondInsert)
	}
	t, err := r.sig()
	if err != nil {
		return err
	}
	if w == "INSERT" && t == TokWord && isKeyword(r.last(), "IGNORE") {
		r.st.Kind = "INSERT IGNORE"
		if t, err = r.sig(); err != nil {
			return err
		}
	}
	if t != TokWord || !isKeyword(r.last(), "INTO") {
		return stop(reasonForm)
	}
	if t, err = r.sig(); err != nil {
		return err
	}
	if t != TokName && t != TokWord {
		return stop(reasonForm)
	}
	r.st.Table = nameOf(t, r.last())
	if t, err = r.sig(); err != nil {
		return err
	}
	if isPunct(t, r.last(), '.') {
		return stop(reasonQualified)
	}
	if isPunct(t, r.last(), '(') {
		if err := r.columnList(); err != nil {
			return err
		}
		if t, err = r.sig(); err != nil {
			return err
		}
	}
	switch {
	case t == TokWord && isKeyword(r.last(), "VALUES"):
	case t == TokWord && isKeyword(r.last(), "SELECT", "WITH", "TABLE"), isPunct(t, r.last(), '('):
		return stop(reasonInsertSelect)
	case t == TokWord && isKeyword(r.last(), "SET"):
		return stop(reasonInsertSet)
	default:
		return stop(reasonForm)
	}
	r.state, r.row, r.rowLen = stRowOpen, -1, 0
	return nil
}

// columnList reads an INSERT's column list after its (.
func (r *Reader) columnList() error {
	for {
		t, err := r.sig()
		if err != nil {
			return err
		}
		if t == TokWord && isKeyword(r.last(), "SELECT", "WITH", "TABLE", "VALUES") {
			return stop(reasonInsertSelect)
		}
		if t != TokName && t != TokWord {
			return stop(reasonForm)
		}
		if len(r.st.Columns) == maxColumns {
			return stop(reasonColumns)
		}
		r.st.Columns = append(r.st.Columns, nameOf(t, r.last()))
		if t, err = r.sig(); err != nil {
			return err
		}
		switch {
		case isPunct(t, r.last(), ')'):
			return nil
		case !isPunct(t, r.last(), ','):
			return stop(reasonForm)
		}
	}
}

func (r *Reader) setHead() error {
	r.st.Kind = "SET"
	r.state, r.sub, r.set, r.csNext, r.charsetNext = stPass, subSet, setState{}, r.lx.cs, r.charset
	r.setSaves = r.setSaves[:0]
	if err := r.condWhole(); err != nil {
		return err
	}
	r.gtid = gtidAt
	t, err := r.sig()
	if err != nil {
		return err
	}
	if t == TokWord {
		switch upper(r.last()) {
		case "NAMES":
			r.st.Kind = "SET NAMES"
		case "CHARACTER":
			r.st.Kind = "SET CHARACTER SET"
		case "CHARSET":
			r.st.Kind = "SET CHARSET"
		case "STATEMENT":
			// MariaDB's SET STATEMENT ... FOR runs the statement after FOR,
			// such as an INSERT or an ALTER TABLE, that the run does not
			// read (D-11).
			r.st.Kind = "SET STATEMENT"
			return stop(reasonSetStatement)
		}
	}
	return r.passTok(t, r.last())
}

// createHead reads the head of a CREATE or an ALTER, w, up to its
// object: a table, a database, a view, a trigger, a routine, or an
// event. Their prefixes (OR REPLACE, ALGORITHM, DEFINER, SQL SECURITY)
// may sit in conditional comments of their own, as mysqldump writes
// them.
func (r *Reader) createHead(w string) error {
	r.st.Kind = w
	temporary := false
	t, err := r.sig()
	for err == nil && t == TokWord {
		temporary = temporary || isKeyword(r.last(), "TEMPORARY")
		var more bool
		if t, more, err = r.createPrefix(); !more {
			break
		}
	}
	if err != nil {
		return err
	}
	if t != TokWord {
		return stop(reasonNotRead)
	}
	obj := upper(r.last())
	switch obj {
	case "TABLE":
		r.st.Kind = w + " TABLE"
		if w == "CREATE" && temporary {
			// D-37: a temporary table hides the table of its name for the
			// rest of the session, with columns that the run does not
			// follow.
			return stop(reasonTemporary)
		}
		if w == "CREATE" {
			r.sub = subCreate
			if err := r.condWhole(); err != nil {
				return err
			}
			return r.createTableHead()
		}
		r.state, r.sub, r.alt = stPass, subAlter, alterState{}
		return r.condWhole()
	case "VIEW", "PROCEDURE", "FUNCTION", "EVENT":
		r.st.Kind = w + " " + obj
		r.state, r.view = stPass, viewState{}
		return nil
	case "DATABASE", "SCHEMA", "TRIGGER":
		if w == "CREATE" {
			r.st.Kind = w + " " + obj
			if obj == "SCHEMA" {
				r.st.Kind = "CREATE DATABASE"
			}
			r.state = stPass
			return nil
		}
	}
	if objectKeywords[obj] {
		r.st.Kind = w + " " + obj
	}
	return stop(reasonNotRead)
}

// createPrefix reads the prefix of a CREATE that starts at the last
// queued word, and returns the token after it. more is false when the
// word is no prefix.
func (r *Reader) createPrefix() (TokenType, bool, error) {
	var err error
	switch upper(r.last()) {
	case "OR":
		err = r.expect("REPLACE")
	case "TEMPORARY", "AGGREGATE":
	case "ALGORITHM":
		err = r.assignment(false)
	case "SQL":
		if err = r.expect("SECURITY"); err == nil {
			_, err = r.sigWord()
		}
	case "DEFINER":
		err = r.assignment(true)
	default:
		return TokWord, false, nil
	}
	if err != nil {
		return 0, false, err
	}
	t, err := r.sig()
	return t, true, err
}

// assignment reads = and a word, or with user, = and a user name:
// name@host, or CURRENT_USER with optional ().
func (r *Reader) assignment(user bool) error {
	t, err := r.sig()
	if err != nil {
		return err
	}
	if !isPunct(t, r.last(), '=') {
		return stop(reasonForm)
	}
	if t, err = r.sig(); err != nil {
		return err
	}
	if !user {
		if t != TokWord {
			return stop(reasonForm)
		}
		return nil
	}
	if t != TokWord && t != TokName && t != TokString {
		return stop(reasonForm)
	}
	// The part after the user name: @host, or () after CURRENT_USER.
	// What follows that is the caller's, so look ahead in the lexer.
	if b := r.lx.peek(1); len(b) == 1 && (b[0] == '@' || b[0] == '(') {
		if t, err = r.sig(); err != nil {
			return err
		}
		if isPunct(t, r.last(), '(') {
			if t, err = r.sig(); err != nil {
				return err
			}
			if !isPunct(t, r.last(), ')') {
				return stop(reasonForm)
			}
			return nil
		}
		if t, err = r.sig(); err != nil {
			return err
		}
		if t != TokWord && t != TokName && t != TokString {
			return stop(reasonForm)
		}
	}
	return nil
}

func (r *Reader) createTableHead() error {
	t, err := r.sig()
	if err != nil {
		return err
	}
	if t == TokWord && isKeyword(r.last(), "IF") {
		if err := r.expect("NOT", "EXISTS"); err != nil {
			return err
		}
		r.st.IfNotExists = true
		if t, err = r.sig(); err != nil {
			return err
		}
	}
	if t != TokName && t != TokWord {
		return stop(reasonForm)
	}
	r.st.Class = ClassCreateTable
	r.st.Table = nameOf(t, r.last())
	r.state, r.sub, r.ct = stPass, subCreate, createState{}
	if t, err = r.sig(); err != nil {
		return err
	}
	if isPunct(t, r.last(), '.') {
		return stop(reasonQualified)
	}
	return r.passTok(t, r.last())
}

func (r *Reader) dropHead() error {
	r.st.Kind = "DROP"
	t, err := r.sig()
	if err != nil {
		return err
	}
	temporary := t == TokWord && isKeyword(r.last(), "TEMPORARY")
	if temporary {
		if t, err = r.sig(); err != nil {
			return err
		}
	}
	if t != TokWord {
		return stop(reasonNotRead)
	}
	obj := upper(r.last())
	switch obj {
	case "TABLE", "TABLES":
		r.st.Kind = "DROP TABLE"
		r.state, r.sub, r.drp = stPass, subDrop, dropState{temporary: temporary}
		return r.condWhole()
	case "VIEW", "TRIGGER", "PROCEDURE", "FUNCTION", "EVENT":
		r.st.Kind = "DROP " + obj
		r.state = stPass
		return nil
	}
	if objectKeywords[obj] {
		r.st.Kind = "DROP " + obj
	}
	return stop(reasonNotRead)
}

// pass reads a token of a statement without rows.
func (r *Reader) pass() (Token, error) {
	t, err := r.lex()
	if err != nil {
		return Token{}, err
	}
	tok := r.out(t)
	if err := r.passTok(t, r.lx.buf); err != nil {
		return Token{}, err
	}
	return tok, nil
}

// passTok follows a token of a statement without rows: the bounds of
// conditional comments, the delimiter that ends it, and the checks of
// SET and CREATE TABLE.
func (r *Reader) passTok(t TokenType, raw []byte) error {
	if r.sub == subSet {
		s := &r.set
		s.gap, s.trivia = s.trivia, t == TokSpace || t == TokComment || t == TokCondOpen || t == TokCondClose
	}
	if hasBody(r.st.Kind) {
		if err := r.bodyTok(t, raw); err != nil {
			return err
		}
	}
	if r.delim != ";" {
		if err := r.chunkTok(t, raw); err != nil {
			return err
		}
	}
	switch t {
	case TokCondOpen:
		r.inCond = true
		return nil
	case TokCondClose:
		r.inCond = false
		return nil
	case TokDelimiter:
		if r.inCond {
			return stop(reasonCondEnd)
		}
		switch r.sub {
		case subCreate:
			if err := r.createEnd(); err != nil {
				return err
			}
		case subSet:
			if err := r.setEnd(); err != nil {
				return err
			}
		case subAlter:
			r.alterEnd()
		case subDrop:
			r.dropEnd()
		}
		if r.st.Kind == "CREATE VIEW" {
			r.viewEnd()
		}
		r.end()
		return nil
	case TokSpace, TokComment:
		if r.sub == subCreate && r.ct.phase == ctDefs {
			r.ct.def.trivia(raw)
		}
		return nil
	}
	if r.st.Kind == "CREATE VIEW" {
		r.viewTok(t, raw)
	}
	switch r.sub {
	case subSet:
		return r.setTok(t, raw)
	case subCreate:
		return r.createTok(t, raw)
	case subAlter:
		return r.alterTok(t, raw)
	case subDrop:
		r.dropTok(t, raw)
	}
	return nil
}

// hasBody reports whether a statement kind has a body of statements.
func hasBody(kind string) bool {
	switch kind {
	case "CREATE TRIGGER", "CREATE PROCEDURE", "CREATE FUNCTION", "CREATE EVENT", "ALTER EVENT":
		return true
	}
	return false
}

func (r *Reader) rowOpen() (Token, error) {
	t, err := r.lex()
	if err != nil {
		return Token{}, err
	}
	switch {
	case t == TokSpace || t == TokComment:
		return r.out(t), nil
	case t == TokCondOpen:
		return Token{}, stop(reasonCondInsert)
	case !isPunct(t, r.lx.buf, '('):
		return Token{}, stop(reasonNoRow)
	}
	r.row++
	r.col = 0
	r.state = stValue
	tok := r.out(TokRowOpen)
	tok.Row = r.row
	return tok, nil
}

func (r *Reader) value() (Token, error) {
	t, err := r.lx.value(r.delim, r.inCond)
	if errors.Is(err, io.EOF) {
		err = stop(reasonTruncated)
	}
	if err != nil {
		return Token{}, err
	}
	tok := r.out(t)
	tok.Row = r.row
	switch t {
	case TokSpace, TokComment:
		return tok, nil
	case TokString, TokNumber, TokHex, TokBit, TokNull:
		tok.Column = r.col
		r.state = stAfterValue
		return tok, nil
	case TokCondOpen:
		return Token{}, stop(reasonCondInsert)
	case TokDelimiter:
		return Token{}, stop(reasonRowEnd)
	}
	return Token{}, stop(reasonNotLiteral)
}

func (r *Reader) afterValue() (Token, error) {
	t, err := r.lex()
	if err != nil {
		return Token{}, err
	}
	tok := r.out(t)
	tok.Row = r.row
	switch {
	case t == TokSpace || t == TokComment:
		return tok, nil
	case isPunct(t, r.lx.buf, ','):
		r.col++
		r.state = stValue
		return tok, nil
	case isPunct(t, r.lx.buf, ')'):
		if err := r.rowEnd(r.col + 1); err != nil {
			return Token{}, err
		}
		tok.Type = TokRowClose
		r.state = stAfterRow
		return tok, nil
	case t == TokCondOpen:
		return Token{}, stop(reasonCondInsert)
	case t == TokDelimiter:
		return Token{}, stop(reasonRowEnd)
	}
	return Token{}, stop(reasonNotLiteral)
}

// rowEnd checks the number of values of a row, n.
func (r *Reader) rowEnd(n int) error {
	if c := len(r.st.Columns); c > 0 && n != c {
		return stop(reasonRowColumns)
	}
	if r.rowLen > 0 && n != r.rowLen {
		return stop(reasonRowLen)
	}
	r.rowLen = n
	return nil
}

func (r *Reader) afterRow() (Token, error) {
	t, err := r.lex()
	if err != nil {
		return Token{}, err
	}
	switch {
	case t == TokSpace || t == TokComment:
		return r.out(t), nil
	case isPunct(t, r.lx.buf, ','):
		r.state = stRowOpen
		return r.out(t), nil
	case t == TokDelimiter:
		tok := r.out(t)
		r.end()
		return tok, nil
	case t == TokWord && isKeyword(r.lx.buf, "ON"):
		r.push(t)
		if err := r.expect("DUPLICATE", "KEY", "UPDATE"); err != nil {
			return Token{}, err
		}
		if r.st.Kind == "REPLACE" {
			return Token{}, stop(reasonForm)
		}
		r.state = stUpdateItem
		return r.pop(), nil
	case t == TokCondOpen:
		return Token{}, stop(reasonCondInsert)
	}
	return Token{}, stop(reasonForm)
}

// updateItem reads an item of ON DUPLICATE KEY UPDATE, which must be
// column = VALUES(column) (D-11). It returns the item's tokens only
// once the whole item is read.
func (r *Reader) updateItem() (Token, error) {
	steps := [...]func(TokenType, []byte) bool{
		isNameToken,
		func(t TokenType, raw []byte) bool { return isPunct(t, raw, '=') },
		func(t TokenType, raw []byte) bool { return t == TokWord && isKeyword(raw, "VALUES") },
		func(t TokenType, raw []byte) bool { return isPunct(t, raw, '(') },
		isNameToken,
		func(t TokenType, raw []byte) bool { return isPunct(t, raw, ')') },
	}
	for _, ok := range steps {
		t, err := r.sig()
		if err != nil {
			return Token{}, err
		}
		if !ok(t, r.last()) {
			return Token{}, updateStop(t, r.last())
		}
	}
	r.state = stAfterItem
	return r.pop(), nil
}

func (r *Reader) afterItem() (Token, error) {
	t, err := r.lex()
	if err != nil {
		return Token{}, err
	}
	switch {
	case t == TokSpace || t == TokComment:
		return r.out(t), nil
	case isPunct(t, r.lx.buf, ','):
		r.state = stUpdateItem
		return r.out(t), nil
	case t == TokDelimiter:
		tok := r.out(t)
		r.end()
		return tok, nil
	case t == TokCondOpen:
		return Token{}, stop(reasonCondInsert)
	}
	return Token{}, updateStop(t, r.lx.buf)
}

// updateStop is the stop on a token that breaks the form of an
// ON DUPLICATE KEY UPDATE item.
func updateStop(t TokenType, raw []byte) error {
	switch {
	case t == TokString || t == TokNumber || t == TokHex || t == TokBit,
		t == TokWord && isKeyword(raw, "NULL", "TRUE", "FALSE"),
		isPunct(t, raw, '-') || isPunct(t, raw, '+'):
		return stop(reasonUpdateLiteral)
	}
	return stop(reasonUpdateForm)
}

// createState follows a CREATE TABLE to read its columns.
type createState struct {
	phase  uint8
	phase2 uint8 // in (LIKE source): ctLike or ctLikeName
	depth  int
	item   uint8
	not    bool // NOT came before
	def    defaultCapture
	keys   keyState // the PRIMARY KEY and UNIQUE items of the column list
	rule   uint8    // what the partition rule's comment needs next
	open   bool     // the last token was a (
}

const (
	ruleNone  uint8 = iota // none: no such comment, or after it
	ruleWord               // PARTITION
	ruleBy                 // BY
	ruleGroup              // the rule's first group in parentheses
	ruleRest               // nothing: only the rest of the rule may follow
)

// keyState reads the PRIMARY KEY and UNIQUE items of a CREATE TABLE's
// column list or of an ALTER TABLE: phase is where the current item is in
// one, part that the next token inside its parentheses starts a key part,
// and cols the columns that they name; named that the last token named
// one, prefix those whose name a prefix length follows, and length that
// the next token is that length.
type keyState struct {
	phase  uint8
	part   bool
	named  bool
	length bool
	cols   []string
	prefix []KeyPrefix
}

const (
	keyNone       uint8 = iota // no key of unique values
	keyConstraint              // after CONSTRAINT: its kind comes later
	keyWait                    // after PRIMARY or UNIQUE: at its key parts
	keyParts                   // in its key parts
	keyDone                    // after its key parts
)

// likeTok follows a token of the source of CREATE TABLE ... LIKE: its
// name, and a "." that makes it a table of another database, whose
// columns are unknown.
func (r *Reader) likeTok(t TokenType, raw []byte) {
	c := &r.ct
	at := &c.phase
	if c.item == itemLike {
		at = &c.phase2
	}
	switch *at {
	case ctLike:
		*at = ctLikeName
		if t == TokName || t == TokWord {
			r.st.LikeTable = nameOf(t, raw)
		}
	case ctLikeName:
		if isPunct(t, raw, '.') {
			r.st.LikeTable = ""
		}
		if c.item == itemLike {
			c.item = itemSkip
		} else {
			c.phase = ctAfter
		}
	}
}

const (
	ctStart    uint8 = iota // after the table name
	ctDefs                  // in the column list
	ctAfter                 // after the column list: the table options
	ctLike                  // after LIKE: at the source table
	ctLikeName              // after the source table's name
)

const (
	itemStart     uint8 = iota // at an item of the column list
	itemType                   // after a column's name
	itemAfterType              // after its type
	itemLength                 // at the first token in the type's ()
	itemLengthEnd              // in the rest of the type's ()
	itemAttrs                  // in its attributes
	itemSkip                   // in an index, a key, or a constraint
	itemLike                   // after the LIKE of CREATE TABLE ... (LIKE source)
)

// createTok follows a significant token after the table name of a CREATE
// TABLE. It stops on a query in parentheses, which can stand in the
// place of the column list and after it: a ( before one of the words
// that start a query, each reserved, so never an unquoted column name.
func (r *Reader) createTok(t TokenType, raw []byte) error {
	c := &r.ct
	first := c.open
	c.open = isPunct(t, raw, '(')
	if first && t == TokWord && isKeyword(raw, "SELECT", "TABLE", "VALUES", "WITH") {
		return stop(reasonCreateSelect)
	}
	switch c.phase {
	case ctStart:
		if isPunct(t, raw, '(') {
			c.phase, c.depth, c.item = ctDefs, 1, itemStart
			return nil
		}
		c.phase = ctAfter
		if t == TokWord && isKeyword(raw, "LIKE") {
			r.st.Like, c.phase = true, ctLike
			return nil
		}
		return c.options(t, raw)
	case ctLike:
		r.likeTok(t, raw)
		return nil
	case ctLikeName:
		if isPunct(t, raw, '.') {
			r.likeTok(t, raw)
			return nil
		}
		c.phase = ctAfter
		return c.options(t, raw)
	case ctAfter:
		return c.options(t, raw)
	}
	consumed := c.def.phase != dNone && c.def.offer(t, raw, r.column())
	if t == TokPunct {
		switch raw[0] {
		case '(':
			c.depth++
		case ')':
			c.depth--
			if c.depth == 0 {
				c.def.done(r.column())
				c.phase = ctAfter
				return nil
			}
		}
	}
	if consumed {
		return nil
	}
	return r.defItem(t, raw)
}

// column returns the column that the CREATE TABLE reads, or nil.
func (r *Reader) column() *Column {
	if len(r.st.Defs) == 0 {
		return nil
	}
	return &r.st.Defs[len(r.st.Defs)-1]
}

// defItem follows a token of an item of the column list, at depth 1
// for the item itself and 2 inside the type's parentheses.
func (r *Reader) defItem(t TokenType, raw []byte) error {
	c := &r.ct
	if c.depth == 1 && isPunct(t, raw, ',') {
		c.item, c.not, c.keys.phase = itemStart, false, keyNone
		return nil
	}
	col := r.column()
	switch c.item {
	case itemLike:
		r.likeTok(t, raw)
		return nil
	case itemStart:
		c.item = itemSkip
		if c.depth == 1 && t == TokWord {
			c.keys.start(raw)
		}
		if c.depth == 1 && len(r.st.Defs) == 0 && t == TokWord && isKeyword(raw, "LIKE") {
			r.st.Like, c.item, c.phase2 = true, itemLike, ctLike
			return nil
		}
		if c.depth == 1 && (t == TokName || t == TokWord && !constraintWords[upper(raw)]) {
			if len(r.st.Defs) == maxColumns {
				return stop(reasonColumns)
			}
			r.st.Defs = append(r.st.Defs, Column{Name: nameOf(t, raw), Nullable: true})
			c.item = itemType
		}
	case itemType:
		c.item = itemAttrs
		if t == TokWord {
			col.Type = lower(raw)
			c.item = itemAfterType
			return nil
		}
		return c.attr(t, raw, col)
	case itemAfterType:
		if c.depth == 2 && isPunct(t, raw, '(') {
			c.item = itemLength
			return nil
		}
		c.item = itemAttrs
		return c.attr(t, raw, col)
	case itemLength, itemLengthEnd:
		if c.depth == 1 {
			c.item = itemAttrs
			return nil
		}
		if c.item == itemLength && t == TokNumber {
			col.Length, _ = strconv.Atoi(string(raw))
		}
		c.item = itemLengthEnd
	case itemAttrs:
		return c.attr(t, raw, col)
	case itemSkip:
		return c.keys.tok(t, raw, c.depth-1)
	}
	return nil
}

// start begins an item at its first word, or the one after ADD, where no
// key is.
func (k *keyState) start(word []byte) {
	switch upper(word) {
	case "PRIMARY", "UNIQUE":
		k.phase = keyWait
	case "CONSTRAINT":
		k.phase = keyConstraint
	}
}

// hold keeps the column name of a key, and stops at one too many.
func (k *keyState) hold(name string) error {
	if len(k.cols) == maxKeyColumns {
		return stop(reasonKeyColumns)
	}
	k.cols = append(k.cols, name)
	return nil
}

// keyName returns the column name of a key as nameOf does, and stops, before
// it copies it, at one longer than a server takes.
func keyName(t TokenType, raw []byte) (string, error) {
	limit := maxKeyName
	if t == TokName {
		limit += 2 // its backticks
	}
	if len(raw) > limit {
		return "", stop(reasonKeyName)
	}
	return nameOf(t, raw), nil
}

// tok follows a token of an item after its first word, at depth
// parentheses inside the item, and keeps the columns of a PRIMARY KEY or
// a UNIQUE key: the name that starts each of its key parts, at depth 1 (a
// prefix length or an expression is deeper), and those of them that a
// prefix length follows, with that length.
func (k *keyState) tok(t TokenType, raw []byte, depth int) error {
	named, length := k.named, k.length
	k.named, k.length = false, false
	switch k.phase {
	case keyConstraint:
		if depth == 0 && t == TokWord {
			switch upper(raw) {
			case "PRIMARY", "UNIQUE":
				k.phase = keyWait
			case "FOREIGN", "CHECK":
				k.phase = keyNone
			}
		}
	case keyWait:
		if depth == 1 && isPunct(t, raw, '(') {
			k.phase, k.part = keyParts, true
		}
	case keyParts:
		switch {
		case depth == 0:
			k.phase = keyDone
		case depth == 1 && isPunct(t, raw, ','):
			k.part = true
		case depth == 1 && k.part:
			k.part = false
			if t == TokName || t == TokWord {
				name, err := keyName(t, raw)
				if err != nil {
					return err
				}
				k.named = true
				return k.hold(name)
			}
		case depth == 2 && named && isPunct(t, raw, '('):
			// The ( of a prefix length, as in `ref`(2).
			k.prefix = append(k.prefix, KeyPrefix{Column: k.cols[len(k.cols)-1], Length: 1})
			k.length = true
		case length && t == TokNumber:
			if n, err := strconv.Atoi(string(raw)); err == nil && n > 0 {
				k.prefix[len(k.prefix)-1].Length = n
			}
		}
	}
	return nil
}

// attr follows a token of a column's attributes: NULL, NOT NULL, DEFAULT,
// and its keys.
func (c *createState) attr(t TokenType, raw []byte, col *Column) error {
	not := c.not
	c.not = false
	if c.depth != 1 || t != TokWord {
		return nil
	}
	switch upper(raw) {
	case "NOT":
		c.not = true
	case "NULL":
		col.Nullable = !not
	case "DEFAULT":
		c.def.start()
	case "PRIMARY", "UNIQUE", "KEY":
		// UNIQUE [KEY], [PRIMARY] KEY: the column's values are unique.
		return c.keys.hold(col.Name)
	}
	return nil
}

// options follows a token after the column list, and stops on a CREATE
// TABLE that copies rows from a query. Inside parentheses, TABLE can be
// a table's name (UNION=(db.table)) and VALUES is a word of a partition
// rule, so there only createTok stops on them. In the conditional
// comment of a partition rule, it also stops on a token outside
// parentheses that is no part of such a rule.
func (c *createState) options(t TokenType, raw []byte) error {
	switch {
	case isPunct(t, raw, '('):
		c.depth++
		if c.rule == ruleGroup {
			c.rule = ruleRest
		}
	case t == TokWord && (isKeyword(raw, "SELECT") || c.depth == 0 && isKeyword(raw, "AS", "TABLE", "VALUES")):
		return stop(reasonCreateSelect)
	case c.depth == 0 && c.rule >= ruleGroup && !partitionPart(t, raw):
		return stop(reasonCondSplit)
	case isPunct(t, raw, ')'):
		c.depth--
	}
	return nil
}

// partitionPart reports whether a token can stand in a partition rule
// after PARTITION BY, outside parentheses and other than a (.
func partitionPart(t TokenType, raw []byte) bool {
	return t == TokNumber || t == TokWord && isKeyword(raw, "LINEAR", "HASH", "KEY", "RANGE", "LIST", "COLUMNS",
		"PARTITIONS", "SUBPARTITION", "BY", "SUBPARTITIONS")
}

// createEnd ends a CREATE TABLE at its delimiter.
func (r *Reader) createEnd() error {
	if r.ct.phase == ctDefs {
		return stop(reasonDefs)
	}
	r.st.Unique, r.st.Prefix = r.ct.keys.cols, r.ct.keys.prefix
	return nil
}

// defaultCapture reads the value of a DEFAULT clause: a literal, a
// signed number, a literal with an introducer, a word with an optional
// call such as current_timestamp(), or an expression in parentheses.
type defaultCapture struct {
	phase   uint8
	nest    int
	raw     []byte
	pending []byte // the spaces and comments after the last token
}

const (
	dNone  uint8 = iota
	dFirst       // after DEFAULT
	dSign        // after a sign
	dIntro       // after an introducer
	dCall        // after a word
	dGroup       // inside parentheses
)

func (d *defaultCapture) start() {
	d.phase, d.nest, d.raw, d.pending = dFirst, 0, d.raw[:0], d.pending[:0]
}

// offer follows a token of a DEFAULT clause and reports whether it is
// part of the value. A token that is not ends the value.
func (d *defaultCapture) offer(t TokenType, raw []byte, col *Column) bool {
	switch d.phase {
	case dFirst:
		d.raw = append(d.raw, raw...)
		switch {
		case isPunct(t, raw, '-') || isPunct(t, raw, '+'):
			d.phase = dSign
		case isPunct(t, raw, '('):
			d.phase, d.nest = dGroup, 1
		case t == TokWord && (raw[0] == '_' || len(raw) == 1 && raw[0]|0x20 == 'n'):
			d.phase = dIntro
		case t == TokWord:
			d.phase = dCall
		default:
			d.done(col)
		}
		return true
	case dSign:
		if t == TokNumber {
			d.add(raw)
			d.done(col)
			return true
		}
	case dIntro:
		if t == TokString || t == TokHex || t == TokBit {
			d.add(raw)
			d.done(col)
			return true
		}
	case dCall:
		if isPunct(t, raw, '(') {
			d.add(raw)
			d.phase, d.nest = dGroup, 1
			return true
		}
	case dGroup:
		d.raw = append(d.raw, raw...)
		switch {
		case isPunct(t, raw, '('):
			d.nest++
		case isPunct(t, raw, ')'):
			if d.nest--; d.nest == 0 {
				d.done(col)
			}
		}
		return true
	}
	d.done(col)
	return false
}

// trivia follows a space or a comment inside the column list.
func (d *defaultCapture) trivia(raw []byte) {
	switch d.phase {
	case dSign, dIntro, dCall:
		d.pending = append(d.pending, raw...)
	case dGroup:
		d.raw = append(d.raw, raw...)
	}
}

func (d *defaultCapture) add(raw []byte) {
	d.raw = append(d.raw, d.pending...)
	d.raw = append(d.raw, raw...)
	d.pending = d.pending[:0]
}

// done ends the value, and gives it to col.
func (d *defaultCapture) done(col *Column) {
	if d.phase != dNone && col != nil {
		col.Default = bytes.Clone(d.raw)
	}
	d.phase = dNone
	d.pending = d.pending[:0]
}

func isPunct(t TokenType, raw []byte, c byte) bool {
	return t == TokPunct && raw[0] == c
}

func isNameToken(t TokenType, _ []byte) bool { return t == TokName || t == TokWord }

// isKeyword reports whether the word raw is one of the keywords, in
// any case of its ASCII letters. MySQL and MariaDB match keywords byte by
// byte in ASCII (F-78), so a byte of 0x80 or more matches only itself:
// caſe (U+017F) or ıf (U+0131) is a name to them, never CASE or IF.
func isKeyword(raw []byte, keywords ...string) bool {
	for _, k := range keywords {
		if len(raw) == len(k) && upperEqual(raw, k) {
			return true
		}
	}
	return false
}

// upperEqual reports whether raw, with its ASCII letters in upper case,
// is the upper-case keyword k, both of one length.
func upperEqual(raw []byte, k string) bool {
	for i, c := range raw {
		if upperByte(c) != upperByte(k[i]) {
			return false
		}
	}
	return true
}

// upper returns the word raw with its ASCII letters in upper case, for
// comparisons with keywords only, as the servers make them (F-78): no
// byte of 0x80 or more changes.
func upper(raw []byte) string {
	b := make([]byte, len(raw))
	for i, c := range raw {
		b[i] = upperByte(c)
	}
	return string(b)
}

// lower returns the word raw with its ASCII letters in lower case, for
// comparisons with keywords and charset names only (F-78).
func lower(raw []byte) string {
	b := make([]byte, len(raw))
	for i, c := range raw {
		if 'A' <= c && c <= 'Z' {
			c += 'a' - 'A'
		}
		b[i] = c
	}
	return string(b)
}

func upperByte(c byte) byte {
	if 'a' <= c && c <= 'z' {
		return c - ('a' - 'A')
	}
	return c
}

// nameOf returns the name that a word or a `quoted` name stands for.
func nameOf(t TokenType, raw []byte) string {
	if t != TokName {
		return string(raw)
	}
	return strings.ReplaceAll(string(raw[1:len(raw)-1]), "``", "`")
}
