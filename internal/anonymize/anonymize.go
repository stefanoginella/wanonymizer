// Package anonymize runs one anonymization: it reads the dump's tokens
// from internal/dump, matches each table to its rules through packs,
// asks internal/pseudo for the replacements, rewrites the fields of
// serialized values through internal/rewrite, removes the rows of keys
// that a rule removes, sweeps through internal/sweep every string value
// that leaves the run without a rule or that a rule keeps (M-004 D-01),
// counts into internal/report, and writes the result through
// internal/dump.
//
// The sweep checks the rows of the tables without a rule and of the keys
// without a rule, which stay, the columns that no rule names, and the
// values that a rule keeps: each string as text, or each string inside
// it when WordPress reads it as serialized or it reads as JSON. A value
// that looks serialized and cannot be read whole is emptied (D-09). The
// sweep knows the login, email, display name, and URL of each user of a
// users table, and their replacements (D-03), from the first pass.
//
// The input is a regular file (M-011: internal/dump refuses any other),
// and a first pass reads it before the run with the same reader and
// stops at nothing but the rows of the users tables (M-003 D-09). It
// asks internal/pseudo for each users row in dump order, as the run
// will, and keeps per users table the new display name and login of
// each user ID, so that the first and last names, nicknames, and names
// of a row whose table names its user column follow that user's new
// names, also when the dump writes them before the users table. It also reads the shop's location rules (the rows of
// the tables with a locations key), each order's customer, and each
// user's original account name (M-005, shop.go), so that the city and
// postcode rules match the shop's tax and shipping rules (address.go)
// and a billing or shipping name equal to the customer's account name
// takes the customer's new name; and the PRIMARY KEY and UNIQUE keys that
// an ALTER TABLE adds to a table, often after its rows, as phpMyAdmin
// writes them, so that the run knows them from the table's CREATE TABLE
// on (Q-016).
//
// It holds in memory the head of the current row (up to the values that
// its rules need: its when columns, its key, its user ID, and the login,
// email, display name, and URL of a users row), the tokens of an
// INSERT of keys before its first kept row and between two rows, the
// column names and lengths of each CREATE TABLE, the numbers of the columns
// of the keys that an ALTER TABLE adds to a table with rows, the new display name
// and login of each user of the first pass, the values of the known
// users of the sweep and their replacements, the location rows, order
// links, and account names of the shop, the output of a key set whose
// city or postcode waits for its country, bounded in bytes (address.go),
// the tokens of an INSERT that it reads ahead for the sweep's workers,
// bounded in bytes (ahead.go), and the report's names and counts, never
// a statement or a whole table.
package anonymize

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"math"
	"os"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/stefanoginella/wanonymizer/internal/always"
	"github.com/stefanoginella/wanonymizer/internal/config"
	"github.com/stefanoginella/wanonymizer/internal/dump"
	"github.com/stefanoginella/wanonymizer/internal/forms"
	"github.com/stefanoginella/wanonymizer/internal/pseudo"
	"github.com/stefanoginella/wanonymizer/internal/report"
	"github.com/stefanoginella/wanonymizer/internal/rewrite"
	"github.com/stefanoginella/wanonymizer/internal/sweep"
	"github.com/stefanoginella/wanonymizer/internal/wcloc"
	"github.com/stefanoginella/wanonymizer/packs"
)

// Options are the settings of one run.
type Options struct {
	Input   string // the FILE, a regular file
	Output  string // the -o FILE, or "" for stdout
	Report  string // the --report FILE, or "" for none
	Prefix  string // the --prefix PREFIX, or "" for every prefix
	Style   pseudo.Style
	Locale  pseudo.Locale // the --locale of the realistic names (M-010); "" is en
	Version string        // the tool's version, for the report
	// Strict: what no rule names leaves the output (M-004 D-02): the rows
	// of the tables and keys without a rule are removed, and the strings
	// of the columns that no rule names are emptied. The values with a
	// rule are still swept.
	Strict bool
	// Pack is the rules of the run; nil for the config's pack, else the
	// built-in packs (packs.Builtin).
	Pack *packs.Pack
	// Config is the project config of --config (M-006), nil for none: its
	// pack, the built-in rules that it replaced, the files read, and the
	// always and never lists of its local file.
	Config *config.Config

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
	reasonUnknownColumns = "rows of a table named like a table of the rules whose columns are unknown " +
		"(no column list, and no CREATE TABLE before them, or an ALTER TABLE, a DROP TABLE, " +
		"a USE, or a CREATE TABLE of a table that may exist since)"
	reasonValueCount = "a row whose number of values differs from its CREATE TABLE"
	reasonReplace    = "cannot replace a value of the users row"
	reasonReplaceRow = "cannot replace a value of the row"
	// M-003: the rule of a value of a table of keys comes from its key.
	reasonKeylessValue = "an INSERT into a table of keys whose column list names the value column but not the key column"
	reasonStopped      = "the run was stopped by a signal"
	reasonHeld         = "a users row whose values before its login, email, and display name take more than 64 MiB"
	reasonHeldRow      = "a row whose values before the ones that its rules need take more than 64 MiB"
	reasonHeldInsert   = "an INSERT whose bytes outside its rows, before a row that stays, take more than 64 MiB"

	// F-81: a value maps to its rule through its column's name.
	reasonTwiceColumn = "an INSERT into a table of the rules whose column list, or CREATE TABLE when it has none, names one column twice"

	// M-005 D-42: the rows of a shop's location rules link by their
	// columns.
	reasonLocationColumn = "an INSERT into a table of a shop's tax or shipping rules whose column list leaves out a column that the rules read"

	// Q-003 D-03: with --strict, a key column that no rule names gets a
	// filler per value.
	reasonKeyFiller = "with --strict, a value of a PRIMARY KEY or UNIQUE column that no rule names needs a filler of its own, " +
		"and the column has no room for one"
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
// the input or the output, and holds no value of the dump. It reads no
// stdin: the input is the FILE of opts, a regular file, and an input
// that is not one fails as an open error (M-011); the reader in the
// second place is not used.
func Run(opts Options, _ io.Reader, stdout, stderr io.Writer, random io.Reader) error {
	input := opts.Input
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
	in, err := dump.OpenInput(opts.Input)
	if err != nil {
		return o.fail(err)
	}
	defer func() { _ = in.Close() }()
	locale := opts.Locale
	if locale == "" {
		locale = pseudo.LocaleEN
	}
	gen, err := pseudo.New(random, opts.Style, locale)
	if err != nil {
		return o.fail(err)
	}
	pack := opts.Pack
	if pack == nil && opts.Config != nil {
		pack = opts.Config.Pack
	}
	if pack == nil {
		if pack, err = packs.Builtin(); err != nil {
			return o.fail(err)
		}
	}

	sw := sweep.New(gen)
	if opts.Config != nil {
		sw.Never(opts.Config.Never)
	}
	sh := newShop()
	fs := newFormsState(pack.FormPostTypes())
	added := &addedKeys{}
	// The first pass reads the file that the run opened, at an offset of
	// its own, never the path again (M-011).
	again, err := in.Again()
	if err != nil {
		return o.fail(err)
	}
	users, firstStop, firstErr := firstPass(opts, again, gen, sw, pack, sh, fs, added)
	rep := report.New(opts.Version, styleName(opts.Style))
	rep.Packs(pack.Names()...)
	if opts.Strict {
		rep.Strict()
	}
	if c := opts.Config; c != nil {
		rep.Config(c.Files()...)
		for _, o := range c.Overrides {
			rep.ConfigOverride(o.Suffix, o.What)
		}
	}
	r := newRun(opts, in, out, gen, sw, pack, rep)
	r.users, r.shop, r.forms, r.added = users, sh, fs, added
	r.firstErr, r.firstStop = firstErr, firstStop
	if opts.Config != nil {
		r.always = always.New(opts.Config.Always, gen.Always)
	}
	if r.always != nil {
		rep.AlwaysList()
	}
	if r.names != nil {
		// The names of the dump and the config that the report prints
		// hold no entry of either list, whole word or not, nor a filler
		// (M-006 AC-07, Q-006 AC-02).
		rep.Names(r.names.Name)
	}
	if err := r.stream(); err != nil {
		return o.fail(err)
	}
	if opts.Config != nil {
		r.rep.AlwaysReplaced(r.alwaysN)
		r.rep.NeverKept(r.neverN)
	}
	if firstErr != nil {
		// The run reads what the first pass read, and stops at the first
		// pass's error or before it (stream), with the output of M-002 up
		// to there; it fails here on an error of the first pass at the end
		// of the input, or on a file that changed in between.
		return o.fail(firstErr)
	}
	if err := o.commit(r.rep); err != nil {
		return err
	}
	// D-28: the run is committed; a text report that stderr cannot take
	// does not change its outcome.
	_ = r.rep.WriteText(stderr)
	return nil
}

// newRun returns a run of opts over the input in.
func newRun(opts Options, in *dump.Input, out *dump.Output, gen *pseudo.Generator, sw *sweep.Sweeper,
	pack *packs.Pack, rep *report.Report) *run {
	return &run{
		input:     in.Name,
		prefix:    opts.Prefix,
		strict:    opts.Strict,
		rd:        dump.NewReader(in, in.Name),
		out:       out,
		gen:       gen,
		sw:        sw,
		pack:      pack,
		rep:       rep,
		tables:    map[string][]column{},
		present:   map[string]bool{},
		absent:    map[string]bool{},
		forms:     newFormsState(pack.FormPostTypes()),
		firstStop: -1,
		names:     configNames(opts.Config),
	}
}

// configNames returns the masker of the entries of the always and never
// lists of c in names, nil for none or for no config.
func configNames(c *config.Config) *always.Names {
	if c == nil {
		return nil
	}
	return always.NewNames(slices.Concat(c.Always, c.Never))
}

// firstPass reads in, the run's input file from its first byte, once
// before the run (M-003 D-09), and closes it: with the run's reader,
// table knowledge, and matcher, it asks gen for the replacement of each
// users row in dump order, as the run will, so that the run gets the
// same replacements from gen's memo, and
// keeps per users table the new display name and login of each user ID,
// and gives sw the values of each user (D-03). It also reads into sh the
// rows of the locations tables, each order's customer, and each user's
// account name (M-005); and into fs the form definitions and the
// entries' submitters (M-008); and into added the keys that each ALTER
// TABLE adds (Q-016). It writes nothing
// and its report is dropped. On an error it returns the users so far with
// it, and the count of tokens read when it stopped, -1 when it stopped at
// the end of the input: the run, which reads the same tokens, stops at
// that count or before it. The file is only read.
func firstPass(opts Options, in *dump.Input, gen *pseudo.Generator, sw *sweep.Sweeper, pack *packs.Pack, sh *shop,
	fs *formsState, added *addedKeys) (userTables, int, error) {
	defer func() { _ = in.Close() }()
	r := newRun(opts, in, nil, gen, sw, pack, report.New(opts.Version, styleName(opts.Style)))
	r.first = true
	r.users, r.shop, r.forms, r.added = userTables{}, sh, fs, added
	err := r.stream()
	fs.resolvePending()
	added.end()
	return r.users, r.firstStop, err
}

// people are the users of one users table of the dump, from the first
// pass (M-003 D-09): the new display name and login of each user ID, and
// the ID of each original login and email (in ASCII lower case), so that
// a name inside a serialized or JSON value that names its user by login
// or email follows that user (M-005 D-35). The run holds those originals
// only to compare them, as the sweep holds its known users; an ID is a
// number of the dump that the run keeps as it is.
type people struct {
	name    string // the users table's name in lower case
	prefix  string // its prefix, in lower case
	byID    map[string]pseudo.Person
	byLogin map[string]string
	byEmail map[string]string
}

// userTables are the users tables of the first pass: per database of
// the dump, by the USE statements before it, the people of each users
// table by its name in lower case. A table of another database never
// takes their names.
type userTables map[int]map[string]*people

// addedKeys are the PRIMARY KEY and UNIQUE keys that the ALTER TABLE
// statements of the dump add, from the first pass (Q-016), so that the run
// knows them at the rows before them. keys holds the columns of these keys,
// and tables, in the order of n, those of each table by the number of its
// CREATE TABLE, in dump order from 0 and of those whose columns are known,
// which both passes number alike: a key reaches the rows of its own table
// only, not those of an earlier or later table of the same name. The two are
// all that stays of a table that the dump leaves, and only of one with rows
// and such a key: 24 bytes, and 4 for each column that these keys hold.
//
// now and last are used in the first pass only. now holds by its exact name
// each table that the current database holds, as two tables can have names
// that differ only in case; last holds by name in lower case the last one
// created of them. now keeps a table whose columns the run forgets at an
// ALTER TABLE (D-25), since a key that comes after that still holds the rows
// before it.
type addedKeys struct {
	keys   []addedKey
	tables []addedTable
	now    map[string]*keyTable
	last   map[string]*keyTable
}

// addedKey is a column that a key holds, by its number in the CREATE TABLE,
// and its keyHold.prefix, or the most that fits for a longer one, which no
// server takes.
type addedKey struct{ column, prefix uint16 }

// addedTable is a table of number n whose keys are addedKeys.keys[from:to].
type addedTable struct{ n, from, to int }

// keyTable is a table in the first pass: the number of its CREATE TABLE, its
// columns, nil when the run does not know them, so that its keys go to no
// other table, and whether an INSERT follows whose rows the run maps to them.
type keyTable struct {
	n    int
	defs []column
	rows bool
}

// create records, in the first pass, that a CREATE TABLE makes the table
// name: the one of number n and of the columns defs, or nil for unknown ones.
func (a *addedKeys) create(name string, n int, defs []column) {
	a.leave(name)
	if a.now == nil {
		a.now, a.last = map[string]*keyTable{}, map[string]*keyTable{}
	}
	t := &keyTable{n: n, defs: defs}
	a.now[name], a.last[strings.ToLower(name)] = t, t
}

// defs returns the columns of the table name of the current database: the
// one of exactly that name, else the last one created whose name differs
// in case, as a server that compares names without case reads it; or nil. A
// table named as db.table may be of another database; it is taken for the
// one of this database, as where it changes the columns (forget), since a
// key that the run misses breaks the import.
func (a *addedKeys) defs(name string) []column {
	t := a.now[name]
	if t == nil {
		t = a.last[strings.ToLower(name)]
	}
	if t == nil {
		return nil
	}
	return t.defs
}

// insert records, in the first pass, an INSERT into the table whose name in
// lower case is key and whose columns the run knows then: those of the last
// CREATE TABLE of that name.
func (a *addedKeys) insert(key string) {
	if t := a.last[key]; t != nil {
		t.rows = true
	}
}

// leave ends the table name, at a DROP TABLE or another CREATE TABLE.
func (a *addedKeys) leave(name string) {
	t := a.now[name]
	if t == nil {
		return
	}
	a.keep(t)
	delete(a.now, name)
	if key := strings.ToLower(name); a.last[key] == t {
		delete(a.last, key)
	}
}

// leaveAll ends every table, at a USE.
func (a *addedKeys) leaveAll() {
	for _, t := range a.now {
		a.keep(t)
	}
	a.now, a.last = nil, nil
}

// end ends the first pass: every table, and puts them in order for of.
func (a *addedKeys) end() {
	a.leaveAll()
	slices.SortFunc(a.tables, func(t, u addedTable) int { return t.n - u.n })
}

// of returns, in the run, the keys of the table of number n.
func (a *addedKeys) of(n int) []addedKey {
	i, ok := slices.BinarySearchFunc(a.tables, n, func(t addedTable, n int) int { return t.n - n })
	if !ok {
		return nil
	}
	return a.keys[a.tables[i].from:a.tables[i].to]
}

// keep keeps for the run the keys that the ALTER TABLE statements added to
// t, when it has rows that need them.
func (a *addedKeys) keep(t *keyTable) {
	if !t.rows {
		return
	}
	from := len(a.keys)
	for i, d := range t.defs {
		if d.sofar != d.keyHold {
			a.keys = append(a.keys, addedKey{uint16(i), uint16(min(d.sofar.prefix, math.MaxUint16))}) //nolint:gosec // G115: the reader takes at most 4,096 columns
		}
	}
	if to := len(a.keys); to > from {
		a.tables = append(a.tables, addedTable{t.n, from, to})
	}
}

// keyHold is how the PRIMARY KEY and UNIQUE keys of a table hold one of its
// columns: unique, one of them does, and prefix, the length of the shortest
// prefix of its values that one holds it by, 0 when each holds them whole.
type keyHold struct {
	unique bool
	prefix int
}

// addKeys adds to h the keys of o.
func (h *keyHold) addKeys(o keyHold) {
	h.unique = h.unique || o.unique
	if o.prefix > 0 && (h.prefix == 0 || o.prefix < h.prefix) {
		h.prefix = o.prefix
	}
}

// keyColumns are the columns that the keys of a statement hold, by name in
// lower case.
type keyColumns map[string]keyHold

// add adds the columns of the keys of st, a CREATE TABLE or an ALTER TABLE.
func (k keyColumns) add(st *dump.Statement) {
	hold := func(name string, o keyHold) {
		name = strings.ToLower(name)
		h := k[name]
		h.addKeys(o)
		k[name] = h
	}
	for _, name := range st.Unique {
		hold(name, keyHold{unique: true})
	}
	for _, p := range st.Prefix {
		hold(p.Column, keyHold{unique: true, prefix: p.Length})
	}
}

// of returns how the keys hold the column name.
func (k keyColumns) of(name string) keyHold {
	return k[strings.ToLower(name)]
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

// column is a column of a table: its name and declared length, whether
// a UNIQUE or PRIMARY KEY holds it, of its CREATE TABLE (M-004 D-29) or
// that an ALTER TABLE adds to it (Q-016), and in an INSERT of a pack
// table the rule of its values, or the rules of the fields of its
// serialized or JSON values (M-005 D-15).
type column struct {
	name   string
	length int
	// typ is the column's type in lower case, such as "varchar".
	typ string
	// keyHold is how the keys that the table has at any point of the dump
	// hold the column (Q-016), and sofar those that it has at the current
	// statement, which a CREATE TABLE ... LIKE copies. In the first pass,
	// keyHold is as at the CREATE TABLE, so that the two differ by the keys
	// that came later (addedKeys.keep).
	keyHold
	sofar keyHold
	// room records, in the run, the fillers of a key column whose prefix or
	// length is shorter than one (Q-016), nil for none; it is the column's
	// own, never that of a copy of its table.
	room *sweep.FillerRoom
	rule packs.Rule // "" for a column that no rule names (D-09), or whose fields hold its rules
	// fields: the rules of the fields of its values, when its rule is
	// serialized: or json: (Fields not nil), or the literal rule with its
	// text (M-007 D-07).
	fields packs.KeyRule
}

// mode is what the run does with the tokens of the current statement.
type mode uint8

const (
	modeCopy  mode = iota // every token as it is
	modeDrop              // no token: an INSERT that the first pass does not read, or with --strict one of a table without a rule (M-004 D-02)
	modeSweep             // the INSERT of a table without a rule: its rows swept (M-004 D-01)
	modeRules             // the INSERT of a table of the pack: its rows by their rules
	modeKeep              // the INSERT of a locations table, whose rows the first pass read (M-005 D-26), or of a table with keep (M-006 D-01): every token as it is
	modeEmpty             // the INSERT of a table with empty (M-006 D-01): no token
	modeRead              // in the first pass, an INSERT whose rows give the shop's rules, links, or names: read, not written
)

// kind is the kind of a table of the pack, as the report lists it.
type kind uint8

const (
	kindUsers kind = iota // a login and a display-name rule: a users table
	kindRuled             // column rules only: a ruled table
	kindKeys              // a table of keys and values (M-003 D-06)
)

// kindOf returns the kind of a pack table whose dump table has the
// column names.
func kindOf(t *packs.Table, names []string) kind {
	if t.Keys() != nil {
		return kindKeys
	}
	login, display := false, false
	for _, name := range names {
		rule, _ := t.Rule(name)
		login = login || rule == packs.Login
		display = display || rule == packs.DisplayName
	}
	if login && display {
		return kindUsers
	}
	return kindRuled
}

type run struct {
	input  string
	prefix string
	strict bool // --strict (M-004 D-02)
	rd     *dump.Reader
	ahead  *readAhead // the read-ahead over rd, nil in the first pass
	out    *dump.Output
	gen    *pseudo.Generator
	sw     *sweep.Sweeper
	pack   *packs.Pack
	rep    *report.Report

	// always replaces the entries of the config's always list in every
	// string value that the run writes, last (M-006 D-06, D-07); nil for
	// none. alwaysN counts the occurrences that it replaced.
	always  *always.Replacer
	alwaysN int
	// names masks the entries of the config's always and never lists in
	// the names that the report and the stop errors give (Q-006 AC-02,
	// AC-03); nil for none.
	names *always.Names
	// neverN counts what the config's never list kept from the sweep:
	// each detection, and each hinted or known user's value (M-006 D-08).
	neverN int
	// domainRow: the row being written is the siteurl or home of a
	// site's options or network meta, so that an always entry replaced
	// in it changes the site domain (M-006 D-07).
	domainRow bool

	// first: the run is the first pass (M-003 D-09), which reads only the
	// rows of the users tables and writes nothing. users are the users
	// tables of the first pass: those it fills, or in the run those it
	// filled. segment counts the USE statements so far, which both passes
	// read alike.
	first   bool
	users   userTables
	segment int
	// tokens counts the tokens read so far, in the order that both
	// passes read them. In the run, firstErr is the first pass's error,
	// nil for none, and firstStop the count of tokens at which the first
	// pass stopped on it, -1 for its end: the run stops there too, so
	// that it writes no token after the one that the first pass stopped
	// on. By default a users row is held until its login, email, display
	// name, and url are read (ready, urlCol), as the first pass reads
	// them, so the run writes no value of a row before the first pass
	// knows its user. A users table that a config sweeps whole (action:
	// sweep) is not held: where the first pass stops partway through a
	// row of it, the run still writes that row's values before the stop
	// token, with its user unknown to the sweep (B-044).
	tokens    int
	firstErr  error
	firstStop int
	// shop is what the run knows of the shop's location rules, orders,
	// and account names (M-005), which the first pass fills.
	shop *shop
	// reading is what the first pass reads from the rows of the current
	// INSERT, in modeRead; nil for nothing.
	reading *reading
	// forms is what the run knows of the form plugins (M-008, forms.go),
	// which the first pass fills through flearn, the reading of the
	// definitions and submitters of the current INSERT (nil for none).
	// fcols are the forms blocks of the current INSERT of a pack table,
	// frow the values of the current row that they read, and fset the
	// entry whose rows or keys the run reads, for its addresses.
	forms  *formsState
	flearn *formReading
	fcols  formCols
	frow   []formVals
	fset   formSet
	// formNames: the value being written is a form entry's, whose name
	// rule takes the entry's names (formName, M-008 D-02).
	formNames bool

	// What the run knows of the tables of the current database (D-37),
	// by name in lower case: the columns of each CREATE TABLE so far,
	// the tables known to exist, and those known not to exist since a
	// DROP TABLE. A table in neither set may exist: the database may
	// hold tables that the dump does not create.
	tables  map[string][]column
	present map[string]bool
	absent  map[string]bool
	// added are the keys that the ALTER TABLE statements add, which the
	// first pass fills, and creates counts the CREATE TABLEs of known
	// columns so far.
	added   *addedKeys
	creates int

	// The tables that a CREATE TABLE declared, named like a table of the
	// pack, whose columns are unknown: listed at the end when no INSERT
	// listed them (D-21).
	unlisted []string

	// The current statement.
	stmt *dump.Statement
	mode mode
	rows int // the rows of the current INSERT

	// What the sweep changed in the rows of the current INSERT of a
	// table without a rule, and in each column of the current INSERT of
	// a table of the pack, by value position (M-004 D-01).
	sweptRows report.Counts
	sweptCols []sweptColumn
	// sweepKey: in the current INSERT of a table without a rule that is
	// the options or sitemeta table of another prefix, the position of
	// its key column, whose keys take rows and values out by sweepKeys,
	// the rules of the built-in packs and of the config that remove or
	// empty (Q-010 D-01, D-02); else -1. sweepVal is the position of its
	// value column, -1 for none, and sweepRemoved counts the rows that
	// left the output.
	sweepKey     int
	sweepVal     int
	sweepKeys    *packs.OtherPrefixKeys
	sweepRemoved int

	// The current INSERT of a table of the pack.
	table    *packs.Table
	kind     kind
	cols     []column // by value position
	keyCol   int      // the position of the key column of a table of keys, or -1
	valueCol int      // the position of its value column, or -1
	// tableStrict: --strict applies to the table, whose whole-table
	// choice is not sweep (M-006 D-01).
	tableStrict bool
	// whenCols: by the table's WhenColumns, the position of each column
	// that its when blocks test, -1 for one that the INSERT leaves out;
	// hasWhen: whether it gives any (M-005 D-47). whenVals holds a row's
	// values of them.
	whenCols []int
	hasWhen  bool
	whenVals []string
	// slugCols: the positions of the columns whose values an email-slug
	// rule reads (Table.SlugSources), held until the row is decided
	// (M-008 D-03).
	slugCols []int
	// swept: by value position, whether the run may sweep a value of the
	// column, so that the workers detect in it (ahead.go); anySwept:
	// whether it may sweep any. A new slice for each INSERT, since the
	// workers read it while the run reads the next statement.
	swept    []bool
	anySwept bool
	// identity: the rows take a users-row replacement (M-002 D-10),
	// since a column has a login, slug, or display-name rule; idCols
	// are the positions of the login, email, and display-name columns
	// it is made from.
	identity bool
	idCols   []int
	// urlCol: the position of the url column of a users table, whose
	// value the sweep's known users take (D-03), or -1. The run holds a
	// users row until it, as the first pass does, so that both stop at
	// the same row (D-24).
	urlCol   int
	lengths  pseudo.Lengths
	password []byte
	// link: in the first pass, the people of the current users INSERT;
	// in the run, the people of the users table that the current
	// INSERT's rows name their user from: of the longest prefix that
	// the table's own starts with (wp_2_comments takes wp_users). nil
	// when none. userCol is the position of the user column, or -1
	// when link is nil.
	link    *people
	userCol int
	// userNames: in the run, the original account names of the users of
	// the current INSERT's rows, from the first pass (M-005 D-05), so
	// that a first or last name takes its user's new name only when it is
	// the user's account name; nil when the first pass read none.
	userNames map[uint64]accountName
	// valueUser: while the run rewrites a serialized or JSON value, the
	// user whom its ruled login or email names (M-005 D-35); nil for
	// none.
	valueUser *customer
	// orderCol is the position of the order column of an INSERT whose
	// rows take their first and last names from the order's customer
	// (M-005 D-05), and order what its customers come from; -1 and nil
	// for none.
	orderCol int
	order    *orderLink
	// addrCols are, per address of a table, the positions of its country,
	// state, city, and postcode columns, -1 for a field that it does not
	// name or the INSERT leaves out; colAddr, by position, whether a
	// column is one of them (M-005 D-22).
	addrCols [][roles]int
	colAddr  []bool
	// site is the site whose location rules the addresses of the current
	// INSERT match (shop.siteOf), nil for none read.
	site *site
	// keyAddr are the fields of the addresses of a table of keys, by key
	// name in ASCII lower case; setCol is the position of the column of
	// its key sets, the order column, else the user column, -1 for none
	// (every row of the table is one set); set is the current key set,
	// and pend the output held for it (address.go).
	keyAddr map[string]keyAddress
	setCol  int
	set     keySet
	pend    pending
	// removable: a row can leave the output, so the tokens before the
	// first kept row (head) and after the last row so far (between)
	// are held until a kept row or the delimiter (M-003 plan).
	removable bool
	head      held
	between   held
	sawRow    bool // a row of the INSERT has begun
	written   int  // the rows of the INSERT in the output so far

	// The current row.
	row rowState
}

// held is a run of tokens that the run holds, with their raw bytes in
// arena.
type held struct {
	toks  []heldToken
	arena []byte
}

type heldToken struct {
	typ        dump.TokenType
	col        int
	start, end int
}

func (h *held) reset() {
	h.toks, h.arena = h.toks[:0], h.arena[:0]
}

func (h *held) add(tok dump.Token) {
	start := len(h.arena)
	h.arena = append(h.arena, tok.Raw...)
	h.toks = append(h.toks, heldToken{typ: tok.Type, col: tok.Column, start: start, end: len(h.arena)})
}

func (h *held) token(i int) dump.Token {
	t := h.toks[i]
	return dump.Token{Type: t.typ, Raw: h.arena[t.start:t.end], Row: 0, Column: t.col}
}

// rowState is a row of the current INSERT. Its tokens are held until
// the values that its rules need are read: the when columns, the key,
// and the login, email, and display name of a row that takes a
// users-row replacement. Then the row is decided: it stays or leaves
// the output, and the rules of its values are fixed.
type rowState struct {
	decided bool
	drop    bool  // the row leaves the output
	values  int   // the values read so far
	at      []int // by column, the index of its value in toks, or -1
	toks    held
	sep     held // the tokens between the row before and this one

	rules []packs.Rule // the rules of the row's columns, when blocks applied
	// fields: in a table with when blocks, the rules of the fields of the
	// row's columns whose rules they are, when blocks applied (M-005
	// D-30); else the columns' fields hold them.
	fields []packs.KeyRule
	user   pseudo.User
	// person: the new names of the row's user, from the first pass,
	// when hasPerson is true (M-003 D-09). account: the user's original
	// account name, when hasAccount is true (M-005 D-05).
	person     pseudo.Person
	hasPerson  bool
	account    accountName
	hasAccount bool
	// customer: the customer of the row's order, whose new names a first
	// or last name equal to its account name takes (M-005 D-05); nil for
	// none.
	customer *customer
	// addrOut: by column, the drawn city or postcode of each address
	// column of the row (rowAddresses); addrKey: the address field of the
	// row's key in a key set, and isAddrKey whether it is one.
	addrOut   []string
	addrKey   keyAddress
	isAddrKey bool
	// fkey: the forms block that reads the value of the row's key as an
	// entry value, -1 for none; fdefs: a forms block reads it as a form
	// definition, written as it is (M-008).
	fkey  int
	fdefs bool
	// fileKey: the new key of a row whose key is a hash of its file's URL
	// (forms.FileRowKey), nil for another row (M-008 D-23).
	fileKey []byte
	// setEmail: the row's value is the original email of its form entry's
	// key set (formSet.email), which the set's later rows follow.
	setEmail bool
	// fperson: the submitter of the form entry whose key set the row is
	// in, whose new names a name of another key of the entry takes where
	// it is the user's account name (D-02), or with none, the user whose
	// original email a key of the set ruled email holds; nil for none.
	fperson *customer
	// fentry: the row is of a table of form entries (M-008), whose name
	// rules give a full name of its own as the entries' parts do
	// (formName).
	fentry  bool
	key     packs.KeyRule
	keyName []byte // the decoded key, for the report's unreadable count
	// noRule: the row's key has no rule, so its value is swept with the
	// key's name (M-004 D-01, D-15). In an options or sitemeta table of
	// another prefix, it means that no built-in rule names the key: key
	// can still hold what a rule of the config takes out (sweepKeyToken,
	// Q-010 D-02). swept is what the sweep changed in the value of a row
	// of a key without a rule or whose rule keeps it, or in the fields
	// that no rule touched inside a value that rules rewrite field by
	// field (sweptInside).
	noRule      bool
	swept       report.Counts
	sweptInside bool
}

// sweptColumn is what the sweep did in a column of the current INSERT
// of a table of the pack: the rows whose value it checked, and what it
// changed in them. With --strict, emptied: the rows of the column that
// no rule names in them, and empties counts the strings among them that
// it emptied (M-004 D-02).
type sweptColumn struct {
	rows    int
	changed report.Counts
	emptied bool
	empties int
}

// stream copies the input to the output, token by token. The run, not
// the first pass, reads ahead in the INSERTs whose values it may sweep,
// so that workers run the sweep's detectors on them first (M-009 D-01,
// ahead.go); the workers stop when it returns.
func (r *run) stream() error {
	if !r.first {
		r.ahead = newReadAhead(r.rd, r.sw)
		defer r.ahead.close()
		if r.firstErr != nil && r.firstStop == 0 {
			return r.firstErr // the first pass read no token
		}
	}
	for {
		tok, err := r.next()
		if errors.Is(err, io.EOF) {
			// The end of the input ends the last key set and entry set.
			if r.first {
				r.firstStop = -1 // an error from here stops at the end
			}
			if err := r.endSet(); err != nil {
				return err
			}
			if err := r.endFormSet(); err != nil {
				return err
			}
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
		r.tokens++
		if r.first {
			// Where the first pass stops on an error of this token.
			r.firstStop = r.tokens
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
		if !r.first && r.firstErr != nil && r.tokens == r.firstStop {
			// The first pass stopped on this token, and so does the run,
			// which handled it as the first pass could not: it writes no
			// value after it, of a user that the first pass did not read.
			return r.firstErr
		}
	}
}

// next returns the next token of the input, or the reader's error: read
// ahead inside an INSERT whose rows the run keeps and may sweep values
// of: every column of a table without a rule, and the columns of
// r.swept in a table of the pack.
func (r *run) next() (dump.Token, error) {
	if r.ahead == nil {
		return r.rd.Next()
	}
	var st *dump.Statement
	var cols []bool
	if r.stmt != nil && r.stmt.Class == dump.ClassInsert {
		switch {
		case r.mode == modeSweep:
			st = r.stmt
		case r.mode == modeRules && r.anySwept:
			st, cols = r.stmt, r.swept
		}
	}
	return r.ahead.next(st, cols)
}

// start begins the statement st, or the tokens between statements when
// st is nil.
func (r *run) start(st *dump.Statement) error {
	r.domainRow = false
	if r.set.open && st != nil && !r.set.continues(st, r.segment) {
		// A key set goes on through the INSERTs of its table that follow
		// one another, as mysqldump splits a table's rows (F-20); any
		// other statement ends it, before it writes anything.
		if err := r.endSet(); err != nil {
			return err
		}
	}
	if r.fset.open && st != nil && !r.fset.continues(st, r.segment) {
		// An entry's rows go on the same way (M-008).
		if err := r.endFormSet(); err != nil {
			return err
		}
	}
	r.stmt, r.mode, r.rows, r.reading, r.flearn = st, modeCopy, 0, nil, nil
	r.fcols.active = false
	if st == nil || st.Class != dump.ClassInsert {
		return nil
	}
	defs, haveDefs := r.tables[strings.ToLower(st.Table)]
	names := st.Columns
	if haveDefs {
		names = namesOf(defs)
		if r.first {
			r.added.insert(strings.ToLower(st.Table))
		}
	}
	table, match := r.pack.Match(st.Table, r.prefix, names)
	switch match {
	case packs.ColumnsUnknown:
		return r.stop(reasonUnknownColumns, nil)
	case packs.NoRule:
		r.rep.TableWithoutRule(st.Table)
		if r.first || r.strict {
			// --strict removes the rows of a table without a rule; its
			// other statements stay (M-004 D-02).
			r.mode = modeDrop
			return nil
		}
		r.sweepInsert(st, defs)
		if r.prefix != "" {
			r.sweepByKey(st.Table, names)
		}
		return nil
	}
	if r.first {
		// A users table that a config table takes whole (M-006 D-19)
		// still gives the sweep its known users (D-23): the first pass
		// reads it by the rules of the users table it takes, and the run
		// writes it by the config's choice.
		if tk := table.Taken(st.Table, r.prefix, names); tk != nil && kindOf(tk, names) == kindUsers {
			table = tk
		}
	}
	if r.listChoice(st.Table, table, names) {
		// A whole-table choice (M-006 D-01), also with --strict: keep
		// writes every token as it is, unswept, as the rows of a shop's
		// location rules (M-005 D-26); empty writes no row; sweep, with no
		// rule for the table, keeps and sweeps its rows as those of a
		// table without a rule. Their other statements stay.
		switch table.Action() {
		case packs.ActionKeep:
			r.mode = modeKeep
		case packs.ActionEmpty:
			r.mode = modeEmpty
		default:
			r.mode = modeDrop
			if !r.first {
				r.sweepInsert(st, defs)
			}
		}
		return nil
	}
	r.mode = modeRules
	if hasTwice(st, defs) {
		// A rule maps to one column of each name: a second column of
		// the same name would be copied as it is, so the run stops
		// rather than guess which one the rule meant (F-81). A server
		// rejects such an INSERT too.
		return r.stop(reasonTwiceColumn, nil)
	}
	r.insert(st, table, defs, kindOf(table, names))
	if r.kind == kindKeys && r.valueCol >= 0 && r.keyCol < 0 {
		// The rule of a value comes from its row's key: with no key in
		// the row, no rule can be told, so the run stops rather than
		// copy or guess (D-05 fails closed the same way).
		return r.stop(reasonKeylessValue, nil)
	}
	values := st.Columns
	if values == nil {
		values = namesOf(defs)
	}
	if l := table.Locations(); l != nil {
		// The rows of a shop's location rules stay as they are (M-005
		// D-26); the first pass read them. A row without a column that the
		// rules read cannot be linked to its rate or zone, which would then
		// fit every address (D-42).
		for _, c := range []string{l.ID, l.Country, l.State, l.Code, l.Type} {
			if c != "" && !slices.ContainsFunc(values, func(n string) bool { return strings.EqualFold(n, c) }) {
				return r.stop(reasonLocationColumn, fmt.Errorf("table %s: column %s", r.errName(st.Table), r.errName(c)))
			}
		}
		if !r.first {
			r.mode = modeKeep
			return nil
		}
	}
	if r.first && r.kind != kindUsers {
		// The first pass reads the rows of the users tables, and those that
		// give the shop's location rules, its orders' customers, and its
		// users' account names (M-005), and the form definitions and the
		// entries' submitters (M-008).
		r.mode = modeDrop
		if r.reading = newReading(table, st.Table, values); r.reading != nil {
			r.mode = modeRead
		}
		if r.flearn = r.newFormReading(st.Table, table, values); r.flearn != nil {
			r.mode = modeRead
		}
	}
	return nil
}

// sweepInsert begins an INSERT of a table without a rule, whose rows the
// run keeps and sweeps (M-004 D-01): each value maps to its column, and
// to the column's name and declared length, as insert says; a value of
// no known column is swept with no name or length.
func (r *run) sweepInsert(st *dump.Statement, defs []column) {
	r.mode = modeSweep
	r.sweptRows = report.Counts{}
	r.sweepKey, r.sweepRemoved = -1, 0
	byName := make(map[string]column, len(defs))
	for _, d := range defs {
		byName[strings.ToLower(d.name)] = d
	}
	names := st.Columns
	if names == nil {
		names = namesOf(defs)
	}
	r.cols = r.cols[:0]
	for _, name := range names {
		d := byName[strings.ToLower(name)]
		r.cols = append(r.cols, column{name: name, length: d.length, typ: d.typ, keyHold: d.keyHold, room: d.room})
	}
}

// sweepByKey begins, after sweepInsert, an INSERT of a table without a
// rule of another prefix that is an options or sitemeta table without
// the prefix (packs.Pack.OtherPrefixKeys), from the dump table's name and
// column names: a row whose key a built-in rule or a rule of the config
// removes leaves the output, a value or field that such a rule empties
// becomes empty, and every other value is swept, with its key's name when
// no built-in rule names the key (Q-010 D-01, D-02). An INSERT that
// leaves out the key column is swept whole, by its columns' names.
func (r *run) sweepByKey(table string, names []string) {
	keys := r.pack.OtherPrefixKeys(table, names)
	if keys == nil {
		return
	}
	at := func(name string) int {
		return slices.IndexFunc(r.cols, func(c column) bool { return strings.EqualFold(c.name, name) })
	}
	r.sweepKeys, r.sweepKey, r.sweepVal = keys, at(keys.Key()), at(keys.Value())
	r.head.reset()
	r.between.reset()
	r.sawRow, r.written = false, 0
}

// sweepKeyToken handles a token of an INSERT whose rows the run sweeps by
// their keys (sweepByKey): the tokens outside its rows are held as
// outside holds them, and a row's tokens until its key, then the row
// leaves, or its tokens are written by the key's rule.
func (r *run) sweepKeyToken(tok dump.Token) error {
	if tok.Row < 0 {
		return r.outside(tok)
	}
	row := &r.row
	switch {
	case tok.Type == dump.TokRowOpen:
		row.decided, row.drop = false, false
		row.key, row.keyName, row.noRule = packs.KeyRule{}, nil, true
		row.toks.reset()
		// The tokens since the row before are this row's separator.
		row.sep, r.between = r.between, row.sep
		r.between.reset()
		r.sawRow = true
	case tok.Type == dump.TokRowClose:
		if !row.decided {
			// A row with no key value: kept and swept.
			if err := r.keepSweptRow(); err != nil {
				return err
			}
		}
		if row.drop {
			r.sweepRemoved++
			return nil
		}
		r.rows++
		return r.writeToken(tok)
	case tok.Column == r.sweepKey && !row.decided:
		// A copy, since the value after the key is read into the token's
		// buffer.
		key := string(tok.Decode())
		kr, ok := r.sweepKeys.Rule(key)
		row.key, row.keyName, row.noRule = kr, []byte(key), !ok
		if kr.Rule == packs.Remove {
			row.decided, row.drop = true, true
			row.toks.reset()
			row.sep.reset()
			return nil
		}
		if err := r.keepSweptRow(); err != nil {
			return err
		}
	}
	switch {
	case row.drop:
		return nil
	case !row.decided:
		if len(row.toks.arena)+len(tok.Raw) > maxHeld {
			return r.stop(reasonHeldRow, nil)
		}
		row.toks.add(tok)
		return nil
	case tok.Column >= 0:
		return r.sweepKeyRowValue(tok)
	}
	return r.writeToken(tok)
}

// keepSweptRow keeps the row of sweepKeyToken that its key keeps:
// writes the tokens held before it, after the INSERT's head for its
// first kept row, else after its separator, and then its tokens held so
// far, each value by the key's rule.
func (r *run) keepSweptRow() error {
	row := &r.row
	row.decided = true
	before := &row.sep
	if r.written == 0 {
		before = &r.head
	}
	if err := r.flush(before); err != nil {
		return err
	}
	row.sep.reset()
	r.written++
	for i, h := range row.toks.toks {
		tok := row.toks.token(i)
		var err error
		if h.col >= 0 {
			err = r.sweepKeyRowValue(tok)
		} else {
			err = r.writeToken(tok)
		}
		if err != nil {
			return err
		}
	}
	row.toks.reset()
	return nil
}

// sweepKeyRowValue writes a value of a kept row of sweepKeyToken: the
// value of the row's key by what the key's rule takes out, whole or in
// its fields, the rest of it swept, with the key's name when no built-in
// rule names the key, so that a config rule of some fields leaves no
// string that the name covers (Q-010 AC-03); every other value as
// sweepRowValue writes it. The report lists no rule for the table, so a
// value that a rule changes there counts as a name hint, as one that the
// sweep empties by its key's name does.
func (r *run) sweepKeyRowValue(tok dump.Token) error {
	if tok.Column != r.sweepVal {
		return r.sweepRowValue(tok)
	}
	row, col := &r.row, r.cols[r.sweepVal]
	if row.key.Rule != "" {
		// Empty or EmptyList: a removed row has no value to write.
		if tok.Type == dump.TokNull || tok.Empty() {
			return r.writeToken(tok)
		}
		old := tok.Decode()
		v, err := r.replace(row.key.Rule, old, col.length, r.stmt.Charset())
		if err != nil {
			return r.stop(r.reasonReplace(), fmt.Errorf("column %s: %w", r.errName(col.name), err))
		}
		if bytes.Equal(v, old) {
			// Already []: the value keeps its bytes as written.
			return r.writeToken(tok)
		}
		r.sweptRows.Add(report.Counts{NameHint: 1})
		return r.writeValue(v)
	}
	p := place{limit: col.length, unique: col.unique, room: col.room}
	if row.noRule {
		p.name = string(row.keyName)
	}
	unreadable := func() { r.rep.UnreadableColumn(r.stmt.Table, col.name) }
	var counts report.Counts
	var err error
	if row.key.Fields != nil {
		counts, _, err = r.fieldsValue(tok, col.name, row.key, p, unreadable)
	} else {
		counts, err = r.sweepToken(tok, p, unreadable)
	}
	r.sweptRows.Add(counts)
	return err
}

// insert sets the rules of the values of an INSERT of a pack table of
// the kind k: each value maps to its column through the INSERT's column
// list, else through the CREATE TABLE's order, and takes its declared
// length from the CREATE TABLE. The kind comes from the columns that
// matched the table, those of the CREATE TABLE when it is known, so a
// column list that leaves out a column does not change it.
func (r *run) insert(st *dump.Statement, table *packs.Table, defs []column, k kind) {
	byName := make(map[string]column, len(defs))
	for _, d := range defs {
		byName[strings.ToLower(d.name)] = d
	}
	names := st.Columns
	if names == nil {
		names = namesOf(defs)
	}
	r.table, r.kind = table, k
	r.tableStrict = r.strictFor(table)
	r.cols = r.cols[:0]
	r.keyCol, r.valueCol, r.hasWhen = -1, -1, false
	r.whenCols, r.slugCols = r.whenCols[:0], r.slugCols[:0]
	for range table.WhenColumns() {
		r.whenCols = append(r.whenCols, -1)
	}
	r.identity, r.idCols, r.urlCol, r.lengths = false, r.idCols[:0], -1, pseudo.Lengths{}
	r.password = []byte(pseudo.Password)
	r.removable = r.kind == kindKeys
	r.head.reset()
	r.between.reset()
	r.sawRow, r.written = false, 0
	switch r.kind {
	case kindUsers:
		r.rep.UsersTable(st.Table)
	case kindRuled:
		r.rep.RuledTable(st.Table)
	case kindKeys:
		r.rep.KeyTable(st.Table)
	}
	keys := table.Keys()
	for i, name := range names {
		kr, _ := table.Column(name)
		rule := kr.Rule
		lower := strings.ToLower(name)
		d := byName[lower]
		c := column{name: name, length: d.length, typ: d.typ, keyHold: d.keyHold, room: d.room, rule: rule}
		if kr.Fields != nil || rule == packs.Literal || rule == packs.EmailSlug {
			c.fields = kr
		}
		r.cols = append(r.cols, c)
		switch r.kind {
		case kindUsers:
			r.rep.Column(st.Table, name, classFor(table, name, r.tableStrict))
		case kindRuled:
			r.rep.RuledColumn(st.Table, name, classFor(table, name, r.tableStrict))
		case kindKeys:
			keyColumn(r.rep, st.Table, table, name, r.tableStrict)
		}
		if keys != nil && lower == keys.Key() && r.keyCol < 0 {
			r.keyCol = i
		}
		if keys != nil && lower == keys.Value() && r.valueCol < 0 {
			r.valueCol = i
		}
		if w := slices.Index(table.WhenColumns(), lower); w >= 0 && r.whenCols[w] < 0 {
			r.whenCols[w], r.hasWhen = i, true
		}
		if slices.Contains(table.SlugSources(), lower) {
			r.slugCols = append(r.slugCols, i)
		}
		switch rule {
		case packs.Login:
			r.lengths.Login = c.length
			r.idCols = append(r.idCols, i)
		case packs.Email:
			r.lengths.Email = c.length
			r.idCols = append(r.idCols, i)
		case packs.Slug:
			r.lengths.Slug = c.length
		case packs.URL:
			r.lengths.URL = c.length
			if r.kind == kindUsers && r.urlCol < 0 {
				r.urlCol = i
			}
		case packs.DisplayName:
			r.lengths.DisplayName = c.length
			r.idCols = append(r.idCols, i)
		case packs.Password:
			if c.length > 0 && c.length < len(r.password) {
				r.password = r.password[:c.length]
			}
		}
		switch rule {
		case packs.Login, packs.Slug, packs.DisplayName:
			r.identity = true
		}
	}
	if !r.identity {
		r.idCols = r.idCols[:0]
		r.urlCol = -1
	}
	if cap(r.sweptCols) < len(r.cols) {
		r.sweptCols = make([]sweptColumn, len(r.cols))
	}
	r.sweptCols = r.sweptCols[:len(r.cols)]
	clear(r.sweptCols)
	r.formsInsert(st.Table, table, names)
	r.setSwept()
	r.linkUsers(st.Table, table, names)
	r.linkOrders(st.Table, table, names)
	r.setAddresses(table, names)
	r.site = r.shop.siteOf(r.segment, table.Prefix(st.Table))
	if cap(r.row.at) < len(r.cols) {
		r.row.at = make([]int, len(r.cols))
	}
	r.row.at = r.row.at[:len(r.cols)]
}

// setSwept sets r.swept and r.anySwept for the current INSERT of a pack
// table, as value reads its rules: the value column of a table of keys
// may be swept, as its rule comes from the row's key; any other column
// may be when a rule that it can take in a row, its when blocks'
// included, sweeps it: none without --strict, or keep, or the rules of
// its fields, which leave the rest of its value to the sweep. A column
// whose every rule replaces, empties, or fills its value is never swept.
func (r *run) setSwept() {
	r.swept, r.anySwept = make([]bool, len(r.cols)), false
	for i, c := range r.cols {
		sw := i == r.valueCol || c.fields.Fields != nil || sweepsRule(c.rule, r.tableStrict)
		if r.fcols.active {
			// A form entry value may be swept where the reader gives it no
			// field; a definition is written as it is (M-008).
			sw = sw && !r.fcols.asIs[i] || r.fcols.byValue[i] >= 0
		}
		if !sw && r.hasWhen {
			sw = slices.ContainsFunc(r.table.WhenRules(c.name), func(w packs.KeyRule) bool {
				return w.Fields != nil || sweepsRule(w.Rule, r.tableStrict)
			})
		}
		r.swept[i] = sw
		r.anySwept = r.anySwept || sw
	}
}

// sweepsRule reports whether value sweeps a column value under rule: no
// rule without --strict, keep, or hash, which keeps a value with no hash
// as keep does.
func sweepsRule(rule packs.Rule, strict bool) bool {
	return rule == "" && !strict || rule == packs.Keep || rule == packs.Hash
}

// hasHash reports whether tok, a value that is not empty, ends in a hash
// that the hash rule replaces.
func hasHash(tok dump.Token) bool {
	_, ok := pseudo.TrailingHash(string(tok.Decode()))
	return ok
}

// elseHash reports whether the else rule of kr, the rules of the fields
// of a value, takes tok: kr's else is hash, and tok is a hash whole, so
// no serialized or JSON text (M-005 D-30), as the MD5 that Action
// Scheduler keeps in args when the JSON sits in extended_args.
func elseHash(kr packs.KeyRule, tok dump.Token) bool {
	if kr.Else != packs.Hash || tok.Type == dump.TokNull || tok.Empty() {
		return false
	}
	at, ok := pseudo.TrailingHash(string(tok.Decode()))
	return ok && at == 0
}

// hashValue writes tok, a value of the column named column of declared
// length limit that ends in a hash, with the hash rule's replacement.
func (r *run) hashValue(tok dump.Token, column string, limit int) error {
	v, err := r.replace(packs.Hash, tok.Decode(), limit, r.stmt.Charset())
	if err != nil {
		return r.stop(r.reasonReplace(), fmt.Errorf("column %s: %w", r.errName(column), err))
	}
	return r.writeValue(v)
}

// linkUsers sets the people and the user column of an INSERT of the
// pack table into the dump table name, with its value columns names
// (M-003 D-09). In the first pass, a users table's user column is its
// ID column, and its rows fill its people. In the run, a table whose
// rows name their user takes the people of the users table of the
// longest prefix that its own starts with, in the same database.
func (r *run) linkUsers(name string, table *packs.Table, names []string) {
	r.link, r.userCol = nil, -1
	user := table.User()
	if user == "" {
		return
	}
	at := slices.IndexFunc(names, func(n string) bool { return strings.ToLower(n) == user })
	switch {
	case r.first && r.kind == kindUsers:
		if at >= 0 {
			r.link = r.peopleOf(name, table)
		}
	case r.first || r.kind == kindUsers:
		// Another table of the first pass, or a users table of the run:
		// no names to link.
	case at >= 0:
		r.link = r.linkOf(table.Prefix(name))
	}
	if r.link != nil {
		r.userCol = at
	}
	r.userNames = nil
	if r.link != nil && !r.first {
		r.userNames = r.shop.namesOf(r.segment, table.Prefix(name))
	}
}

// peopleOf returns the people of the users table name in the current
// database, made empty at its first INSERT.
func (r *run) peopleOf(name string, table *packs.Table) *people {
	seg := r.users[r.segment]
	if seg == nil {
		seg = map[string]*people{}
		r.users[r.segment] = seg
	}
	key := strings.ToLower(name)
	p := seg[key]
	if p == nil {
		p = &people{name: key, prefix: table.Prefix(name), byID: map[string]pseudo.Person{},
			byLogin: map[string]string{}, byEmail: map[string]string{}}
		seg[key] = p
	}
	return p
}

// linkOf returns the people of the users table of the current database
// whose prefix is the longest that prefix starts with, the first by
// name of two with one prefix, or nil when none is.
func (r *run) linkOf(prefix string) *people {
	var best *people
	for _, p := range r.users[r.segment] {
		if !strings.HasPrefix(prefix, p.prefix) {
			continue
		}
		if best == nil || len(p.prefix) > len(best.prefix) || len(p.prefix) == len(best.prefix) && p.name < best.name {
			best = p
		}
	}
	return best
}

// linkOrders sets the order column and the customers of an INSERT of
// the pack table into the dump table name, with its value columns names
// (M-005 D-05): in the run, the rows of a table with an order column take
// a first or last name equal to the account name of their order's
// customer from that customer's new names. The links and account names
// are those the first pass read for the table's prefix, and the people
// those of its users table (linkUsers).
func (r *run) linkOrders(name string, table *packs.Table, names []string) {
	r.orderCol, r.order = -1, nil
	if table.Order() == "" || r.first {
		return
	}
	at := slices.IndexFunc(names, func(n string) bool { return strings.ToLower(n) == table.Order() })
	prefix := table.Prefix(name)
	links := r.shop.links[r.segment][prefix]
	if at < 0 || links == nil {
		return
	}
	r.orderCol = at
	r.order = &orderLink{links: links, names: r.shop.namesOf(r.segment, prefix), people: r.linkOf(prefix)}
}

// setAddresses sets the addresses of an INSERT of the pack table with
// the value columns names (D-22, D-25): the positions of the columns of
// each address of a row, and the address fields of the keys of a table
// of keys, whose key sets are the rows of one order, else of one user,
// else of the whole table, in its INSERTs that follow one another: an
// open key set goes on in this INSERT (start ended any other).
func (r *run) setAddresses(table *packs.Table, names []string) {
	r.addrCols, r.colAddr, r.keyAddr, r.setCol = r.addrCols[:0], nil, nil, -1
	if r.first {
		return
	}
	at := func(column string) int {
		if column == "" {
			return -1
		}
		return slices.IndexFunc(names, func(n string) bool { return strings.ToLower(n) == column })
	}
	for _, a := range table.Addresses() {
		var cols [roles]int
		for role, f := range [roles]string{a.Country, a.State, a.City, a.Postcode} {
			cols[role] = at(f)
		}
		r.addrCols = append(r.addrCols, cols)
	}
	if len(r.addrCols) > 0 {
		r.colAddr = make([]bool, len(names))
		for _, cols := range r.addrCols {
			for _, c := range cols {
				if c >= 0 {
					r.colAddr[c] = true
				}
			}
		}
	}
	keys := table.Keys()
	if keys == nil || len(keys.Addresses()) == 0 {
		return
	}
	r.keyAddr = map[string]keyAddress{}
	for i, a := range keys.Addresses() {
		for role, f := range [roles]string{a.Country, a.State, a.City, a.Postcode} {
			if f != "" {
				r.keyAddr[f] = keyAddress{addr: i, role: role}
			}
		}
	}
	switch {
	case table.Order() != "":
		r.setCol = at(table.Order())
	case table.User() != "":
		r.setCol = at(table.User())
	}
}

// end ends the statement st at its delimiter.
func (r *run) end(st *dump.Statement) {
	switch {
	case st.Class == dump.ClassCreateTable:
		r.createTable(st)
	case st.Class == dump.ClassOther && len(st.Unique) > 0:
		r.alterKeys(st) // an ALTER TABLE's; no other statement has any
	case r.mode == modeDrop:
		r.rep.RowsRemoved(st.Table, r.rows)
	case r.mode == modeEmpty:
		r.rep.RowsEmptiedByChoice(st.Table, r.rows)
	case r.mode == modeSweep:
		r.rep.RowsSwept(st.Table, r.rows, r.sweptRows)
		// The rows whose key a built-in rule or a rule of the config
		// removes, in a table of another prefix (Q-010 D-01, D-02).
		r.rep.RowsRemoved(st.Table, r.sweepRemoved)
	case r.mode == modeRules && r.kind == kindUsers:
		r.rep.Rows(st.Table, r.rows)
	case r.mode == modeRules && r.kind == kindRuled, r.mode == modeKeep:
		r.rep.RuledRows(st.Table, r.rows)
	}
	if r.mode == modeRules {
		r.reportSweptColumns(st.Table)
	}
	if st.Class == dump.ClassInsert {
		r.exists(st.Table)
	}
	r.forget(st)
	r.stmt, r.mode, r.rows = nil, modeCopy, 0
}

// reportSweptColumns adds to the report the swept columns of the INSERT
// into the table name that ends: each column that no rule names, and
// each column whose rule keeps its value, in the rows where the sweep
// read it, a string that is not empty (M-004 D-01), with those rows and
// what the sweep changed in them, so that a column's rows add up over
// every INSERT of its table.
func (r *run) reportSweptColumns(name string) {
	for i, s := range r.sweptCols {
		if s.rows > 0 {
			r.rep.SweptColumn(name, r.cols[i].name, s.rows, s.changed)
		}
		if s.emptied {
			r.rep.EmptiedColumn(name, r.cols[i].name, s.empties)
		}
	}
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
		r.segment++
		clear(r.tables)
		clear(r.present)
		clear(r.absent)
		r.added.leaveAll()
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
		r.added.leave(name)
		r.absent[key] = true
	}
	if st.NewNames {
		clear(r.absent)
	}
	for _, name := range st.Exists {
		r.exists(name)
	}
}

// alterKeys gives the PRIMARY KEY and UNIQUE keys that the ALTER TABLE st
// adds to the table's columns (column.sofar): in the first pass for the run,
// and in the run for a later copy of the table.
func (r *run) alterKeys(st *dump.Statement) {
	defs := r.tables[strings.ToLower(st.Table)]
	if r.first {
		defs = r.added.defs(st.Table)
	}
	keys := keyColumns{}
	keys.add(st)
	for i := range defs {
		defs[i].sofar.addKeys(keys.of(defs[i].name))
	}
}

// createTable keeps the columns of a CREATE TABLE and lists the table in
// the report (D-21). A CREATE TABLE ... LIKE copies the known columns of
// its source. The columns are unknown when the server may not use them
// (D-37): a CREATE TABLE IF NOT EXISTS of a table that is not known to
// be absent may leave an earlier table in place, and a CREATE TABLE of
// a table known to exist fails. The keys of the known columns are its own,
// or for a copy those that its source has so far, and those that the first
// pass read from the later ALTER TABLE statements (Q-016).
func (r *run) createTable(st *dump.Statement) {
	key := strings.ToLower(st.Table)
	var defs []column
	known := false
	switch {
	case st.Like:
		if src, ok := r.tables[strings.ToLower(st.LikeTable)]; ok && st.LikeTable != "" {
			defs, known = append([]column(nil), src...), true
			for i := range defs {
				defs[i].keyHold = defs[i].sofar
			}
		}
	case len(st.Defs) > 0:
		defs, known = make([]column, len(st.Defs)), true
		keys := keyColumns{}
		keys.add(st)
		for i, d := range st.Defs {
			h := keys.of(d.Name)
			defs[i] = column{name: d.Name, length: d.Length, typ: d.Type, keyHold: h, sofar: h}
		}
	}
	if st.IfNotExists && !r.absent[key] || !st.IfNotExists && r.present[key] {
		known = false
	}
	r.exists(st.Table)
	if !known {
		delete(r.tables, key)
		if r.first && !st.IfNotExists {
			// Where the statement does not fail, it makes a new table: a
			// later key is not of the earlier one.
			r.added.create(st.Table, 0, nil)
		}
		table, match := r.pack.Match(st.Table, r.prefix, nil)
		switch {
		case match == packs.ColumnsUnknown:
			// Named like a table of the pack: its rows would stop the run, so
			// it is listed at the end, as a table without a rule, unless
			// an INSERT with a column list matched it first.
			r.unlisted = append(r.unlisted, st.Table)
			return
		case match == packs.Matched && r.listChoice(st.Table, table, nil):
			return
		}
		r.rep.TableWithoutRule(st.Table)
		return
	}
	if r.first {
		r.added.create(st.Table, r.creates, defs)
	} else {
		for _, k := range r.added.of(r.creates) {
			if i := int(k.column); i < len(defs) { // else the file changed in between
				defs[i].addKeys(keyHold{unique: true, prefix: int(k.prefix)})
			}
		}
		for i := range defs {
			d := &defs[i]
			d.room = nil
			if d.unique {
				d.room = sweep.NewFillerRoom(d.prefix, d.length)
			}
		}
	}
	r.creates++
	r.tables[key] = defs
	names := namesOf(defs)
	table, match := r.pack.Match(st.Table, r.prefix, names)
	switch match {
	case packs.Matched:
		if r.listChoice(st.Table, table, names) {
			return
		}
		strict := r.strictFor(table)
		switch kindOf(table, names) {
		case kindUsers:
			r.rep.UsersTable(st.Table)
			for _, d := range defs {
				r.rep.Column(st.Table, d.name, classFor(table, d.name, strict))
			}
		case kindRuled:
			r.rep.RuledTable(st.Table)
			for _, d := range defs {
				r.rep.RuledColumn(st.Table, d.name, classFor(table, d.name, strict))
			}
		case kindKeys:
			r.rep.KeyTable(st.Table)
			for _, d := range defs {
				keyColumn(r.rep, st.Table, table, d.name, strict)
			}
		}
	case packs.NoRule:
		r.rep.TableWithoutRule(st.Table)
	}
}

// listChoice lists in the report a dump table of the column names (nil
// when unknown) whose pack table sets a whole-table choice (M-006 D-01),
// with its choice, and reports whether that lists it whole: with keep,
// as a ruled table whose every column is kept, as the tables of a shop's
// location rules (M-005 D-26); with empty, by its choice alone; with
// sweep and no rule that applies to it, as a table without a rule. A
// table with sweep and rules is listed by its kind, as without --strict,
// and so is a table without a choice.
func (r *run) listChoice(name string, table *packs.Table, names []string) bool {
	a := table.Action()
	if a == "" {
		return false
	}
	r.rep.TableAction(name, string(a))
	switch {
	case a == packs.ActionKeep:
		r.rep.RuledTable(name)
		for _, n := range names {
			r.rep.RuledColumn(name, n, report.Kept)
		}
	case a == packs.ActionSweep && ruled(table, names):
		return false
	case a == packs.ActionSweep:
		r.rep.TableWithoutRule(name)
	}
	return true
}

// strictFor reports whether --strict applies to the rows of a pack
// table: the run has --strict, and the table's whole-table choice is not
// sweep, which keeps and sweeps them (M-006 D-01).
func (r *run) strictFor(table *packs.Table) bool {
	return r.strict && table.Action() != packs.ActionSweep
}

// domainKey reports whether key, in the dump table named table, holds
// the site's URL: siteurl or home of a table of options or of network
// meta (sitemeta), compared in ASCII without case.
func domainKey(table string, key []byte) bool {
	t, k := pseudo.LowerASCII(table), pseudo.LowerASCII(string(key))
	return (strings.HasSuffix(t, "options") || strings.HasSuffix(t, "sitemeta")) && (k == "siteurl" || k == "home")
}

// ruled reports whether a rule of the pack table applies to a dump table
// of the column names: its keys, its when blocks, its forms blocks, or a
// rule of one of the columns.
func ruled(table *packs.Table, names []string) bool {
	return table.Keys() != nil || len(table.WhenColumns()) > 0 || len(table.Forms()) > 0 ||
		slices.ContainsFunc(names, func(n string) bool {
			_, ok := table.Column(n)
			return ok
		})
}

// keyColumn lists a column of a table of keys that no rule names: as
// swept (M-004 D-01), or with --strict as emptied (D-02). The value
// column takes the rules of the keys, and a column of a forms block is
// kept (M-008).
func keyColumn(rep *report.Report, name string, table *packs.Table, column string, strict bool) {
	if _, ok := table.Rule(column); ok || strings.ToLower(column) == table.Keys().Value() {
		return
	}
	if _, ok := formsClass(table, column); ok {
		return
	}
	if strict {
		rep.EmptiedColumn(name, column, 0)
		return
	}
	rep.KeyColumnSwept(name, column)
}

// columnClass returns the class of a column of a pack table by every
// rule that can apply to it, its when blocks' included: replaced when a
// rule replaces it, else emptied when a rule empties it, else kept;
// swept when no rule names it, or with --strict emptied (M-004 D-02).
// The rules of its fields replace it (M-005 D-15). A column that a when
// block of the project's config rules takes the weakest class of its
// rules instead, kept before emptied before replaced, so that a column
// that the config keeps in some rows is never named replaced (M-006
// D-02).
func columnClass(table *packs.Table, column string, strict bool) report.Class {
	if table.Locations() != nil {
		// Its rows stay as they are, not swept (M-005 D-26).
		return report.Kept
	}
	kr, _ := table.Column(column)
	c := classOf(kr.Rule)
	if kr.Fields != nil {
		c = report.Replaced
	}
	if c == report.Swept && strict {
		c = report.Emptied
	}
	weakest := table.ConfigWhen(column)
	for _, w := range table.WhenRules(column) {
		wc := classOf(w.Rule)
		if w.Fields != nil {
			wc = report.Replaced
		}
		if weakest {
			if wc == report.Kept || wc == report.Emptied && c == report.Replaced {
				c = wc
			}
			continue
		}
		switch wc {
		case report.Replaced:
			c = report.Replaced
		case report.Emptied:
			if c == report.Kept {
				c = report.Emptied
			}
		}
	}
	return c
}

func classOf(rule packs.Rule) report.Class {
	switch rule {
	case "":
		return report.Swept
	case packs.Keep:
		return report.Kept
	case packs.Empty, packs.EmptyList:
		return report.Emptied
	}
	return report.Replaced
}

// hasTwice reports whether the columns that the values of the INSERT st
// map to, its column list, else the CREATE TABLE's defs, name one
// column twice, in any case.
func hasTwice(st *dump.Statement, defs []column) bool {
	names := st.Columns
	if names == nil {
		names = namesOf(defs)
	}
	seen := make(map[string]bool, len(names))
	for _, n := range names {
		lower := strings.ToLower(n)
		if seen[lower] {
			return true
		}
		seen[lower] = true
	}
	return false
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
	if r.first {
		// The first pass writes nothing: it reads the users rows, and the
		// rows that give the shop's rules, links, and names (M-005).
		switch {
		case r.mode == modeRules && tok.Row >= 0:
			return r.rowToken(tok)
		case r.mode == modeRead && tok.Row >= 0:
			if r.reading != nil {
				r.reading.token(tok, r.shop, r.segment)
			}
			if r.flearn != nil {
				r.flearn.token(tok, r)
			}
		}
		return nil
	}
	return r.modeToken(tok)
}

// modeToken handles a token of the current statement in the run, by the
// statement's mode.
func (r *run) modeToken(tok dump.Token) error {
	switch r.mode {
	case modeDrop, modeEmpty:
		if tok.Type == dump.TokRowClose {
			r.rows++
		}
		return nil
	case modeSweep:
		if r.sweepKey >= 0 {
			return r.sweepKeyToken(tok)
		}
		if tok.Type == dump.TokRowClose {
			r.rows++
		}
		if tok.Row >= 0 && tok.Column >= 0 {
			return r.sweepRowValue(tok)
		}
	case modeRules:
		if tok.Row >= 0 {
			return r.rowToken(tok)
		}
		if r.removable {
			return r.outside(tok)
		}
	case modeKeep:
		if tok.Type == dump.TokRowClose {
			r.rows++
		}
	}
	return r.writeToken(tok)
}

// sweepRowValue writes a value of a row of a table without a rule after
// the sweep, with its column's name and declared length when they are
// known (M-004 D-01, D-15). An unreadable value of a column that the
// dump does not name is counted under its position in the row, as
// "(value N)", so that the report names a column for it (D-09).
func (r *run) sweepRowValue(tok dump.Token) error {
	var c column
	if tok.Column < len(r.cols) {
		c = r.cols[tok.Column]
	}
	where := c.name
	if where == "" {
		where = "(value " + strconv.Itoa(tok.Column+1) + ")"
	}
	counts, err := r.sweepToken(tok, place{name: c.name, limit: c.length, unique: c.unique, room: c.room},
		func() { r.rep.UnreadableColumn(r.stmt.Table, where) })
	r.sweptRows.Add(counts)
	return err
}

// outside handles a token of an INSERT whose rows can leave the output,
// outside its rows. The tokens before the first row are held until the
// first kept row, and those after a row until the next row or the
// delimiter: an INSERT whose rows all leave leaves no statement, and a
// row that leaves takes its comma with it (M-003 plan).
func (r *run) outside(tok dump.Token) error {
	if tok.Type == dump.TokDelimiter {
		if r.written == 0 {
			r.head.reset()
			r.between.reset()
			return nil
		}
		if err := r.flush(&r.between); err != nil {
			return err
		}
		return r.writeToken(tok)
	}
	h := &r.head
	if r.sawRow {
		h = &r.between
	}
	if len(r.head.arena)+len(r.between.arena)+len(tok.Raw) > maxHeld {
		return r.stop(reasonHeldInsert, nil)
	}
	h.add(tok)
	return nil
}

// flush writes the held tokens of h and empties it.
func (r *run) flush(h *held) error {
	for i := range h.toks {
		if err := r.writeToken(h.token(i)); err != nil {
			return err
		}
	}
	h.reset()
	return nil
}

// rowToken handles a token of a row, from its ( through its ).
func (r *run) rowToken(tok dump.Token) error {
	row := &r.row
	switch {
	case tok.Type == dump.TokRowOpen:
		row.decided, row.drop, row.values = false, false, 0
		row.key, row.keyName, row.noRule, row.swept, row.sweptInside = packs.KeyRule{}, nil, false, report.Counts{}, false
		row.fkey, row.fdefs, row.fileKey, row.setEmail = -1, false, nil, false
		for i := range row.at {
			row.at[i] = -1
		}
		row.toks.reset()
		// The tokens since the row before are this row's separator.
		row.sep, r.between = r.between, row.sep
		r.between.reset()
		r.sawRow = true
		if err := r.hold(tok); err != nil {
			return err
		}
		if r.ready() {
			return r.decide()
		}
		return nil
	case tok.Column >= 0:
		if tok.Column >= len(r.cols) {
			return r.stop(reasonValueCount, nil)
		}
		row.values = tok.Column + 1
		if row.drop {
			return nil
		}
		if !row.decided {
			row.at[tok.Column] = len(row.toks.toks)
			if err := r.hold(tok); err != nil {
				return err
			}
			if r.ready() {
				return r.decide()
			}
			return nil
		}
		return r.value(tok, tok.Column)
	case tok.Type == dump.TokRowClose:
		if row.values != len(r.cols) {
			return r.stop(reasonValueCount, nil)
		}
		r.rows++
		if !row.decided {
			if err := r.decide(); err != nil {
				return err
			}
		}
	}
	if row.drop {
		return nil
	}
	if !row.decided {
		return r.hold(tok)
	}
	if tok.Type == dump.TokRowClose {
		r.endKeyRow()
	}
	return r.writeToken(tok)
}

// endKeyRow counts in the report what the sweep changed in a kept row of
// a table of keys: one of a key without a rule, with its key, or one
// whose key's rule keeps its value or rewrites it field by field (M-004
// D-01).
func (r *run) endKeyRow() {
	row := &r.row
	switch {
	case r.kind != kindKeys || r.keyCol < 0 || r.first:
	case row.noRule:
		r.rep.KeySwept(r.stmt.Table, row.keyName, row.swept)
	case row.key.Rule == packs.Keep || row.sweptInside:
		r.rep.KeyKeptSwept(r.stmt.Table, row.swept)
	}
}

// hold keeps a token of a row that is not decided yet.
func (r *run) hold(tok dump.Token) error {
	if len(r.row.toks.arena)+len(tok.Raw) > maxHeld {
		if r.kind == kindUsers {
			return r.stop(reasonHeld, nil)
		}
		return r.stop(reasonHeldRow, nil)
	}
	r.row.toks.add(tok)
	return nil
}

// ready reports whether the row holds the values that its rules need:
// the when columns, the key, the user ID of a row that takes its names
// from its user, and the login, email, display name, and URL of a row
// that takes a users-row replacement.
func (r *run) ready() bool {
	at := r.row.at
	if r.keyCol >= 0 && at[r.keyCol] < 0 ||
		r.userCol >= 0 && at[r.userCol] < 0 || r.urlCol >= 0 && at[r.urlCol] < 0 ||
		r.orderCol >= 0 && at[r.orderCol] < 0 || r.setCol >= 0 && at[r.setCol] < 0 {
		return false
	}
	for _, c := range r.idCols {
		if at[c] < 0 {
			return false
		}
	}
	if r.fcols.active {
		for _, c := range r.fcols.need {
			if at[c] < 0 {
				return false
			}
		}
	}
	for _, c := range r.whenCols {
		if c >= 0 && at[c] < 0 {
			return false
		}
	}
	for _, c := range r.slugCols {
		if at[c] < 0 {
			return false
		}
	}
	for _, cols := range r.addrCols {
		for _, c := range cols {
			if c >= 0 && at[c] < 0 {
				return false
			}
		}
	}
	return true
}

// heldValue returns the decoded value of column c of the row, or nil
// when the row holds no value of it.
func (r *run) heldValue(c int) []byte {
	i := r.row.at[c]
	if i < 0 {
		return nil
	}
	return r.row.toks.token(i).Decode()
}

// decide fixes the row's rules from its when columns, decides from its
// key whether it stays, gets its users-row replacement and its user's
// names, and writes the tokens held so far: after the INSERT's head for
// its first kept row, else after its separator. In the first pass, it
// keeps the users row's new names by its ID and drops the row.
func (r *run) decide() error {
	row := &r.row
	row.decided = true
	r.domainRow = false
	if cap(row.rules) < len(r.cols) {
		row.rules = make([]packs.Rule, len(r.cols))
	}
	row.rules = row.rules[:len(r.cols)]
	if r.hasWhen {
		if cap(row.fields) < len(r.cols) {
			row.fields = make([]packs.KeyRule, len(r.cols))
		}
		row.fields = row.fields[:len(r.cols)]
		// The values of the columns that the when blocks test, "" for
		// one that the INSERT leaves out, which no block's value is.
		r.whenVals = r.whenVals[:0]
		for _, c := range r.whenCols {
			v := ""
			if c >= 0 {
				v = string(r.heldValue(c))
			}
			r.whenVals = append(r.whenVals, v)
		}
		for i, c := range r.cols {
			kr, _ := r.table.RowColumn(r.whenVals, c.name)
			row.rules[i], row.fields[i] = kr.Rule, kr
		}
	} else {
		for i, c := range r.cols {
			row.rules[i] = c.rule
		}
	}
	withForms := r.fcols.active && !r.first
	if withForms {
		r.formRowVals()
	}
	if r.keyCol >= 0 {
		key := r.heldValue(r.keyCol)
		kr, ok := r.table.Keys().Rule(r.stmt.Table, string(key))
		fkey, fdefs := -1, false
		if _, cfg := r.table.Keys().ConfigRule(r.stmt.Table, string(key)); withForms && !cfg {
			// A config key rule takes its keys from the forms blocks of
			// the packs (M-006 D-02).
			fkey, fdefs = r.formKey(key)
		}
		switch {
		case fdefs:
			// A form definition, kept byte for byte (M-008 D-05).
			r.rep.KeyRow(r.stmt.Table, report.KeyKept)
			row.fdefs = true
		case fkey >= 0:
			// A form entry value, by its field's type (M-008 D-05).
			r.rep.KeyRow(r.stmt.Table, report.KeyRewritten)
			row.fkey = fkey
			if forms.FileRowKey(r.fcols.blocks[fkey].f.Reader, string(key)) {
				fk, err := r.fileRowKey(string(key))
				if err != nil {
					return r.stop(r.reasonReplace(), fmt.Errorf("column %s: %w", r.errName(r.cols[r.keyCol].name), err))
				}
				row.fileKey = fk
			}
		case !ok && r.tableStrict:
			// --strict removes the rows of a key without a rule (M-004
			// D-02), but in a table with sweep (M-006 D-01).
			r.rep.KeyWithoutRule(r.stmt.Table, key)
			row.drop = true
		case !ok:
			// Kept and swept (M-004 D-01): counted at the row's end.
			row.noRule = true
		case kr.Rule == packs.Remove:
			r.rep.KeyRow(r.stmt.Table, report.KeyRemoved)
			row.drop = true
		case kr.Rule == packs.Keep:
			r.rep.KeyRow(r.stmt.Table, report.KeyKept)
		default:
			r.rep.KeyRow(r.stmt.Table, report.KeyRewritten)
		}
		row.key, row.keyName = kr, key
		r.domainRow = r.always != nil && domainKey(r.stmt.Table, key)
	}
	var whenVals []string
	if r.hasWhen {
		whenVals = r.whenVals
	}
	if r.table.Extension(whenVals) || r.keyCol >= 0 && row.key.Extension {
		// A row that a pack of a WooCommerce extension rules, removed or
		// not (M-007).
		r.rep.Extension()
	}
	if row.drop {
		row.toks.reset()
		row.sep.reset()
		return nil
	}
	if r.identity {
		var orig pseudo.Original
		for _, c := range r.idCols {
			setOriginal(&orig, r.cols[c].rule, string(r.heldValue(c)))
		}
		u, err := r.gen.User(orig, r.lengths)
		if err != nil {
			return r.stop(r.reasonReplace(), err)
		}
		row.user = u
		if r.first {
			// The first pass reads only the rows of the users tables, and
			// gives the sweep every user of the dump, before the run sweeps
			// a value (D-03).
			url := ""
			if r.urlCol >= 0 {
				url = string(r.heldValue(r.urlCol))
			}
			r.knowUser(orig, u, url)
			r.keepPerson(orig, u)
		}
	}
	if r.first {
		row.drop = true
		row.toks.reset()
		row.sep.reset()
		return nil
	}
	row.hasPerson, row.hasAccount = false, false
	if r.link != nil {
		uid := r.heldValue(r.userCol)
		row.person, row.hasPerson = r.link.byID[string(uid)]
		if u, ok := id(uid); ok && r.userNames != nil {
			// A user with no account name read has none: every name of
			// the row is then a name of its own.
			row.account, row.hasAccount = r.userNames[u], true
		}
	}
	row.customer = nil
	if r.order != nil {
		row.customer = r.order.customerOf(r.heldValue(r.orderCol))
	}
	if r.table.Customer() != "" || r.keyCol >= 0 && r.table.Keys().Customer() != "" &&
		packs.LowerASCII(string(row.keyName)) == r.table.Keys().Customer() {
		// A row of an order: of a table with a customer column (HPOS), or
		// a legacy order's customer key (M-005 D-41).
		r.rep.Order()
	}
	if len(r.addrCols) > 0 {
		r.rowAddresses()
	}
	row.isAddrKey = false
	if r.keyAddr != nil && r.keyCol >= 0 {
		// A row of another order or user ends the key set before it, and
		// writes what that set held, before this row writes anything.
		id := ""
		if r.setCol >= 0 {
			id = string(r.heldValue(r.setCol))
		}
		if !r.set.open || r.set.id != id {
			if err := r.endSet(); err != nil {
				return err
			}
			r.startSet(id)
		}
		row.addrKey, row.isAddrKey = r.keyAddr[packs.LowerASCII(string(row.keyName))]
	}
	row.fperson, row.fentry = nil, withForms && r.fcols.entries
	if withForms && r.fcols.setBlock >= 0 {
		// A row of another form entry ends the entry set before it, as a
		// key set (M-008 D-13).
		if err := r.formRowSet(); err != nil {
			return err
		}
		row.fperson = r.frow[r.fcols.setBlock].person
		if row.fperson == nil && r.keyCol >= 0 {
			// A key set with no submitter: the user whose original email
			// its key ruled email holds (M-008 D-02).
			row.fperson = r.formSetPerson()
			row.setEmail = r.fset.email == "" && row.key.Fields == nil && row.key.Rule == packs.Email
		}
	} else if withForms && r.fcols.payBlock >= 0 {
		// A payment's row, with the submitter of its payment's entry
		// (M-008 D-17).
		row.fperson = r.frow[r.fcols.payBlock].person
	}
	if r.removable {
		before := &row.sep
		if r.written == 0 {
			before = &r.head
		}
		if err := r.flush(before); err != nil {
			return err
		}
		row.sep.reset()
	}
	r.written++
	for i, h := range row.toks.toks {
		tok := row.toks.token(i)
		var err error
		if h.col >= 0 {
			err = r.value(tok, h.col)
		} else {
			err = r.writeToken(tok)
		}
		if err != nil {
			return err
		}
	}
	row.toks.reset()
	return nil
}

// setOriginal sets in orig the value v of a users row's column of the
// rule, when the rule is login, email, or display name.
func setOriginal(orig *pseudo.Original, rule packs.Rule, v string) {
	switch rule {
	case packs.Login:
		orig.Login = v
	case packs.Email:
		orig.Email = v
	case packs.DisplayName:
		// Only compared, so that the row never gets it back (D-30).
		orig.DisplayName = v
	}
}

// knowUser gives the sweep the login, email, display name, and URL (""
// for none) of the current users row with the replacements that the row
// gets for them, so that a swept value equal to one gets the same
// (D-03).
func (r *run) knowUser(orig pseudo.Original, u pseudo.User, url string) {
	r.sw.Know(orig.Login, u.Login)
	r.sw.Know(orig.Email, u.Email)
	r.sw.Know(orig.DisplayName, u.DisplayName)
	r.sw.Know(url, u.URL)
}

// keepPerson keeps, in the first pass, the new display name and login
// of the current users row by its ID. A row with neither a login nor an
// email has no memo in gen, so the run gives it other replacements: its
// ID keeps no names, and the rows of that user draw names of their own.
// A display name or login that the row holds empty (or NULL, or not at
// all) stays so in the output, so the ID keeps none of it, and the names
// that would follow it are drawn on their own. It also keeps the ID of
// the row's original login and email (M-005 D-35).
func (r *run) keepPerson(orig pseudo.Original, u pseudo.User) {
	if r.link == nil || orig.Login == "" && orig.Email == "" {
		return
	}
	id := r.heldValue(r.userCol)
	if len(id) == 0 {
		return
	}
	if orig.Login != "" {
		r.link.byLogin[orig.Login] = string(id)
	}
	if orig.Email != "" {
		r.link.byEmail[packs.LowerASCII(orig.Email)] = string(id)
	}
	var p pseudo.Person
	if orig.DisplayName != "" {
		p.DisplayName = u.DisplayName
	}
	if orig.Login != "" {
		p.Login = u.Login
	}
	if p != (pseudo.Person{}) {
		r.link.byID[string(id)] = p
	}
}

// userPerson returns the new names of the row's user, or nil when the
// row has none: no user column, or a user ID with no users row.
func (row *rowState) userPerson() *pseudo.Person {
	if !row.hasPerson {
		return nil
	}
	return &row.person
}

// value writes the value of column c of a decided row by its rule
// (D-10): each value of a column that no rule names, swept with the
// column's name, or with --strict emptied when it is a string, and of a
// kept column, swept with none (M-004 D-01, D-02, D-15); an empty or
// NULL value as it is; every other value as its replacement. A form
// definition is written as it is, and a form entry value by its field's
// type (M-008).
func (r *run) value(tok dump.Token, c int) error {
	if c == r.valueCol {
		if r.row.setEmail {
			r.fset.email = string(tok.Decode())
		}
		return r.keyValue(tok)
	}
	if r.row.fdefs {
		// A row of a form definition, kept byte for byte in each column,
		// as the copy of Ninja Forms' doubled key and value (M-008).
		return r.writeToken(tok)
	}
	if c == r.keyCol && r.row.fileKey != nil {
		// A file row's key, the hash of its new URL (M-008 D-23).
		return r.writeValue(r.row.fileKey)
	}
	if r.fcols.active {
		if r.fcols.asIs[c] {
			return r.writeToken(tok)
		}
		if b := r.fcols.byValue[c]; b >= 0 {
			return r.formColumnValue(tok, c, b)
		}
	}
	rule := r.row.rules[c]
	fields := &r.cols[c].fields
	if r.hasWhen {
		// The row's when blocks, if any, gave the column its rule.
		fields = &r.row.fields[c]
	}
	if rule == "" && fields.Fields != nil {
		return r.fieldsColumn(tok, c, *fields)
	}
	if rule == "" && r.tableStrict {
		return r.emptyColumn(tok, c)
	}
	if rule == "" || rule == packs.Keep {
		return r.sweepColumn(tok, c, rule)
	}
	if tok.Type == dump.TokNull || tok.Empty() {
		return r.writeToken(tok)
	}
	if rule == packs.Hash && !hasHash(tok) {
		// A value with no hash is kept, as keep keeps it (M-005 report
		// D-29).
		return r.sweepColumn(tok, c, packs.Keep)
	}
	if r.colAddr != nil && r.colAddr[c] && (rule == packs.City || rule == packs.Postcode) {
		// Drawn with its address when the row was decided (D-22).
		return r.writeValue([]byte(r.row.addrOut[c]))
	}
	if r.identity {
		u := &r.row.user
		switch rule {
		case packs.Login:
			return r.writeValue([]byte(u.Login))
		case packs.Slug:
			return r.writeValue([]byte(u.Slug))
		case packs.Email:
			return r.writeValue([]byte(u.Email))
		case packs.URL:
			return r.writeValue([]byte(u.URL))
		case packs.DisplayName:
			return r.writeValue([]byte(nameIn(u.DisplayName, r.stmt.Charset(), r.cols[c].length)))
		case packs.Password:
			return r.writeValue(r.password)
		}
	}
	if rule == packs.EmailSlug {
		return r.emailSlugColumn(c, fields.Value)
	}
	if r.row.fperson != nil {
		// A name of a form entry's row follows the entry's submitter
		// where it is the user's account name, as in its key (M-008 D-02,
		// D-17).
		r.valueUser, r.formNames = r.row.fperson, true
		defer func() { r.valueUser, r.formNames = nil, false }()
	}
	if rule == packs.EmailsInText || rule == packs.NameAndEmail {
		return r.sweptTextColumn(tok, c, rule)
	}
	// WriteValue drops an introducer: the value is read in the
	// connection charset.
	v, err := r.replaceText(rule, fields.Value, tok.Decode(), r.cols[c].length, r.stmt.Charset())
	if err != nil {
		return r.stop(r.reasonReplace(), fmt.Errorf("column %s: %w", r.errName(r.cols[c].name), err))
	}
	return r.writeValue(v)
}

// sweptTextColumn writes the value of column c of a decided row, a
// string that is not empty, under rule, emails-in-text or name-and-email:
// its addresses (and names) replaced and the rest swept as a kept
// column's value is (sweptText), counted as the column's sweep (M-004
// D-01).
func (r *run) sweptTextColumn(tok dump.Token, c int, rule packs.Rule) error {
	col := r.cols[c]
	// WriteValue drops an introducer: the value is read in the
	// connection charset.
	p := place{limit: col.length, kept: true, unique: col.unique, room: col.room, cs: r.stmt.Charset()}
	v, counts, err := r.sweptText(rule, tok.Decode(), p, func() { r.rep.UnreadableColumn(r.stmt.Table, col.name) })
	if err != nil {
		return r.stop(r.reasonReplace(), fmt.Errorf("column %s: %w", r.errName(col.name), err))
	}
	s := &r.sweptCols[c]
	if tok.Type == dump.TokString {
		s.rows++ // the sweep reads strings only
	}
	s.changed.Add(counts)
	return r.writeValue(v)
}

// emailSlugColumn writes the value of column c of a decided row, a
// string that is not empty, under the email-slug rule (M-008 D-03): the
// slug of the email rule's replacement of the row's column source, the
// one that the source gets under the email rule, cut to the column's
// declared length. A row with no value of the source, which the slug
// was made from, gets an empty slug.
func (r *run) emailSlugColumn(c int, source string) error {
	src := slices.IndexFunc(r.cols, func(col column) bool { return strings.ToLower(col.name) == source })
	var orig []byte
	if src >= 0 {
		orig = r.heldValue(src)
	}
	if len(orig) == 0 {
		return r.writeValue(nil)
	}
	email, err := r.email(string(orig), r.cols[src].length)
	if err != nil {
		return r.stop(r.reasonReplace(), fmt.Errorf("column %s: %w", r.errName(r.cols[c].name), err))
	}
	v := emailSlug(email)
	if limit := r.cols[c].length; limit > 0 && len(v) > limit {
		v = strings.TrimRight(v[:limit], "-")
	}
	return r.writeValue([]byte(v))
}

// emailSlug returns the slug that Flamingo gives a contact of email
// (class-contact.php): the email with its @ as -, through WordPress's
// sanitize_title_with_dashes, which writes it in lower case, turns each
// . and space into -, drops every other character but a-z, 0-9, _, and
// -, and folds runs of - into one, with none at either end. A
// replacement email is ASCII, so no accent or %-escape needs its steps.
func emailSlug(email string) string {
	var b strings.Builder
	dash := false
	for _, ch := range strings.ToLower(email) {
		switch {
		case ch == '@' || ch == '.' || ch == ' ' || ch == '-':
			dash = true
			continue
		case ch >= 'a' && ch <= 'z' || ch >= '0' && ch <= '9' || ch == '_':
		default:
			continue
		}
		if dash && b.Len() > 0 {
			b.WriteByte('-')
		}
		dash = false
		b.WriteRune(ch)
	}
	return b.String()
}

// emptyColumn writes, with --strict, the value of column c of a decided
// row that no rule names: a string, a hex literal, or a bit literal
// empty, as a blob written as hex holds text (M-004 D-02, D-33); a
// number and NULL as they are. In a column that a PRIMARY KEY or UNIQUE
// key holds, where empty values would clash, a value gets a filler of
// its own instead, drawn per value and cut to the column's length
// (sweep.KeyFiller; Q-003 D-03); where no such filler can import, the
// run stops (keyFillerRoom). It is counted with the emptied values, as
// its original is gone.
func (r *run) emptyColumn(tok dump.Token, c int) error {
	s := &r.sweptCols[c]
	s.emptied = true
	switch tok.Type {
	case dump.TokString, dump.TokHex, dump.TokBit:
	default:
		return r.writeToken(tok)
	}
	if tok.Empty() {
		return r.writeToken(tok)
	}
	s.empties++
	col := r.cols[c]
	if !col.unique {
		return r.writeValue(nil)
	}
	if why := keyFillerRoom(col); why != "" {
		return r.stop(reasonKeyFiller, fmt.Errorf("table %s: column %s: %s", r.errName(r.stmt.Table), r.errName(col.name), why))
	}
	v, ok := r.sw.KeyFiller(col.length)
	if !ok {
		return r.stop(reasonKeyFiller, fmt.Errorf("table %s: column %s: no free filler fits its %d characters",
			r.errName(r.stmt.Table), r.errName(col.name), col.length))
	}
	return r.writeValue([]byte(v))
}

// keyFillerRoom returns why key column col has no room for a filler of
// sweep.KeyFiller that imports, or "" when it has (Q-003 D-03): a type
// other than a string type, which would turn the filler into another
// value or refuse it, or a key on a prefix of its values, where two
// fillers can share the prefix.
func keyFillerRoom(col column) string {
	switch {
	case col.typ == "":
		return "its type is unknown"
	case !stringTypes[col.typ]:
		return "its type " + col.typ + " is not a string type"
	case col.prefix > 0:
		return "a key holds a prefix of its values"
	}
	return ""
}

// stringTypes are the column types whose values a filler of lowercase
// letters and digits can be (Q-003 D-03).
var stringTypes = map[string]bool{
	"char": true, "varchar": true, "binary": true, "varbinary": true,
	"tinytext": true, "text": true, "mediumtext": true, "longtext": true,
	"tinyblob": true, "blob": true, "mediumblob": true, "longblob": true,
}

// sweepColumn writes the value of column c of a decided row, whose rule
// in the row is rule: none, so the sweep takes the column's name, or
// keep, so it takes none and matches no known user (M-004 D-01, D-15,
// D-27).
func (r *run) sweepColumn(tok dump.Token, c int, rule packs.Rule) error {
	col := r.cols[c]
	p := place{limit: col.length, kept: rule == packs.Keep, unique: col.unique, room: col.room}
	if rule == "" {
		p.name = col.name
	}
	counts, err := r.sweepToken(tok, p, func() { r.rep.UnreadableColumn(r.stmt.Table, col.name) })
	s := &r.sweptCols[c]
	if tok.Type == dump.TokString && !tok.Empty() {
		s.rows++ // the sweep reads strings only
	}
	s.changed.Add(counts)
	return err
}

// keyValue writes the value of a kept row of a table of keys by its
// key's rule: swept with the key's name for a key without a rule, and
// with none and no known user for keep (M-004 D-01, D-15, D-27); as it is for an empty or NULL
// value (D-10); with the fields of its serialized or JSON value replaced
// (fieldsValue); else replaced whole.
func (r *run) keyValue(tok dump.Token) error {
	switch {
	case r.row.fdefs:
		// A form definition, kept byte for byte, not swept (M-008).
		return r.writeToken(tok)
	case r.row.fkey >= 0:
		return r.formKeyValue(tok)
	}
	if r.row.isAddrKey {
		return r.keyAddressValue(tok, r.row.addrKey)
	}
	kr := r.row.key
	if r.row.noRule || kr.Rule == packs.Keep {
		return r.sweepKeyValue(tok)
	}
	if tok.Type == dump.TokNull || tok.Empty() {
		return r.writeToken(tok)
	}
	if kr.Rule == packs.Hash && !hasHash(tok) {
		// A value with no hash is kept, as keep keeps it (M-005 report
		// D-29), and its sweep is counted with the key's table.
		r.row.sweptInside = true
		return r.sweepKeyValue(tok)
	}
	if kr.Fields == nil && (kr.Rule == packs.EmailsInText || kr.Rule == packs.NameAndEmail) {
		// The addresses (and names) replaced and the rest swept, as a
		// kept value is, counted with the key's table; a name with no
		// user of its own address follows the entry's submitter, as a
		// name key does (M-008 D-02).
		col := r.cols[r.valueCol]
		p := place{limit: col.length, kept: true, unique: col.unique, room: col.room, cs: r.stmt.Charset()}
		r.valueUser, r.formNames = r.row.fperson, r.row.fentry
		v, counts, err := r.sweptText(kr.Rule, tok.Decode(), p, func() { r.rep.Unreadable(r.stmt.Table, r.row.keyName) })
		r.valueUser, r.formNames = nil, false
		if err != nil {
			return r.stop(r.reasonReplace(), fmt.Errorf("column %s: %w", r.errName(col.name), err))
		}
		r.row.swept.Add(counts)
		r.row.sweptInside = true
		return r.writeValue(v)
	}
	if kr.Fields == nil {
		col := r.cols[r.valueCol]
		// A name of a form entry's key follows the entry's submitter where
		// it is the user's account name (M-008 D-02).
		r.valueUser, r.formNames = r.row.fperson, r.row.fentry
		v, err := r.replaceText(kr.Rule, kr.Value, tok.Decode(), col.length, r.stmt.Charset())
		r.valueUser, r.formNames = nil, false
		if err != nil {
			return r.stop(r.reasonReplace(), fmt.Errorf("column %s: %w", r.errName(col.name), err))
		}
		return r.writeValue(v)
	}
	// The fields that no rule touches are swept after the rewrite, with
	// the key's name and no known user, as inside a kept value (M-004
	// D-01, D-21 withdrawn, D-27).
	col := r.cols[r.valueCol]
	if elseHash(kr, tok) {
		return r.hashValue(tok, col.name, col.length)
	}
	counts, read, err := r.fieldsValue(tok, col.name, kr, place{name: string(r.row.keyName), limit: col.length, kept: true},
		func() { r.rep.Unreadable(r.stmt.Table, r.row.keyName) })
	r.row.swept.Add(counts)
	r.row.sweptInside = read
	return err
}

// sweepKeyValue writes the value of a kept row of a table of keys whose
// key has no rule, swept with the key's name, or whose rule keeps it,
// swept with none and no known user (M-004 D-01, D-15, D-27).
func (r *run) sweepKeyValue(tok dump.Token) error {
	col := r.cols[r.valueCol]
	p := place{limit: col.length, kept: !r.row.noRule, unique: col.unique, room: col.room}
	if r.row.noRule {
		p.name = string(r.row.keyName)
	}
	counts, err := r.sweepToken(tok, p,
		func() { r.rep.Unreadable(r.stmt.Table, r.row.keyName) })
	r.row.swept.Add(counts)
	return err
}

// fieldsColumn writes the value of column c of a decided row, whose
// rules kr are those of the fields of its serialized or JSON value
// (fieldsValue): the fields that no rule touches are swept with the
// column's name and no known user, as inside a kept value, and counted
// as the column's sweep (M-004 D-01, D-27; M-005 D-15). A hash that
// kr's else rule takes gets the hash rule's replacement (M-005 D-30).
func (r *run) fieldsColumn(tok dump.Token, c int, kr packs.KeyRule) error {
	col := r.cols[c]
	if elseHash(kr, tok) {
		return r.hashValue(tok, col.name, col.length)
	}
	counts, _, err := r.fieldsValue(tok, col.name, kr,
		place{name: col.name, limit: col.length, kept: true, unique: col.unique, room: col.room},
		func() { r.rep.UnreadableColumn(r.stmt.Table, col.name) })
	s := &r.sweptCols[c]
	if tok.Type == dump.TokString && !tok.Empty() {
		s.rows++ // the sweep reads strings only
	}
	s.changed.Add(counts)
	return err
}

// fieldsValue writes a row value of the column named column whose rule
// kr rewrites the fields of its PHP-serialized value, or of its JSON
// value with kr.JSON (M-005 D-15): each string that a field's rule names
// replaced, then each other string of it swept at p (ruledValue). An
// empty or NULL value stays as it is (D-10). A value that cannot be read
// with its rules, as not serialized or not JSON, or as a rule's path
// meets its data in another shape, is emptied, or becomes a filler in a key
// column (unread), and unreadable is called
// (M-003 D-05, M-004 D-09), as it is for each string inside it that
// looks serialized and cannot be read whole, which is emptied alone. A
// value that its rules take past the column's declared length gets
// their replacements fitted into the room that the column leaves (M-005
// D-33); one that no fitted replacements fit, or a rule that cannot give
// a value, stops the run. It returns what the
// sweep changed in the value, and read: the value was read with its
// rules and swept.
func (r *run) fieldsValue(tok dump.Token, column string, kr packs.KeyRule, p place,
	unreadable func()) (counts report.Counts, read bool, err error) {
	if tok.Type == dump.TokNull || tok.Empty() {
		return report.Counts{}, false, r.writeToken(tok)
	}
	orig := tok.Decode()
	// The rewritten value keeps the token's introducer (WriteValueLike),
	// so that its names are written in the introducer's charset.
	p.cs = tok.Charset(r.stmt.Charset())
	var ferr error
	var addrs *valueAddresses
	if len(kr.Addresses) > 0 {
		addrs = r.readValueAddresses(orig, kr)
	}
	r.valueUser = r.readValueUser(orig, kr)
	if r.valueUser == nil && r.valueCol >= 0 {
		// Else, in a form entry's key, the entry's submitter (M-008 D-02).
		r.valueUser = r.row.fperson
	}
	r.formNames = r.row.fentry
	defer func() { r.valueUser, r.formNames = nil, false }()
	var kept keptFields
	p.unswept = kr.Unswept
	v, did, err := ruledValue(r.sw, orig, r.fieldRules(kr, p.cs, addrs, &kept, &ferr), kr.JSON, p)
	did.counts = either(did.counts, kept.total())
	did.unreadable += len(kept.unreadable)
	if err != nil && !errors.Is(err, errNoRoom) {
		// The rewrite's errors all mean a value that cannot be read with
		// its rules; any other would be read the same way, so that
		// nothing unread is copied (D-05).
		unreadable()
		return report.Counts{}, false, r.writeValue(unread(r.sw, orig, p.limit, p.unique, p.room))
	}
	if ferr == nil {
		ferr = err
	}
	if ferr != nil {
		return report.Counts{}, false, r.stop(r.reasonReplace(), fmt.Errorf("column %s: %w", r.errName(column), ferr))
	}
	for range did.unreadable {
		unreadable()
	}
	r.neverN += did.counts.Never
	if addrs != nil {
		for i := range addrs.found {
			r.count(&addrs.found[i])
		}
	}
	if bytes.Equal(v, orig) {
		// Nothing changed: the value keeps its bytes as written.
		return countsOf(did.counts), true, r.writeToken(tok)
	}
	// The value keeps the original's other bytes: in the original
	// token's form, so that they keep its character set.
	return countsOf(did.counts), true, r.writeValueLike(tok, v)
}

// fieldRules returns the rewrite rules of the fields of kr, in a value
// that the server reads in cs; the first error of a replacement goes to
// ferr, and its string stays as it is. A city or postcode of an address
// takes its value from addrs, drawn with its address (D-25). In a serialized value, a name is
// written as cs holds it, and in cp1252 bytes under latin1 its s: counts
// its UTF-8 bytes (M-010 D-22), as does a literal rule's text (M-007
// D-07). In a JSON value, a name stays in UTF-8
// under latin1 and is written with \u for each character from U+0080,
// as PHP's json_encode() writes it by default, so that the JSON text
// stays ASCII, which latin1 holds (M-010 AC-03). Each rule's draw gives
// its replacement in fewer characters too, for a value that the full
// replacements take past its column (M-005 D-33). A kept field is still
// swept, as a kept column is, into kept (F-22).
func (r *run) fieldRules(kr packs.KeyRule, cs dump.Charset, addrs *valueAddresses, kept *keptFields, ferr *error) []fieldRule {
	rules := make([]fieldRule, len(kr.Fields))
	for i, f := range kr.Fields {
		rule, rcs := f.Rule, cs
		rr := rewrite.Rule{Path: f.Path, All: rule == packs.EmptyAll}
		switch {
		case kr.JSON && cs == dump.CharsetLatin1:
			rcs, rr.ASCII = dump.CharsetUTF8, true
		case !kr.JSON && cs == dump.CharsetLatin1 && (nameRule(rule) || rule == packs.Literal || rule == packs.NameAndEmail):
			rr.Count = cp1252Len[[]byte]
		}
		path, text := f.Path, f.Value
		draw := func(old []byte, limit int) ([]byte, error) {
			if rule == packs.Keep {
				return kept.sweep(r.sw, old, limit, rcs), nil
			}
			if rule == packs.EmailsInText || rule == packs.NameAndEmail {
				return r.sweptField(rule, old, limit, rcs, kept)
			}
			if rule == packs.City || rule == packs.Postcode {
				if v, ok := addrs.value(path); ok && (limit == 0 || utf8.RuneCountInString(v) <= limit) {
					return []byte(v), nil
				}
			}
			v, err := r.replaceText(rule, text, old, limit, rcs)
			if r.mode == modeSweep && err == nil && !bytes.Equal(v, old) {
				// In a table without a rule, a field's rule only empties
				// (packs.OtherPrefixKeys.Rule), and a value that it changes
				// counts as one that a name hint emptied (sweepKeyRowValue).
				kept.counts.NameHint = 1
			}
			return v, err
		}
		rr.Replace = func(old []byte) []byte {
			v, err := draw(old, 0)
			if err != nil {
				if *ferr == nil {
					*ferr = err
				}
				return old
			}
			return v
		}
		rules[i] = fieldRule{rule: rr, draw: draw, exact: rule == packs.Literal}
	}
	return rules
}

// fieldRule is the rule of the strings at a path inside a serialized or
// JSON value (fieldRules): rule, whose Replace gives each its full
// replacement, and draw, which gives the replacement of old in limit
// characters (0 for none), or an error when none fits, for a value that
// the full replacements take past its column (M-005 D-33); exact: the
// literal rule, whose text is never cut or emptied (M-007 D-07).
type fieldRule struct {
	rule  rewrite.Rule
	draw  func(old []byte, limit int) ([]byte, error)
	exact bool
}

// replace returns the replacement of a decoded value under a rule, outside
// the users-row replacement of a row: in a table whose rows take none, in
// a key's value, and in a field of a serialized value. An empty value
// stays empty (D-10). limit is the declared length in characters, zero
// for none; every replacement but a realistic name is ASCII, and a
// display, first, or last name is written as cs, the charset that the
// server reads the written value in, holds it (M-010 D-03). The error
// names no value.
func (r *run) replace(rule packs.Rule, orig []byte, limit int, cs dump.Charset) ([]byte, error) {
	if len(orig) == 0 || rule == packs.Keep {
		return orig, nil
	}
	s := string(orig)
	var v string
	var err error
	switch rule {
	case packs.Empty, packs.EmptyAll: // EmptyAll: each string under a field's path
	case packs.EmptyList:
		v = "[]"
	case packs.Login:
		var u pseudo.User
		u, err = r.gen.User(pseudo.Original{Login: s}, pseudo.Lengths{Login: limit})
		v = u.Login
	case packs.Slug:
		var u pseudo.User
		u, err = r.gen.User(pseudo.Original{Login: s}, pseudo.Lengths{Slug: limit})
		v = u.Slug
	case packs.Email:
		v, err = r.email(s, limit)
	case packs.EmailOrID:
		// A user ID stays; a guest's email gets the email rule's
		// replacement (M-005 report D-29).
		if wcloc.Digits(s) {
			return orig, nil
		}
		v, err = r.email(s, limit)
	case packs.IDEmail:
		v, err = r.idEmail(s, limit)
	case packs.EmailList:
		v, err = r.emailList(s, limit)
	case packs.EmailsInText:
		v, err = r.emailsInText(s, limit)
	case packs.NameAndEmail:
		v, err = r.nameAndEmail(s, limit, cs)
	case packs.Hash:
		v, err = r.gen.Hash(s)
	case packs.URL:
		v, err = fixed(siteURL, limit, false)
	case packs.DisplayName:
		v, err = r.gen.Name(s, nil, limit)
	case packs.Name:
		v, err = r.nameValue(s, limit)
	case packs.SenderName:
		v, err = r.nameWithTags(s, limit)
	case packs.NameOrEmail:
		// An email gets the email rule's replacement, any other value the
		// name rule's (M-008 D-18).
		if strings.Contains(s, "@") {
			v, err = r.email(s, limit)
			break
		}
		v, err = r.nameValue(s, limit)
	case packs.Password:
		v, err = fixed(pseudo.Password, limit, true)
	case packs.FirstName:
		v, err = r.gen.FirstName(s, r.namePerson(s, false), limit)
	case packs.LastName:
		v, err = r.gen.LastName(s, r.namePerson(s, true), limit)
	case packs.Nickname:
		v, err = r.gen.Nickname(s, r.row.userPerson(), limit)
	case packs.IP:
		v, err = r.gen.IP(s, limit)
	case packs.Filler:
		v = r.gen.Filler(s, limit)
	case packs.PostPassword:
		v, err = fixed(pseudo.PostPassword, limit, true)
	case packs.Phone:
		v = r.sw.Phone(s, sweep.Field{Limit: limit})
	case packs.Street:
		v = pseudo.Street(s, limit)
	case packs.Company:
		v = pseudo.Company(s, limit)
	case packs.City, packs.Postcode:
		v = r.addressValue(rule, s, limit)
	case packs.FileURL:
		v, err = r.gen.FileURL(s, limit)
	default:
		// A rule that the run does not know: stop rather than copy the
		// value.
		return nil, fmt.Errorf("unknown rule %q", rule)
	}
	if err != nil {
		return nil, err
	}
	if nameRule(rule) {
		v = nameIn(v, cs, limit)
	}
	return []byte(v), nil
}

// nameWithTags returns the sender-name rule's replacement of orig, a
// form notification's sender name, whose merge tags ({site_name},
// {wp:site_title}, {Name (First):1.3}, {inputs.email}, {field_id="3"})
// keep their bytes (M-008 AC-03): a value that holds no other letter
// stays as it is, and each run of text between the tags that holds a
// letter gets a name of its own (nameValue), its spaces kept. A tag is
// one of mergeTags, so a name in brackets or braces ([Ann Lee], {Ann
// Lee}) gets a name (F-118).
func (r *run) nameWithTags(orig string, limit int) (string, error) {
	tags := mergeTags(orig)
	if len(tags) == 0 {
		return r.nameValue(orig, limit)
	}
	var texts [][2]int // the runs of text with a letter, trimmed
	around := utf8.RuneCountInString(orig)
	at := 0
	for _, t := range append(tags, [2]int{len(orig), len(orig)}) {
		seg := orig[at:t[0]]
		if trimmed := strings.TrimSpace(seg); strings.IndexFunc(trimmed, unicode.IsLetter) >= 0 {
			start := at + strings.Index(seg, trimmed)
			texts = append(texts, [2]int{start, start + len(trimmed)})
			around -= utf8.RuneCountInString(trimmed)
		}
		at = t[1]
	}
	if len(texts) == 0 {
		return orig, nil
	}
	build := func(room int) (string, error) {
		var b strings.Builder
		at := 0
		for _, t := range texts {
			v, err := r.nameValue(orig[t[0]:t[1]], room)
			if err != nil {
				return "", err
			}
			b.WriteString(orig[at:t[0]] + v)
			at = t[1]
		}
		b.WriteString(orig[at:])
		return b.String(), nil
	}
	v, err := build(0)
	if err != nil || limit == 0 || utf8.RuneCountInString(v) <= limit {
		return v, err
	}
	room := (limit - around) / len(texts)
	if room < 1 {
		return "", fmt.Errorf("the column declares %d characters, too few for a replacement", limit)
	}
	return build(room)
}

// mergeTags returns the byte spans of the merge tags of s, in order: a
// {…} with no brace and no @ inside, whose text is a merge tag of the
// grammar of one of the four plugins whose sender names the rule takes
// (mergeTagText). None of them writes a tag in square brackets (F-118).
func mergeTags(s string) [][2]int {
	var out [][2]int
	for i := 0; i < len(s); i++ {
		if s[i] != '{' {
			continue
		}
		j := strings.IndexAny(s[i+1:], "{}@")
		if j < 0 || s[i+1+j] != '}' || !mergeTagText(s[i+1:i+1+j]) {
			continue
		}
		out = append(out, [2]int{i, i + j + 2})
		i += j + 1
	}
	return out
}

// mergeTagText reports whether t, the text inside a {…}, is a merge tag
// of Gravity Forms, Fluent Forms, Ninja Forms, or WPForms, as each
// plugin's own pattern reads it (F-118, F-120):
//
//   - a word: {admin_email}, {site_name}, {all_fields};
//   - words joined by dots, Fluent Forms': {inputs.email},
//     {wp.admin_email}, {inputs.names.first_name}; and its date
//     smartcode, date. and a PHP date format (phpDateFormat):
//     {date.m/d/Y}, {date.d M Y};
//   - a word, a colon, and a value with no space, Ninja Forms' and
//     Gravity Forms': {wp:site_title}, {field:email_1},
//     {user:display_name}, {all_fields:noadmin};
//   - a Gravity Forms date tag with its options and a PHP date format
//     (gfDateTag): {date_created:format:d M Y};
//   - a Gravity Forms field tag (gfFieldTag): any label, a colon, a
//     field or input ID, and maybe a colon and Gravity Forms' own
//     modifiers: {Name (First):1.3}, {Phone: Mobile:3},
//     {Email:2:value}, {Date:4:year, urlencode};
//   - a word and attributes word="value", WPForms': {field_id="3"},
//     {query_var key="ref"}, {date format="F j, Y"}.
//
// A word is ASCII letters, digits, and _, not starting with a digit;
// a dot-joined part may hold - too. No tag holds a line break. Any other
// braced text, such as a name with a space ({Ann Lee}, {date.Ann Lee},
// {X:1:Ann Lee}, {created_by:Ann Lee}), is no tag.
func mergeTagText(t string) bool {
	word := func(s string) bool {
		if s == "" || s[0] >= '0' && s[0] <= '9' {
			return false
		}
		return strings.IndexFunc(s, func(c rune) bool { return !isWordByte(c) }) < 0
	}
	if word(t) {
		return true
	}
	if strings.ContainsAny(t, "\r\n") {
		return false
	}
	if format, ok := strings.CutPrefix(t, "date."); ok && phpDateFormat(format) {
		return true
	}
	if parts := strings.Split(t, "."); len(parts) > 1 && word(parts[0]) {
		dotted := true
		for _, p := range parts[1:] {
			if p == "" || strings.IndexFunc(p, func(c rune) bool { return !isWordByte(c) && c != '-' }) >= 0 {
				dotted = false
			}
		}
		if dotted {
			return true
		}
	}
	if head, rest, ok := strings.Cut(t, ":"); ok && word(head) && rest != "" {
		if !strings.ContainsAny(rest, " \t") || gfDateTag(head, rest) {
			return true
		}
	}
	if m := gfFieldTag.FindStringSubmatch(t); m != nil && (m[1] == "" || gfModifiers(m[2])) {
		return true
	}
	return wpformsTag(t, word)
}

// gfFieldTag is the text of a Gravity Forms field merge tag, by its own
// pattern '/{[^{]*?:(\d+(\.\w+)?)(:(.*?))?}/mi' (common.php:1469 of
// 3.2.3.1): a label, a colon, a field ID and maybe a dot and an input,
// and maybe a colon and the modifiers, the second submatch.
var gfFieldTag = regexp.MustCompile(`^[^{]*?:\d+(?:\.\w+)?(:(.*))?$`)

// gfFieldModifiers are the modifiers of a Gravity Forms field merge tag
// that Gravity Forms 3.2.3.1 reads (common.php replace_field_variable,
// includes/fields/*.php get_value_merge_tag, the date field's list).
var gfFieldModifiers = []string{
	"value", "label", "admin", "numeric", "qty", "price", "currency", "urlencode", "text", "html", "url",
	"download", "clean", "id", "img_url", "title", "caption", "description", "alt", "e164", "code", "count",
	"hour", "minute", "ampm", "year", "month", "day", "ymd", "ymd_dash", "ymd_dot", "ymd_slash", "mdy",
	"mdy_dash", "mdy_dot", "mdy_slash", "dmy", "dmy_dash", "dmy_dot", "dmy_slash",
}

// gfModifiers reports whether s is a comma-separated list of Gravity
// Forms field modifiers, each trimmed and without case, as Gravity Forms
// splits them (common.php:7486-7490).
func gfModifiers(s string) bool {
	for m := range strings.SplitSeq(s, ",") {
		if !slices.Contains(gfFieldModifiers, strings.ToLower(strings.TrimSpace(m))) {
			return false
		}
	}
	return true
}

// gfDateTag reports whether head and rest, a tag's text before and after
// its first colon, are a Gravity Forms date tag (common.php:1705-1760 of
// 3.2.3.1): date_created, date_updated, payment_date, or today, and
// colon-separated options (human, diff, raw, timestamp, time), format
// followed by a PHP date format whose colons are escaped (\:).
func gfDateTag(head, rest string) bool {
	if !slices.Contains([]string{"date_created", "date_updated", "payment_date", "today"}, strings.ToLower(head)) {
		return false
	}
	parts := strings.Split(strings.ReplaceAll(rest, `\:`, "\x00"), ":")
	for i := 0; i < len(parts); i++ {
		switch parts[i] {
		case "human", "diff", "raw", "timestamp", "time":
		case "format":
			i++
			if i == len(parts) || !phpDateFormat(strings.ReplaceAll(parts[i], "\x00", `\:`)) {
				return false
			}
		default:
			return false
		}
	}
	return true
}

// phpDateFormat reports whether s is a PHP date format as a sender's
// merge tag holds one: PHP date format letters, each alone between
// separators (/ - . : , and space) or with the S suffix after d or j
// (jS), and backslash escapes. So a word such as Ann, whose letters are
// format letters too, is no date format.
func phpDateFormat(s string) bool {
	const letters = "dDjlNSwzWFmMntLoXxYyaABgGhHisuveIOPpTZcrU"
	if s == "" {
		return false
	}
	prev := byte(0) // the format letter just before, 0 after a separator
	for i := 0; i < len(s); i++ {
		c := s[i]
		switch {
		case c == '\\':
			if i++; i == len(s) {
				return false
			}
			prev = 0
		case strings.IndexByte("/-.:, ", c) >= 0:
			prev = 0
		case strings.IndexByte(letters, c) < 0:
			return false
		case prev == 0:
			prev = c
		case c == 'S' && (prev == 'd' || prev == 'j'):
			prev = 'S'
		default:
			return false
		}
	}
	return true
}

// isWordByte reports whether c is an ASCII letter, digit, or _.
func isWordByte(c rune) bool {
	return c == '_' || c >= '0' && c <= '9' || c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z'
}

// wpformsTag reports whether t is a WPForms merge tag with attributes:
// word="value" pairs, each after a space, the first maybe right at the
// start ({field_id="3"}) or after a word and a space ({query_var
// key="ref"}); a value holds no ".
func wpformsTag(t string, word func(string) bool) bool {
	rest := t
	if head, tail, ok := strings.Cut(t, " "); ok && word(head) {
		rest = tail
	}
	attrs := 0
	for {
		rest = strings.TrimLeft(rest, " ")
		if rest == "" {
			return attrs > 0
		}
		name, after, ok := strings.Cut(rest, `="`)
		if !ok || !word(name) {
			return false
		}
		_, tail, ok := strings.Cut(after, `"`)
		if !ok || tail != "" && tail[0] != ' ' {
			return false
		}
		rest, attrs = tail, attrs+1
	}
}

// nameValue returns the name rule's replacement of orig: in a form
// entry, as the entry's own names (M-008 D-02), else a full name of the
// row's user or of the user whom a serialized or JSON value names.
func (r *run) nameValue(orig string, limit int) (string, error) {
	if r.formNames {
		return r.formName(packs.Name, orig, limit, r.valueUser)
	}
	return r.fullName(orig, r.fullNamePerson(orig), limit)
}

// replaceText returns the replacement of a decoded value under a rule as
// replace does, and under the literal rule its text (M-007 D-07), which
// an empty value does not take (D-10).
func (r *run) replaceText(rule packs.Rule, text string, orig []byte, limit int, cs dump.Charset) ([]byte, error) {
	if rule != packs.Literal {
		return r.replace(rule, orig, limit, cs)
	}
	if len(orig) == 0 {
		return orig, nil
	}
	return literal(text, limit, cs)
}

// literal returns the text of a literal rule (M-007 D-07), UTF-8, as cs
// holds it: as nameIn writes a name, so in cp1252 bytes under latin1.
// It is never cut: a text longer than limit characters (zero for none)
// is an error, which quotes no part of it.
func literal(text string, limit int, cs dump.Charset) ([]byte, error) {
	v := nameIn(text, cs, 0)
	n := len(v)
	if cs == dump.CharsetUTF8 {
		n = utf8.RuneCountInString(v)
	}
	if limit > 0 && n > limit {
		return nil, fmt.Errorf("the column declares %d characters, too few for the rule's text", limit)
	}
	return []byte(v), nil
}

// email returns the email rule's replacement of orig, an email or any
// other text: one per original email in ASCII lower case across the run,
// as a users row gets it, fitted to limit characters (zero for none).
func (r *run) email(orig string, limit int) (string, error) {
	u, err := r.gen.User(pseudo.Original{Email: orig}, pseudo.Lengths{Email: limit})
	return u.Email, err
}

// idEmail returns the id-email rule's replacement of orig, a user ID and
// an email as <digits>:<email>, the form of a coupon's _used_by_email
// (M-005 report D-29): the prefix stays, and the email after it gets the
// email rule's replacement, fitted to what limit leaves; a value with no
// such prefix is an email whole, and a prefix with nothing after it
// stays as it is.
func (r *run) idEmail(orig string, limit int) (string, error) {
	id, email, ok := strings.Cut(orig, ":")
	if !ok || !wcloc.Digits(id) {
		return r.email(orig, limit)
	}
	if email == "" {
		return orig, nil
	}
	room := 0
	if limit > 0 {
		if room = limit - len(id) - 1; room < 1 {
			return "", fmt.Errorf("the column declares %d characters, too few for a replacement", limit)
		}
	}
	v, err := r.email(email, room)
	if err != nil {
		return "", err
	}
	return id + ":" + v, nil
}

// emailList returns the email-list rule's replacement of orig, a list of
// addresses separated by commas, as a WooCommerce email's recipients
// (M-005 D-45): each address, without the spaces around it, gets the
// email rule's replacement, the one that it gets everywhere in the run,
// and the commas and spaces stay; a part with no address (notAddress)
// stays as it is. When the full replacements take more than limit
// characters (zero for none), each address gets an even share of the
// room that the commas and spaces and the kept parts leave.
func (r *run) emailList(orig string, limit int) (string, error) {
	parts := strings.Split(orig, ",")
	n, around := 0, len(parts)-1 // the addresses, and the characters around them
	for _, p := range parts {
		addr := strings.TrimSpace(p)
		if notAddress(addr) {
			around += utf8.RuneCountInString(p)
			continue
		}
		n++
		around += utf8.RuneCountInString(p) - utf8.RuneCountInString(addr)
	}
	if n == 0 {
		return orig, nil
	}
	build := func(room int) (string, error) {
		var b strings.Builder
		for i, p := range parts {
			if i > 0 {
				b.WriteByte(',')
			}
			addr := strings.TrimSpace(p)
			if notAddress(addr) {
				b.WriteString(p)
				continue
			}
			v, err := r.email(addr, room)
			if err != nil {
				return "", err
			}
			at := strings.Index(p, addr)
			b.WriteString(p[:at] + v + p[at+len(addr):])
		}
		return b.String(), nil
	}
	v, err := build(0)
	if err != nil || limit == 0 || utf8.RuneCountInString(v) <= limit {
		return v, err
	}
	room := (limit - around) / n
	if room < 1 {
		return "", fmt.Errorf("the column declares %d characters, too few for a replacement", limit)
	}
	return build(room)
}

// emailsInText returns the emails-in-text rule's replacement of orig, a
// text that holds email addresses, such as a form's confirmation message
// or a mail's Reply-To and Cc headers (M-008 D-16): each address that
// sweep.Addresses finds, at a reserved domain too, gets the email rule's
// replacement, the one that it gets everywhere in the run, and every
// other byte stays. When the full replacements take more than limit
// characters (zero for none), each address gets an even share of the
// room that the kept text leaves.
func (r *run) emailsInText(orig string, limit int) (string, error) {
	spans := sweep.Addresses(orig)
	if len(spans) == 0 {
		return orig, nil
	}
	around := utf8.RuneCountInString(orig)
	for _, sp := range spans {
		around -= sp[1] - sp[0] // an address is ASCII
	}
	build := func(room int) (string, error) {
		var b strings.Builder
		at := 0
		for _, sp := range spans {
			v, err := r.email(orig[sp[0]:sp[1]], room)
			if err != nil {
				return "", err
			}
			b.WriteString(orig[at:sp[0]] + v)
			at = sp[1]
		}
		b.WriteString(orig[at:])
		return b.String(), nil
	}
	v, err := build(0)
	if err != nil || limit == 0 || utf8.RuneCountInString(v) <= limit {
		return v, err
	}
	room := (limit - around) / len(spans)
	if room < 1 {
		return "", fmt.Errorf("the column declares %d characters, too few for a replacement", limit)
	}
	return build(room)
}

// nameAndEmail returns the name-and-email rule's replacement of orig, a
// text of names and email addresses, such as Flamingo's sender "Name
// <address>" or a contact's "address\nName" (M-008 D-21), whose names
// are written as cs holds them: each address that sweep.Addresses finds
// gets the email rule's replacement, as under emails-in-text, and each
// name (textParts) the name rule's, which follows the user whom its
// address names where the name is that user's account name (M-005
// D-35), else the name rule's own link. Every other byte stays: the
// spaces, quotes, and brackets around a name, a blank line, and the text
// around an address that no name comes before. When the full
// replacements take more than limit characters (zero for none), each
// part gets an even share of the room that the kept text leaves.
func (r *run) nameAndEmail(orig string, limit int, cs dump.Charset) (string, error) {
	parts := textParts(orig)
	if len(parts) == 0 {
		return orig, nil
	}
	around := utf8.RuneCountInString(orig)
	for _, pt := range parts {
		around -= utf8.RuneCountInString(orig[pt.start:pt.end])
	}
	build := func(room int) (string, error) {
		var b strings.Builder
		at := 0
		for _, pt := range parts {
			var v string
			var err error
			if pt.name {
				v, err = r.textName(orig[pt.start:pt.end], pt.addr, room, cs)
			} else {
				v, err = r.email(orig[pt.start:pt.end], room)
			}
			if err != nil {
				return "", err
			}
			b.WriteString(orig[at:pt.start] + v)
			at = pt.end
		}
		b.WriteString(orig[at:])
		return b.String(), nil
	}
	v, err := build(0)
	if err != nil || limit == 0 || utf8.RuneCountInString(v) <= limit {
		return v, err
	}
	room := (limit - around) / len(parts)
	if room < 1 {
		return "", fmt.Errorf("the column declares %d characters, too few for a replacement", limit)
	}
	return build(room)
}

// textName returns the name rule's replacement of orig, a name inside a
// text under name-and-email, in limit characters (zero for none), as cs
// holds it: the new display name of the user whose original email is
// addr where orig is that user's account name (M-008 D-21, M-005 D-35),
// else what the name rule gives it.
func (r *run) textName(orig, addr string, limit int, cs dump.Charset) (string, error) {
	var v string
	var err error
	if c := r.emailUser(addr); c != nil {
		v, err = r.formName(packs.Name, orig, limit, c)
	} else {
		v, err = r.nameValue(orig, limit)
	}
	if err != nil {
		return "", err
	}
	return nameIn(v, cs, limit), nil
}

// emailUser returns the user of the users table of the current table's
// prefix whose original email is email, compared without ASCII case,
// with the user's account name, or nil: for an empty email, or for no
// such user.
func (r *run) emailUser(email string) *customer {
	if email == "" {
		return nil
	}
	prefix := r.table.Prefix(r.stmt.Table)
	p := r.linkOf(prefix)
	if p == nil {
		return nil
	}
	uid, ok := p.byEmail[packs.LowerASCII(email)]
	if !ok {
		return nil
	}
	c := &customer{}
	if c.person, c.hasPerson = p.byID[uid]; !c.hasPerson {
		return nil
	}
	if n, ok := id([]byte(uid)); ok {
		c.name = r.shop.namesOf(r.segment, prefix)[n]
	}
	return c
}

// textPart is a part of a text that name-and-email replaces, at its byte
// offsets start and end: an email address, or with name a name, whose
// user is that of addr, its address ("" for none).
type textPart struct {
	start, end int
	name       bool
	addr       string
}

// textParts returns the parts of text that name-and-email replaces, in
// order (M-008 D-21): each email address that sweep.Addresses finds;
// before an address in <>, the text from the start of its line or the
// end of the previous address, without the spaces, commas, semicolons,
// and double quotes around it, a name of that address; and a line with
// no address, without the spaces and double quotes around it, a name of
// the text's one address (the same address wherever the text holds it),
// else of none. A blank line is no part, nor is the text around an
// address that no name comes before.
func textParts(text string) []textPart {
	spans := sweep.Addresses(text)
	only := ""
	for i, sp := range spans {
		a := text[sp[0]:sp[1]]
		if i == 0 {
			only = a
		} else if packs.LowerASCII(a) != packs.LowerASCII(only) {
			only = ""
			break
		}
	}
	// name adds the name in text[s:e], trimmed of the bytes that cut
	// reports, as a name of addr.
	var out []textPart
	name := func(s, e int, cut func(rune) bool, addr string) {
		left := strings.TrimLeftFunc(text[s:e], cut)
		core := strings.TrimRightFunc(left, cut)
		if core == "" {
			return
		}
		s = e - len(left)
		out = append(out, textPart{start: s, end: s + len(core), name: true, addr: addr})
	}
	around := func(r rune) bool { return unicode.IsSpace(r) || r == '"' }
	listed := func(r rune) bool { return around(r) || r == ',' || r == ';' }
	next := 0 // the next span
	for ls := 0; ls <= len(text); {
		le := strings.IndexByte(text[ls:], '\n')
		if le < 0 {
			le = len(text)
		} else {
			le += ls
		}
		if next >= len(spans) || spans[next][0] >= le {
			name(ls, le, around, only)
		}
		from := ls
		for ; next < len(spans) && spans[next][0] < le; next++ {
			s, e := spans[next][0], spans[next][1]
			bracketed := s > 0 && text[s-1] == '<' && e < len(text) && text[e] == '>'
			if bracketed && s-1 >= from {
				name(from, s-1, listed, text[s:e])
			}
			out = append(out, textPart{start: s, end: e})
			from = e
			if bracketed {
				from = e + 1
			}
		}
		ls = le + 1
	}
	return out
}

// sweptText returns the replacement of orig under rule, emails-in-text
// or name-and-email, a row value that is no serialized or JSON field,
// swept at p as a kept value is (M-005 F-22): each address (and name)
// replaced, then the rest of the text swept for phones, IPs, tokens, and
// the other detectors' finds. The replacements sit at example.com, a
// reserved domain that the sweep keeps (D-10), so no replaced address
// is swept again. A swept value that starts like a serialized value and
// cannot be read whole is emptied, or becomes a filler in a key column
// (unread), and unreadable is called (D-09). It returns what the sweep
// changed in the value.
func (r *run) sweptText(rule packs.Rule, orig []byte, p place, unreadable func()) ([]byte, report.Counts, error) {
	v, err := r.replace(rule, orig, p.limit, p.cs)
	if err != nil || len(v) == 0 {
		return v, report.Counts{}, err
	}
	out, did, ok := sweepValue(r.sw, v, p)
	if !ok {
		unreadable()
		return unread(r.sw, orig, p.limit, p.unique, p.room), report.Counts{}, nil
	}
	for range did.unreadable {
		unreadable()
	}
	r.neverN += did.counts.Never
	if bytes.Equal(out, v) {
		return v, report.Counts{}, nil
	}
	return out, countsOf(did.counts), nil
}

// sweptField returns the replacement of old under rule, emails-in-text
// or name-and-email, a string inside a serialized or JSON value, in
// limit characters (0 for none), swept as a kept field is (keptFields),
// so that its sweep counts with the value's: each address (and name)
// replaced, then the rest swept; the replacements sit at a reserved
// domain that the sweep keeps.
func (r *run) sweptField(rule packs.Rule, old []byte, limit int, cs dump.Charset, kept *keptFields) ([]byte, error) {
	v, err := r.replace(rule, old, limit, cs)
	if err != nil || len(v) == 0 {
		return v, err
	}
	return kept.sweep(r.sw, v, limit, cs), nil
}

// notAddress reports whether a part of an email list, without the spaces
// around it, holds no address that the email-list rule replaces: it is
// empty, a merge tag that a form plugin fills when it sends the mail
// ({admin_email}, {Name (First):1.3}, {field_id="3"}, [your-email];
// M-008 Scope), or a field ID of only digits, as a Gravity Forms
// notification whose recipient is a field of the form (R-011). A merge
// tag is one tag: its brackets only at its ends and no @ inside, so an
// address in brackets ({ada@example.org}) is an address. A tag may hold
// spaces, as a Gravity Forms field label does.
func notAddress(part string) bool {
	if part == "" || wcloc.Digits(part) {
		return true
	}
	if len(part) < 2 {
		return false
	}
	open, end := part[0], part[len(part)-1]
	tag := open == '{' && end == '}' || open == '[' && end == ']'
	return tag && !strings.ContainsAny(part[1:len(part)-1], "@"+string(open)+string(end))
}

// namePerson returns the person whose new names a first name, or a last
// name with last, takes (M-005 D-05): the row's user when orig is the
// user's original account name, or when the first pass read no account
// names; else, inside a serialized or JSON value, the user whom the
// value's login or email names when orig is that user's account name
// (D-35); else the customer of the row's order when orig is the
// customer's original account name; nil for a name of its own, such as
// a gift recipient's.
func (r *run) namePerson(orig string, last bool) *pseudo.Person {
	is := func(n accountName) bool {
		if last {
			return orig == n.last
		}
		return orig == n.first
	}
	row := &r.row
	if p := row.userPerson(); p != nil && (!row.hasAccount || is(row.account)) {
		return p
	}
	if v := r.valueUser; v != nil && v.hasPerson && is(v.name) {
		return &v.person
	}
	if c := row.customer; c != nil && c.hasPerson && is(c.name) {
		return &c.person
	}
	return nil
}

// fullNamePerson returns the person whose new display name the name rule
// gives orig: the row's user; else, inside a serialized or JSON value,
// the user whom the value's login or email names when orig is that
// user's original first and last name joined by a space (M-005 D-35,
// M-007); nil for a name of its own.
func (r *run) fullNamePerson(orig string) *pseudo.Person {
	if p := r.row.userPerson(); p != nil {
		return p
	}
	if v := r.valueUser; v != nil && v.hasPerson && v.name.first != "" && v.name.last != "" &&
		orig == v.name.first+" "+v.name.last {
		return &v.person
	}
	return nil
}

// addressValue returns the value of the city or postcode rule for orig,
// a city or a postcode, outside an address: a pack cannot rule one so
// (D-22), and a serialized or JSON value whose addresses cannot be read
// is unreadable, so it is only a guard, drawn with no country, against
// no rule.
func (r *run) addressValue(rule packs.Rule, orig string, limit int) string {
	if rule == packs.City {
		v, _ := pseudo.City(wcloc.Address{City: orig}, nil, limit)
		return v
	}
	v, _ := r.gen.Postcode(wcloc.Address{Postcode: orig}, nil)
	return v
}

// nameRule reports whether rule gives, or can give, a realistic display,
// first, or last name, which replace writes in the value's charset
// (nameIn); name-or-email's email replacement is ASCII, which nameIn
// keeps.
func nameRule(rule packs.Rule) bool {
	switch rule {
	case packs.DisplayName, packs.Name, packs.NameOrEmail, packs.FirstName, packs.LastName, packs.SenderName:
		return true
	}
	return false
}

// siteURL is the url rule's value outside a users row: an address under
// example.com that names no one.
const siteURL = "https://example.com"

// fixed returns a fixed value cut to limit characters, zero for none,
// or an error when it does not fit and may not be cut.
func fixed(v string, limit int, cut bool) (string, error) {
	if limit == 0 || len(v) <= limit {
		return v, nil
	}
	if !cut {
		return "", fmt.Errorf("the column declares %d characters, too few for a replacement", limit)
	}
	return v[:limit], nil
}

// reasonReplace returns the reason of a value that cannot be replaced:
// it names the users row in a users table, else the row.
func (r *run) reasonReplace() string {
	if r.kind == kindUsers {
		return reasonReplace
	}
	return reasonReplaceRow
}

// errName returns a table or column name of the dump as a stop error
// gives it: with each occurrence of an entry of the config's always or
// never list as a mask of its length, whole word or not (Q-006 AC-03).
func (r *run) errName(name string) string {
	if r.names == nil {
		return name
	}
	return r.names.Name(name)
}

// stop returns the error of the current statement: its input, line, and
// kind, and the reason, which is fixed text. In a --config run, the text
// of err holds each entry of the always or never list as a mask of its
// length, so a table or column name that err gives at any depth, such as
// a WordPress column in the text of a users identity draw, holds no
// entry (Q-006 AC-03).
func (r *run) stop(reason string, err error) error {
	if err != nil && r.names != nil {
		err = &maskedError{text: r.names.Name(err.Error()), err: err}
	}
	e := &dump.Error{Input: r.input, Reason: reason, Err: err}
	if r.stmt != nil {
		e.Line, e.Kind = r.stmt.Line, r.stmt.Kind
	}
	return e
}

// maskedError is an error whose text is masked by the config's lists,
// and that unwraps to the error under it.
type maskedError struct {
	text string
	err  error
}

func (e *maskedError) Error() string { return e.text }
func (e *maskedError) Unwrap() error { return e.err }
