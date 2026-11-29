package dump

// alterState follows an ALTER TABLE, to tell whether it may change the
// number, the order, or the lengths of the table's columns (D-25,
// D-37). It fails closed: a form that it does not know forgets the
// table's columns.
type alterState struct {
	phase     uint8
	table     string
	named     bool // the table's name was read
	qualified bool // db.table
	forget    bool
	renamed   bool // the table may now have a name that the reader does not know
	depth     int
	item      uint8 // what the current item's first word was
	first     bool  // at the first token of an item
}

const (
	altName      uint8 = iota // at the table's name, or IF EXISTS
	altIf                     // after IF: EXISTS
	altAfterName              // after the name: a "." or the first item
	altQualified              // after the "." of db.table
	altItems                  // in the items
)

// The items of an ALTER TABLE, by their first word.
const (
	altItemKeep   uint8 = iota // keeps the columns: a key, a table option
	altItemAdd                 // ADD: a key keeps, a column does not
	altItemDrop                // DROP: a key keeps, a column does not
	altItemRename              // RENAME: an index keeps, a column or the table does not
)

// alterKeepWords start the items that keep the columns as they are: the
// table options, the keys, and the column default (ALTER COLUMN).
var alterKeepWords = map[string]bool{
	"DISABLE": true, "ENABLE": true, "ALTER": true, "AUTO_INCREMENT": true, "ENGINE": true,
	"DEFAULT": true, "CHARSET": true, "CHARACTER": true, "COLLATE": true, "COMMENT": true,
	"CONVERT": true, "ROW_FORMAT": true, "KEY_BLOCK_SIZE": true, "STATS_PERSISTENT": true,
	"STATS_AUTO_RECALC": true, "STATS_SAMPLE_PAGES": true, "PACK_KEYS": true, "CHECKSUM": true,
	"MAX_ROWS": true, "MIN_ROWS": true, "AVG_ROW_LENGTH": true, "DELAY_KEY_WRITE": true,
	"ALGORITHM": true, "LOCK": true, "FORCE": true, "ORDER": true,
}

// keyWords follow ADD or DROP in an item that adds or drops a key or a
// constraint, not a column.
var keyWords = map[string]bool{
	"PRIMARY": true, "KEY": true, "INDEX": true, "UNIQUE": true, "FULLTEXT": true, "SPATIAL": true,
	"CONSTRAINT": true, "FOREIGN": true, "CHECK": true, "PARTITION": true,
}

func (r *Reader) alterTok(t TokenType, raw []byte) {
	a := &r.alt
	switch a.phase {
	case altName:
		if t == TokWord && isKeyword(raw, "IF") {
			// D-37: ALTER TABLE IF EXISTS forgets the table's columns.
			a.phase, a.forget = altIf, true
			return
		}
		a.phase = altAfterName
		if t == TokName || t == TokWord {
			a.table, a.named = nameOf(t, raw), true
			return
		}
		a.forget = true
		return
	case altIf:
		a.phase = altName
		if t != TokWord || !isKeyword(raw, "EXISTS") {
			a.phase = altItems // no name: the table is unknown
		}
		return
	case altAfterName:
		if isPunct(t, raw, '.') {
			a.phase = altQualified
			return
		}
		a.phase, a.first = altItems, true
	case altQualified:
		// db.table: a table of another database, or of this one. Forget
		// the table of this name, which fails closed.
		a.phase = altItems
		a.first = true
		a.qualified = true
		if t == TokName || t == TokWord {
			a.table = nameOf(t, raw)
			return
		}
		a.forget = true
		return
	}
	a.itemTok(t, raw)
}

// itemTok follows a token of the items of an ALTER TABLE.
func (a *alterState) itemTok(t TokenType, raw []byte) {
	if t == TokPunct {
		switch raw[0] {
		case '(':
			a.depth++
		case ')':
			a.depth--
		case ',':
			if a.depth == 0 {
				a.first = true
				return
			}
		}
	}
	word := t == TokWord
	if word && a.depth == 0 && isKeyword(raw, "INVISIBLE", "VISIBLE") {
		a.forget = true // an invisible column leaves the INSERT's values
	}
	if a.first {
		a.first = false
		a.item = altItemKeep
		w := ""
		if word {
			w = upper(raw)
		}
		switch {
		case w == "ADD":
			a.item = altItemAdd
		case w == "DROP":
			a.item = altItemDrop
		case w == "RENAME":
			a.item = altItemRename
		case w == "MODIFY", w == "CHANGE":
			// D-37: a MODIFY or a CHANGE may move the column, rename it,
			// or change its length.
			a.forget = true
		case alterKeepWords[w]:
		default:
			// A form that the reader does not know may also rename the
			// table.
			a.forget, a.renamed = true, true
		}
		return
	}
	switch a.item {
	case altItemAdd, altItemDrop:
		if !word || !keyWords[upper(raw)] {
			a.forget = true // ADD [COLUMN], DROP [COLUMN]
		}
		a.item = altItemKeep
	case altItemRename:
		switch {
		case word && isKeyword(raw, "INDEX", "KEY"):
		case word && isKeyword(raw, "COLUMN"):
			a.forget = true
		default:
			a.forget, a.renamed = true, true // RENAME [TO | AS] name
		}
		a.item = altItemKeep
	}
}

// alterEnd ends an ALTER TABLE at its delimiter.
func (r *Reader) alterEnd() {
	a := &r.alt
	if !a.named {
		r.st.ForgetAll, r.st.NewNames = true, true
		return
	}
	if a.forget || a.phase != altItems {
		r.st.Forget = append(r.st.Forget, a.table)
	}
	r.st.NewNames = a.renamed
	if !a.qualified {
		r.st.Exists = append(r.st.Exists, a.table)
	}
}

// dropState follows a DROP TABLE to read its tables:
// [IF EXISTS] name [, name] ... [RESTRICT | CASCADE].
type dropState struct {
	phase  uint8
	tables []string
	unsure bool
}

const (
	dropStart  uint8 = iota // after TABLE: IF, or a name
	dropIf                  // after IF: EXISTS
	dropName                // at a name
	dropAfter               // after a name: ",", ".", or the end
	dropQual                // after the "." of db.table
	dropOption              // after RESTRICT or CASCADE
)

func (r *Reader) dropTok(t TokenType, raw []byte) {
	d := &r.drp
	name := t == TokName || t == TokWord
	switch d.phase {
	case dropStart:
		if t == TokWord && isKeyword(raw, "IF") {
			d.phase = dropIf
			return
		}
		d.phase = dropName
		r.dropTok(t, raw)
	case dropIf:
		d.phase = dropName
		if t != TokWord || !isKeyword(raw, "EXISTS") {
			d.unsure = true
		}
	case dropName, dropQual:
		if !name {
			d.unsure = true
			return
		}
		if d.phase == dropQual {
			d.tables = d.tables[:len(d.tables)-1]
		}
		d.tables = append(d.tables, nameOf(t, raw))
		d.phase = dropAfter
	case dropAfter:
		switch {
		case isPunct(t, raw, ','):
			d.phase = dropName
		case isPunct(t, raw, '.'):
			d.phase = dropQual
		case t == TokWord && isKeyword(raw, "RESTRICT", "CASCADE"):
			d.phase = dropOption
		default:
			d.unsure = true
		}
	default:
		d.unsure = true
	}
}

// dropEnd ends a DROP TABLE at its delimiter.
func (r *Reader) dropEnd() {
	d := &r.drp
	if d.unsure || len(d.tables) == 0 || d.phase == dropName || d.phase == dropQual {
		r.st.ForgetAll = true
		return
	}
	r.st.Forget = append(r.st.Forget, d.tables...)
}
