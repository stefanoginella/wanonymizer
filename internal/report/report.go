// Package report counts what a run did and writes the run report (M-002
// D-03): as text for stderr, and as the JSON of D-13 for --report, with
// the keys that M-003 adds under the same format (M-003 D-14) and those
// of the sweep (M-004 AC-07, D-12).
//
// Its API takes table names, column names, key names, and counts only,
// never a value of the dump, so neither form of the report can hold
// one. A key name is data of the dump too: the report shows it only
// through the filter of M-003 D-12, which lives here so that no caller
// can pass a name around it.
package report

import (
	"cmp"
	"crypto/sha256"
	"encoding/json"
	"io"
	"slices"
	"strconv"
	"strings"
)

// Format is the format number of the JSON report.
const Format = 1

// Class is what a run did with the values of a column of a users table
// or of a ruled table.
type Class uint8

// The column classes of a users table and of a ruled table.
const (
	Replaced Class = iota // a rule replaces each non-empty value
	Emptied               // a rule empties each non-empty value
	Kept                  // a rule keeps each value as it is
	Swept                 // no rule names the column: the sweep checks each value (M-004 D-01, D-12)
	classes
)

// KeyOutcome is what a run did with a row of a table of keys whose key
// has a rule (M-003 D-15).
type KeyOutcome uint8

// The outcomes of a row of a table of keys.
const (
	KeyKept      KeyOutcome = iota // the key's rule keeps the value
	KeyRewritten                   // the key's rule replaces, empties, or rewrites inside the value, empty or NULL included
	KeyRemoved                     // the key's rule removes the row (M-003 D-08)
)

// textKeyNames is how many keys without a rule the text report names
// per table, those with the most rows (M-003 D-12); the JSON names all.
const textKeyNames = 50

// otherKey is the name that the report gives an unreadable value's key
// that the filter of D-12 does not show.
const otherKey = "(a key that the report does not name)"

// The lines on what a run did not check. They are fixed text, but the
// first, which packsLine builds from the packs of the run.
const (
	// M-007 D-08: the start and the end of the line on the tables
	// without a rule, around the packs that have rules, and, with a
	// project config (M-006), the config.
	lineOtherTablesStart = "Only the tables of the "
	lineOtherTablesEnd   = " have rules: every other table, " +
		"the tables of other plugins and themes included, is a table without a rule."
	phraseConfig = " and of the project config"
	// M-004 D-02: with --strict, what no rule names leaves unread.
	lineStrict = "With --strict, the rows of the tables and keys without a rule were removed, " +
		"and the strings, hex, and bit values of the columns that no rule names were emptied, without a sweep; " +
		"the other statements of those tables were kept as they are."
	lineKeyColumns = "The emptied columns of the tables of keys: "
	// M-004 AC-07: what the sweep does not find.
	lineSweepNames = "The sweep does not find names, street addresses, and other personal data without a pattern " +
		"inside text: it replaces them only in a field whose name is on the name-hint list, " +
		"or, in a value that no rule names, as a whole value equal to the login, email, display name, or URL " +
		"of a user whom the sweep knew from a users table."
	lineSweepWords = "The sweep does not find the login, display name, or URL of a known user inside longer text: " +
		"it replaces only a whole value equal to one."
	lineSweepForms = "The sweep does not read values in base64, compressed, or URL-encoded form, " +
		`or characters written as \u escapes in JSON that it does not read as JSON, such as JSON inside a longer text.`
	// M-004 review F-59: the sweep reads strings only.
	lineSweepLiterals = "The sweep does not read hex or bit literals, such as a blob that the dump writes as 0x...: " +
		"they were kept as they are. With --strict, those of the columns that no rule names are emptied."
	lineStatements = "Statements without rows, such as table definitions, triggers, " +
		"and views, were kept as they are, not checked."
	// M-006 F-54: the always list rewrites their strings too.
	lineStatementsAlways = "Statements without rows, such as table definitions, triggers, " +
		"and views, had their strings matched against the always list of the project config, and nothing else was checked."
	lineLinked = "The ID and user_registered of each users row were kept: they can link the row " +
		"to the live site's public author data, such as /?author=<ID> and /wp-json/wp/v2/users/<ID>."
	lineDisplayName = "Each realistic display_name is a name from a list of common names, never its row's own " +
		"original, but it can equal another row's original display_name by chance."
	// M-003 D-03.
	lineDomain = "The site domain was kept everywhere: in siteurl and home, in guid, in the links inside content " +
		"and settings, and in the domains of a multisite network. For a local copy, change it after the import " +
		"with wp search-replace <old-url> <new-url>."
	// M-006 D-07: an always entry replaced in siteurl or home.
	lineDomainAlways = "The always list of the project config changed the site domain: each whole word or phrase of " +
		"an entry in siteurl and home, and wherever else it sits, such as guid and the links inside content and settings, " +
		"became its filler, and the rest of the domain was kept. For a local copy, read the new address after the import " +
		"with wp option get siteurl, and change it with wp search-replace <that-url> <new-url>."
	// M-005 D-01, D-13, D-41: what a shop's orders keep.
	lineOrders = "Order dates, totals, and transaction IDs were kept: together they can match a bank statement, " +
		"a card payment, or a record of the payment gateway, which names the payer."
	// M-007 D-01: what the packs of the WooCommerce extensions keep.
	lineExtensions = "Payment gateway customer, intent, charge, order, and refund IDs and subscription, membership, " +
		"and booking dates were kept: with the shop's gateway account, an ID opens the payer's record, " +
		"and the dates can match a bank statement or a calendar."
	// M-003 D-09: a run without the first pass.
	lineOwnNames = "The dump was read once, from stdin, a pipe, a path under /dev, or another input that is not a regular file, " +
		"so first and last names, nicknames, and comment authors were drawn on their own: " +
		"they do not match the new names of their users. Give the dump as a FILE to match them."
	// M-004 D-03 on stdin: the sweep knows only the users rows before a
	// value. With lineOwnNames, the two make one line.
	lineOnePassKnown = "The sweep knew only the users whose rows came before a value, as the dump was read once: " +
		"a value before its users table that equals a user's login, display name, or URL was kept as it is " +
		"(an email in it is still replaced as an email)."
	// M-005 D-02: the advice after the count of the addresses replaced
	// before the rules.
	lineBeforeRules = "their postcodes and cities were drawn as if the shop had no tax or shipping rule. " +
		"Give the dump as a FILE so that they keep the tax rates and shipping zones that they match."
	// M-008 D-06: the advice after the count of the entry values filled
	// before their form definition.
	lineFormBefore = "they were read on stdin before their form definition. " +
		"Give the dump as a FILE so that they take the rules of their fields."
	// M-008 D-12: the advice after the count of the entry values with no
	// known field type.
	lineFormUntyped = "their field was deleted from its form, its form has no definition in the dump, " +
		"or the form pack does not map its type."
	// M-003 D-04: the last line.
	lineLogin = "No password of the dump works: after the import, set one with " +
		"wp user update <ID> --user_pass=<new> to log in."
)

// Counts are the values that the sweep changed, per detector (M-004):
// each SQL value counts once per detector that changed it, also when
// the detector changed it in more than one place.
type Counts struct {
	Email, Phone, IP, Token, KnownUser, NameHint int
}

// Add adds the counts of o to c.
func (c *Counts) Add(o Counts) {
	c.Email += o.Email
	c.Phone += o.Phone
	c.IP += o.IP
	c.Token += o.Token
	c.KnownUser += o.KnownUser
	c.NameHint += o.NameHint
}

func (c Counts) json() jsonCounts {
	return jsonCounts(c)
}

// text returns the counts as the text report gives them, each before
// its detector's words.
func (c Counts) text() string {
	return "values changed: " + strconv.Itoa(c.Email) + " email, " + strconv.Itoa(c.Phone) + " phone, " +
		strconv.Itoa(c.IP) + " IP, " + strconv.Itoa(c.Token) + " token, " + strconv.Itoa(c.KnownUser) + " known user, " +
		strconv.Itoa(c.NameHint) + " name hint"
}

// Report is the report of one run.
type Report struct {
	version  string
	style    string
	users    []*usersTable
	ruled    []*usersTable
	keys     []*keyTable
	unread   []*unreadable
	without  []*tableWithoutRule
	usersOf  map[string]*usersTable
	ruledOf  map[string]*usersTable
	keysOf   map[string]*keyTable
	unreadOf map[[3]string]*unreadable
	withOf   map[string]*tableWithoutRule
	ownNames bool // names of users were drawn on their own (M-003 D-09)
	onePass  bool // the dump was read once, with no first pass (M-003 D-09)
	strict   bool // the run has --strict (M-004 D-02)
	orders   bool // the run met an order row of a shop (M-005 D-41)
	ext      bool // the run met a row that a pack of a WooCommerce extension rules (M-007)
	// packs are the names of the built-in packs of the run, as the line
	// on the tables without a rule gives them (M-007 D-08).
	packs []string

	// What the sweep checked (M-004): the swept columns of the users
	// tables, the ruled tables, and the tables of keys, in the order of
	// their first rows.
	sweptCols  []*sweptColumn
	sweptColOf map[[2]string]*sweptColumn
	sweptByTab map[string][]*sweptColumn // the same, by table

	// What --strict emptied (M-004 D-02): the columns that no rule names,
	// of every table of the pack, in the order the run met them.
	emptiedCols  []*emptiedColumn
	emptiedColOf map[[2]string]*emptiedColumn
	emptiedByTab map[string][]*emptiedColumn // the same, by table

	// The addresses that the run met (M-005): how many, those whose
	// postcode or city a tax or shipping rule kept (D-12), and those that
	// it replaced before it read the shop's location rules (D-02).
	addresses, addrKept, addrBefore int

	// The project config of the run (M-006): config is whether the run
	// has one, files the config files it read (D-05), overrides the
	// built-in rules that the config replaced (D-02), and actions each
	// dump table with a whole-table choice (D-01), in the order the run
	// met them, by name too.
	config    bool
	files     []string
	overrides []jsonConfigOverride
	actions   []*tableAction
	actionOf  map[string]*tableAction
	// always counts the occurrences of the entries of the always list
	// that the run replaced (D-06); never the values that the never list
	// kept from the sweep (D-08).
	always int
	never  int
	// domainChanged: the always list changed siteurl or home (D-07).
	domainChanged bool

	// The entry values of the form packs (M-008): forms, whether the run
	// met one; formBefore, those filled because their form definition
	// came later in the dump (D-06); formUntyped, those filled with no
	// known field type (D-12).
	forms                   bool
	formBefore, formUntyped int
	// name, when not nil, gives each name of the dump or the config that
	// the report prints (a table, a key, a column, a replaced rule) with
	// each occurrence of an entry of the always list masked (M-006 AC-07).
	name func(string) string
}

// The whole-table choices of a config table (M-006 D-01), as the report
// names them.
const (
	actionKeep  = "keep"
	actionSweep = "sweep"
	actionEmpty = "empty"
)

// tableAction is a dump table whose config table sets a whole-table
// choice, and, for empty, the rows that the choice removed.
type tableAction struct {
	name, action string
	removed      int
}

// emptiedColumn is a column of a table of the pack that no rule names,
// whose strings --strict emptied (M-004 D-02): values is how many.
type emptiedColumn struct {
	table, column string
	values        int
}

// sweptColumn is a column whose values the sweep checked: one that no
// rule names, or one whose rule keeps its values (M-004 D-01).
type sweptColumn struct {
	table, column string
	rows          int
	changed       Counts
}

// usersTable is a users table, or a ruled table: a table whose columns
// have rules and whose rows have no key.
type usersTable struct {
	name    string
	rows    int
	columns [classes][]string
	seen    map[string]bool // the columns so far, in lower case
}

type tableWithoutRule struct {
	name    string
	removed int
	swept   int    // the rows that the run kept and swept (M-004 D-01)
	changed Counts // what the sweep changed in them
}

// keyTable is a table of keys and values, such as usermeta (M-003
// D-14).
type keyTable struct {
	name                                        string
	rows, kept, rewritten, removed, withoutRule int
	named                                       map[string]int        // a key without a rule, as D-12 shows it: its rows
	other                                       map[[16]byte]struct{} // a digest of each key that D-12 does not show
	otherRows                                   int
	swept                                       int             // the rows of keys without a rule, kept and swept (M-004 D-01)
	unnamed                                     []string        // the columns that no rule names, swept (M-004 D-01)
	seen                                        map[string]bool // the unnamed columns so far, in lower case

	// What the sweep changed (M-004): in the rows of each key without a
	// rule that D-12 shows, in those of the other keys without a rule,
	// and in the whole table, the rows whose key's rule keeps the value
	// included.
	namedChanged map[string]Counts
	otherChanged Counts
	changed      Counts
}

// unreadable counts the values of one table and key that a rule
// rewrites inside and that could not be read, so were emptied (M-003
// D-05), or the swept values of one table and key or column that start
// like a serialized value and could not be read whole (M-004 D-09).
// key is empty for a column, and column for a key.
type unreadable struct {
	table, key, column string
	values             int
}

// New returns the empty report of a run of the tool's version in the
// style, "realistic" or "synthetic".
func New(version, style string) *Report {
	return &Report{
		version:    version,
		style:      style,
		usersOf:    map[string]*usersTable{},
		ruledOf:    map[string]*usersTable{},
		keysOf:     map[string]*keyTable{},
		unreadOf:   map[[3]string]*unreadable{},
		withOf:     map[string]*tableWithoutRule{},
		sweptColOf: map[[2]string]*sweptColumn{},
		sweptByTab: map[string][]*sweptColumn{},

		emptiedColOf: map[[2]string]*emptiedColumn{},
		emptiedByTab: map[string][]*emptiedColumn{},
		actionOf:     map[string]*tableAction{},
	}
}

// Config records that the run has a project config (M-006), and the
// config files that it read, as given and derived (D-05): the report
// then names them, the whole-table choices, and the built-in rules that
// the config replaced, also when it has none.
func (r *Report) Config(files ...string) {
	r.config = true
	r.files = append(r.files, files...)
}

// ConfigOverride lists a built-in rule that the config replaced (M-006
// D-02), or a built-in table that it took whole (D-19): the pack
// table's suffix, and what it rules, such as "column X", "key Y", or
// "table, taken by S".
func (r *Report) ConfigOverride(suffix, what string) {
	r.overrides = append(r.overrides, jsonConfigOverride{Suffix: suffix, What: what})
}

// AlwaysReplaced adds n occurrences of the entries of the config's
// always list that the run replaced (M-006 D-06): the report gives their
// number, never an entry.
func (r *Report) AlwaysReplaced(n int) {
	r.always += n
}

// NeverKept adds n values in which the config's never list kept what
// the sweep would have replaced (M-006 D-08): the report gives their
// number, never an entry or a value.
func (r *Report) NeverKept(n int) {
	r.never += n
}

// DomainChanged records that the always list of the config changed the
// siteurl or home of a site (M-006 D-07): the report then says that the
// site domain changed, instead of that it was kept.
func (r *Report) DomainChanged() {
	r.domainChanged = true
}

// Names sets how the report prints each name of the dump or the config,
// a table, a key, a column, or a built-in rule that the config replaced:
// f's result, the name with each occurrence of an entry of the config's
// always list masked, whole word or not (M-006 AC-07), so that no entry
// is printed. A run calls it when its always list is in effect, so the
// line on the statements without rows then says that the list read
// their strings (F-54).
func (r *Report) Names(f func(string) string) {
	r.name = f
}

// nm returns a name of the dump or the config as the JSON report prints
// it (Names). Every name that the report prints goes through it, in the
// text report through textName.
func (r *Report) nm(s string) string {
	if r.name == nil {
		return s
	}
	return r.name(s)
}

// textName returns a name of the dump or the config as the text report
// prints it: printable, then nm, so that the mask reads the bytes that
// the text holds.
func (r *Report) textName(s string) string {
	return r.nm(printable(s))
}

// nms returns names as the report prints them (nm), an empty list for
// none.
func (r *Report) nms(names []string) []string {
	out := make([]string, 0, len(names))
	for _, n := range names {
		out = append(out, r.nm(n))
	}
	return out
}

// TableAction lists a dump table whose config table sets a whole-table
// choice, keep, sweep, or empty (M-006 D-01), once per name. A table
// with sweep keeps and sweeps its rows also with --strict, so the report
// shows it as a run without --strict does.
func (r *Report) TableAction(name, action string) {
	r.tableAction(name, action)
}

func (r *Report) tableAction(name, action string) *tableAction {
	if a, ok := r.actionOf[name]; ok {
		return a
	}
	a := &tableAction{name: name, action: action}
	r.actionOf[name] = a
	r.actions = append(r.actions, a)
	return a
}

// RowsEmptiedByChoice adds n rows of a table whose whole-table choice is
// empty (M-006 D-01), which the run removed.
func (r *Report) RowsEmptiedByChoice(table string, n int) {
	r.tableAction(table, actionEmpty).removed += n
}

// strictFor reports whether --strict applies to the table name: the run
// has --strict, and the table's whole-table choice is not sweep.
func (r *Report) strictFor(name string) bool {
	if !r.strict {
		return false
	}
	a, ok := r.actionOf[name]
	return !ok || a.action != actionSweep
}

// swept reports whether the run kept and swept what no rule names in any
// table: it has no --strict, or a table's whole-table choice is sweep.
func (r *Report) swept() bool {
	return !r.strict || slices.ContainsFunc(r.actions, func(a *tableAction) bool { return a.action == actionSweep })
}

// UsersTable lists a users table, once per name.
func (r *Report) UsersTable(name string) {
	r.usersTable(name)
}

func (r *Report) usersTable(name string) *usersTable {
	if u, ok := r.usersOf[name]; ok {
		return u
	}
	u := &usersTable{name: name, seen: map[string]bool{}}
	r.usersOf[name] = u
	r.users = append(r.users, u)
	return u
}

// Strict records that the run has --strict (M-004 D-02): the rows of the
// tables and keys without a rule are removed, not swept.
func (r *Report) Strict() {
	r.strict = true
}

// Column lists a column of a users table in its class, once per column
// name compared without case. A swept column is listed in the swept
// columns too, with no rows until SweptColumn adds them.
func (r *Report) Column(table, column string, c Class) {
	if r.usersTable(table).column(column, c) {
		r.sweptColumn(table, column)
	}
}

// column lists a column in its class, and reports whether it listed it
// as swept.
func (u *usersTable) column(column string, c Class) bool {
	if c >= classes {
		c = Swept
	}
	key := strings.ToLower(column)
	if u.seen[key] {
		return false
	}
	u.seen[key] = true
	u.columns[c] = append(u.columns[c], column)
	return c == Swept
}

// Rows adds n rows to a users table.
func (r *Report) Rows(table string, n int) {
	r.usersTable(table).rows += n
}

// RuledTable lists a ruled table, once per name: a table of the packs
// that is neither a users table nor a table of keys.
func (r *Report) RuledTable(name string) {
	r.ruledTable(name)
}

func (r *Report) ruledTable(name string) *usersTable {
	if u, ok := r.ruledOf[name]; ok {
		return u
	}
	u := &usersTable{name: name, seen: map[string]bool{}}
	r.ruledOf[name] = u
	r.ruled = append(r.ruled, u)
	return u
}

// RuledColumn lists a column of a ruled table in its class, once per
// column name compared without case.
func (r *Report) RuledColumn(table, column string, c Class) {
	if r.ruledTable(table).column(column, c) {
		r.sweptColumn(table, column)
	}
}

// RuledRows adds n rows to a ruled table.
func (r *Report) RuledRows(table string, n int) {
	r.ruledTable(table).rows += n
}

// OwnNames records that the run drew the names that a rule takes from
// the row's user on their own, since it read the dump once, with no
// first pass over its users tables (M-003 D-09).
func (r *Report) OwnNames() {
	r.ownNames = true
}

// OnePass records that the run read the dump once, with no first pass
// over its users tables (M-003 D-09), so that the sweep knew only the
// users whose rows came before each value (M-004 D-03).
func (r *Report) OnePass() {
	r.onePass = true
}

// Order records that the run met an order row of a shop (M-005 D-41),
// so that the report says that order dates, totals, and transaction IDs
// stay.
func (r *Report) Order() {
	r.orders = true
}

// Extension records that the run met a row that a pack of a WooCommerce
// extension rules (M-007), so that the report says that gateway IDs and
// subscription, membership, and booking dates stay.
func (r *Report) Extension() {
	r.ext = true
}

// Packs sets the names of the built-in packs of the run (M-007 D-08),
// in the order that the line on the tables without a rule names them.
func (r *Report) Packs(names ...string) {
	r.packs = names
}

// packsLine returns the line on the tables without a rule: the packs
// whose tables have rules, and the project config when the run has one.
// A run names every built-in pack, seven of them, or, with a pack of
// its own that packs.Load reads, none.
func (r *Report) packsLine() string {
	var b strings.Builder
	b.WriteString(lineOtherTablesStart)
	if n := len(r.packs); n == 0 {
		b.WriteString("packs")
	} else {
		b.WriteString(strings.Join(r.packs[:n-1], ", ") + ", and " + r.packs[n-1] + " packs")
	}
	if r.config {
		b.WriteString(phraseConfig)
	}
	b.WriteString(lineOtherTablesEnd)
	return b.String()
}

// Address counts an address that the run met (M-005): one billing or
// shipping address of one owner, such as an order, a user, or the store,
// with a postcode or a city. kept tells that a tax or shipping rule kept
// its postcode or city (D-12).
func (r *Report) Address(kept bool) {
	r.addresses++
	if kept {
		r.addrKept++
	}
}

// FormValues records that the run met an entry value of a form pack
// (M-008), so that both reports count the filled ones, 0 included.
func (r *Report) FormValues() {
	r.forms = true
}

// FormValuesBeforeDefinition counts n entry values, strings, that the
// run filled because their form definition came later in the dump, on
// stdin (M-008 D-06).
func (r *Report) FormValuesBeforeDefinition(n int) {
	r.forms = true
	r.formBefore += n
}

// FormValuesWithoutType counts n entry values, strings, that the run
// filled as they have no known field type (M-008 D-12).
func (r *Report) FormValuesWithoutType(n int) {
	r.forms = true
	r.formUntyped += n
}

// AddressesBeforeRules counts n addresses, each counted by Address, that
// the run replaced on stdin before location rules of their site that
// come later in the dump (D-02, D-44).
func (r *Report) AddressesBeforeRules(n int) {
	r.addrBefore += n
}

// KeyTable lists a table of keys, once per name.
func (r *Report) KeyTable(name string) {
	r.keyTable(name)
}

func (r *Report) keyTable(name string) *keyTable {
	if k, ok := r.keysOf[name]; ok {
		return k
	}
	k := &keyTable{name: name, named: map[string]int{}, other: map[[16]byte]struct{}{}, seen: map[string]bool{},
		namedChanged: map[string]Counts{}}
	r.keysOf[name] = k
	r.keys = append(r.keys, k)
	return k
}

// KeyColumnSwept lists a column of a table of keys that no rule names,
// so is swept (M-004 D-01), once per column name compared without case,
// and in the swept columns, with no rows until SweptColumn adds them.
func (r *Report) KeyColumnSwept(table, column string) {
	k := r.keyTable(table)
	key := strings.ToLower(column)
	if k.seen[key] {
		return
	}
	k.seen[key] = true
	k.unnamed = append(k.unnamed, column)
	r.sweptColumn(table, column)
}

// KeyRow counts a row of a table of keys whose key has a rule.
func (r *Report) KeyRow(table string, o KeyOutcome) {
	k := r.keyTable(table)
	k.rows++
	switch o {
	case KeyKept:
		k.kept++
	case KeyRewritten:
		k.rewritten++
	default:
		k.removed++
	}
}

// KeyWithoutRule counts a row of a table of keys whose key has no rule,
// so was removed. The key is named as D-12 shows it, or counted as
// another key.
func (r *Report) KeyWithoutRule(table string, key []byte) {
	r.keyTable(table).withoutRule++
	r.keyWithoutRule(table, key, Counts{})
}

// KeySwept counts a row of a table of keys whose key has no rule, which
// the run kept and swept, and what the sweep changed in it (M-004 D-01).
// The key is named as D-12 shows it, or counted as another key.
func (r *Report) KeySwept(table string, key []byte, c Counts) {
	r.keyTable(table).swept++
	r.keyWithoutRule(table, key, c)
}

func (r *Report) keyWithoutRule(table string, key []byte, c Counts) {
	k := r.keyTable(table)
	k.rows++
	k.changed.Add(c)
	if name, ok := keyName(key); ok {
		k.named[name]++
		n := k.namedChanged[name]
		n.Add(c)
		k.namedChanged[name] = n
		return
	}
	sum := sha256.Sum256(key)
	k.other[[16]byte(sum[:16])] = struct{}{}
	k.otherRows++
	k.otherChanged.Add(c)
}

// KeyKeptSwept adds what the sweep changed in the value of a row of a
// table of keys whose key's rule keeps it, or in the fields that no rule
// touched inside a value that its key's rules rewrite field by field
// (M-004 D-01); KeyRow counts the row.
func (r *Report) KeyKeptSwept(table string, c Counts) {
	r.keyTable(table).changed.Add(c)
}

// Unreadable counts a value of a table and key that could not be read,
// so was emptied: one that a rule rewrites inside (M-003 D-05), or a
// swept one that starts like a serialized value (M-004 D-09). The key
// is named as D-12 shows it.
func (r *Report) Unreadable(table string, key []byte) {
	name, ok := keyName(key)
	if !ok {
		name = otherKey
	}
	r.unreadable(table, name, "")
}

// UnreadableColumn counts a swept value of a column of a table that
// starts like a serialized value and could not be read whole, so was
// emptied (M-004 D-09).
func (r *Report) UnreadableColumn(table, column string) {
	r.unreadable(table, "", column)
}

func (r *Report) unreadable(table, key, column string) {
	id := [3]string{table, key, column}
	u, ok := r.unreadOf[id]
	if !ok {
		u = &unreadable{table: table, key: key, column: column}
		r.unreadOf[id] = u
		r.unread = append(r.unread, u)
	}
	u.values++
}

// keyName returns a key name as M-003 D-12 shows it, and false when the
// report does not show it: a name of ASCII letters, digits, _, -, and
// ., with each run of 6 or more hex digits as *, so that the names that
// a plugin builds from an ID or a hash group into one, and each run of
// digits and the . or - between them that holds 6 or more digits in
// total as * too, so that an IPv4 address or a phone number in a name
// does not show (D-37). Runs that touch or overlap show as one *.
func keyName(key []byte) (string, bool) {
	if len(key) == 0 {
		return "", false
	}
	for _, c := range key {
		if !isNameByte(c) {
			return "", false
		}
	}
	masked := make([]bool, len(key))
	for i := 0; i < len(key); {
		j := i
		for j < len(key) && isHex(key[j]) {
			j++
		}
		if j-i >= 6 {
			for k := i; k < j; k++ {
				masked[k] = true
			}
		}
		i = max(j, i+1)
	}
	for i := 0; i < len(key); {
		if !isDigit(key[i]) {
			i++
			continue
		}
		end, digits := groupEnd(key, i)
		if digits >= 6 {
			for k := i; k < end; k++ {
				masked[k] = true
			}
		}
		i = end
	}
	var b strings.Builder
	for i := 0; i < len(key); i++ {
		switch {
		case !masked[i]:
			b.WriteByte(key[i])
		case i == 0 || !masked[i-1]:
			b.WriteByte('*')
		}
	}
	return b.String(), true
}

// groupEnd returns the end of the run of digits that starts at key[i]
// and goes on through each . or - run that a digit follows, and the
// digits that it holds.
func groupEnd(key []byte, i int) (end, digits int) {
	end = i
	for j := i; j < len(key); {
		if isDigit(key[j]) {
			digits++
			j++
			end = j
			continue
		}
		k := j
		for k < len(key) && (key[k] == '.' || key[k] == '-') {
			k++
		}
		if k == j || k == len(key) || !isDigit(key[k]) {
			break
		}
		j = k
	}
	return end, digits
}

func isDigit(c byte) bool {
	return '0' <= c && c <= '9'
}

func isNameByte(c byte) bool {
	return 'a' <= c && c <= 'z' || 'A' <= c && c <= 'Z' || '0' <= c && c <= '9' || c == '_' || c == '-' || c == '.'
}

func isHex(c byte) bool {
	return '0' <= c && c <= '9' || 'a' <= c && c <= 'f' || 'A' <= c && c <= 'F'
}

// namedKey is a key without a rule of a table as D-12 shows it: its
// name as the report prints it (nm), its rows, and what the sweep
// changed in them.
type namedKey struct {
	name    string
	rows    int
	changed Counts
}

// namedKeys returns the keys without a rule of a table as D-12 shows
// them, the most rows first, then by name.
func (r *Report) namedKeys(k *keyTable) []namedKey {
	out := make([]namedKey, 0, len(k.named))
	for name, rows := range k.named {
		out = append(out, namedKey{name: r.nm(name), rows: rows, changed: k.namedChanged[name]})
	}
	slices.SortFunc(out, func(a, b namedKey) int {
		if c := cmp.Compare(b.rows, a.rows); c != 0 {
			return c
		}
		return strings.Compare(a.name, b.name)
	})
	return out
}

// keysJSON returns the keys without a rule of a table for the JSON
// report, as namedKeys orders them.
func (r *Report) keysJSON(k *keyTable) []jsonKeyCount {
	named := r.namedKeys(k)
	out := make([]jsonKeyCount, 0, len(named))
	for _, n := range named {
		out = append(out, jsonKeyCount{Name: n.name, Rows: n.rows, ValuesChanged: n.changed.json()})
	}
	return out
}

// TableWithoutRule lists a table without a rule, once per name.
func (r *Report) TableWithoutRule(name string) {
	r.tableWithoutRule(name)
}

func (r *Report) tableWithoutRule(name string) *tableWithoutRule {
	if w, ok := r.withOf[name]; ok {
		return w
	}
	w := &tableWithoutRule{name: name}
	r.withOf[name] = w
	r.without = append(r.without, w)
	return w
}

// Listed reports whether the report lists a table of the name, as a
// users table, a ruled table, a table of keys, or a table without a
// rule.
func (r *Report) Listed(name string) bool {
	_, users := r.usersOf[name]
	_, ruled := r.ruledOf[name]
	_, keys := r.keysOf[name]
	_, without := r.withOf[name]
	_, action := r.actionOf[name]
	return users || ruled || keys || without || action
}

// RowsRemoved adds n removed rows to a table without a rule.
func (r *Report) RowsRemoved(table string, n int) {
	r.tableWithoutRule(table).removed += n
}

// RowsSwept adds n rows of a table without a rule that the run kept and
// swept, and what the sweep changed in them (M-004 D-01).
func (r *Report) RowsSwept(table string, n int, c Counts) {
	w := r.tableWithoutRule(table)
	w.swept += n
	w.changed.Add(c)
}

// SweptColumn adds n rows of a column of a users table, a ruled table,
// or a table of keys whose values the sweep checked, and what it
// changed in them (M-004 D-01): a column that no rule names, or one
// whose rule keeps its values.
func (r *Report) SweptColumn(table, column string, n int, c Counts) {
	s := r.sweptColumn(table, column)
	s.rows += n
	s.changed.Add(c)
}

// sweptColumn returns the swept column of a table, listed once per
// column name compared without case.
func (r *Report) sweptColumn(table, column string) *sweptColumn {
	id := [2]string{table, strings.ToLower(column)}
	s, ok := r.sweptColOf[id]
	if !ok {
		s = &sweptColumn{table: table, column: column}
		r.sweptColOf[id] = s
		r.sweptCols = append(r.sweptCols, s)
		r.sweptByTab[table] = append(r.sweptByTab[table], s)
	}
	return s
}

// EmptiedColumn lists a column of a users table, a ruled table, or a
// table of keys that no rule names, whose strings --strict empties, once
// per column name compared without case, and adds n emptied values to
// it (M-004 D-02).
func (r *Report) EmptiedColumn(table, column string, n int) {
	id := [2]string{table, strings.ToLower(column)}
	e, ok := r.emptiedColOf[id]
	if !ok {
		e = &emptiedColumn{table: table, column: column}
		r.emptiedColOf[id] = e
		r.emptiedCols = append(r.emptiedCols, e)
		r.emptiedByTab[table] = append(r.emptiedByTab[table], e)
	}
	e.values += n
}

// notChecked returns the lines on what the run did not check.
func (r *Report) notChecked() []string {
	lines := []string{r.packsLine()}
	if len(r.users) > 0 {
		lines = append(lines, lineLinked)
		if r.style == "realistic" {
			lines = append(lines, lineDisplayName)
		}
	}
	if line, ok := r.strictLine(); ok {
		lines = append(lines, line)
	}
	// The lines of a WordPress site's tables beyond the users tables
	// (M-003 D-03, D-04): a dump of those alone holds no settings or
	// domain, and is not a site to log in to.
	site := len(r.ruled) > 0 || len(r.keys) > 0
	switch {
	case site && r.domainChanged:
		lines = append(lines, lineDomainAlways)
	case site:
		lines = append(lines, lineDomain)
	}
	if r.orders {
		lines = append(lines, lineOrders)
	}
	if r.ext {
		lines = append(lines, lineExtensions)
	}
	lines = append(lines, lineSweepNames, lineSweepWords, lineSweepForms)
	if r.swept() {
		lines = append(lines, lineSweepLiterals)
	}
	if r.name != nil {
		lines = append(lines, lineStatementsAlways)
	} else {
		lines = append(lines, lineStatements)
	}
	// On stdin, with no --strict, which removes or empties what no rule
	// names, the users read later were not matched.
	known := r.onePass && !r.strict && len(r.users) > 0
	switch {
	case r.ownNames && known:
		lines = append(lines, lineOwnNames+" "+lineOnePassKnown)
	case r.ownNames:
		lines = append(lines, lineOwnNames)
	case known:
		lines = append(lines, lineOnePassKnown)
	}
	if site && len(r.users) > 0 {
		lines = append(lines, lineLogin)
	}
	return lines
}

// strictLine returns the line on what --strict removed and emptied, and
// false when the run has no --strict or removed and emptied nothing. The
// emptied columns of the tables of keys have no list of classes in the
// JSON, so the line names them, table by table.
func (r *Report) strictLine() (string, bool) {
	if !r.strict {
		return "", false
	}
	applies := slices.ContainsFunc(r.without, func(t *tableWithoutRule) bool { return r.strictFor(t.name) }) ||
		len(r.emptiedCols) > 0 || slices.ContainsFunc(r.keys, func(k *keyTable) bool { return k.withoutRule > 0 })
	if !applies {
		return "", false
	}
	var keyColumns []string
	for _, e := range r.emptiedCols {
		if _, ok := r.keysOf[e.table]; ok {
			keyColumns = append(keyColumns, r.textName(e.table)+"."+r.textName(e.column))
		}
	}
	if len(keyColumns) == 0 {
		return lineStrict, true
	}
	return lineStrict + " " + lineKeyColumns + strings.Join(keyColumns, ", ") + ".", true
}

// The JSON report of D-13, with the keys of M-003 D-14 and of M-004
// AC-07.
type jsonReport struct {
	Format            int                    `json:"format"`
	Version           string                 `json:"version"`
	Style             string                 `json:"style"`
	UsersTables       []jsonUsersTable       `json:"users_tables"`
	RuledTables       []jsonUsersTable       `json:"ruled_tables"`
	KeyTables         []jsonKeyTable         `json:"key_tables"`
	UnreadableValues  []jsonUnreadable       `json:"unreadable_values"`
	TablesWithoutRule []jsonTableWithoutRule `json:"tables_without_rule"`
	SweptTables       []jsonSweptTable       `json:"swept_tables"`
	SweptColumns      []jsonSweptColumn      `json:"swept_columns"`
	NotChecked        []string               `json:"not_checked"`
	// The address counters of M-005 (D-12, D-02), only when the run met
	// an address, so that a report of a dump without one keeps its keys.
	AddressesKeptByRule          *int `json:"addresses_kept_by_rule,omitempty"`
	AddressesReplacedBeforeRules *int `json:"addresses_replaced_before_rules,omitempty"`
	// The counters of the form packs (M-008), only when the run met an
	// entry value of one, so that a report of a dump without one keeps
	// its keys.
	FormValuesFilledBeforeDefinition *int `json:"form_values_filled_before_definition,omitempty"`
	FormValuesWithoutType            *int `json:"form_values_without_type,omitempty"`
	// The keys of the project config (M-006), only in a run with one, so
	// that a report of a run without keeps its keys: a nil list is left
	// out, an empty one is [].
	ConfigFiles     []string             `json:"config_files,omitzero"`
	TableActions    []jsonTableAction    `json:"table_actions,omitzero"`
	ConfigOverrides []jsonConfigOverride `json:"config_overrides,omitzero"`
	AlwaysReplaced  *int                 `json:"always_replaced,omitempty"`
	NeverKept       *int                 `json:"never_kept,omitempty"`
}

// jsonTableAction is a dump table with a whole-table choice (M-006 D-01).
type jsonTableAction struct {
	Name   string `json:"name"`
	Action string `json:"action"`
}

// jsonConfigOverride is a built-in rule that the config replaced (M-006
// D-02).
type jsonConfigOverride struct {
	Suffix string `json:"suffix"`
	What   string `json:"what"`
}

// jsonCounts are the values that the sweep changed, per detector.
type jsonCounts struct {
	Email     int `json:"email"`
	Phone     int `json:"phone"`
	IP        int `json:"ip"`
	Token     int `json:"token"`
	KnownUser int `json:"known_user"`
	NameHint  int `json:"name_hint"`
}

type jsonSweptTable struct {
	Name          string     `json:"name"`
	Rows          int        `json:"rows"`
	ValuesChanged jsonCounts `json:"values_changed"`
}

type jsonSweptColumn struct {
	Table         string     `json:"table"`
	Column        string     `json:"column"`
	Rows          int        `json:"rows"`
	ValuesChanged jsonCounts `json:"values_changed"`
}

type jsonKeyTable struct {
	Name                   string           `json:"name"`
	Rows                   int              `json:"rows"`
	RowsKept               int              `json:"rows_kept"`
	RowsRewritten          int              `json:"rows_rewritten"`
	RowsRemovedByRule      int              `json:"rows_removed_by_rule"`
	RowsRemovedWithoutRule int              `json:"rows_removed_without_rule"`
	KeysWithoutRule        []jsonKeyCount   `json:"keys_without_rule"`
	OtherKeysWithoutRule   jsonOtherKeyRows `json:"other_keys_without_rule"`
	ValuesChanged          jsonCounts       `json:"values_changed"`
}

type jsonKeyCount struct {
	Name          string     `json:"name"`
	Rows          int        `json:"rows"`
	ValuesChanged jsonCounts `json:"values_changed"`
}

type jsonOtherKeyRows struct {
	Keys          int        `json:"keys"`
	Rows          int        `json:"rows"`
	ValuesChanged jsonCounts `json:"values_changed"`
}

type jsonUnreadable struct {
	Table  string `json:"table"`
	Key    string `json:"key"`
	Column string `json:"column"`
	Values int    `json:"values"`
}

type jsonUsersTable struct {
	Name     string   `json:"name"`
	Rows     int      `json:"rows"`
	Replaced []string `json:"replaced"`
	Emptied  []string `json:"emptied"`
	Kept     []string `json:"kept"`
	Swept    []string `json:"swept"`
}

type jsonTableWithoutRule struct {
	Name        string `json:"name"`
	RowsRemoved int    `json:"rows_removed"`
}

// WriteJSON writes the report as the JSON of D-13, with a line end.
func (r *Report) WriteJSON(w io.Writer) error {
	j := jsonReport{
		Format:            Format,
		Version:           r.version,
		Style:             r.style,
		UsersTables:       []jsonUsersTable{},
		RuledTables:       []jsonUsersTable{},
		KeyTables:         []jsonKeyTable{},
		UnreadableValues:  []jsonUnreadable{},
		TablesWithoutRule: []jsonTableWithoutRule{},
		SweptTables:       []jsonSweptTable{},
		SweptColumns:      []jsonSweptColumn{},
		NotChecked:        r.notChecked(),
	}
	if r.addresses > 0 {
		kept, before := r.addrKept, r.addrBefore
		j.AddressesKeptByRule, j.AddressesReplacedBeforeRules = &kept, &before
	}
	if r.forms {
		before, untyped := r.formBefore, r.formUntyped
		j.FormValuesFilledBeforeDefinition, j.FormValuesWithoutType = &before, &untyped
	}
	if r.config {
		j.ConfigFiles = append([]string{}, r.files...)
		j.ConfigOverrides = []jsonConfigOverride{}
		for _, o := range r.overrides {
			j.ConfigOverrides = append(j.ConfigOverrides, jsonConfigOverride{Suffix: r.nm(o.Suffix), What: r.nm(o.What)})
		}
		always := r.always
		j.AlwaysReplaced = &always
		never := r.never
		j.NeverKept = &never
		j.TableActions = []jsonTableAction{}
		for _, a := range r.actions {
			j.TableActions = append(j.TableActions, jsonTableAction{Name: r.nm(a.name), Action: a.action})
		}
	}
	for _, u := range r.users {
		j.UsersTables = append(j.UsersTables, r.usersJSON(u))
	}
	for _, u := range r.ruled {
		j.RuledTables = append(j.RuledTables, r.usersJSON(u))
	}
	for _, k := range r.keys {
		j.KeyTables = append(j.KeyTables, jsonKeyTable{
			Name:                   r.nm(k.name),
			Rows:                   k.rows,
			RowsKept:               k.kept,
			RowsRewritten:          k.rewritten,
			RowsRemovedByRule:      k.removed,
			RowsRemovedWithoutRule: k.withoutRule,
			KeysWithoutRule:        r.keysJSON(k),
			OtherKeysWithoutRule: jsonOtherKeyRows{Keys: len(k.other), Rows: k.otherRows,
				ValuesChanged: k.otherChanged.json()},
			ValuesChanged: k.changed.json(),
		})
	}
	for _, u := range r.unread {
		j.UnreadableValues = append(j.UnreadableValues,
			jsonUnreadable{Table: r.nm(u.table), Key: r.nm(u.key), Column: r.nm(u.column), Values: u.values})
	}
	for _, t := range r.without {
		j.TablesWithoutRule = append(j.TablesWithoutRule, jsonTableWithoutRule{Name: r.nm(t.name), RowsRemoved: t.removed})
		if !r.strictFor(t.name) {
			j.SweptTables = append(j.SweptTables, jsonSweptTable{Name: r.nm(t.name), Rows: t.swept, ValuesChanged: t.changed.json()})
		}
	}
	for _, s := range r.sweptCols {
		j.SweptColumns = append(j.SweptColumns,
			jsonSweptColumn{Table: r.nm(s.table), Column: r.nm(s.column), Rows: s.rows, ValuesChanged: s.changed.json()})
	}
	b, err := json.MarshalIndent(j, "", "  ")
	if err != nil {
		return err
	}
	_, err = w.Write(append(b, '\n'))
	return err
}

// usersJSON returns a users or ruled table of the JSON report, its
// names as the report prints them (nm).
func (r *Report) usersJSON(u *usersTable) jsonUsersTable {
	return jsonUsersTable{
		Name:     r.nm(u.name),
		Rows:     u.rows,
		Replaced: r.nms(u.columns[Replaced]),
		Emptied:  r.nms(u.columns[Emptied]),
		Kept:     r.nms(u.columns[Kept]),
		Swept:    r.nms(u.columns[Swept]),
	}
}

// classLabels are the labels of the column classes in the text report.
var classLabels = [classes]string{
	Replaced: "replaced",
	Emptied:  "emptied",
	Kept:     "kept",
	Swept:    "swept",
}

// WriteText writes the report as text: a line per table with its rows,
// a line per column class of each users table and ruled table, the
// counts and the keys without a rule of each table of keys, a line per
// swept and per emptied column under its table, the tables without a
// rule with their rows removed and, but with --strict, swept, the
// unreadable values, and the lines on what the run did not check.
func (r *Report) WriteText(w io.Writer) error {
	var b strings.Builder
	b.WriteString("wanonymizer " + printable(r.version) + " report, " + r.style + " style\n")
	r.writeConfig(&b)
	if len(r.users) == 0 {
		b.WriteString("users tables: none\n")
	}
	for _, u := range r.users {
		r.writeUsers(&b, u, "users table ")
		r.writeColumns(&b, u.name)
	}
	for _, u := range r.ruled {
		r.writeUsers(&b, u, "ruled table ")
		r.writeColumns(&b, u.name)
	}
	for _, k := range r.keys {
		r.writeKeyTable(&b, k)
	}
	for _, t := range r.without {
		b.WriteString("table without a rule " + r.textName(t.name) + ": " +
			count(t.removed, "row removed", "rows removed") + "\n")
		if !r.strictFor(t.name) {
			b.WriteString("swept table " + r.textName(t.name) + ": " + count(t.swept, "row", "rows") + "; " +
				t.changed.text() + "\n")
		}
	}
	r.writeActions(&b)
	for _, u := range r.unread {
		where := ", key " + r.textName(u.key)
		if u.column != "" {
			where = ", column " + r.textName(u.column)
		}
		b.WriteString("unreadable values emptied in " + r.textName(u.table) + where + ": " +
			count(u.values, "value", "values") + "\n")
	}
	if r.addresses > 0 {
		b.WriteString("addresses whose postcode or city a tax or shipping rule kept: " + strconv.Itoa(r.addrKept) + "\n")
	}
	if r.addrBefore > 0 {
		b.WriteString("addresses replaced before the tax and shipping rules were read: " + strconv.Itoa(r.addrBefore) +
			"; " + lineBeforeRules + "\n")
	}
	if r.forms {
		b.WriteString("form entry values filled before their form definition: " + strconv.Itoa(r.formBefore))
		if r.formBefore > 0 {
			b.WriteString("; " + lineFormBefore)
		}
		b.WriteString("\nform entry values filled with no known field type: " + strconv.Itoa(r.formUntyped))
		if r.formUntyped > 0 {
			b.WriteString("; " + lineFormUntyped)
		}
		b.WriteString("\n")
	}
	b.WriteString("not checked by this run:\n")
	for _, l := range r.notChecked() {
		b.WriteString("  - " + l + "\n")
	}
	_, err := io.WriteString(w, b.String())
	return err
}

// writeConfig writes a line per config file that the run read, and per
// built-in rule that the config replaced (M-006 D-05, D-02), and the
// occurrences of the always list that the run replaced (D-06), and the
// values that the never list kept from the sweep (D-08).
func (r *Report) writeConfig(b *strings.Builder) {
	for _, f := range r.files {
		b.WriteString("config file read: " + printable(f) + "\n")
	}
	for _, o := range r.overrides {
		b.WriteString("built-in rule replaced by the config: " + r.textName(o.Suffix) + " " + r.textName(o.What) + "\n")
	}
	if r.config {
		b.WriteString("occurrences of the always list replaced: " + strconv.Itoa(r.always) + "\n")
		b.WriteString("values kept by the never list: " + strconv.Itoa(r.never) + "\n")
	}
}

// writeActions writes a line per dump table with a whole-table choice
// (M-006 D-01): what the choice did with its rows.
func (r *Report) writeActions(b *strings.Builder) {
	for _, a := range r.actions {
		b.WriteString("table " + r.textName(a.name) + ", whole-table choice " + a.action + ": ")
		switch a.action {
		case actionKeep:
			b.WriteString("its rows kept as they are, not swept")
		case actionSweep:
			b.WriteString("its rows kept, ruled where a rule names them, and swept, also with --strict")
		default:
			b.WriteString(count(a.removed, "row removed", "rows removed") + ", its CREATE TABLE kept")
		}
		b.WriteString("\n")
	}
}

// writeUsers writes a users or ruled table: a line with its rows, and a
// line per column class.
func (r *Report) writeUsers(b *strings.Builder, u *usersTable, label string) {
	b.WriteString(label + r.textName(u.name) + ": " + count(u.rows, "row", "rows") + "\n")
	for c := range classes {
		b.WriteString("  " + classLabels[c] + ": ")
		if len(u.columns[c]) == 0 {
			b.WriteString("none")
		}
		for i, col := range u.columns[c] {
			if i > 0 {
				b.WriteString(", ")
			}
			b.WriteString(r.textName(col))
		}
		b.WriteString("\n")
	}
}

// writeColumns writes a line per swept column of a table, with its rows
// and what the sweep changed in them, and a line per column of it whose
// strings --strict emptied, with how many. It reads the columns of the
// table only, so the report takes linear time in its tables.
func (r *Report) writeColumns(b *strings.Builder, table string) {
	for _, s := range r.sweptByTab[table] {
		b.WriteString("  swept column " + r.textName(s.column) + ": " + count(s.rows, "row", "rows") + "; " +
			s.changed.text() + "\n")
	}
	for _, e := range r.emptiedByTab[table] {
		b.WriteString("  emptied column " + r.textName(e.column) + " (--strict): " +
			count(e.values, "value", "values") + "\n")
	}
}

// writeKeyTable writes a table of keys: its counts, its columns that no
// rule names, what the sweep changed in it, the keys without a rule with
// the most rows (D-12) and what the sweep changed in each, how many more
// there are, and the other keys without a rule.
func (r *Report) writeKeyTable(b *strings.Builder, k *keyTable) {
	b.WriteString("table of keys " + r.textName(k.name) + ": " + count(k.rows, "row", "rows") + ": " +
		strconv.Itoa(k.kept) + " kept, " + strconv.Itoa(k.rewritten) + " rewritten, " +
		strconv.Itoa(k.removed) + " removed by a rule, " + strconv.Itoa(k.swept) + " swept without a rule, " +
		strconv.Itoa(k.withoutRule) + " removed without a rule\n")
	strict := r.strictFor(k.name)
	unnamed, label := k.unnamed, "swept"
	if strict {
		unnamed, label = nil, "emptied"
		for _, e := range r.emptiedByTab[k.name] {
			unnamed = append(unnamed, e.column)
		}
	}
	if len(unnamed) > 0 {
		b.WriteString("  " + label + ":")
		for i, col := range unnamed {
			if i > 0 {
				b.WriteString(",")
			}
			b.WriteString(" " + r.textName(col))
		}
		b.WriteString("\n")
	}
	r.writeColumns(b, k.name)
	b.WriteString("  whole table: " + k.changed.text() + "\n")
	named := r.namedKeys(k)
	if len(named) > 0 {
		if strict {
			b.WriteString("  keys without a rule, rows removed:\n")
		} else {
			b.WriteString("  keys without a rule, rows kept and swept:\n")
		}
	}
	for _, n := range named[:min(len(named), textKeyNames)] {
		if strict {
			b.WriteString("    " + n.name + ": " + count(n.rows, "row removed", "rows removed") + "\n")
			continue
		}
		b.WriteString("    " + n.name + ": " + count(n.rows, "row", "rows") + "; " + n.changed.text() + "\n")
	}
	if more := len(named) - textKeyNames; more > 0 {
		b.WriteString("  and " + count(more, "more key", "more keys") + " without a rule, in the JSON report\n")
	}
	if k.otherRows > 0 {
		b.WriteString("  other keys without a rule, not named: " + count(len(k.other), "key", "keys") + ", " +
			count(k.otherRows, "row", "rows"))
		if !strict {
			b.WriteString("; " + k.otherChanged.text())
		}
		b.WriteString("\n")
	}
}

func count(n int, one, many string) string {
	if n == 1 {
		return "1 " + one
	}
	return strconv.Itoa(n) + " " + many
}

// printable returns a name with each control character as '?', C0,
// DEL, and C1 (U+0080 to U+009F), so that a name cannot move the cursor
// or end a line of the text report.
func printable(s string) string {
	return strings.Map(func(r rune) rune {
		if r < 0x20 || r >= 0x7f && r <= 0x9f {
			return '?'
		}
		return r
	}, s)
}
