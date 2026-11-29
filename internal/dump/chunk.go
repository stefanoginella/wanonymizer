package dump

// bodyState follows a trigger, a routine, or an event under a delimiter
// other than ";" (D-38): where its body starts, which compound blocks
// are open in it, and whether the next token starts a body statement.
// It fails closed: a block that it does not see open makes a ";" look
// top-level, which stops the run, and it opens a block only on a word
// that the server reads as one, a BEGIN, IF, WHILE, LOOP, REPEAT, or
// CASE in keyword position. The action of a DECLARE ... HANDLER is a
// statement, so it starts as a body statement does, and a token of its
// condition list that is no condition form, or a token after it that
// starts no statement, stops the run (D-44). A word right after @@ or
// "." is a variable name or an identifier to the server, never a
// keyword, so it takes no part in the head or the blocks (F-80). After a
// single @, the name is the run of word, number, and "." tokens right
// after it, as the servers lex it: a space or a comment ends it, and the
// next word is read as before (F-85).
type bodyState struct {
	phase   uint8
	depth   int     // the parentheses open in the head
	stack   []uint8 // the open blocks, innermost last
	start   bool    // the next token starts a body statement
	label   bool    // the last token was a word at a statement's start
	begin   bool    // a BEGIN at a statement's start: a ':' after it makes it a label
	atomic  uint8   // after a BEGIN: 1, and 2 after its NOT (NOT ATOMIC)
	swallow uint8   // after an END: the block whose word may follow it
	handler uint8   // in a DECLARE ... HANDLER FOR, before its action
	ref     bool    // the last token was the second @ of @@ or a ".": a word now is a name
	at      uint8   // the name after a single @: atNone, atStart, or atRun
}

// The states of the name after a single @ (F-85).
const (
	atNone  uint8 = iota // not after an @
	atStart              // right after an @
	atRun                // in the name right after an @
)

// The phases of a body's head, by kind, then the body.
const (
	bhStart     uint8 = iota // the first token after the head's object
	bhTrigger                // a trigger: before FOR EACH ROW
	bhFor                    // after FOR
	bhEach                   // after FOR EACH
	bhRow                    // after FOR EACH ROW: FOLLOWS, PRECEDES, or the body
	bhOrder                  // after FOLLOWS or PRECEDES: the other trigger
	bhParams                 // a routine: before and in its parameters
	bhChars                  // after a procedure's parameters: its characteristics
	bhReturns                // after a function's parameters: RETURNS
	bhType                   // after RETURNS: the type's first word
	bhTypeRest               // in the rest of the type
	bhTypeName               // after CHARSET, COLLATE, or CHARACTER SET: a name
	bhCharacter              // after CHARACTER in the type: SET
	bhEvent                  // an event: before its name
	bhEventName              // after its name: a "." or the rest
	bhEventDot               // after the "." of db.name
	bhEventRest              // before DO
	bhBody                   // in the body
	bhEnded                  // after the body: a */ ended it
)

// The blocks of a body.
const (
	blockBegin    uint8 = iota + 1 // BEGIN ... END
	blockIf                        // IF ... END IF
	blockCaseStmt                  // CASE ... END CASE, as a statement
	blockCaseExpr                  // CASE ... END, in an expression
	blockWhile                     // WHILE ... DO ... END WHILE
	blockLoop                      // LOOP ... END LOOP
	blockRepeat                    // REPEAT ... END REPEAT
)

// The phases of a DECLARE ... HANDLER FOR at a body statement's start,
// whose action is a statement (D-38).
const (
	hdNone      uint8 = iota // not in a handler's head
	hdDeclare                // after DECLARE: CONTINUE, EXIT, or UNDO
	hdAction                 // after the handler's action: HANDLER
	hdHandler                // after HANDLER: FOR
	hdCondition              // at a condition of the list
	hdSQLState               // after SQLSTATE: VALUE or the string
	hdValue                  // after SQLSTATE VALUE: the string
	hdNot                    // after NOT: FOUND
	hdPlus                   // after MariaDB's + of an error code: the number
	hdNext                   // after a condition: a comma, or the action
	hdBad                    // a token after FOR that is no condition or action: a stop
)

// blockWords are the words after END that close each block.
var blockWords = map[uint8]string{
	blockIf: "IF", blockCaseStmt: "CASE", blockWhile: "WHILE", blockLoop: "LOOP", blockRepeat: "REPEAT",
}

// characteristicWords are the words of a routine's characteristics, and
// typeWords those of a function's return type after its first word.
var (
	characteristicWords = map[string]bool{
		"COMMENT": true, "LANGUAGE": true, "SQL": true, "NOT": true, "DETERMINISTIC": true, "CONTAINS": true,
		"NO": true, "READS": true, "MODIFIES": true, "DATA": true, "SECURITY": true, "DEFINER": true, "INVOKER": true,
	}
	typeWords = map[string]bool{
		"UNSIGNED": true, "SIGNED": true, "ZEROFILL": true, "BINARY": true, "ASCII": true, "UNICODE": true,
		"BYTE": true, "PRECISION": true, "VARYING": true, "CHAR": true, "VARCHAR": true,
	}
)

// chunkTok follows a token of a statement without rows under a
// delimiter other than ";". The mysql client sends the bytes up to the
// delimiter as one chunk, and the server runs each statement in it, so
// a top-level ";" followed by more than spaces and comments would hide
// a second statement from the run: it stops. In the body of a trigger,
// a routine, or an event, a ";" inside a compound block is the body's
// (D-38); a body that is no block ends at its first ";", and a
// conditional comment's */ ends the body.
func (r *Reader) chunkTok(t TokenType, raw []byte) error {
	b := &r.body
	switch t {
	case TokDelimiter:
		if hasBody(r.st.Kind) && (len(b.stack) > 0 || b.begin) {
			return stop(reasonBlockOpen)
		}
		return nil
	case TokSpace, TokComment:
		b.at = atNone // F-85: a space or a comment ends the name after @
		return nil
	}
	if r.semi {
		return stop(reasonChunk)
	}
	if !hasBody(r.st.Kind) {
		r.semi = isPunct(t, raw, ';')
		return nil
	}
	if b.name(t, raw) && t == TokWord {
		t = TokName // F-80: a name, like a `quoted` one, never a keyword
	}
	switch {
	case t == TokCondOpen:
		return nil
	case t == TokCondClose:
		b.phase, b.stack = bhEnded, b.stack[:0]
		return nil
	case b.phase == bhEnded:
		r.semi = isPunct(t, raw, ';')
		return nil
	case b.phase != bhBody:
		if isPunct(t, raw, ';') && b.depth == 0 {
			r.semi = true
			return nil
		}
		b.head(r.st.Kind, t, raw)
		return nil
	}
	r.semi = b.bodyTok(t, raw)
	if b.handler == hdBad {
		return stop(reasonHandler)
	}
	return nil
}

// name follows the names after @, @@, and "." (F-80, F-85), and reports
// whether the token is part of one. After a single @, MySQL and MariaDB
// take the run of alnum, ".", "_", and "$" bytes right after it as the
// name, and lex the next token as usual; after @@ or a "." of a
// qualified name, the next word is a name. The lexer stops on a hex or
// bit literal in that run (F-91).
func (b *bodyState) name(t TokenType, raw []byte) bool {
	at, ref := b.at, b.ref
	b.at, b.ref = atNone, false
	dot := isPunct(t, raw, '.')
	switch {
	case at == atStart && isPunct(t, raw, '@'):
		b.ref = true // @@: a system variable's name follows
		return false
	case at != atNone && (t == TokWord || t == TokNumber || dot):
		b.at = atRun
		return true
	case isPunct(t, raw, '@'):
		b.at = atStart
	case dot:
		b.ref = true
	}
	return ref
}

// head follows a token of the head of a trigger, a routine, or an
// event, up to the first token of its body.
func (b *bodyState) head(kind string, t TokenType, raw []byte) {
	word := t == TokWord
	if b.phase == bhStart {
		switch kind {
		case "CREATE TRIGGER":
			b.phase = bhTrigger
		case "CREATE PROCEDURE", "CREATE FUNCTION":
			b.phase = bhParams
		default:
			b.phase = bhEvent
		}
	}
	switch b.phase {
	case bhTrigger:
		if word && isKeyword(raw, "FOR") {
			b.phase = bhFor
		}
	case bhFor, bhEach:
		switch {
		case b.phase == bhFor && word && isKeyword(raw, "EACH"):
			b.phase = bhEach
		case b.phase == bhEach && word && isKeyword(raw, "ROW"):
			b.phase = bhRow
		default:
			b.phase = bhTrigger
		}
	case bhRow:
		if word && isKeyword(raw, "FOLLOWS", "PRECEDES") {
			b.phase = bhOrder
			return
		}
		b.enter(t, raw)
	case bhOrder:
		b.phase, b.start = bhBody, true // the next token starts the body
	case bhParams:
		switch {
		case isPunct(t, raw, '('):
			b.depth++
		case isPunct(t, raw, ')'):
			if b.depth--; b.depth == 0 {
				b.phase = bhChars
				if kind == "CREATE FUNCTION" {
					b.phase = bhReturns
				}
			}
		}
	case bhReturns:
		b.phase = bhChars
		if word && isKeyword(raw, "RETURNS") {
			b.phase = bhType
			return
		}
		b.chars(t, raw)
	case bhType:
		b.phase = bhTypeRest
	case bhTypeRest, bhTypeName, bhCharacter:
		b.typeTok(t, raw)
	case bhChars:
		b.chars(t, raw)
	case bhEvent:
		if !word || !isKeyword(raw, "IF", "NOT", "EXISTS") {
			b.phase = bhEventName
		}
	case bhEventName:
		b.phase = bhEventRest
		if isPunct(t, raw, '.') {
			b.phase = bhEventDot
			return
		}
		b.eventTok(t, raw)
	case bhEventDot:
		b.phase = bhEventRest
	case bhEventRest:
		b.eventTok(t, raw)
	}
}

// typeTok follows a token of a function's return type after its first
// word: its parentheses, its attributes, and its charset and collation.
func (b *bodyState) typeTok(t TokenType, raw []byte) {
	switch {
	case b.phase == bhTypeName:
		b.phase = bhTypeRest
	case b.phase == bhCharacter:
		b.phase = bhTypeRest
		if t == TokWord && isKeyword(raw, "SET") {
			b.phase = bhTypeName
			return
		}
		b.typeTok(t, raw)
	case b.depth > 0 || isPunct(t, raw, '('):
		switch {
		case isPunct(t, raw, '('):
			b.depth++
		case isPunct(t, raw, ')'):
			b.depth--
		}
	case t == TokWord && isKeyword(raw, "CHARSET", "COLLATE"):
		b.phase = bhTypeName
	case t == TokWord && isKeyword(raw, "CHARACTER"):
		b.phase = bhCharacter
	case t == TokWord && typeWords[upper(raw)]:
	default:
		b.phase = bhChars
		b.chars(t, raw)
	}
}

// chars follows a token of a routine's characteristics; the first other
// token starts the body.
func (b *bodyState) chars(t TokenType, raw []byte) {
	if t == TokString || t == TokWord && characteristicWords[upper(raw)] {
		return
	}
	b.enter(t, raw)
}

// eventTok follows a token of an event before its DO, which starts the
// body.
func (b *bodyState) eventTok(t TokenType, raw []byte) {
	switch {
	case isPunct(t, raw, '('):
		b.depth++
	case isPunct(t, raw, ')'):
		b.depth--
	case b.depth == 0 && t == TokWord && isKeyword(raw, "DO"):
		b.phase, b.start = bhBody, true
	}
}

// enter starts the body at its first token.
func (b *bodyState) enter(t TokenType, raw []byte) {
	b.phase, b.start = bhBody, true
	b.bodyTok(t, raw)
}

// bodyTok follows a significant token of a body, and reports whether it
// is a ";" outside every block, which ends the body.
func (b *bodyState) bodyTok(t TokenType, raw []byte) bool {
	word := t == TokWord
	if k := b.swallow; k != 0 {
		b.swallow = 0
		if word && isKeyword(raw, blockWords[k]) {
			return false // END IF and the like
		}
	}
	if b.begin {
		b.begin = false
		if isPunct(t, raw, ':') {
			b.start = true // begin: a label
			return false
		}
		b.stack = append(b.stack, blockBegin)
		b.start, b.atomic = true, 1
	}
	if b.handler != hdNone && b.handlerTok(t, raw) {
		b.start, b.label, b.atomic = false, false, 0
		return false
	}
	at, label, atomic := b.start, b.label, b.atomic
	b.start, b.label, b.atomic = false, false, 0
	top := uint8(0)
	if n := len(b.stack); n > 0 {
		top = b.stack[n-1]
	}
	switch {
	case word && at:
		switch upper(raw) {
		case "BEGIN":
			b.begin = true
		case "IF":
			b.stack = append(b.stack, blockIf)
		case "CASE":
			b.stack = append(b.stack, blockCaseStmt)
		case "WHILE":
			b.stack = append(b.stack, blockWhile)
		case "LOOP":
			b.stack, b.start = append(b.stack, blockLoop), true
		case "REPEAT":
			b.stack, b.start = append(b.stack, blockRepeat), true
		case "ELSE":
			b.start = top == blockIf || top == blockCaseStmt
		case "END":
			b.end()
		case "NOT":
			if atomic == 1 {
				b.start, b.atomic = true, 2
			} else {
				b.label = true
			}
		case "ATOMIC":
			b.start = atomic == 2
		case "DECLARE":
			b.handler = hdDeclare
		default:
			b.label = true
		}
	case t == TokName && at:
		b.label = true // a `quoted` label
	case word:
		switch upper(raw) {
		case "CASE":
			b.stack = append(b.stack, blockCaseExpr)
		case "THEN", "ELSE":
			b.start = top == blockIf || top == blockCaseStmt
		case "DO":
			b.start = top == blockWhile
		case "END":
			b.end()
		}
	case isPunct(t, raw, ':'):
		b.start = label
	case isPunct(t, raw, ';'):
		if len(b.stack) == 0 {
			return true
		}
		b.start = true
	}
	return false
}

// handlerTok follows a token after the DECLARE at a body statement's
// start, and reports whether it belongs to the head of a handler:
// DECLARE {CONTINUE | EXIT | UNDO} HANDLER FOR and its conditions,
// SQLSTATE [VALUE] '…', a condition name, SQLWARNING, NOT FOUND,
// SQLEXCEPTION, or an error code (decimal, 0x hex, or MariaDB's +<code>),
// separated by commas. The first token after the conditions starts the
// handler's action, a statement (D-44): a word (a statement's keyword or
// a label), a `quoted` label, or the ( of a parenthesized SELECT, the
// first tokens of a statement in the MySQL and MariaDB grammars. Before
// FOR, a token that leaves the form ends the head, and is read as before
// (DECLARE of a variable, a cursor, or a condition); after FOR, it sets
// hdBad, which stops the run, as does any other token after a condition.
func (b *bodyState) handlerTok(t TokenType, raw []byte) bool {
	word := t == TokWord
	phase := b.handler
	b.handler = hdNone
	switch phase {
	case hdDeclare:
		if word && isKeyword(raw, "CONTINUE", "EXIT", "UNDO") {
			b.handler = hdAction
		}
	case hdAction:
		if word && isKeyword(raw, "HANDLER") {
			b.handler = hdHandler
		}
	case hdHandler:
		if word && isKeyword(raw, "FOR") {
			b.handler = hdCondition
		}
	case hdCondition:
		switch {
		case word && isKeyword(raw, "SQLSTATE"):
			b.handler = hdSQLState
		case word && isKeyword(raw, "NOT"):
			b.handler = hdNot
		case isPunct(t, raw, '+'):
			b.handler = hdPlus
		case word, t == TokName, t == TokNumber, t == TokHex:
			b.handler = hdNext
		default:
			b.handler = hdBad
		}
	case hdSQLState, hdValue:
		switch {
		case phase == hdSQLState && word && isKeyword(raw, "VALUE"):
			b.handler = hdValue
		case t == TokString:
			b.handler = hdNext
		default:
			b.handler = hdBad
		}
	case hdNot:
		b.handler = hdBad
		if word && isKeyword(raw, "FOUND") {
			b.handler = hdNext
		}
	case hdPlus:
		b.handler = hdBad
		if t == TokNumber {
			b.handler = hdNext
		}
	case hdNext:
		switch {
		case isPunct(t, raw, ','):
			b.handler = hdCondition
			return true
		case word, t == TokName, isPunct(t, raw, '('):
			b.start = true // the action
			return false
		}
		b.handler = hdBad
	}
	return b.handler != hdNone
}

// end closes the innermost block at an END.
func (b *bodyState) end() {
	n := len(b.stack)
	if n == 0 {
		return
	}
	b.swallow = b.stack[n-1]
	b.stack = b.stack[:n-1]
}
