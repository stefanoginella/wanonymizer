package dump

import (
	"runtime/debug"
	"slices"
	"strings"
)

// A Row is one row of a table with rules, and only valid until Change returns.
// A column is given by its place in the columns that Rules got.
type Row struct {
	reader  *reader
	table   *table
	places  []int // of the cell of each column, or -1
	cells   []cell
	removed bool
	err     error
}

// Value returns the text of a cell as it is in the dump, without the quotes
// and escapes of SQL. It returns false for NULL, and for a column that the
// INSERT does not name. The run stops when the value is not known: Adminer
// writes a bit, a place on a map, and a vector as a call.
func (r *Row) Value(column int) (value string, ok bool) {
	c := r.cell(column)
	if c == nil || c.form == formNull {
		return "", false
	}
	if c.form == formCall {
		r.err = errUnknown
		return "", false
	}
	if !c.read {
		c.read, c.value = true, c.valueIn(r.reader.held)
	}
	return c.value, true
}

// Set gives a cell a new value. A cell keeps its bytes when the value is the
// same, and when Value returns false for it. Value still returns the old one.
func (r *Row) Set(column int, value string) {
	if old, ok := r.Value(column); ok {
		c := r.cell(column)
		c.changed, c.newValue = value != old, value
	}
}

// Remove leaves the row out of the output.
func (r *Row) Remove() { r.removed = true }

// OneByte reports whether each byte that the database holds for a cell is one
// character in the dump. The column then has a character set such as latin1,
// and the dump is UTF-8, in which the same character can have more bytes. So
// a length inside the value that counts bytes counts characters here.
func (r *Row) OneByte(column int) bool {
	c := r.cell(column)
	if c == nil || !oneByteCharsets[r.table.columns[column].charset] {
		return false
	}
	charset := c.charset
	if charset == "" {
		charset = r.reader.client
	}
	return strings.HasPrefix(charset, "utf8")
}

func (r *Row) cell(column int) *cell {
	if r.places[column] < 0 {
		return nil
	}
	return &r.cells[r.places[column]]
}

// insert reads the rest of an INSERT or REPLACE. It leaves out a statement
// that loses all its rows, with its line end.
func (r *reader) insert() {
	next := r.token()
	for _, option := range []string{"DELAYED", "IGNORE"} {
		if next.is(option) {
			next = r.token()
		}
	}
	if !next.is("INTO") {
		r.stop(errUnknown)
	}
	into := r.tables[r.object(token{word, "table"})]
	if into == nil {
		r.stop(errNoTable)
	}
	var names []string
	width := into.width
	if next = r.token(); next.is("(") {
		names = r.columnList(into.width)
		width, next = len(names), r.token()
	}
	if !next.is("VALUES") {
		r.stop(errUnknown)
	}
	r.keep = false
	if into.rules == nil {
		next = r.passRows(into, width)
	} else {
		next = r.changeRows(&Row{reader: r, table: into, places: r.placesOf(into, names), cells: make([]cell, width)})
	}
	r.keep, r.size = true, 0
	if next.is("ON") {
		next = r.onDuplicateKey()
	}
	if next.kind != end {
		r.stop(errUnknown)
	}
	if r.to == toNowhere {
		for _, lineEnd := range []string{"\r\n", "\n"} {
			if r.has(lineEnd) {
				r.pass(len(lineEnd))
				break
			}
		}
	}
}

// columnList reads the columns that an INSERT names.
func (r *reader) columnList(most int) []string {
	var names []string
	for {
		if names = append(names, r.name()); len(names) > most {
			r.stop(errUnknown)
		}
		if next := r.token(); next.is(")") {
			return names
		} else if !next.is(",") {
			r.stop(errUnknown)
		}
	}
}

// placesOf finds the cell of each column in the rows of an INSERT. Without
// names, the cells have the order of the columns.
func (r *reader) placesOf(into *table, names []string) []int {
	places := make([]int, len(into.columns))
	for i := range places {
		places[i] = i
		if names != nil {
			places[i] = -1
		}
	}
	for at, column := range names {
		i := slices.IndexFunc(into.columns, func(c Column) bool { return strings.EqualFold(c.Name, column) })
		// A second cell for the same column would stay as it is.
		if i < 0 || places[i] >= 0 {
			r.stop(errUnknown)
		}
		places[i] = at
	}
	for _, column := range into.rules.Needs {
		if places[column] < 0 {
			r.stop(errNoKey)
		}
	}
	return places
}

// onDuplicateKey reads the parts column = VALUES(column), and returns the
// token after them. Another value could be a personal one.
func (r *reader) onDuplicateKey() token {
	r.want("DUPLICATE", "KEY", "UPDATE")
	for {
		column := r.name()
		r.want("=", "VALUES", "(")
		if !strings.EqualFold(r.name(), column) {
			r.stop(errUnknown)
		}
		r.want(")")
		if next := r.token(); !next.is(",") {
			return next
		}
	}
}

// passRows reads the rows of a table without a rule, and returns the token
// after them. It keeps no row in memory. The rows go to the output only in a
// run without rules.
func (r *reader) passRows(into *table, width int) token {
	object := &r.report.Objects[into.place]
	if r.rules != nil {
		r.to, r.held = toNowhere, r.held[:0]
	}
	for {
		r.row(width, nil)
		object.Rows++
		if r.rules != nil {
			object.Removed++
		}
		if next := r.token(); !next.is(",") {
			return next
		}
	}
}

// changeRows gives each row to the rules of its table, and writes the rows
// that stay. It returns the token after them. The start of the INSERT waits
// for the first row that stays, and a comma goes with the row behind it.
func (r *reader) changeRows(row *Row) token {
	object := &r.report.Objects[row.table.place]
	r.gaps()
	inComment := r.conditional
	before, written := len(r.held), false
	for {
		r.row(len(row.cells), row)
		if object.Rows++; row.removed {
			object.Removed++
		} else {
			written = true
		}
		// A comment that holds only a part of the rows would lose one end.
		if r.conditional != inComment {
			r.stop(errUnknown)
		}
		if written {
			before = 0
		}
		r.held = r.held[:before]
		next := r.token()
		if !next.is(",") {
			if written {
				r.release()
			} else {
				r.to, r.held = toNowhere, r.held[:0]
			}
			return next
		}
		r.gaps()
		if r.conditional != inComment {
			r.stop(errUnknown)
		}
		if !written {
			r.held = r.held[:before]
		}
	}
}

// row reads one row, and passes it to the rules if there are some. An error
// in it names the line of the row.
func (r *reader) row(width int, row *Row) {
	statement := r.at
	r.gaps()
	if r.peek() == '(' {
		r.at = r.line
	}
	r.want("(")
	for i := 0; r.depth > 0; i++ {
		r.gaps()
		if i == width || r.next() == ')' {
			r.stop(errRow)
		}
		if c := r.cell(); row != nil {
			row.cells[i] = c
		}
		switch t := r.token(); {
		case t.is(")") && i < width-1:
			r.stop(errRow)
		case !t.is(")", ","):
			r.stop(errUnknown)
		}
	}
	if row != nil {
		r.change(row)
	}
	r.at = statement
}

// change calls the rules for a row, and writes all held bytes when the row
// stays. Only the cells with a new value are different.
func (r *reader) change(row *Row) {
	if len(r.held) > largeRow { // The garbage of an earlier large row can be 400 MB.
		debug.FreeOSMemory()
	}
	row.removed, row.err = false, nil
	if err := row.table.rules.Change(row); err != nil {
		r.stop(err)
	}
	if row.err != nil {
		r.stop(row.err)
	}
	if row.removed {
		return
	}
	at := 0
	for i := range row.cells {
		c := &row.cells[i]
		if !c.changed {
			continue
		}
		r.write(r.held[at:c.start])
		if c.charset != "" { // The bytes of the new value have it too.
			r.write([]byte("_" + c.charset + " "))
		}
		r.write([]byte{'\''})
		if _, err := escapes.WriteString(r.out, c.newValue); err != nil {
			panic(stopped{err})
		}
		r.write([]byte{'\''})
		at = c.end
	}
	r.write(r.held[at:])
}

var escapes = strings.NewReplacer(`\`, `\\`, `'`, `\'`, "\x00", `\0`, "\n", `\n`, "\r", `\r`, "\x1a", `\Z`)
