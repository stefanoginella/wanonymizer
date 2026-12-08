package dump

import (
	"strings"
)

// The reasons of the SET stops: fixed text, never a byte of the dump.
const (
	reasonSQLMode        = "a sql_mode that turns on NO_BACKSLASH_ESCAPES or ANSI_QUOTES, in which strings end where the run does not see"
	reasonSQLModeValue   = "a sql_mode value other than a plain string or a saved mode"
	reasonCharsetValue   = "a charset value other than a plain name or string"
	reasonCharsetDefault = "a charset of DEFAULT, the server's global charset, which the dump does not show"
	reasonCharsetName    = "a charset or collation name with a byte other than an ASCII letter, a digit, or _"
	reasonCondSet        = "a sql_mode or a charset set in a conditional comment that some supported servers skip"
	reasonVarName        = "a variable name with a byte of 0x80 or more, or a quoted one that starts or ends with a space"
)

// deniedModes are the sql_mode words that change where a string or a
// quoted name ends (D-23): NO_BACKSLASH_ESCAPES and ANSI_QUOTES, and the
// combination modes of MySQL and MariaDB that hold ANSI_QUOTES.
var deniedModes = map[string]bool{
	"NO_BACKSLASH_ESCAPES": true, "ANSI_QUOTES": true, "ANSI": true, "DB2": true,
	"MAXDB": true, "MSSQL": true, "ORACLE": true, "POSTGRESQL": true,
}

// The limits of the user variables that the reader follows. MySQL
// refuses a user variable name longer than 64 characters.
const (
	maxSavedVars   = 4096
	maxVarNameSize = 64
)

// varSave is a user variable that a SET assigns, with what it holds
// from the SET's end on (F-87).
type varSave struct {
	name string
	val  savedValue
}

// savedValue is what the reader knows of a user variable that a SET
// assigned: whether it holds a sql_mode or a charset that the run reads,
// the class of that charset (F-81), and that charset as Charset gives it
// (M-010 D-03). The zero value is a variable that a restore of either
// cannot trust.
type savedValue struct {
	mode    bool
	charset bool
	cs      uint8
	names   Charset
}

// The targets of an assignment of a SET.
const (
	targetOther   uint8 = iota // a variable that the reader does not check
	targetUser                 // a user variable, @name
	targetSQLMode              // the sql_mode system variable
	targetCharset              // the character_set_client system variable
	targetNames                // SET NAMES, SET CHARSET, SET CHARACTER SET
)

// The shapes of an assigned value.
const (
	valNone   uint8 = iota // no token yet
	valString              // one plain '…' or "…" string
	valWord                // one plain word
	valName                // one `quoted` name
	valAt                  // @
	valUser                // @name: a user variable
	valAtAt                // @@
	valSys                 // @@name or @@scope.name: a system variable
	valSysDot              // @@scope.
	valOther               // any other value
)

// setState follows the assignments of a SET: the charsets that it
// declares (D-11) through SET NAMES, SET CHARACTER SET, SET CHARSET, and
// the character_set_client system variable; the sql_mode system
// variable (D-23); and the user variables that save and restore them.
type setState struct {
	phase  uint8
	depth  int
	ats    int    // the @ before the variable's name: 1 for a user variable
	name   string // the variable's name so far, in lower case
	odd    bool   // the user variable's name is not one plain word (D-36)
	words  int    // the name tokens of the variable so far
	target uint8
	user   string // the user variable of targetUser, in lower case
	val    setValue
	colon  bool // the last token of the value was a ':'
	nested bool // the value holds a := that assigns a variable (D-36)
	scoped bool // a GLOBAL, PERSIST, or PERSIST_ONLY came before, in this SET (F-81)
	trivia bool // the last token was a space, a comment, or a conditional comment's bound
	gap    bool // such a token came right before the current one (F-85)
}

// setValue is the shape of an assigned value, as far as the checks need
// it.
type setValue struct {
	shape   uint8
	text    string // valString, valWord, valName: the value; valUser, valSys: the variable's name, in lower case
	scope   string // valSys: the word before the '.', in lower case
	collate uint8  // targetNames: 1 after COLLATE, 2 after its name
}

const (
	setStart     uint8 = iota // at an assignment
	setLHS                    // in a variable's name
	setCharacter              // after CHARACTER, before SET
	setRHS                    // in an assigned value
)

func (r *Reader) setTok(t TokenType, raw []byte) error {
	s := &r.set
	switch s.phase {
	case setStart:
		if t == TokWord {
			switch upper(raw) {
			case "NAMES", "CHARSET":
				s.rhs(targetNames)
				return nil
			case "CHARACTER":
				s.phase = setCharacter
				return nil
			}
		}
		*s = setState{phase: setLHS, scoped: s.scoped}
		return s.lhs(t, raw)
	case setLHS:
		return s.lhs(t, raw)
	case setCharacter:
		if t == TokWord && isKeyword(raw, "SET") {
			s.rhs(targetNames)
			return nil
		}
		s.rhs(targetOther)
		return r.setValueTok(t, raw)
	default:
		return r.setValueTok(t, raw)
	}
}

// rhs starts the value of an assignment to target.
func (s *setState) rhs(target uint8) {
	s.phase, s.target, s.val = setRHS, target, setValue{}
}

// lhs follows a token of a variable's name, up to its = or :=. A user
// variable's name must be one plain word: a quoted name (@'m', @"m",
// @`m`) or a name of more tokens is one that the reader cannot follow
// (D-36). A name that the server may find as another stops (F-82).
func (s *setState) lhs(t TokenType, raw []byte) error {
	switch t {
	case TokWord, TokName, TokString:
		if oddVarName(t, raw) {
			return stop(reasonVarName)
		}
		if s.ats == 1 && s.words == 0 && s.gap {
			// F-85: after an @ and a space or a comment, the server reads an
			// empty name, and this word as another token.
			s.odd = true
		}
		s.words++
		if s.ats == 1 && (t != TokWord || s.words > 1) {
			s.odd = true
		}
		s.name = strings.ToLower(varName(t, raw))
		if t == TokWord && s.ats != 1 && isKeyword(raw, "GLOBAL", "PERSIST", "PERSIST_ONLY") {
			s.scoped = true
		}
	case TokPunct:
		switch raw[0] {
		case '@':
			if s.name == "" {
				s.ats++
			}
		case '.':
			if s.ats == 1 {
				s.odd = true
			}
		case ':':
		case '=':
			switch {
			case s.ats == 1:
				s.rhs(targetUser)
				s.user = s.name
			case s.name == "sql_mode":
				s.rhs(targetSQLMode)
			case s.name == "character_set_client":
				s.rhs(targetCharset)
			default:
				s.rhs(targetOther)
			}
		default:
			s.odd = s.odd || s.ats == 1
			s.rhs(targetOther)
		}
	default:
		s.odd = s.odd || s.ats == 1
		s.rhs(targetOther)
	}
	return nil
}

// setValueTok follows a token of an assigned value. A comma outside
// parentheses ends the assignment. A := inside the value assigns a
// variable that the reader cannot follow (D-36).
func (r *Reader) setValueTok(t TokenType, raw []byte) error {
	s := &r.set
	colon := s.colon
	s.colon = isPunct(t, raw, ':')
	if colon && isPunct(t, raw, '=') {
		s.nested = true
	}
	if t == TokPunct {
		switch raw[0] {
		case '(':
			s.depth++
		case ')':
			s.depth--
		case ',':
			if s.depth == 0 {
				if err := r.setAssigned(); err != nil {
					return err
				}
				*s = setState{scoped: s.scoped}
				return nil
			}
		}
	}
	if s.charsetValue() && (t == TokWord || t == TokName || t == TokString) && !plainName(varName(t, raw)) {
		// F-81: a server may trim or cut such a name to a charset that
		// the reader does not see, such as big5 for big5\xff or big5\0.
		return stop(reasonCharsetName)
	}
	if s.target == targetOther && s.charsetValue() && (t == TokWord || t == TokName || t == TokString) &&
		lower([]byte(varName(t, raw))) == "swe7" {
		// F-90: swe7 stops in every character_set_* variable, also one
		// that does not change how the server reads the dump.
		return stop(reasonSwe7)
	}
	if s.target == targetOther {
		return nil
	}
	if v := s.val.shape; (v == valAt || v == valAtAt || v == valSysDot) && oddVarName(t, raw) {
		return stop(reasonVarName) // F-82: a variable that a restore may read
	}
	if v := s.val.shape; (v == valAt || v == valAtAt) && s.gap {
		// F-85: after @ or @@ and a space or a comment, the server reads no
		// name of this variable.
		s.val.shape = valOther
		return s.check()
	}
	s.val.add(t, raw, s.target == targetNames)
	return s.check()
}

// charsetValue reports whether the value is that of a charset: of SET
// NAMES, SET CHARACTER SET, SET CHARSET, or a character_set_* system
// variable.
func (s *setState) charsetValue() bool {
	switch s.target {
	case targetCharset, targetNames:
		return true
	case targetOther:
		return strings.HasPrefix(s.name, "character_set_")
	}
	return false
}

// plainName reports whether a name holds only ASCII letters, digits, and
// "_", as every charset and collation name does.
func plainName(name string) bool {
	for i := 0; i < len(name); i++ {
		if c := name[i]; c != '_' && !isDigit(c) && (c|0x20 < 'a' || c|0x20 > 'z') {
			return false
		}
	}
	return true
}

// add follows a token of a value. names allows the COLLATE clause of
// SET NAMES.
func (v *setValue) add(t TokenType, raw []byte, names bool) {
	name := t == TokWord || t == TokName
	switch v.shape {
	case valNone:
		switch {
		case t == TokString && raw[0] != '_':
			v.shape, v.text = valString, string(decode(t, raw))
		case t == TokWord:
			v.shape, v.text = valWord, string(raw)
		case t == TokName:
			v.shape, v.text = valName, nameOf(t, raw)
		case isPunct(t, raw, '@'):
			v.shape = valAt
		default:
			v.shape = valOther
		}
	case valAt:
		switch {
		case isPunct(t, raw, '@'):
			v.shape = valAtAt
		case t == TokWord:
			v.shape, v.text = valUser, strings.ToLower(string(raw))
		default:
			// A quoted name, @'m', @"m", or @`m`: not a restore that the
			// reader follows (D-36).
			v.shape = valOther
		}
	case valAtAt, valSysDot:
		v.shape = valOther
		if name {
			v.shape, v.text = valSys, strings.ToLower(nameOf(t, raw))
		}
	case valSys:
		v.shape = valOther
		if isPunct(t, raw, '.') && v.scope == "" {
			v.shape, v.scope = valSysDot, v.text
		}
	case valString, valWord, valName:
		switch {
		case names && v.collate == 0 && t == TokWord && isKeyword(raw, "COLLATE"):
			v.collate = 1
		case v.collate == 1 && (name || t == TokString):
			v.collate = 2
		default:
			v.shape = valOther
		}
	default:
		v.shape = valOther
	}
}

// oddVarName reports whether the name of a variable in the token holds a
// byte of 0x80 or more, or, quoted, starts or ends with a space. MySQL
// 8.4 finds system and user variables under utf8mb3_general_ci, which
// ignores accents and trailing spaces and reads ſ as s, so the server
// may find another variable than the one the reader names, such as
// sql_mode for sql_mödé (F-82). No dump tool writes such names.
func oddVarName(t TokenType, raw []byte) bool {
	switch t {
	case TokWord, TokName, TokString:
	default:
		return false
	}
	name := varName(t, raw)
	for i := 0; i < len(name); i++ {
		if name[i] >= 0x80 {
			return true
		}
	}
	return t != TokWord && name != "" && (isSpace(name[0]) || isSpace(name[len(name)-1]))
}

// varName returns the name of a user variable after its @: a word, a
// `quoted` name, or a quoted string.
func varName(t TokenType, raw []byte) string {
	if t == TokString {
		return string(decode(t, raw))
	}
	return nameOf(t, raw)
}

// check stops, as soon as the value shows it, on a value of sql_mode or
// of a charset that the run does not read.
func (s *setState) check() error {
	v := &s.val
	switch s.target {
	case targetSQLMode:
		switch v.shape {
		case valOther:
			return stop(reasonSQLModeValue)
		case valString:
			if !modeReadable(v.text) {
				return stop(reasonSQLMode)
			}
		}
	case targetCharset, targetNames:
		switch v.shape {
		case valOther:
			return stop(reasonCharsetValue)
		case valString, valWord, valName:
			if v.shape == valWord && isKeyword([]byte(v.text), "DEFAULT") {
				// F-86: the global character_set_client, which can be latin1
				// or a denied charset.
				return stop(reasonCharsetDefault)
			}
			if reason, ok := deniedCharsets[lower([]byte(v.text))]; ok {
				return stop(reason)
			}
		}
	}
	return nil
}

// setEnd ends the last assignment of a SET at its delimiter. The
// charset that the SET gives the connection holds from the next
// statement on, as the server parses each statement whole before it
// runs it (F-81). The user variables that it assigns take their values
// now too, in the order of the assignments: MySQL and MariaDB evaluate
// every value of a SET before they assign any, so each value reads the
// variables as they were before the SET (F-87).
func (r *Reader) setEnd() error {
	if r.set.phase == setRHS {
		if err := r.setAssigned(); err != nil {
			return err
		}
	}
	r.lx.cs, r.charset = r.csNext, r.charsetNext
	for _, v := range r.setSaves {
		r.saveVar(v.name, v.val)
	}
	r.setSaves = r.setSaves[:0]
	return nil
}

// charsetClass returns the class of the charset that a plain value
// names (F-81): UTF-8 or another.
func charsetClass(v *setValue) uint8 {
	switch lower([]byte(v.text)) {
	case "utf8mb4", "utf8mb3", "utf8":
		return csUTF8
	}
	return csOther
}

// charsetOf returns the Charset of the charset that a plain value names
// (M-010 D-03).
func charsetOf(v *setValue) Charset {
	switch lower([]byte(v.text)) {
	case "utf8mb4", "utf8mb3", "utf8":
		return CharsetUTF8
	case "latin1":
		return CharsetLatin1
	}
	return CharsetOther
}

// setAssigned ends an assignment: it stops on a sql_mode or a charset
// whose value is not one the run reads, and records what a user
// variable holds.
func (r *Reader) setAssigned() error {
	s := &r.set
	v := &s.val
	var cs uint8
	var names Charset
	if s.nested || s.odd {
		r.varsUnsure = true
	}
	switch s.target {
	case targetSQLMode:
		switch {
		case v.shape == valString:
		case v.shape == valUser && r.savedVar(v.text).mode:
		default:
			return stop(reasonSQLModeValue)
		}
	case targetCharset, targetNames:
		switch {
		case (v.shape == valString || v.shape == valWord || v.shape == valName) && v.collate != 1:
			cs, names = charsetClass(v), charsetOf(v)
		case v.shape == valUser && s.target == targetCharset && r.savedVar(v.text).charset:
			cs, names = r.savedVar(v.text).cs, r.savedVar(v.text).names
		default:
			return stop(reasonCharsetValue)
		}
	}
	if r.condHeadUnsure {
		// D-35: some supported server skips this SET, so a mode or a
		// charset that it sets may or may not hold, and a variable that
		// it sets may hold this value or its earlier one.
		switch s.target {
		case targetSQLMode, targetCharset, targetNames:
			return stop(reasonCondSet)
		case targetUser:
			if !s.odd {
				r.taint(s.user)
			}
		}
		return nil
	}
	switch {
	case s.target == targetCharset || s.target == targetNames:
		// A charset of another scope leaves the session's: the class
		// keeps the stricter of the two (F-81).
		if s.scoped {
			cs = min(cs, r.csNext)
			if names != r.charsetNext {
				names = CharsetOther
			}
		}
		r.csNext, r.charsetNext = cs, names
	case s.target == targetUser && !s.odd && len(s.user) <= maxVarNameSize:
		// A longer name is never recorded, so a restore from it stops.
		if len(r.setSaves) >= maxSavedVars {
			r.varsUnsure = true // past the limit, no restore passes
			return nil
		}
		r.setSaves = append(r.setSaves, varSave{name: s.user, val: r.varValue(v)})
	}
	return nil
}

// savedVar returns what a user variable holds, as far as a restore of
// sql_mode or of a charset can trust it (D-36): the value of its last
// top-level SET, from a checked string or from the session value. A
// variable that no SET that the reader followed assigned, or that was
// assigned where the reader cannot evaluate it, holds nothing a restore
// can trust.
func (r *Reader) savedVar(name string) savedValue {
	if r.varsUnsure || r.tainted[name] {
		return savedValue{}
	}
	return r.vars[name]
}

// varValue returns what the value v gives a user variable: the
// session's sql_mode or charset, a plain string, or anything else.
func (r *Reader) varValue(v *setValue) savedValue {
	var sv savedValue
	switch v.shape {
	case valSys:
		session := v.scope == "" || v.scope == "session" || v.scope == "local"
		sv.mode = session && v.text == "sql_mode"
		sv.charset = session && v.text == "character_set_client"
		// The server reads the value as it was before the SET (F-87).
		sv.cs, sv.names = r.lx.cs, r.charset
	case valString:
		sv.mode = modeReadable(v.text)
		_, denied := deniedCharsets[lower([]byte(v.text))]
		sv.charset = !denied && plainName(v.text) // F-81
		sv.cs, sv.names = charsetClass(v), charsetOf(v)
	}
	return sv
}

// saveVar records sv as what the user variable name holds. Past the
// limit a new variable is not recorded, so a restore from it stops.
func (r *Reader) saveVar(name string, sv savedValue) {
	if _, ok := r.vars[name]; !ok && len(r.vars) >= maxSavedVars {
		return
	}
	if r.vars == nil {
		r.vars = map[string]savedValue{}
	}
	r.vars[name] = sv
}

// taint marks the user variable name as assigned where the reader
// cannot evaluate it, such as in the body of a trigger, which may run at
// any later INSERT: no restore from it passes from then on (D-36).
// Past the limits, no restore from any variable passes.
func (r *Reader) taint(name string) {
	if len(name) > maxVarNameSize {
		return // never recorded, so a restore from it stops anyway
	}
	if !r.tainted[name] && len(r.tainted) >= maxSavedVars {
		r.varsUnsure = true
		return
	}
	if r.tainted == nil {
		r.tainted = map[string]bool{}
	}
	r.tainted[name] = true
}

// bodyTok follows a token of a trigger, routine, or event after its
// head. Every user variable that the body names may be assigned when
// it runs (SET, SELECT ... INTO, a CALL's OUT parameter), so each is
// tainted; a quoted variable name, or a PREPARE or EXECUTE, whose SQL
// the reader cannot see, makes every variable untrusted (D-36). A name
// after @, @@, or @@scope. that the server may find as another stops
// (F-82).
func (r *Reader) bodyTok(t TokenType, raw []byte) error {
	switch t {
	case TokSpace, TokComment, TokCondOpen, TokCondClose, TokDelimiter:
		return nil
	}
	ats, sys := r.bodyAts, r.bodySys
	r.bodyAts, r.bodySys = 0, false
	if ats > 0 && oddVarName(t, raw) {
		return stop(reasonVarName)
	}
	switch {
	case isPunct(t, raw, '@'):
		r.bodyAts = ats + 1
	case sys && isPunct(t, raw, '.'):
		r.bodyAts = 2 // the name after @@scope.
	case ats >= 2:
		r.bodySys = true
	case ats == 1 && t == TokWord:
		r.taint(strings.ToLower(string(raw)))
	case ats == 1:
		r.varsUnsure = true
	case t == TokWord && isKeyword(raw, "PREPARE", "EXECUTE"):
		r.varsUnsure = true
	}
	return nil
}

// The phases of mysqldump's GTID_PURGED line (F-67, D-41), SET
// @@GLOBAL.GTID_PURGED=/*!80000 '+'*/ '<gtid set>';, at its next
// significant token after SET.
const (
	gtidNone    uint8 = iota // not the form
	gtidAt                   // the first @
	gtidAtAt                 // the second @
	gtidScope                // GLOBAL
	gtidDot                  // the "."
	gtidName                 // GTID_PURGED
	gtidEq                   // the =
	gtidValue                // the conditional comment or the literal
	gtidPlus                 // the '+' in the comment
	gtidClose                // the comment's */
	gtidLiteral              // the literal after the comment
	gtidEnd                  // after the literal: the delimiter only
)

// gtidTok follows a significant token of a SET that may be mysqldump's
// GTID_PURGED line, and reports whether the token belongs to its
// conditional comment or follows it. That one comment passes inside a
// SET: whether a server runs it or not, the SET assigns only the
// GTID_PURGED system variable, from a plain string, and sets no mode,
// charset, or user variable. Once the comment is taken, a token that
// leaves the form stops.
func (r *Reader) gtidTok(t TokenType, raw []byte) (bool, error) {
	taken := r.gtidCond
	next := gtidNone
	switch r.gtid {
	case gtidAt, gtidAtAt:
		if isPunct(t, raw, '@') {
			next = r.gtid + 1
		}
	case gtidScope:
		if t == TokWord && isKeyword(raw, "GLOBAL") {
			next = gtidDot
		}
	case gtidDot:
		if isPunct(t, raw, '.') {
			next = gtidName
		}
	case gtidName:
		if t == TokWord && isKeyword(raw, "GTID_PURGED") {
			next = gtidEq
		}
	case gtidEq:
		if isPunct(t, raw, '=') {
			next = gtidValue
		}
	case gtidValue:
		switch {
		case t == TokCondOpen && string(raw) == "/*!80000" && r.condOpens == 0:
			next, r.gtidCond, taken = gtidPlus, true, true
		case plainString(t, raw):
			next = gtidEnd
		}
	case gtidPlus:
		if t == TokString && string(raw) == "'+'" {
			next = gtidClose
		}
	case gtidClose:
		if t == TokCondClose {
			next = gtidLiteral
		}
	case gtidLiteral:
		if plainString(t, raw) {
			next = gtidEnd
		}
	}
	r.gtid = next
	if taken && next == gtidNone {
		return true, stop(reasonCondSplit)
	}
	return taken, nil
}

// plainString reports whether a token is a quoted string without an
// introducer.
func plainString(t TokenType, raw []byte) bool {
	return t == TokString && (raw[0] == '\'' || raw[0] == '"')
}

// modeReadable reports whether a sql_mode string is a list of mode
// words without a denied one.
func modeReadable(s string) bool {
	for _, m := range strings.Split(s, ",") {
		m = strings.TrimSpace(m)
		for i := 0; i < len(m); i++ {
			if c := m[i] | 0x20; m[i] != '_' && (c < 'a' || c > 'z') {
				return false
			}
		}
		if deniedModes[upper([]byte(m))] {
			return false
		}
	}
	return true
}
