// Package anonymize runs one anonymization: it reads the dump's tokens
// from internal/dump, matches each table to its rules through packs,
// asks internal/pseudo for the replacements of the users tables, removes
// the rows of the tables without a rule, counts into internal/report,
// and writes the result through internal/dump.
//
// It holds in memory the head of the current users row (up to its login,
// email, and display name), the column names and lengths of each CREATE TABLE, and the
// report's names and counts, never a statement or a row of a table
// without a rule.
package anonymize

import (
	"errors"
	"fmt"
	"io"
	"os"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/stefanoginella/wanonymizer/internal/dump"
	"github.com/stefanoginella/wanonymizer/internal/pseudo"
	"github.com/stefanoginella/wanonymizer/internal/report"
	"github.com/stefanoginella/wanonymizer/packs"
)

// Options are the settings of one run.
type Options struct {
	Input   string // the FILE, or "" for stdin
	Output  string // the -o FILE, or "" for stdout
	Report  string // the --report FILE, or "" for none
	Prefix  string // the --prefix PREFIX, or "" for every prefix
	Style   pseudo.Style
	Version string // the tool's version, for the report

	// Stop, when it is not nil, delivers the signals that end the run
	// (D-28, D-39). On one, the temporary files go at once, also while
	// the run waits in a read or in a write that a full pipe blocks; the
	// failure line follows on stdout if the output comes free within a
	// short wait; then Stopped is called with the error. The caller's
	// Stopped is expected to exit the process; the outputs stay closed
	// to the run from then on.
	Stop    <-chan os.Signal
	Stopped func(error)
}

// The reasons of the run's own stops: fixed text, never a byte of the
// dump (D-15).
const (
	reasonUnknownColumns = "rows of a table named like a users table whose columns are unknown " +
		"(no column list, and no CREATE TABLE before them, or an ALTER TABLE, a DROP TABLE, " +
		"a USE, or a CREATE TABLE of a table that may exist since)"
	reasonValueCount = "a row whose number of values differs from its CREATE TABLE"
	reasonReplace    = "cannot replace a value of the users row"
	reasonStopped    = "the run was stopped by a signal"
	reasonHeld       = "a users row whose values before its login, email, and display name take more than 64 MiB"
)

// stopWait is how long a signal waits for the output to come free, so
// that it can end stdout in the failure line, before the run ends
// without it (D-39).
const stopWait = time.Second

// maxHeld caps the bytes of a users row that the run holds until its
// login, email, and display name are read (D-24, D-30): far beyond any WordPress row, and a
// bound on memory that does not grow with a plugin's columns.
const maxHeld = 64 << 20

// outputs are the -o or stdout output and the --report file of a run,
// which the run and a stop end once, under one lock: committed, or
// failed (D-02). state tells, without the lock, whether a signal or the
// commit came first.
type outputs struct {
	mu     sync.Mutex
	input  string // the input, as errors name it
	out    *dump.Output
	report *dump.File // nil without --report; set before the watch starts
	ended  bool
	state  atomic.Uint32
}

// The states of a run's outputs.
const (
	stateRunning   uint32 = iota
	stateStopped          // a signal ended the run
	stateFailed           // the run failed on its own
	stateCommitted        // the run saved its outputs
)

// fail runs the failure path once: it ends the output as D-02 says and
// removes the report's temporary file. It returns err.
func (o *outputs) fail(err error) error {
	o.mu.Lock()
	defer o.mu.Unlock()
	o.failLocked()
	return err
}

func (o *outputs) failLocked() {
	if o.ended {
		return
	}
	o.ended = true
	o.state.CompareAndSwap(stateRunning, stateFailed)
	_ = o.out.Fail()
	if o.report != nil {
		_ = o.report.Abort()
	}
}

// watch runs the failure path on a signal of stop, until done is
// closed (D-28, D-39). It removes the temporary files, and a report
// that the commit saved, without waiting for a lock, since a write to a
// full pipe can hold the output's lock for as long as the reader does
// not read. It then waits up to stopWait for the locks, to end stdout
// in the failure line, and calls stopped. Once it has the run's lock it
// keeps it through stopped, so that the run, which may still be
// reading, cannot end the outputs another way.
func (o *outputs) watch(input string, stop <-chan os.Signal, stopped func(error), done <-chan struct{}) {
	select {
	case sig := <-stop:
		if !o.state.CompareAndSwap(stateRunning, stateStopped) {
			return // committed, or failed on its own
		}
		o.out.Discard()
		if o.report != nil {
			o.report.Discard()
		}
		failed := make(chan struct{})
		go func() {
			o.mu.Lock()
			o.failLocked()
			close(failed)
			if stopped == nil {
				o.mu.Unlock()
			}
		}()
		select {
		case <-failed:
		case <-time.After(stopWait):
		}
		if stopped != nil {
			stopped(&dump.Error{Input: input, Reason: reasonStopped, Err: errors.New(sig.String())})
		}
	case <-done:
	}
}

// Run anonymizes the input of opts into its output. On success it saves
// the --report file, if any, then the output, and then writes the text
// report to stderr. On failure it returns the error, ends the output as
// D-02 says, and leaves no -o or --report file. The error's text names
// the input or the output, and holds no value of the dump.
func Run(opts Options, stdin io.Reader, stdout, stderr io.Writer, random io.Reader) error {
	input := dump.InputName(opts.Input)
	out, err := dump.CreateOutput(opts.Output, input, stdout)
	if err != nil {
		return err
	}
	o := &outputs{input: input, out: out}
	if opts.Report != "" {
		// Before the watch starts, which reads o.report without the lock;
		// a signal until then waits in its channel.
		if o.report, err = dump.CreateFile(opts.Report, input); err != nil {
			return o.fail(err)
		}
	}
	if opts.Stop != nil {
		done := make(chan struct{})
		defer close(done)
		go o.watch(input, opts.Stop, opts.Stopped, done)
	}
	in, err := dump.OpenInput(opts.Input, stdin)
	if err != nil {
		return o.fail(err)
	}
	defer func() { _ = in.Close() }()
	gen, err := pseudo.New(random, opts.Style)
	if err != nil {
		return o.fail(err)
	}
	pack, err := packs.Core()
	if err != nil {
		return o.fail(err)
	}

	r := &run{
		input:   in.Name,
		prefix:  opts.Prefix,
		rd:      dump.NewReader(in, in.Name),
		out:     out,
		gen:     gen,
		pack:    pack,
		rep:     report.New(opts.Version, styleName(opts.Style)),
		tables:  map[string][]column{},
		present: map[string]bool{},
		absent:  map[string]bool{},
	}
	if err := r.stream(); err != nil {
		return o.fail(err)
	}
	if err := o.commit(r.rep); err != nil {
		return err
	}
	// D-28: the run is committed; a text report that stderr cannot take
	// does not change its outcome.
	_ = r.rep.WriteText(stderr)
	return nil
}

// commit ends a run that succeeded. D-29: the report first, so that a
// report that cannot be saved fails the run before the dump looks
// complete; a dump that cannot be saved takes the saved report with it.
func (o *outputs) commit(rep *report.Report) error {
	o.mu.Lock()
	defer o.mu.Unlock()
	stoppedErr := &dump.WriteError{Input: o.input, Output: o.out.Name, Reason: reasonStopped, Err: os.ErrClosed}
	if o.ended || o.state.Load() != stateRunning {
		o.failLocked()
		return stoppedErr
	}
	if o.report != nil {
		if err := rep.WriteJSON(o.report); err != nil {
			o.failLocked()
			return err
		}
		if err := o.report.Commit(); err != nil {
			o.failLocked()
			return err
		}
	}
	if err := o.out.Commit(); err != nil {
		if o.report != nil {
			_ = o.report.Remove()
		}
		o.failLocked()
		return err
	}
	if !o.state.CompareAndSwap(stateRunning, stateCommitted) {
		// A signal came during the commit, and the watch removed what it
		// found: remove what the commit saved since.
		o.out.Discard()
		if o.report != nil {
			_ = o.report.Remove()
		}
		o.failLocked()
		return stoppedErr
	}
	o.ended = true
	return nil
}

func styleName(s pseudo.Style) string {
	if s == pseudo.Synthetic {
		return "synthetic"
	}
	return "realistic"
}

// column is a column of a table: its name and declared length, and in a
// users INSERT the rule of its values.
type column struct {
	name   string
	length int
	rule   packs.Rule // "" for a column that no rule names (D-09)
}

// mode is what the run does with the tokens of the current statement.
type mode uint8

const (
	modeCopy  mode = iota // every token as it is
	modeDrop              // the INSERT of a table without a rule: no token (D-16)
	modeUsers             // the INSERT of a users table: its rows rewritten
)

type run struct {
	input  string
	prefix string
	rd     *dump.Reader
	out    *dump.Output
	gen    *pseudo.Generator
	pack   *packs.Pack
	rep    *report.Report

	// What the run knows of the tables of the current database (D-37),
	// by name in lower case: the columns of each CREATE TABLE so far,
	// the tables known to exist, and those known not to exist since a
	// DROP TABLE. A table in neither set may exist: the database may
	// hold tables that the dump does not create.
	tables  map[string][]column
	present map[string]bool
	absent  map[string]bool

	// The tables that a CREATE TABLE declared, named like a users table,
	// whose columns are unknown: listed at the end when no INSERT listed
	// them (D-21).
	unlisted []string

	// The current statement.
	stmt *dump.Statement
	mode mode
	rows int // the rows of the current INSERT

	// The current users INSERT.
	cols     []column // by value position
	identity bool     // a rule needs the row's replacement
	idCols   int      // the columns of the login, the email, and the display name
	lengths  pseudo.Lengths
	password []byte

	// The current users row.
	row usersRow
}

// usersRow is a users row whose replacement is not known yet: its tokens
// are held, with their raw bytes in arena, until its login, email, and
// display name are read.
type usersRow struct {
	resolved bool
	seen     int // the login, email, and display name columns read so far
	values   int // the values read so far
	orig     pseudo.Original
	user     pseudo.User
	toks     []heldToken
	arena    []byte
}

type heldToken struct {
	typ        dump.TokenType
	col        int
	start, end int
}

// stream copies the input to the output, token by token.
func (r *run) stream() error {
	for {
		tok, err := r.rd.Next()
		if errors.Is(err, io.EOF) {
			for _, name := range r.unlisted {
				if !r.rep.Listed(name) {
					r.rep.TableWithoutRule(name)
				}
			}
			return nil
		}
		if err != nil {
			return err
		}
		if tok.Stmt != r.stmt {
			if err := r.start(tok.Stmt); err != nil {
				return err
			}
		}
		if err := r.token(tok); err != nil {
			return err
		}
		if tok.Type == dump.TokDelimiter && tok.Stmt != nil {
			r.end(tok.Stmt)
		}
	}
}

// start begins the statement st, or the tokens between statements when
// st is nil.
func (r *run) start(st *dump.Statement) error {
	r.stmt, r.mode, r.rows = st, modeCopy, 0
	if st == nil || st.Class != dump.ClassInsert {
		return nil
	}
	defs, haveDefs := r.tables[strings.ToLower(st.Table)]
	names := st.Columns
	if haveDefs {
		names = namesOf(defs)
	}
	table, match := r.pack.Match(st.Table, r.prefix, names)
	switch match {
	case packs.ColumnsUnknown:
		return r.stop(reasonUnknownColumns, nil)
	case packs.NoRule:
		r.mode = modeDrop
		r.rep.TableWithoutRule(st.Table)
		return nil
	}
	r.mode = modeUsers
	r.usersInsert(st, table, defs)
	return nil
}

// usersInsert sets the rules of the values of a users INSERT: each value
// maps to its column through the INSERT's column list, else through the
// CREATE TABLE's order, and takes its declared length from the CREATE
// TABLE.
func (r *run) usersInsert(st *dump.Statement, table *packs.Table, defs []column) {
	lengths := make(map[string]int, len(defs))
	for _, d := range defs {
		lengths[strings.ToLower(d.name)] = d.length
	}
	names := st.Columns
	if names == nil {
		names = namesOf(defs)
	}
	r.cols = r.cols[:0]
	r.identity, r.idCols, r.lengths = false, 0, pseudo.Lengths{}
	r.password = []byte(pseudo.Password)
	r.rep.UsersTable(st.Table)
	for _, name := range names {
		rule, _ := table.Rule(name)
		c := column{name: name, length: lengths[strings.ToLower(name)], rule: rule}
		r.cols = append(r.cols, c)
		r.rep.Column(st.Table, name, classOf(rule))
		switch rule {
		case packs.Login:
			r.lengths.Login = c.length
			r.idCols++
		case packs.Email:
			r.lengths.Email = c.length
			r.idCols++
		case packs.Slug:
			r.lengths.Slug = c.length
		case packs.URL:
			r.lengths.URL = c.length
		case packs.DisplayName:
			r.lengths.DisplayName = c.length
			r.idCols++
		case packs.Password:
			if c.length > 0 && c.length < len(r.password) {
				r.password = r.password[:c.length]
			}
		}
		switch rule {
		case packs.Login, packs.Email, packs.Slug, packs.URL, packs.DisplayName:
			r.identity = true
		}
	}
}

// end ends the statement st at its delimiter.
func (r *run) end(st *dump.Statement) {
	switch {
	case st.Class == dump.ClassCreateTable:
		r.createTable(st)
	case r.mode == modeDrop:
		r.rep.RowsRemoved(st.Table, r.rows)
	case r.mode == modeUsers:
		r.rep.Rows(st.Table, r.rows)
	}
	if st.Class == dump.ClassInsert {
		r.exists(st.Table)
	}
	r.forget(st)
	r.stmt, r.mode, r.rows = nil, modeCopy, 0
}

// exists records that the table name exists in the current database.
func (r *run) exists(name string) {
	key := strings.ToLower(name)
	r.present[key] = true
	delete(r.absent, key)
}

// forget follows what st changes in the run's table knowledge (D-25,
// D-37): it drops the known columns of the tables that st may change in
// number, order, or length, so that a later INSERT without a column
// list into one of them stops as columns unknown, and follows which
// tables exist. A USE forgets every table. Table names compare without
// case, which fails closed where the server compares with it.
func (r *run) forget(st *dump.Statement) {
	if st.UseDatabase {
		clear(r.tables)
		clear(r.present)
		clear(r.absent)
		return
	}
	if st.ForgetAll {
		clear(r.tables)
	}
	for _, name := range st.Forget {
		delete(r.tables, strings.ToLower(name))
	}
	for _, name := range st.Drop {
		key := strings.ToLower(name)
		delete(r.present, key)
		r.absent[key] = true
	}
	if st.NewNames {
		clear(r.absent)
	}
	for _, name := range st.Exists {
		r.exists(name)
	}
}

// createTable keeps the columns of a CREATE TABLE and lists the table in
// the report (D-21). A CREATE TABLE ... LIKE copies the known columns of
// its source. The columns are unknown when the server may not use them
// (D-37): a CREATE TABLE IF NOT EXISTS of a table that is not known to
// be absent may leave an earlier table in place, and a CREATE TABLE of
// a table known to exist fails.
func (r *run) createTable(st *dump.Statement) {
	key := strings.ToLower(st.Table)
	var defs []column
	known := false
	switch {
	case st.Like:
		if src, ok := r.tables[strings.ToLower(st.LikeTable)]; ok && st.LikeTable != "" {
			defs, known = append([]column(nil), src...), true
		}
	case len(st.Defs) > 0:
		defs, known = make([]column, len(st.Defs)), true
		for i, d := range st.Defs {
			defs[i] = column{name: d.Name, length: d.Length}
		}
	}
	if st.IfNotExists && !r.absent[key] || !st.IfNotExists && r.present[key] {
		known = false
	}
	r.exists(st.Table)
	if !known {
		delete(r.tables, key)
		if _, match := r.pack.Match(st.Table, r.prefix, nil); match == packs.ColumnsUnknown {
			// Named like a users table: its rows would stop the run, so
			// it is listed at the end, as a table without a rule, unless
			// an INSERT with a column list matched it first.
			r.unlisted = append(r.unlisted, st.Table)
			return
		}
		r.rep.TableWithoutRule(st.Table)
		return
	}
	r.tables[key] = defs
	table, match := r.pack.Match(st.Table, r.prefix, namesOf(defs))
	switch match {
	case packs.Matched:
		r.rep.UsersTable(st.Table)
		for _, d := range defs {
			rule, _ := table.Rule(d.name)
			r.rep.Column(st.Table, d.name, classOf(rule))
		}
	case packs.NoRule:
		r.rep.TableWithoutRule(st.Table)
	}
}

func classOf(rule packs.Rule) report.Class {
	switch rule {
	case "":
		return report.NotChecked
	case packs.Keep:
		return report.Kept
	case packs.Empty:
		return report.Emptied
	}
	return report.Replaced
}

func namesOf(cols []column) []string {
	names := make([]string, len(cols))
	for i, c := range cols {
		names[i] = c.name
	}
	return names
}

// token handles one token of the current statement.
func (r *run) token(tok dump.Token) error {
	switch r.mode {
	case modeDrop:
		if tok.Type == dump.TokRowClose {
			r.rows++
		}
		return nil
	case modeUsers:
		if tok.Row >= 0 {
			return r.rowToken(tok)
		}
	}
	return r.out.WriteToken(tok)
}

// rowToken handles a token of a users row, from its ( through its ).
func (r *run) rowToken(tok dump.Token) error {
	row := &r.row
	switch {
	case tok.Type == dump.TokRowOpen:
		row.resolved, row.seen, row.values = false, 0, 0
		row.orig, row.user = pseudo.Original{}, pseudo.User{}
		row.toks, row.arena = row.toks[:0], row.arena[:0]
		if !r.identity || r.idCols == 0 {
			if err := r.resolve(); err != nil {
				return err
			}
		}
	case tok.Column >= 0:
		if tok.Column >= len(r.cols) {
			return r.stop(reasonValueCount, nil)
		}
		row.values = tok.Column + 1
		if !row.resolved {
			return r.hold(tok)
		}
		return r.value(tok, r.cols[tok.Column])
	case tok.Type == dump.TokRowClose:
		if row.values != len(r.cols) {
			return r.stop(reasonValueCount, nil)
		}
		if !row.resolved {
			if err := r.resolve(); err != nil {
				return err
			}
		}
		r.rows++
	}
	if !row.resolved {
		return r.hold(tok)
	}
	return r.out.WriteToken(tok)
}

// hold keeps a token of a row whose replacement is not known yet, and
// takes the original login, email, and display name from their values;
// the display name only so that the row never gets it back (D-30). Once
// all are read, the row is resolved.
func (r *run) hold(tok dump.Token) error {
	row := &r.row
	if len(row.arena)+len(tok.Raw) > maxHeld {
		return r.stop(reasonHeld, nil)
	}
	start := len(row.arena)
	row.arena = append(row.arena, tok.Raw...)
	row.toks = append(row.toks, heldToken{typ: tok.Type, col: tok.Column, start: start, end: len(row.arena)})
	if tok.Column < 0 {
		return nil
	}
	switch r.cols[tok.Column].rule {
	case packs.Login:
		row.orig.Login = string(tok.Decode())
	case packs.Email:
		row.orig.Email = string(tok.Decode())
	case packs.DisplayName:
		row.orig.DisplayName = string(tok.Decode())
	default:
		return nil
	}
	if row.seen++; row.seen == r.idCols {
		return r.resolve()
	}
	return nil
}

// resolve gets the row's replacement and writes the tokens held so far.
func (r *run) resolve() error {
	row := &r.row
	row.resolved = true
	if r.identity {
		u, err := r.gen.User(row.orig, r.lengths)
		if err != nil {
			return r.stop(reasonReplace, err)
		}
		row.user = u
	}
	for _, h := range row.toks {
		tok := dump.Token{Type: h.typ, Raw: row.arena[h.start:h.end], Row: 0, Column: h.col}
		var err error
		if h.col >= 0 {
			err = r.value(tok, r.cols[h.col])
		} else {
			err = r.out.WriteToken(tok)
		}
		if err != nil {
			return err
		}
	}
	row.toks, row.arena = row.toks[:0], row.arena[:0]
	return nil
}

// value writes a value of a users row by the rule of its column (D-10):
// an empty or NULL value, and each value of a kept column or of a column
// that no rule names (D-09), as it is; every other value as its
// replacement.
func (r *run) value(tok dump.Token, c column) error {
	if c.rule == "" || c.rule == packs.Keep || tok.Type == dump.TokNull {
		return r.out.WriteToken(tok)
	}
	if tok.Empty() {
		return r.out.WriteToken(tok)
	}
	u := &r.row.user
	var v string
	switch c.rule {
	case packs.Empty:
	case packs.Login:
		v = u.Login
	case packs.Slug:
		v = u.Slug
	case packs.Email:
		v = u.Email
	case packs.URL:
		v = u.URL
	case packs.DisplayName:
		v = u.DisplayName
	case packs.Password:
		return r.out.WriteValue(r.password)
	default:
		// A rule that the run does not know: stop rather than copy the
		// value.
		return r.stop(reasonReplace, fmt.Errorf("column %s: unknown rule %q", c.name, c.rule))
	}
	return r.out.WriteValue([]byte(v))
}

// stop returns the error of the current statement: its input, line, and
// kind, and the reason, which is fixed text.
func (r *run) stop(reason string, err error) error {
	e := &dump.Error{Input: r.input, Reason: reason, Err: err}
	if r.stmt != nil {
		e.Line, e.Kind = r.stmt.Line, r.stmt.Kind
	}
	return e
}
