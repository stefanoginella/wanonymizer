// Package packs holds the built-in rule packs, embedded as YAML data
// (M-002 D-05), and matches the tables of a dump to their rules (D-07).
//
// A pack names tables by suffix. A table of the dump is a pack table
// when its name ends in the suffix, or with a prefix is exactly the
// prefix plus the suffix, and its columns hold every match column of
// the pack table. When several pack tables fit, the one with the longest
// suffix wins (M-006 D-03): acme_postmeta over postmeta for
// wp_acme_postmeta, in any order of the tables and the packs, so no pack
// wins by its order. Names are compared in ASCII without case, as MySQL
// compares column names, so that a column spelled in another case is
// never missed by its rule.
//
// Format 1 (M-003 D-06) gives a pack table these keys:
//
//   - suffix, match, and columns: the table's name, the columns that make
//     a dump table one of its tables, and one rule per column.
//   - user: the column that holds the row's user ID, for the rules that
//     take a name from that user (first-name, last-name, nickname, and
//     name). In a users table it is the ID column, which the run's first
//     pass keys each user's new names by (M-003 D-09). nickname needs it.
//   - order: the column that holds the row's order ID. In a table that
//     names one, first-name and last-name take the name of the order's
//     customer where it is the customer's account name (M-005 D-05); in
//     a table with neither a user nor an order column, they give a name
//     of their own (M-005 D-21), but inside a serialized or JSON value
//     whose ruled login or email names a user, that user's where it is
//     the user's account name (M-005 D-35).
//   - customer: in a table that names its order column, the column that
//     holds the user ID of the order's customer, kept (M-005 D-20).
//   - address: a list of addresses, each the country (or country-state,
//     one value of country and state such as US:CA), state, city, and
//     postcode columns of one address in a row, so that the city and
//     postcode rules read their own country and state (M-005 D-22). A
//     country and a state are kept, a city is ruled city, a postcode
//     postcode, and the country column is a match column. Every column
//     ruled city or postcode is in an address, no when block names a
//     column of one, and a column is in one address at most.
//   - a column's rule is a rule, or serialized: or json:, the rules of
//     the fields of its PHP-serialized or JSON value, as for a key's
//     value below (M-005 D-15). A rule of a column, a key, or a field
//     can also be the literal rule, the map {value: "<text>"}: a text
//     of UTF-8, not empty, that takes the place of the value (M-007
//     D-07); an empty or NULL value stays as it is. A column's rule,
//     and no key's or field's, can also be email-slug, the slug of the
//     email replacement of the one other column that its columns map (a
//     table's or a when block's) rules email (M-008 D-03).
//   - keys: a table of keys and values, such as usermeta: the key
//     column, the value column, customer and address as for a table
//     (the customer key named exactly, kept; an address names keys
//     exactly, each ruled as a column of an address is), and rules, a
//     map from a key name to the
//     rule of the value in a row with that key. A name matches exactly,
//     or as a pattern: * stands for any run of characters, and a
//     leading {prefix} for the table's own prefix ({prefix}capabilities
//     is wp_2_capabilities in wp_2_usermeta). An exact name wins over a
//     pattern, and a pattern with more characters other than * and
//     {prefix} wins over one with fewer; Load rejects two patterns of
//     the same length that can match one name, so a pack never depends
//     on the order of its map. A key's rule is a column rule, remove
//     (the row leaves the output), serialized: a map from a field path
//     inside the PHP-serialized value (keys joined by ".", * for each
//     element) to a column rule, or json: the same map for a JSON value
//     (M-005 D-15). A path part compares with its key byte for byte,
//     with case, so a key that holds a "." or is "*" cannot be named on
//     its own. A json: path can also be recursive, **.<property>, a
//     property name that is not digits only: it names the string of each
//     property of that name in the value, at any depth, in objects
//     inside arrays too, and a value of another shape there does not
//     match, so nothing is unreadable for it (M-005 D-32). It is never
//     an address field, and it meets a path of the same value that holds
//     its property as a part, or whose rule is empty-all. A field's rule
//     can also be empty-all, which empties every string under the path,
//     whatever its shape; on a recursive path, in a json: or a
//     serialized: value, every string of each property of that name,
//     a string or a whole array or object, where a string inside that
//     another recursive path names takes that path's rule (record
//     D-16). Beside
//     serialized: or json:, address: lists the addresses of the value
//     by field path, as for a table; the paths of one address differ
//     only in their last part, and an address under * is read in each
//     element on its own: a field that an element lacks, or holds as no
//     string, leaves that element's address without it, never with
//     another element's. Beside them, else: hash gives a value that is no
//     serialized or JSON text and is a hash whole, 32 or more hex
//     digits, the hash rule (M-005 D-30): the MD5 that Action Scheduler
//     keeps in args when the JSON sits in extended_args. Any other value
//     that cannot be read stays unreadable. A row whose key matches no
//     rule has no rule.
//   - when: blocks of a column and a value, or of match, several columns
//     and their values (M-005 D-47), and columns, the rules that replace
//     the table's rules in a row where that column holds that value, or
//     each column of match its value. A when block's rule of a column is
//     a rule, or serialized: or json: with their fields, as a table's
//     (M-005 D-30). Two blocks that one row can meet, as no column that
//     both test holds two values there, never rule a column differently,
//     in one pack or across packs, so no block wins by its order.
//   - locations: the role of a table whose rows hold a shop's location
//     rules (tax-rate, tax-rate-location, or zone-location) and the
//     match columns that the run reads from them: a tax rate's id,
//     country, and state, a location's id, code, and type (M-005 D-26).
//     The run reads its rows as the rules that a city or a postcode
//     keeps matching and keeps them byte for byte: its column rules, if
//     any, are keep, its match columns need none, and it has no keys,
//     when blocks, addresses, or user, order, or customer column.
//   - forms: a list of blocks that name where a form plugin keeps its
//     form definitions or its entry values (M-008 D-05, D-11): each a
//     role (definitions or entries), a reader (gravity-forms,
//     ninja-forms, fluent-forms, contact-form-7, or wpforms; wpforms
//     reads no definitions), the columns that the reader reads (form,
//     entry, user, payment, field, input, and value, each a match
//     column that needs no rule; a rule of one is keep, but an entries
//     block's value column may rule the fields of its value, and a
//     definitions block's too, with json: only, Q-022 D-05), or, in a
//     table of keys, keys: the names of the keys whose values it reads;
//     and post_types, the WordPress post types whose rows or keys a
//     block on keys or with no value reads, by its post column (entry,
//     or a definition's form; M-008 D-25). An
//     entries block maps each field type in types to a rule or to the
//     address part country or state, or to a map from each input of a
//     multi-input type to one, * for the others; a value of a type or
//     input that it does not map has no known type (M-008 D-12). The
//     run keeps a definition byte for byte, not swept, but for the
//     fields that the json: rules of its column name. Two blocks that
//     read one value fail the load, but two entries blocks of different
//     readers on keys, whose readers tell their keys apart; a forms
//     block beside a keep or empty action, or locations, fails too.
//   - action: a whole-table choice (M-006 D-01): keep (the rows stay
//     byte for byte, unswept), sweep (the rows stay, the column and key
//     rules apply, and every other value is swept, also under --strict),
//     or empty (no rows, the CREATE TABLE kept). A table with an action
//     may name no match columns, and its match columns need no rule; a
//     keep or empty table has no column, key, when, address, or
//     locations rules, and no user, order, or customer column; a sweep
//     table has no locations key.
//
// Key names and when values are compared in ASCII without case, like
// column names. Unknown keys are rejected, so that a mistyped pack
// fails to load.
//
// Load reads one pack, or several in order (M-005): a table of a later
// pack whose suffix is the suffix of a table of an earlier one adds its
// column rules, its user, order, and customer columns, its key rules,
// its addresses, its locations key, its action, its when blocks, and its
// forms blocks (one equal to an earlier pack's once) to that table, and
// names no match columns, which stay those of the earlier table. A
// column, a key, a when value's column, a user, order, customer, key, or
// value column, a customer key, an address field, a locations key, or an
// action that two packs rule differently, or two forms blocks of two
// packs that read one value, fails the load, so that no pack's rule wins
// by the order of the packs.
//
// LoadWithConfig reads a project's config document after the packs, as
// a later pack, but where the config rules otherwise a column, a key, a
// field of a serialized or JSON value (field by field: the value's other
// field rules stay), a when block's column, a user, order, or customer
// column, a customer key, an address, or a locations key, its rule
// replaces the pack's, and each replaced rule is listed (M-006 D-02).
// A config table with an action on a suffix of the packs, or with a
// suffix that ends in one, takes the pack table whole instead (D-19):
// none of its rules applies where the config table does, and the table
// taken is listed. A config action on a suffix of the packs, with no
// match of its own, keeps the pack table's match columns (D-21); with
// one, the pack table keeps the dump tables that this match does not
// fit. An address of the config replaces each address of the packs that shares
// one of its fields; a field whose rule the config changes
// leaves its address, and a city or postcode left outside every address
// takes empty (D-14). The config's key rules come before the packs':
// a key that a config rule matches, exactly or by a pattern, takes it.
// A config when block replaces the table's rules in the rows that it
// meets, and a config forms block each forms block of the packs that
// reads one value with it, but one of another reader on keys (M-008).
// A config document may name no table.
package packs

import (
	"cmp"
	"embed"
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"go.yaml.in/yaml/v4"
)

// Format is the pack format that Load reads.
const Format = 1

// Rule is what a run does with the values of a column.
type Rule string

// The rules of a pack. Every rule leaves an empty or NULL value as it
// is (D-10), but remove, which drops the row whatever its value.
const (
	Keep        Rule = "keep"         // the value stays as it is
	Empty       Rule = "empty"        // the value becomes ''
	Login       Rule = "login"        // a new unique login
	Slug        Rule = "slug"         // the slug of the new login
	Email       Rule = "email"        // a new unique address at example.com
	URL         Rule = "url"          // an address under example.com
	DisplayName Rule = "display-name" // the name that the new login is built from
	Password    Rule = "password"     // one fixed value that matches no password

	// The rules of M-003 (D-06).
	FirstName    Rule = "first-name"    // the first word of the new display name of the row's user
	LastName     Rule = "last-name"     // what follows the first word of the new display name of the row's user
	Nickname     Rule = "nickname"      // the new login of the row's user
	Name         Rule = "name"          // a name in the run's style: the row's user's when the table names its user column, else in a serialized or JSON value the new display name of the user whom its ruled login or email names, where it is that user's first and last name joined by a space (M-005 D-35, M-007)
	IP           Rule = "ip"            // IPv4 of 240.0.0.0/4, IPv6 of 2001:db8::/32 (D-07; M-010 D-01)
	Filler       Rule = "filler"        // ASCII words of the original's byte length (D-02)
	PostPassword Rule = "post-password" // one fixed value (D-11)
	EmptyList    Rule = "empty-list"    // the value becomes [] (report D-21)
	Remove       Rule = "remove"        // the row leaves the output: a key's rule only

	// The rules of M-005: the address fields of a shop.
	Phone    Rule = "phone"    // the replacement that the sweep's phone detector gives the original
	Street   Rule = "street"   // one fixed street value (I-001 D-16)
	Company  Rule = "company"  // one fixed company value (D-08)
	City     Rule = "city"     // kept when a tax rate names it, else one fixed city value (D-11)
	Postcode Rule = "postcode" // kept when a rule names it exactly, else redrawn in its shape (D-09, D-12)

	// The rules of M-005 whose replacement depends on the value (report
	// D-29), for the values that hold a user ID, an email, or a hash.
	EmailOrID Rule = "email-or-id" // a value of only digits kept, else the email rule's replacement
	IDEmail   Rule = "id-email"    // a <digits>: prefix kept, the rest the email rule's replacement
	EmailList Rule = "email-list"  // each address of a list separated by commas the email rule's replacement, the commas and spaces kept (D-45), a merge tag or a field ID of digits kept (M-008)
	Hash      Rule = "hash"        // a trailing hash of 32 or more hex digits redrawn in hex of its length, unique in the run; any other value as keep keeps it

	// FileURL is the rule of a file upload's URL, path, or file name
	// (M-008 D-04, D-15): its scheme, host, and folders kept, its
	// extension kept when it is a known file type, its query and
	// fragment dropped, and its file name a new name of the run, one per
	// original name; a URL with no file name (a folder) keeps the rest.
	FileURL Rule = "file-url"

	// EmailsInText gives each email address inside a text the email
	// rule's replacement and keeps every other byte: merge tags, names,
	// line ends, the brackets of Name <address>, and header words such as
	// Reply-To: (M-008 D-16). An address at a reserved domain, which the
	// sweep keeps, is replaced too. The rest of the text is kept as keep
	// keeps a value, so still swept (M-005 F-22).
	EmailsInText Rule = "emails-in-text"

	// NameOrEmail gives a value with an @ the email rule's replacement and
	// any other value the name rule's, as email-or-id tells its kinds
	// apart (M-008 D-18): a form payment's title, which holds the payer's
	// name or, with none, the payer's email.
	NameOrEmail Rule = "name-or-email"

	// NameAndEmail gives each email address inside a text the email
	// rule's replacement, as EmailsInText does, and each name in it the
	// name rule's (M-008 D-21): a line of its own, or the text before a
	// <address>, its spaces, quotes, and brackets kept. A name follows the
	// user whom the address names where it is that user's account name
	// (M-005 D-35): Flamingo's "Name <address>" sender and a contact's
	// "address\nName" content. A blank line and the rest of the text are
	// kept, so still swept (M-005 F-22).
	NameAndEmail Rule = "name-and-email"

	// SenderName is the name rule of a form notification's sender name
	// (M-008 AC-03): a value whose only text is merge tags ({site_name},
	// {Name (First):1.3}) is kept, and each run of text beside a tag gets
	// a name, the tag's bytes kept in place; for a column, a key, or a
	// field, not a form field's type. Every other name rule replaces a
	// bracketed name as any name.
	SenderName Rule = "sender-name"

	// FillerOrID keeps a value of digits only, as EmailOrID does, not
	// swept, and gives any other value the filler rule's words (Q-022
	// D-11): the ID of an item, which holds a field ID or a code that a
	// person can have typed. In a field of a serialized or JSON value, a
	// number written in digits only is an ID too and stays; any other
	// number there makes the value unreadable.
	FillerOrID Rule = "filler-or-id"

	// EmailSlug gives a column the slug that WordPress's sanitize_title
	// makes of the email rule's replacement of another column of its row,
	// with its @ written as - (M-008 D-03): a Flamingo contact's
	// post_name, made from its post_title email. A column rule only: the
	// columns map that names it (a table's or a when block's) rules
	// exactly one other column email, the source, which KeyRule.Value
	// names.
	EmailSlug Rule = "email-slug"

	// EmptyAll empties every string under a field's path, whatever the
	// shape there, and keeps its keys, numbers, booleans, nulls, and
	// structure: a rule of a serialized or JSON field only (report
	// D-44), on a fixed or a recursive path (M-007 record D-16).
	EmptyAll Rule = "empty-all"

	// Literal writes a given text (M-007 D-07): written as the map
	// {value: "<text>"}, never as a name, for a column, a key, or a
	// field; the text is KeyRule.Value or Field.Value.
	Literal Rule = "value"
)

// rules are the rules of a column, and of a field of a serialized or
// JSON value. Remove is not one: only a key's rule can remove its row;
// nor is EmptyAll, which only a field takes.
var rules = map[Rule]bool{
	Keep: true, Empty: true, Login: true, Slug: true,
	Email: true, URL: true, DisplayName: true, Password: true,
	FirstName: true, LastName: true, Nickname: true, Name: true,
	IP: true, Filler: true, PostPassword: true, EmptyList: true,
	Phone: true, Street: true, Company: true, City: true, Postcode: true,
	EmailOrID: true, IDEmail: true, EmailList: true, Hash: true,
	FileURL: true, EmailsInText: true, NameOrEmail: true, EmailSlug: true,
	NameAndEmail: true, SenderName: true, FillerOrID: true,
}

// Action is the whole-table choice of a pack table (M-006 D-01), or ""
// for a table without one.
type Action string

// The whole-table choices of a pack table.
const (
	ActionKeep  Action = "keep"  // the rows stay byte for byte, unswept, also under --strict
	ActionSweep Action = "sweep" // the rows stay, the rules apply, the rest is swept, also under --strict
	ActionEmpty Action = "empty" // no rows, the CREATE TABLE kept, also without --strict
)

// Override is a rule of the packs that the config document of
// LoadWithConfig replaced (M-006 D-02). It holds names only, never a
// value of a rule's table.
type Override struct {
	// Suffix is the suffix of the pack table, in lower case: users.
	Suffix string
	// What names the replaced rule: column X, key X, field X.a.b (the
	// column or key, then the field's path), key X for Y (a key rule X
	// of the packs whose keys a config key rule Y of another name also
	// matches, and wins), when C: column X (a when block by the columns
	// that it tests, or the table rule that a config block replaces in
	// the rows that it meets), user column X, order column
	// X, customer column X, customer key X, address X, Y (an address by
	// its fields; keys address and field X address for those of a keys
	// block and of a value), locations, or table, taken by S (the whole
	// pack table, which the config table of the suffix S takes: M-006
	// D-19).
	What string
}

// LoadError is the error of a pack document that fails to load: the
// pack's name ("" for the one document of Load and for the config
// document of LoadWithConfig), the line of its YAML that the error is
// at (0 when none is known), and the reason, which names tables,
// columns, keys, fields, and rules, never another value of the document.
type LoadError struct {
	Pack string
	Line int
	Err  error
}

func (e *LoadError) Error() string {
	var b strings.Builder
	if e.Pack != "" {
		b.WriteString("pack " + e.Pack + ": ")
	}
	if e.Line > 0 {
		fmt.Fprintf(&b, "line %d: ", e.Line)
	}
	b.WriteString(e.Err.Error())
	return b.String()
}

func (e *LoadError) Unwrap() error { return e.Err }

// atLine is an error at a line of a pack's YAML; its text is the
// error's, and LoadError names the line.
type atLine struct {
	line int
	err  error
}

func (e *atLine) Error() string { return e.err.Error() }

func (e *atLine) Unwrap() error { return e.err }

// withLine returns err at line, unless it is at a line already or line
// is 0.
func withLine(line int, err error) error {
	if err == nil || line <= 0 || lineOf(err) > 0 {
		return err
	}
	return &atLine{line: line, err: err}
}

// lineOf returns the line that err is at, or 0.
func lineOf(err error) int {
	var a *atLine
	if errors.As(err, &a) {
		return a.line
	}
	return 0
}

// userOnlyRules take their value from the row's user only, so a table
// that uses one names its user column. first-name and last-name take it
// from the row's user, else from the order's customer (D-05), else give
// a name of their own (D-21), so they need no column.
var userOnlyRules = map[Rule]bool{Nickname: true}

// Pack is a decoded rule pack.
type Pack struct {
	tables []*Table
	names  []string // the names of the built-in packs that it holds (Names)
	// base: the packs as they load without a project's config, whose key
	// rules OtherPrefixKeys gives beside the config's; nil for a pack of
	// Load.
	base *Pack
}

// Names returns the names of the built-in packs that the pack holds, as
// the report names them (M-007 D-08): the first pack loaded (core), then
// the packs of the WooCommerce extensions, then the packs that they
// extend (WooCommerce), each group in its load order; none for a pack
// of Load or LoadWithConfig.
func (p *Pack) Names() []string { return p.names }

// Table is a table of a pack: its suffix, its match columns, the rule
// of each column it names, and its keys and when blocks.
type Table struct {
	suffix    string
	match     []string           // in lower case
	rules     map[string]KeyRule // keyed by the column name in lower case
	user      string             // the user column in lower case, or ""
	order     string             // the order column in lower case, or ""
	customer  string             // the customer column in lower case, or ""
	addresses []Address
	keys      *Keys
	whenCols  []string    // the columns that the when blocks test, in lower case, sorted
	whens     []whenBlock // sorted by their tests
	locations *Locations  // nil for a table whose rows hold no location rules
	forms     []*Forms    // the forms blocks (M-008 D-05), in their load order
	action    Action
	cfgWhen   map[string]bool // the columns that a when block of the config rules, in lower case
	// taken: the pack table that this table of a project's config takes
	// whole (M-006 D-19), or nil. over: the table is a config action on
	// the suffix of taken with match columns of its own, which leaves
	// taken the dump tables that its match does not fit, so of two
	// tables of one suffix that fit, Match takes it.
	taken *Table
	over  bool
	// ext: a pack of a WooCommerce extension declared the table (M-007);
	// extWhen: one of its when blocks is such a pack's (Extension).
	ext, extWhen bool
}

// Extension reports whether a row of the table whose when columns hold
// values, in the order of WhenColumns, is a row that a pack of a
// WooCommerce extension rules (M-007): every row of a table that such a
// pack declares, and a row that meets a when block whose tests such a
// pack wrote first. A row of a table of keys whose key has such a
// pack's rule is one too, which KeyRule.Extension tells. The report
// then says what those packs keep.
func (t *Table) Extension(values []string) bool {
	if t.ext {
		return true
	}
	if !t.extWhen {
		return false
	}
	for i := range t.whens {
		if b := &t.whens[i]; b.ext && b.holds(values) {
			return true
		}
	}
	return false
}

// Taken returns the pack table that t, a table of a project's config,
// takes whole (M-006 D-19), when that table's name and match columns fit
// the dump table of the name and the columns, with prefix as Match
// reads it; else nil. A dump table that it would rule still gives the
// run what it reads there before the rules: the known users of a users
// table (D-23).
func (t *Table) Taken(name, prefix string, columns []string) *Table {
	if t.taken == nil || len(columns) == 0 || !t.taken.names(name, prefix) || !t.taken.holds(columns) {
		return nil
	}
	return t.taken
}

// Action returns the whole-table choice of the table (M-006 D-01), or ""
// when it has none.
func (t *Table) Action() Action { return t.action }

// ConfigWhen reports whether a when block of a project's config rules
// the column, compared without case (M-006 D-02): its rules then differ
// by row in ways that the config chose, so the report names the
// weakest of them, never a column that some rows keep as replaced.
func (t *Table) ConfigWhen(column string) bool { return t.cfgWhen[strings.ToLower(column)] }

// whenBlock is a when block of a table (M-005 D-47): the values that its
// columns must all hold in a row, and the rules that it gives columns
// there.
type whenBlock struct {
	tests []whenTest         // sorted by column
	cols  map[string]KeyRule // keyed by the column in lower case
	label string             // "when <column> is <value> and ...", as written
	ext   bool               // a pack of a WooCommerce extension wrote its tests first (M-007)
}

// whenTest is a column that a when block tests and the value that it
// must hold, compared in ASCII without case.
type whenTest struct {
	at     int    // the column's index in Table.whenCols
	column string // in lower case
	value  string // in ASCII lower case
}

// holds reports whether a row whose when columns hold values, in the
// order of Table.WhenColumns, meets every test of the block.
func (b *whenBlock) holds(values []string) bool {
	for _, w := range b.tests {
		if w.at >= len(values) || !equalFoldASCII(values[w.at], w.value) {
			return false
		}
	}
	return true
}

// meets reports whether a row can meet both blocks: no column that both
// test must hold two values.
func (b *whenBlock) meets(o *whenBlock) bool {
	for _, w := range b.tests {
		for _, v := range o.tests {
			if w.column == v.column && w.value != v.value {
				return false
			}
		}
	}
	return true
}

// equalFoldASCII reports whether s, as written, is lower (in ASCII lower
// case) with A to Z in any case, as LowerASCII compares.
func equalFoldASCII(s, lower string) bool {
	if len(s) != len(lower) {
		return false
	}
	for i := 0; i < len(s); i++ {
		c := s[i]
		if 'A' <= c && c <= 'Z' {
			c += 'a' - 'A'
		}
		if c != lower[i] {
			return false
		}
	}
	return true
}

// Rule returns the rule of a column, compared without case, and false
// when the table names no rule for it: the column is not checked
// (D-09). The value column of the table's keys has no column rule. A
// column whose value's fields hold its rules (serialized: or json:)
// returns "" and true: Column returns its fields.
func (t *Table) Rule(column string) (Rule, bool) {
	r, ok := t.rules[strings.ToLower(column)]
	return r.Rule, ok
}

// Column returns the rule of a column, compared without case, as a
// rule or as the rules of the fields of its value, and false when the
// table names no rule for it.
func (t *Table) Column(column string) (KeyRule, bool) {
	r, ok := t.rules[strings.ToLower(column)]
	return r, ok
}

// User returns the column that holds the row's user ID, in lower case,
// or "" when the table names none.
func (t *Table) User() string { return t.user }

// Order returns the column that holds the row's order ID, in lower
// case, or "" when the table names none (D-05).
func (t *Table) Order() string { return t.order }

// Customer returns the column that holds the user ID of the customer of
// the row's order, in lower case, or "" when the table names none
// (M-005 D-20): customer_id of wc_orders.
func (t *Table) Customer() string { return t.customer }

// Addresses returns the addresses of a row of the table (M-005 D-22),
// their fields column names in lower case, sorted by country.
func (t *Table) Addresses() []Address { return t.addresses }

// Prefix returns the prefix of a dump table of t: its name in ASCII
// lower case without the table's suffix (wp_2_ of wp_2_comments).
func (t *Table) Prefix(name string) string {
	return strings.TrimSuffix(LowerASCII(name), t.suffix)
}

// Keys returns the keys of the table, or nil when it is not a table of
// keys.
func (t *Table) Keys() *Keys { return t.keys }

// WhenColumns returns the columns that the table's when blocks test, in
// lower case and sorted, or none when it has no when block.
func (t *Table) WhenColumns() []string { return t.whenCols }

// RowRule returns the rule of a column in a row whose when columns hold
// values, in the order of WhenColumns: the rule of a when block whose
// tests the row meets when it names the column, else the table's rule.
// A rule of the fields of the column's value returns "" and true:
// RowColumn returns its fields.
func (t *Table) RowRule(values []string, column string) (Rule, bool) {
	r, ok := t.RowColumn(values, column)
	return r.Rule, ok
}

// RowColumn returns the rule of a column in a row whose when columns
// hold values, in the order of WhenColumns, as a rule or as the rules of
// the fields of its value: the rule of a when block whose tests the row
// meets when it names the column, else the table's (Column). Two blocks
// that one row can meet never rule a column differently (Load), so the
// rule is the same whichever block gives it.
func (t *Table) RowColumn(values []string, column string) (KeyRule, bool) {
	key := strings.ToLower(column)
	for i := range t.whens {
		b := &t.whens[i]
		if r, ok := b.cols[key]; ok && b.holds(values) {
			return r, true
		}
	}
	return t.Column(column)
}

// WhenRules returns the rules that the when blocks give a column,
// compared without case, in the order of their tests, each a rule or the
// rules of its value's fields; none when no block names it.
func (t *Table) WhenRules(column string) []KeyRule {
	var out []KeyRule
	key := strings.ToLower(column)
	for _, b := range t.whens {
		if r, ok := b.cols[key]; ok {
			out = append(out, r)
		}
	}
	return out
}

// Match is how a table of the dump relates to a pack.
type Match uint8

// The results of Pack.Match.
const (
	// NoRule: the table is not a table of the pack, so no rule applies.
	NoRule Match = iota
	// Matched: the table is a table of the pack, and its rules apply.
	Matched
	// ColumnsUnknown: the table is named like a table of the pack, but
	// the dump gives no column names for it, so whether its rules apply
	// is unknown.
	ColumnsUnknown
)

// Match finds the pack table of a dump table, from its name and its
// column names: those of its CREATE TABLE, else those of the INSERT's
// column list. Empty columns mean that the dump gives neither. With a
// non-empty prefix, only the table named exactly prefix plus suffix
// matches. Among the tables that the name fits and whose match columns
// the dump table holds, the one with the longest suffix is Matched
// (M-006 D-03), whatever the order of the tables and the packs: the
// longer name is the one written for that table. A table whose name
// ends in a suffix and whose columns are unknown is ColumnsUnknown, with
// a prefix too (D-26), for the longest such suffix: whether it is a pack
// table cannot be told, so the run stops rather than guess. The pack
// table is returned for Matched and ColumnsUnknown, and nil for NoRule.
// Two tables of one suffix are merged by Load, but for a config action
// on a pack table's suffix with match columns of its own, which leaves
// the pack table the dump tables that its match does not fit (M-006
// D-19): where both fit, the config table wins. A
// table with an action, no match columns, and no column rules (M-006
// D-01) needs no column name, so with its columns unknown it is Matched
// where its name fits.
func (p *Pack) Match(name, prefix string, columns []string) (*Table, Match) {
	var best *Table
	for _, t := range p.tables {
		if best != nil && (len(t.suffix) < len(best.suffix) || len(t.suffix) == len(best.suffix) && !t.over) {
			continue
		}
		if len(columns) == 0 {
			if t.names(name, "") {
				best = t
			}
			continue
		}
		if t.names(name, prefix) && t.holds(columns) {
			best = t
		}
	}
	switch {
	case best == nil:
		return nil, NoRule
	case len(columns) == 0 && (len(best.match) > 0 || len(best.rules) > 0 || !best.names(name, prefix)):
		return best, ColumnsUnknown
	}
	return best, Matched
}

// names reports whether a dump table's name is the table's name: it
// ends in the suffix, or with a prefix it is prefix plus suffix.
func (t *Table) names(name, prefix string) bool {
	name = strings.ToLower(name)
	if prefix != "" {
		return name == strings.ToLower(prefix)+t.suffix
	}
	return strings.HasSuffix(name, t.suffix)
}

// holds reports whether the columns hold every match column.
func (t *Table) holds(columns []string) bool {
	have := make(map[string]bool, len(columns))
	for _, c := range columns {
		have[strings.ToLower(c)] = true
	}
	for _, m := range t.match {
		if !have[m] {
			return false
		}
	}
	return true
}

// builtin holds the built-in packs: core.yaml and the packs that merge
// into it (M-005, M-007).
//
//go:embed *.yaml
var builtin embed.FS

// coreFile is the built-in pack that Builtin loads first.
const coreFile = "core.yaml"

// builtinPack is a built-in pack: its embedded file, its name in the
// report (M-007 D-08), whether it is the pack of a WooCommerce
// extension, whose rows make the report say what such packs keep
// (Table.Extension), and whether the report names it last (Pack.Names).
type builtinPack struct {
	file, name      string
	extension, last bool
}

// builtinPacks are the built-in packs in their load order: core.yaml
// first, woocommerce.yaml next, then the packs of the WooCommerce
// extensions, which merge into the tables that woocommerce.yaml declares
// with their match columns (M-007), then the packs of the form plugins
// (M-008).
var builtinPacks = []builtinPack{
	{file: coreFile, name: "core"},
	{file: "woocommerce.yaml", name: "WooCommerce", last: true},
	{file: "woocommerce-subscriptions.yaml", name: "Subscriptions", extension: true},
	{file: "woocommerce-stripe.yaml", name: "Stripe", extension: true},
	{file: "woocommerce-paypal-payments.yaml", name: "PayPal Payments", extension: true},
	{file: "woocommerce-memberships.yaml", name: "Memberships", extension: true},
	{file: "woocommerce-bookings.yaml", name: "Bookings", extension: true},
	{file: "gravity-forms.yaml", name: "Gravity Forms"},
	{file: "wpforms.yaml", name: "WPForms"},
	{file: "contact-form-7.yaml", name: "Contact Form 7"},
	{file: "fluent-forms.yaml", name: "Fluent Forms"},
	{file: "ninja-forms.yaml", name: "Ninja Forms"},
}

// Core returns the core pack, decoded from the embedded core.yaml.
func Core() (*Pack, error) {
	data, err := builtin.ReadFile(coreFile)
	if err == nil {
		var p *Pack
		if p, err = Load(data); err == nil {
			return p, nil
		}
	}
	return nil, fmt.Errorf("core pack: %w", err)
}

// Builtin returns the built-in packs as one pack, in the order of
// builtinPacks, each loaded after the ones before it as Load loads
// several packs.
func Builtin() (*Pack, error) {
	docs, err := builtinDocs()
	if err != nil {
		return nil, err
	}
	p, _, err := load(docs)
	if err != nil {
		return nil, err
	}
	p.base = p
	return p, nil
}

// BuiltinWithConfig returns the built-in packs, loaded as Builtin loads
// them, with a project's config document loaded after them as
// LoadWithConfig loads it, and the built-in rules that the config
// replaced (M-006 D-02). An error of the config document is a
// *LoadError whose Pack is "".
func BuiltinWithConfig(config []byte) (*Pack, []Override, error) {
	docs, err := builtinDocs()
	if err != nil {
		return nil, nil, err
	}
	return load(append(docs, packDoc{data: config, config: true}))
}

// builtinDocs returns the built-in packs in their load order, that of
// builtinPacks, and an error for an embedded pack that it does not
// list, which would never load.
func builtinDocs() ([]packDoc, error) {
	names, err := fs.Glob(builtin, "*.yaml")
	if err != nil {
		return nil, err
	}
	for _, name := range names {
		if !slices.ContainsFunc(builtinPacks, func(b builtinPack) bool { return b.file == name }) {
			return nil, fmt.Errorf("pack %s: not in the load order of the built-in packs", name)
		}
	}
	docs := make([]packDoc, len(builtinPacks))
	for i, b := range builtinPacks {
		docs[i] = packDoc{name: b.file, title: b.name, ext: b.extension, last: b.last}
		if docs[i].data, err = builtin.ReadFile(b.file); err != nil {
			return nil, fmt.Errorf("pack %s: %w", b.file, err)
		}
	}
	return docs, nil
}

// packFile, tableFile, keysFile, and whenFile are the YAML form of a
// pack.
type packFile struct {
	Format int         `yaml:"format"`
	Tables []tableFile `yaml:"tables"`
}

type tableFile struct {
	Suffix   string        `yaml:"suffix"`
	Match    []string      `yaml:"match"`
	User     string        `yaml:"user"`
	Order    string        `yaml:"order"`
	Customer string        `yaml:"customer"`
	Address  []addressFile `yaml:"address"`
	// A column's rule is a scalar (a rule name) or a mapping
	// (serialized: or json:), so each is decoded from its node by
	// ruleOf.
	Columns   map[string]yaml.Node `yaml:"columns"`
	Keys      *keysFile            `yaml:"keys"`
	When      []whenFile           `yaml:"when"`
	Locations *locationsFile       `yaml:"locations"`
	Forms     []formsFile          `yaml:"forms"`
	Action    string               `yaml:"action"`

	actionLine int // the line of the action in its pack's YAML, or 0
	// cfgWhen are the columns, in lower case, that a when block of a
	// project's config rules (M-006): the report gives them the class
	// of the weakest of their rules (Table.ConfigWhen).
	cfgWhen []string
	// ext: a pack of a WooCommerce extension declared the table first
	// (M-007, Table.Extension).
	ext bool
}

type keysFile struct {
	Key      string        `yaml:"key"`
	Value    string        `yaml:"value"`
	Customer string        `yaml:"customer"`
	Address  []addressFile `yaml:"address"`
	// A rule is a scalar (a rule name) or a mapping (serialized: or
	// json:), so each is decoded from its node by ruleOf.
	Rules map[string]yaml.Node `yaml:"rules"`

	// config are the names of Rules, in ASCII lower case, that a
	// project's config gives, merged into a pack's keys (M-006 D-02):
	// they come before the pack's rules (Keys.Rule). nil when every rule
	// is of one kind.
	config map[string]bool
	// ext are the names of Rules, in ASCII lower case, that a pack of a
	// WooCommerce extension named first (M-007, KeyRule.Extension).
	ext map[string]bool
}

type whenFile struct {
	// One column and its value, or match: several columns and their
	// values, each of which a row must hold (M-005 D-47).
	Column string            `yaml:"column"`
	Value  string            `yaml:"value"`
	Match  map[string]string `yaml:"match"`
	// A rule is a scalar (a rule name) or a mapping (serialized: or
	// json:), so each is decoded from its node by ruleOf (M-005 D-30).
	Columns map[string]yaml.Node `yaml:"columns"`

	ext bool // a pack of a WooCommerce extension wrote its tests first (M-007)
}

// tests returns the columns and values that the block tests, as written:
// its column and value, or its match sorted by column.
func (w whenFile) tests() [][2]string {
	if len(w.Match) == 0 {
		return [][2]string{{w.Column, w.Value}}
	}
	var out [][2]string
	for _, c := range slices.Sorted(maps.Keys(w.Match)) {
		out = append(out, [2]string{c, w.Match[c]})
	}
	return out
}

// label names the block in an error: when <column> is <value>, and each
// other test after "and".
func (w whenFile) label() string {
	var parts []string
	for _, t := range w.tests() {
		parts = append(parts, t[0]+" is "+t[1])
	}
	return "when " + strings.Join(parts, " and ")
}

// tested names the block by the columns that it tests, without their
// values: when <column>, and each other after ", ".
func (w whenFile) tested() string {
	var cols []string
	for _, t := range w.tests() {
		cols = append(cols, t[0])
	}
	return "when " + strings.Join(cols, ", ")
}

// sameTests reports whether two blocks test the same columns for the
// same values, the columns compared without case and the values in
// ASCII without case.
func (w whenFile) sameTests(o whenFile) bool {
	key := func(f whenFile) []string {
		var out []string
		for _, t := range f.tests() {
			out = append(out, strings.ToLower(t[0])+"\x00"+LowerASCII(t[1]))
		}
		slices.Sort(out)
		return out
	}
	return slices.Equal(key(w), key(o))
}

// packDoc is one pack to load: its YAML, the name that its errors start
// with, "" for none, and whether it is the config document of
// LoadWithConfig; for a built-in pack, its name in the report (title),
// whether it is the pack of a WooCommerce extension (ext), and whether
// the report names it last (last).
type packDoc struct {
	name   string
	data   []byte
	config bool
	title  string
	ext    bool
	last   bool
}

// wrap returns err as the LoadError of the document, at err's own line
// or else at line.
func (d packDoc) wrap(line int, err error) error {
	return &LoadError{Pack: d.name, Line: cmp.Or(lineOf(err), line), Err: err}
}

// docLines are the lines of the parts of a pack's YAML that its load
// errors name: its format, each table, and each table's action.
type docLines struct {
	format  int
	tables  []int
	actions []int
}

// table returns the line of the i-th table, or 0.
func (l docLines) table(i int) int {
	if i < len(l.tables) {
		return l.tables[i]
	}
	return 0
}

// linesOf returns the lines of a pack's YAML, which decodes.
func linesOf(data []byte) docLines {
	var out docLines
	var root yaml.Node
	if yaml.Load(data, &root) != nil || root.Kind != yaml.DocumentNode || len(root.Content) == 0 {
		return out
	}
	doc := root.Content[0]
	if f := mappingValue(doc, "format"); f != nil {
		out.format = f.Line
	}
	if tables := mappingValue(doc, "tables"); tables != nil && tables.Kind == yaml.SequenceNode {
		for _, t := range tables.Content {
			out.tables = append(out.tables, t.Line)
			line := 0
			if a := mappingValue(t, "action"); a != nil {
				line = a.Line
			}
			out.actions = append(out.actions, line)
		}
	}
	return out
}

// mappingValue returns the value of a key in a YAML mapping node, or
// nil when n is nil, is no mapping, or does not hold the key.
func mappingValue(n *yaml.Node, key string) *yaml.Node {
	if n == nil || n.Kind != yaml.MappingNode {
		return nil
	}
	for i := 0; i+1 < len(n.Content); i += 2 {
		if n.Content[i].Value == key {
			return n.Content[i+1]
		}
	}
	return nil
}

// yamlError returns the error of the YAML library rebuilt at its line,
// with a reason of its own that quotes no value of the document: the
// library's message can quote one.
func yamlError(err error) error {
	var many *yaml.LoadErrors
	var one *yaml.LoadError
	switch {
	case errors.As(err, &many) && len(many.Errors) > 0:
		one = many.Errors[0]
	case errors.As(err, &one):
	default:
		return errors.New("not valid YAML")
	}
	return &atLine{line: one.Mark.Line, err: errors.New(yamlReason(string(one.Stage), one.Message))}
}

// yamlReason returns the reason of an error of the YAML library from its
// stage and message: the names of a key that the format does not know
// and of a key named twice, the fixed text of a reader, scanner, or
// parser error, and else a text of its own.
func yamlReason(stage, msg string) string {
	switch stage {
	case "constructor":
		if m := reUnknownField.FindStringSubmatch(msg); m != nil {
			return "unknown key " + m[1]
		}
		if m := reFieldTwice.FindStringSubmatch(msg); m != nil {
			return "key " + m[1] + " is named twice"
		}
		if m := reKeyTwice.FindStringSubmatch(msg); m != nil {
			if name, err := strconv.Unquote(m[1]); err == nil {
				return "key " + name + " is named twice"
			}
			return "a key is named twice"
		}
		if strings.Contains(msg, "no documents") {
			return "an empty document"
		}
		return "a value of the wrong type"
	case "reader", "scanner", "parser":
		// Their messages are fixed texts, which name a character at most.
		return "not valid YAML: " + msg
	}
	return "not valid YAML"
}

// The constructor messages of the YAML library whose names yamlError
// keeps: a key that the format does not know, and a key named twice.
var (
	reUnknownField = regexp.MustCompile(`^field (\S+) not found in type `)
	reFieldTwice   = regexp.MustCompile(`^field (\S+) already set in type `)
	reKeyTwice     = regexp.MustCompile(`^mapping key ("(?:[^"\\]|\\.)*") already defined`)
)

// Load decodes a pack from one YAML document, or one pack from several,
// in order: a table of a later document whose suffix is the suffix of a
// table of an earlier one merges into that table (see the package
// comment). It rejects a key that the format does not know, a duplicate
// key, a format other than Format, a rule outside the fixed list, a
// column named twice in any case, a match column without a rule, a
// malformed keys or when block, two key patterns that leave the rule of
// a name to the order of the map, a customer, an address, or a locations
// key that breaks the checks of the package comment, a city or postcode
// rule outside an address, an unknown action or one beside rules that it
// does not take, and a column, key, when value, table column, address
// field, locations key, or action that two documents rule differently,
// so that a mistyped pack fails instead of leaving a column or a key
// without its rule. Each error of a document is a *LoadError, at a line
// of its YAML where one is known.
func Load(docs ...[]byte) (*Pack, error) {
	if len(docs) == 0 {
		return nil, errors.New("no pack")
	}
	named := make([]packDoc, len(docs))
	for i, data := range docs {
		named[i].data = data
		if len(docs) > 1 {
			named[i].name = fmt.Sprint(i + 1)
		}
	}
	p, _, err := load(named)
	return p, err
}

// LoadWithConfig loads the pack documents base in order, as Load does,
// then a project's config document (M-006): the config merges into the
// tables of the packs as a later pack does, but where it rules otherwise
// a rule of the packs (see the package comment), its rule replaces the
// pack's instead of failing the load, and the replaced rules are
// returned sorted by the pack table's suffix, then by Override.What,
// which starts with the rule's kind and then names it, as bytes compare.
// A config table with an action on a suffix of the packs, or with a
// suffix that ends in one, takes the pack table (of the longest such
// suffix) whole, listed as one Override (D-19). Two packs of base that
// rule one
// thing differently still fail. The config may name no table, and no
// suffix twice. Each error is a *LoadError: the packs of base are named
// by their number from 1, and the config is unnamed.
func LoadWithConfig(config []byte, base ...[]byte) (*Pack, []Override, error) {
	docs := make([]packDoc, 0, len(base)+1)
	for i, data := range base {
		docs = append(docs, packDoc{name: fmt.Sprint(i + 1), data: data})
	}
	return load(append(docs, packDoc{data: config, config: true}))
}

func load(docs []packDoc) (*Pack, []Override, error) {
	var files []tableFile          // the tables so far, merged
	var tables []*Table            // the table of each file
	var overrides []Override       // the rules that the config replaced
	var beside []*Table            // the config tables beside the pack table of their suffix
	var base *Pack                 // with the config, the packs before it (Pack.base)
	bySuffix := map[string][]int{} // the files of earlier packs by suffix in lower case
	for _, d := range docs {
		var packTables []*Table // with the config, the tables of the packs before it
		if d.config {
			// The config changes none of these tables: a table that it
			// merges into is built anew and takes the place of the pack's
			// in tables.
			packTables = slices.Clone(tables)
			base = &Pack{tables: packTables}
		}
		var f packFile
		if err := yaml.Load(d.data, &f, yaml.WithKnownFields(), yaml.WithUniqueKeys()); err != nil {
			return nil, nil, d.wrap(0, yamlError(err))
		}
		lines := linesOf(d.data)
		if f.Format != Format {
			return nil, nil, d.wrap(lines.format, fmt.Errorf("format %d: only format %d is known", f.Format, Format))
		}
		if len(f.Tables) == 0 && !d.config {
			return nil, nil, d.wrap(0, errors.New("the pack names no table"))
		}
		var added []tableFile
		seen := map[string]bool{} // the suffixes of the config, in lower case
		for i, tf := range f.Tables {
			if i < len(lines.actions) {
				tf.actionLine = lines.actions[i]
			}
			if d.config {
				for _, w := range tf.When {
					for c := range w.Columns {
						tf.cfgWhen = append(tf.cfgWhen, strings.ToLower(c))
					}
				}
			}
			if d.ext {
				// What a pack of a WooCommerce extension writes first is
				// its own (M-007): a merge keeps the mark of the pack
				// that named a key or a block's tests first.
				tf.ext = true
				for j := range tf.When {
					tf.When[j].ext = true
				}
				if tf.Keys != nil {
					tf.Keys.ext = make(map[string]bool, len(tf.Keys.Rules))
					for name := range tf.Keys.Rules {
						tf.Keys.ext[LowerASCII(name)] = true
					}
				}
			}
			fail := func(err error) error {
				return d.wrap(lines.table(i), fmt.Errorf("table %d: %w", i+1, err))
			}
			suffix := strings.ToLower(tf.Suffix)
			if d.config && seen[suffix] && suffix != "" {
				return nil, nil, fail(fmt.Errorf("%s: the suffix of an earlier table of the config", tf.Suffix))
			}
			seen[suffix] = true
			at := bySuffix[suffix]
			if len(at) > 1 {
				return nil, nil, fail(fmt.Errorf("%s: the suffix of %d tables of earlier packs", tf.Suffix, len(at)))
			}
			if len(at) == 1 && d.config && tf.Action != "" {
				// A config action on a suffix of the packs takes their
				// table whole (M-006 D-19): none of its rules applies
				// where the config table does. Without a match of its
				// own, it keeps the pack table's match columns (D-21), so
				// it takes the dump tables of the pack table, and no
				// other. With one, it takes the dump tables that its match
				// fits, and the pack table keeps the others.
				own := len(tf.Match) > 0
				if !own {
					tf.Match = slices.Clone(files[at[0]].Match)
				}
				t, err := newTable(tf)
				if err != nil {
					return nil, nil, fail(err)
				}
				t.taken = packTables[at[0]]
				overrides = append(overrides, taken(tables[at[0]].suffix, suffix))
				if own {
					t.over = true
					beside = append(beside, t)
					continue
				}
				tables[at[0]], files[at[0]] = t, tf
				continue
			}
			if len(at) == 1 {
				var ov *replaced
				if d.config {
					ov = &replaced{suffix: tables[at[0]].suffix}
				}
				merged, err := mergeTable(files[at[0]], tf, ov)
				var t *Table
				if err == nil {
					t, err = newTable(merged)
				}
				if err != nil {
					return nil, nil, fail(err)
				}
				tables[at[0]], files[at[0]] = t, merged
				if ov != nil {
					overrides = append(overrides, ov.list...)
				}
				continue
			}
			t, err := newTable(tf)
			if err != nil {
				return nil, nil, fail(err)
			}
			if d.config {
				// A config suffix that ends in a suffix of the packs takes
				// the dump tables that both fit, by the longest suffix
				// (M-006 D-03, D-19): the pack table of the longest such
				// suffix is taken there.
				var under string
				for s := range bySuffix {
					if len(s) > len(under) && len(s) < len(suffix) && strings.HasSuffix(suffix, s) {
						under = s
					}
				}
				if under != "" {
					t.taken = packTables[bySuffix[under][0]]
					overrides = append(overrides, taken(tables[bySuffix[under][0]].suffix, suffix))
				}
			}
			added = append(added, tf)
			tables = append(tables, t)
		}
		for _, tf := range added {
			suffix := strings.ToLower(tf.Suffix)
			bySuffix[suffix] = append(bySuffix[suffix], len(files))
			files = append(files, tf)
		}
	}
	// One stable order, whatever the order of the merge: by suffix, then
	// by what the rule rules, which starts with its kind.
	slices.SortStableFunc(overrides, func(a, b Override) int {
		if c := strings.Compare(a.Suffix, b.Suffix); c != 0 {
			return c
		}
		return strings.Compare(a.What, b.What)
	})
	return &Pack{tables: append(tables, beside...), names: docNames(docs), base: base}, overrides, nil
}

// docNames returns the names of the built-in packs of docs in the order
// of Pack.Names: their load order, but the one named last (WooCommerce)
// after the others: the core, the WooCommerce extensions, the form
// plugins, then WooCommerce.
func docNames(docs []packDoc) []string {
	var names, last []string
	for _, d := range docs {
		switch {
		case d.title == "":
		case d.last:
			last = append(last, d.title)
		default:
			names = append(names, d.title)
		}
	}
	return append(names, last...)
}

// replaced collects the rules of a pack table that the config replaces
// (M-006 D-02). A nil *replaced is the merge of two packs, where a rule
// that both give differently fails the load.
type replaced struct {
	suffix string
	list   []Override
}

// taken is the Override of the pack table of suffix that the config
// table of the suffix by takes whole (M-006 D-19).
func taken(suffix, by string) Override {
	return Override{Suffix: suffix, What: "table, taken by " + by}
}

// add lists a replaced rule.
func (r *replaced) add(what string) {
	r.list = append(r.list, Override{Suffix: r.suffix, What: what})
}

// mergeTable returns the table base with the rules of add, a table of a
// later pack with base's suffix, or an error when add names match
// columns or rules a column, a key, a when value's column, or a table
// column otherwise than base. With ov, add is the config's table, whose
// rules replace those of base that it rules otherwise, each listed in
// ov (M-006 D-02). The result is checked as any table is.
func mergeTable(base, add tableFile, ov *replaced) (tableFile, error) {
	s := base.Suffix
	if len(add.Match) > 0 {
		return tableFile{}, fmt.Errorf("%s: match: a table of an earlier pack keeps its match columns", s)
	}
	out := base
	var err error
	if out.User, err = mergeName(s, "user column", base.User, add.User, strings.ToLower, ov); err != nil {
		return tableFile{}, err
	}
	if out.Order, err = mergeName(s, "order column", base.Order, add.Order, strings.ToLower, ov); err != nil {
		return tableFile{}, err
	}
	if out.Customer, err = mergeName(s, "customer column", base.Customer, add.Customer, strings.ToLower, ov); err != nil {
		return tableFile{}, err
	}
	if out.Action, err = mergeName(s, "action", base.Action, add.Action, func(a string) string { return a }, ov); err != nil {
		return tableFile{}, err
	}
	if out.Action != base.Action {
		out.actionLine = add.actionLine
	}
	if out.Locations, err = mergeLocations(s, base.Locations, add.Locations, ov); err != nil {
		return tableFile{}, err
	}
	out.Forms = mergeForms(base.Forms, add.Forms, ov)
	if ov != nil && add.Keys != nil {
		formKeysTaken(out.Forms, add.Keys.Rules, ov)
	}
	out.Columns, err = mergeRules(base.Columns, add.Columns, strings.ToLower, func(name, had string, a, b yaml.Node) (yaml.Node, error) {
		return mergeRule(a, b, false, "", "column", name, had, s, ov)
	})
	if err != nil {
		return tableFile{}, err
	}
	if ov == nil {
		out.Address = mergeAddresses(base.Address, add.Address, strings.ToLower)
	} else {
		var gone []addressFile
		var orphans []string
		out.Address, gone, orphans = overrideAddresses(base.Address, add.Address, strings.ToLower, nodeRules(out.Columns, strings.ToLower, false))
		for _, a := range gone {
			ov.add("address " + a.names())
		}
		emptyOrphans(out.Columns, orphans, strings.ToLower, "column ", ov)
	}
	if add.Keys != nil {
		if base.Keys == nil {
			k := *add.Keys
			out.Keys = &k
		} else {
			k := *base.Keys
			if k.Key, err = mergeName(s, "key column", base.Keys.Key, add.Keys.Key, strings.ToLower, nil); err != nil {
				return tableFile{}, err
			}
			if k.Value, err = mergeName(s, "value column", base.Keys.Value, add.Keys.Value, strings.ToLower, nil); err != nil {
				return tableFile{}, err
			}
			if k.Customer, err = mergeName(s, "customer key", base.Keys.Customer, add.Keys.Customer, LowerASCII, ov); err != nil {
				return tableFile{}, err
			}
			k.Rules, err = mergeRules(base.Keys.Rules, add.Keys.Rules, LowerASCII, func(name, had string, a, b yaml.Node) (yaml.Node, error) {
				return mergeRule(a, b, true, "", "key", name, had, s, ov)
			})
			if err != nil {
				return tableFile{}, err
			}
			if len(add.Keys.ext) > 0 {
				// A key that base names keeps base's mark.
				k.ext = maps.Clone(base.Keys.ext)
				if k.ext == nil {
					k.ext = make(map[string]bool, len(add.Keys.ext))
				}
				named := make(map[string]bool, len(base.Keys.Rules))
				for name := range base.Keys.Rules {
					named[LowerASCII(name)] = true
				}
				for name := range add.Keys.ext {
					if !named[name] {
						k.ext[name] = true
					}
				}
			}
			if ov == nil {
				k.Address = mergeAddresses(base.Keys.Address, add.Keys.Address, LowerASCII)
			} else {
				// The config's key rules come before the packs' (Keys.Rule),
				// so a config rule of another name that can match a key of
				// a pack's rule takes its place there, listed too.
				k.config = make(map[string]bool, len(add.Keys.Rules))
				for name := range add.Keys.Rules {
					k.config[LowerASCII(name)] = true
				}
				keysReplaced(base.Keys.Rules, add.Keys.Rules, ov)
				var gone []addressFile
				k.Address, gone, _ = overrideAddresses(base.Keys.Address, add.Keys.Address, LowerASCII, keyRules(k.Rules, k.config))
				for _, a := range gone {
					ov.add("keys address " + a.names())
				}
				emptyUnaddressed(k.Rules, k.config, k.Address, ov)
			}
			out.Keys = &k
		}
	}
	// A block of add that tests what a block of base tests adds its
	// columns to it; any other is a block of its own, which newTable
	// checks against the others (M-005 D-47).
	// With ov, a column of a config block that base's block does not
	// rule takes the place of base's table rule in the rows that the
	// block meets, so that rule is listed too.
	out.When = slices.Clone(base.When)
	out.cfgWhen = add.cfgWhen
	for _, w := range add.When {
		at := slices.IndexFunc(out.When, w.sameTests)
		if at < 0 || w.checkTests(0) != nil {
			whenReplaced(base.Columns, out.Columns, w.Columns, nil, w.tested()+": ", ov)
			out.When = append(out.When, w)
			continue
		}
		whenReplaced(base.Columns, out.Columns, w.Columns, out.When[at].Columns, w.tested()+": ", ov)
		out.When[at].Columns, err = mergeRules(out.When[at].Columns, w.Columns, strings.ToLower, func(name, had string, a, b yaml.Node) (yaml.Node, error) {
			return mergeRule(a, b, false, w.tested()+": ", "column", name, had, s+": "+w.label(), ov)
		})
		if err != nil {
			return tableFile{}, err
		}
		if ov != nil {
			emptySlugOrphans(out.When[at].Columns, w.tested()+": column ", ov)
		}
	}
	if ov != nil {
		emptySlugOrphans(out.Columns, "column ", ov)
	}
	return out, nil
}

// emptySlugOrphans empties, in nodes, the columns of a config's merged
// table or when block, each column ruled email-slug when no column of
// nodes is ruled email any more: a config that rules the slug's source
// otherwise leaves the slug no email to read, so the slug, which holds
// the original email, is emptied and listed in ov with kind, as an
// address's city and postcode are when its country is (M-006 D-14;
// M-008 F-19).
func emptySlugOrphans(nodes map[string]yaml.Node, kind string, ov *replaced) {
	var slugs []string
	for name, n := range nodes {
		switch {
		case n.Kind == yaml.ScalarNode && Rule(n.Value) == Email:
			return
		case n.Kind == yaml.ScalarNode && Rule(n.Value) == EmailSlug:
			slugs = append(slugs, name)
		}
	}
	for _, name := range slugs {
		nodes[name] = *scalarNode(string(Empty))
		ov.add(kind + name)
	}
}

// mergeName returns the column or key that base names, or add when base
// names none, and an error when both name one and they differ by fold,
// the comparison of their names; with ov, add's, the replaced one of
// base listed as what and its name.
func mergeName(suffix, what, base, add string, fold func(string) string, ov *replaced) (string, error) {
	switch {
	case add == "" || fold(base) == fold(add):
		return base, nil
	case base == "":
		return add, nil
	case ov != nil:
		ov.add(what + " " + base)
		return add, nil
	}
	return "", fmt.Errorf("%s: %s %s: an earlier pack names %s", suffix, what, add, base)
}

// whenReplaced lists in ov, under prefix, each table rule of base (a
// pack's columns) that a column rule of a config when block, cols, takes
// the place of in the rows that the block meets (M-006 D-02): a column
// that the block's own rules in base, had, do not name (those are
// mergeRule's), whose table rule the config leaves as base gives it in
// merged (else it is listed as a column already), and whose block rule
// differs from it. Where both are the fields of a value of one form,
// each field of base's that the block does not rule the same is listed,
// as the block's rule replaces the whole column rule; else the column.
// A rule that cannot be read is newTable's to report.
func whenReplaced(base, merged, cols, had map[string]yaml.Node, prefix string, ov *replaced) {
	if ov == nil {
		return
	}
	find := func(m map[string]yaml.Node, name string) (string, yaml.Node, bool) {
		for n, v := range m {
			if strings.EqualFold(n, name) {
				return n, v, true
			}
		}
		return "", yaml.Node{}, false
	}
	for _, c := range slices.Sorted(maps.Keys(cols)) {
		if _, _, ok := find(had, c); ok {
			continue
		}
		name, bn, ok := find(base, c)
		if !ok {
			continue
		}
		_, mn, _ := find(merged, c)
		rb, errB := ruleOf(&bn, false)
		rm, errM := ruleOf(&mn, false)
		an := cols[c]
		ra, errA := ruleOf(&an, false)
		if errB != nil || errM != nil || errA != nil || !rm.equal(rb) || ra.equal(rb) {
			continue
		}
		if rb.Fields == nil || ra.Fields == nil || rb.JSON != ra.JSON {
			ov.add(prefix + "column " + name)
			continue
		}
		listed := false
		for _, f := range rb.Fields {
			if !slices.Contains(ra.Fields, f) {
				ov.add(prefix + "field " + name + "." + f.Path)
				listed = true
			}
		}
		if !listed {
			ov.add(prefix + "column " + name)
		}
	}
}

// mergeRules returns base with the entries of add whose names, compared
// by fold, base does not have; for a name that both have, add's name and
// base's had, merge returns the entry of the result, under base's name,
// or the error of a different rule.
func mergeRules[V any](base, add map[string]V, fold func(string) string, merge func(name, had string, a, b V) (V, error)) (map[string]V, error) {
	out := maps.Clone(base)
	if out == nil {
		out = make(map[string]V, len(add))
	}
	names := make(map[string]string, len(base))
	for name := range base {
		names[fold(name)] = name
	}
	for _, name := range slices.Sorted(maps.Keys(add)) {
		if had, ok := names[fold(name)]; ok {
			v, err := merge(name, had, base[had], add[name])
			if err != nil {
				return nil, err
			}
			out[had] = v
			continue
		}
		out[name] = add[name]
	}
	return out, nil
}

// mergeRule returns the rule of a column or key that base and add both
// rule, named name in add and had in base: base's when they give the
// same rule, the fields of both when both are the fields of a value of
// one form (joinFields), else an error that starts with at and names
// name (as sameRule's) between two packs. With ov, add is the config's:
// its rule replaces base's, field by field where both are the fields of
// a value of one form, and each replaced rule is listed in ov as prefix,
// kind (column or key), and had, or as prefix, field, and had.path.
func mergeRule(base, add yaml.Node, key bool, prefix, kind, name, had, at string, ov *replaced) (yaml.Node, error) {
	what := fmt.Sprintf("%s: %s %s", at, kind, name)
	if ov == nil {
		ra, errA := ruleOf(&base, key)
		rb, errB := ruleOf(&add, key)
		if errA == nil && errB == nil && !ra.equal(rb) && ra.Fields != nil && rb.Fields != nil && ra.JSON == rb.JSON {
			return joinFields(&base, &add, key, what)
		}
		return base, sameRule(base, add, key, what)
	}
	rb, err := ruleOf(&add, key)
	if err != nil {
		return yaml.Node{}, fmt.Errorf("%s: %w", what, err)
	}
	ra, err := ruleOf(&base, key)
	if err != nil {
		return yaml.Node{}, fmt.Errorf("%s: %w", what, err)
	}
	switch {
	case ra.equal(rb):
		return base, nil
	case ra.Fields != nil && rb.Fields != nil && ra.JSON == rb.JSON:
		merged, gone := mergeFields(&base, &add)
		for _, w := range gone {
			ov.add(prefix + "field " + had + w)
		}
		return merged, nil
	}
	ov.add(prefix + kind + " " + had)
	return add, nil
}

// mergeFields returns the rule node of a serialized or JSON value whose
// field rules are base's with add's (the config's, of the same form) in
// place of each of base's that names the same field as one of add's or
// can name a string of one, and the replaced rules: .path for a field,
// " address" and the fields for an address. add's addresses replace each
// address of base that shares one of their fields; an address of base
// keeps only the fields whose role rules (country, state, city,
// postcode) the merged fields still give, and goes when it is left
// without a country or without a city and a postcode. add's else and
// sweep, if any, replace base's.
func mergeFields(base, add *yaml.Node) (yaml.Node, []string) {
	form, bFields, bAddress, bElse := ruleParts(base)
	_, aFields, aAddress, aElse := ruleParts(add)
	var gone []string
	fields := &yaml.Node{Kind: yaml.MappingNode, Tag: "!!map"}
	for i := 0; i+1 < len(bFields.Content); i += 2 {
		bp, br := bFields.Content[i], bFields.Content[i+1]
		replace := false
		for j := 0; j+1 < len(aFields.Content); j += 2 {
			ap, ar := aFields.Content[j], aFields.Content[j+1]
			switch {
			case ap.Value == bp.Value:
				replace = true
				if fieldRule(ar) != fieldRule(br) {
					gone = append(gone, "."+bp.Value)
				}
			case fieldsMeet(Field{Path: ap.Value, Rule: fieldRule(ar).Rule}, Field{Path: bp.Value, Rule: fieldRule(br).Rule}):
				replace = true
				gone = append(gone, "."+bp.Value)
			}
		}
		if !replace {
			fields.Content = append(fields.Content, bp, br)
		}
	}
	fields.Content = append(fields.Content, aFields.Content...)
	gone = slices.Compact(gone)

	out := yaml.Node{Kind: yaml.MappingNode, Tag: "!!map", Content: []*yaml.Node{form, fields}}
	rules := map[string]Rule{}
	for i := 0; i+1 < len(fields.Content); i += 2 {
		rules[fields.Content[i].Value] = fieldRule(fields.Content[i+1]).Rule
	}
	bAddrs, bErr := addressesOf(bAddress)
	aAddrs, aErr := addressesOf(aAddress)
	switch {
	case bErr != nil || aErr != nil:
		// newTable reports what cannot be read.
		if a := cmp.Or(aAddress, bAddress); a != nil {
			out.Content = append(out.Content, scalarNode("address"), a)
		}
	default:
		addrs, replaced, orphans := overrideAddresses(bAddrs, aAddrs, func(s string) string { return s }, func(f string) Rule { return rules[f] })
		for _, a := range replaced {
			gone = append(gone, " address "+a.names())
		}
		// A city or postcode field whose address went takes empty (M-006
		// D-14).
		for i := 0; i+1 < len(fields.Content); i += 2 {
			if slices.Contains(orphans, fields.Content[i].Value) {
				fields.Content[i+1] = scalarNode(string(Empty))
				gone = append(gone, "."+fields.Content[i].Value)
			}
		}
		if len(addrs) > 0 {
			seq := &yaml.Node{Kind: yaml.SequenceNode, Tag: "!!seq"}
			for _, a := range addrs {
				seq.Content = append(seq.Content, a.node())
			}
			out.Content = append(out.Content, scalarNode("address"), seq)
		}
	}
	if e := cmp.Or(aElse, bElse); e != nil {
		out.Content = append(out.Content, scalarNode("else"), e)
	}
	if w := cmp.Or(sweepNode(add), sweepNode(base)); w != nil {
		out.Content = append(out.Content, scalarNode(sweepKey), w)
	}
	return out, gone
}

// joinFields returns the rule node of a serialized or JSON value that a
// pack and an earlier one both rule field by field, as an extension pack
// rules the PayPal order in the session value that woocommerce.yaml
// rules (M-007 plan): base's fields, then each of add's that base does
// not name, and base's addresses with add's. A field that both name with
// other rules, or an else or a sweep that the two do not give the same,
// is an error that starts with what and names the field, else, or sweep;
// paths of the two
// that can name one field, or a field in two addresses, fail as ruleOf
// fails the joined rule.
func joinFields(base, add *yaml.Node, key bool, what string) (yaml.Node, error) {
	form, bFields, bAddress, bElse := ruleParts(base)
	_, aFields, aAddress, aElse := ruleParts(add)
	if (bElse == nil) != (aElse == nil) || bElse != nil && bElse.Value != aElse.Value {
		return yaml.Node{}, fmt.Errorf("%s: else: an earlier pack rules it differently", what)
	}
	bSweep, errB := sweepOf(sweepNode(base))
	aSweep, errA := sweepOf(sweepNode(add))
	if errA == nil && errB == nil && aSweep != bSweep {
		return yaml.Node{}, fmt.Errorf("%s: %s: an earlier pack rules it differently", what, sweepKey)
	}
	fields := &yaml.Node{Kind: yaml.MappingNode, Tag: "!!map", Content: slices.Clone(bFields.Content)}
	for j := 0; j+1 < len(aFields.Content); j += 2 {
		ap, ar := aFields.Content[j], aFields.Content[j+1]
		named := false
		for i := 0; i+1 < len(bFields.Content); i += 2 {
			if bFields.Content[i].Value != ap.Value {
				continue
			}
			if fieldRule(bFields.Content[i+1]) != fieldRule(ar) {
				return yaml.Node{}, fmt.Errorf("%s: field %s: an earlier pack rules it differently", what, ap.Value)
			}
			named = true
		}
		if !named {
			fields.Content = append(fields.Content, ap, ar)
		}
	}
	out := yaml.Node{Kind: yaml.MappingNode, Tag: "!!map", Content: []*yaml.Node{form, fields}}
	bAddrs, bErr := addressesOf(bAddress)
	aAddrs, aErr := addressesOf(aAddress)
	if err := cmp.Or(bErr, aErr); err != nil {
		return yaml.Node{}, fmt.Errorf("%s: address: %w", what, yamlError(err))
	}
	if addrs := mergeAddresses(bAddrs, aAddrs, func(s string) string { return s }); len(addrs) > 0 {
		seq := &yaml.Node{Kind: yaml.SequenceNode, Tag: "!!seq"}
		for _, a := range addrs {
			seq.Content = append(seq.Content, a.node())
		}
		out.Content = append(out.Content, scalarNode("address"), seq)
	}
	if bElse != nil {
		out.Content = append(out.Content, scalarNode("else"), bElse)
	}
	if w := sweepNode(base); w != nil {
		out.Content = append(out.Content, scalarNode(sweepKey), w)
	}
	if _, err := ruleOf(&out, key); err != nil {
		return yaml.Node{}, fmt.Errorf("%s: %w", what, err)
	}
	return out, nil
}

// fieldRule returns the rule of a field's node as mergeFields compares
// it: a rule name, or the literal rule and its text (M-007 D-07); a node
// that cannot be read is newTable's to report.
func fieldRule(n *yaml.Node) Field {
	if text, ok, err := literalOf(n); ok && err == nil {
		return Field{Rule: Literal, Value: text}
	}
	return Field{Rule: Rule(n.Value)}
}

// ruleParts returns the parts of the mapping node of a rule of a
// value's fields, which ruleOf reads: the key node of its form
// (serialized or json), its fields, and its address and else, nil when
// it has none.
func ruleParts(n *yaml.Node) (form, fields, address, other *yaml.Node) {
	for i := 0; i+1 < len(n.Content); i += 2 {
		switch k := n.Content[i]; k.Value {
		case "address":
			address = n.Content[i+1]
		case "else":
			other = n.Content[i+1]
		case sweepKey:
		default:
			form, fields = k, n.Content[i+1]
		}
	}
	return form, fields, address, other
}

// sweepNode returns the node of the sweep key of a rule of a value's
// fields (M-008 D-30), nil when it has none.
func sweepNode(n *yaml.Node) *yaml.Node {
	for i := 0; i+1 < len(n.Content); i += 2 {
		if n.Content[i].Value == sweepKey {
			return n.Content[i+1]
		}
	}
	return nil
}

// scalarNode returns a node of a string.
func scalarNode(s string) *yaml.Node {
	return &yaml.Node{Kind: yaml.ScalarNode, Tag: "!!str", Value: s}
}

// addressesOf decodes an address list node, none for nil.
func addressesOf(n *yaml.Node) ([]addressFile, error) {
	var out []addressFile
	if n == nil {
		return nil, nil
	}
	err := n.Load(&out, yaml.WithKnownFields(), yaml.WithUniqueKeys())
	return out, err
}

// nodeRules returns a function that gives the rule of a column, or of a
// key named exactly, by its name passed through fold, from rule nodes:
// "" for a name without a rule, or whose rule cannot be read or is the
// rules of its value's fields.
func nodeRules(nodes map[string]yaml.Node, fold func(string) string, key bool) func(string) Rule {
	rules := make(map[string]Rule, len(nodes))
	for name, n := range nodes {
		if r, err := ruleOf(&n, key); err == nil {
			rules[fold(name)] = r.Rule
		}
	}
	return func(name string) Rule { return rules[name] }
}

// emptyOrphans gives each column or key of orphans, a city or postcode
// whose address went (overrideAddresses), the rule empty in nodes, by
// its name passed through fold, and lists its replaced rule as kind and
// its name: such a rule only works inside an address (M-006 D-14).
func emptyOrphans(nodes map[string]yaml.Node, orphans []string, fold func(string) string, kind string, ov *replaced) {
	for _, o := range orphans {
		for name := range nodes {
			if fold(name) == fold(o) {
				nodes[name] = *scalarNode(string(Empty))
				ov.add(kind + name)
			}
		}
	}
}

// keyGlob returns a key name in ASCII lower case as a glob of the names
// that it can match in any table: an exact name as it is, a pattern with
// {prefix} as *, since a table's prefix can be any run of characters.
func keyGlob(name string) string {
	low := LowerASCII(name)
	if rest, ok := strings.CutPrefix(low, prefixMark); ok {
		return "*" + rest
	}
	return low
}

// keysReplaced lists in ov each key rule of base, a pack's, that a key
// rule of add, the config's, of another name takes the place of for
// some key (M-006 D-02): the config's key rules come first (Keys.Rule),
// so a config rule that can match a key that a pack's rule matches, and
// rules it otherwise, wins there, as "key <pack's> for <config's>". A
// pack's exact name that the config also names exactly, or a config
// exact name that a pack also names exactly, is mergeRule's; a rule
// that cannot be read is newKeys' to report.
func keysReplaced(base, add map[string]yaml.Node, ov *replaced) {
	exact := func(m map[string]yaml.Node, name string) bool {
		if strings.Contains(keyGlob(name), "*") {
			return false
		}
		for n := range m {
			if LowerASCII(n) == LowerASCII(name) {
				return true
			}
		}
		return false
	}
	for _, cn := range slices.Sorted(maps.Keys(add)) {
		an := add[cn]
		ra, err := ruleOf(&an, true)
		if err != nil {
			continue
		}
		for _, bn := range slices.Sorted(maps.Keys(base)) {
			if LowerASCII(bn) == LowerASCII(cn) || exact(add, bn) || exact(base, cn) {
				continue
			}
			if !globsMeet(keyGlob(bn), keyGlob(cn)) {
				continue
			}
			node := base[bn]
			if rb, err := ruleOf(&node, true); err != nil || rb.equal(ra) {
				continue
			}
			ov.add("key " + bn + " for " + cn)
		}
	}
}

// keyRules returns a function that gives the rule of a key named
// exactly, in ASCII lower case, from the merged rule nodes of a keys
// block whose names in config are the config's: the config's exact
// rule, else the rule of the config's longest pattern that can match it
// in some table, else the pack's exact rule; "" for none, or for a rule
// that cannot be read or is the rules of its value's fields.
func keyRules(nodes map[string]yaml.Node, config map[string]bool) func(string) Rule {
	exact := nodeRules(nodes, LowerASCII, true)
	type pat struct {
		glob   string
		length int
		rule   Rule
	}
	var pats []pat
	for name, n := range nodes {
		g := keyGlob(name)
		if !config[LowerASCII(name)] || !strings.Contains(g, "*") {
			continue
		}
		if r, err := ruleOf(&n, true); err == nil {
			own := strings.TrimPrefix(LowerASCII(name), prefixMark)
			pats = append(pats, pat{glob: g, length: len(own) - strings.Count(own, "*"), rule: r.Rule})
		}
	}
	slices.SortFunc(pats, func(a, b pat) int { return cmp.Or(cmp.Compare(b.length, a.length), strings.Compare(a.glob, b.glob)) })
	return func(key string) Rule {
		if config[key] {
			return exact(key)
		}
		for _, p := range pats {
			if globMatch(p.glob, key) {
				return p.rule
			}
		}
		return exact(key)
	}
}

// emptyUnaddressed gives each key of nodes that is not the config's
// (config) and whose rule is city or postcode, but that no address
// names, the rule empty, and lists it unless a config rule of another
// name is listed for it already: its address went, or a config pattern
// took it out (M-006 D-14), and such a rule only works inside an
// address.
func emptyUnaddressed(nodes map[string]yaml.Node, config map[string]bool, addrs []addressFile, ov *replaced) {
	in := map[string]bool{}
	for _, a := range addrs {
		for _, f := range a.roles() {
			in[LowerASCII(f[1])] = true
		}
	}
	for _, name := range slices.Sorted(maps.Keys(nodes)) {
		low := LowerASCII(name)
		if config[low] || in[low] {
			continue
		}
		n := nodes[name]
		if r, err := ruleOf(&n, true); err == nil && (r.Rule == City || r.Rule == Postcode) {
			nodes[name] = *scalarNode(string(Empty))
			if !slices.ContainsFunc(ov.list, func(o Override) bool { return strings.HasPrefix(o.What, "key "+name+" for ") }) {
				ov.add("key " + name)
			}
		}
	}
}

// sameRule returns an error, which starts with what, when the rules of
// two nodes differ or one is no rule; key tells a key's rule from a
// column's.
func sameRule(a, b yaml.Node, key bool, what string) error {
	ra, err := ruleOf(&a, key)
	if err != nil {
		return fmt.Errorf("%s: %w", what, err)
	}
	rb, err := ruleOf(&b, key)
	if err != nil {
		return fmt.Errorf("%s: %w", what, err)
	}
	if !ra.equal(rb) {
		return fmt.Errorf("%s: an earlier pack rules it differently", what)
	}
	return nil
}

func newTable(tf tableFile) (*Table, error) {
	if tf.Suffix == "" {
		return nil, errors.New("no suffix")
	}
	t := &Table{
		suffix:   strings.ToLower(tf.Suffix),
		rules:    make(map[string]KeyRule, len(tf.Columns)),
		user:     strings.ToLower(tf.User),
		order:    strings.ToLower(tf.Order),
		customer: strings.ToLower(tf.Customer),
		action:   Action(tf.Action),
		ext:      tf.ext,
	}
	for _, c := range tf.cfgWhen {
		if t.cfgWhen == nil {
			t.cfgWhen = map[string]bool{}
		}
		t.cfgWhen[c] = true
	}
	if err := checkAction(tf); err != nil {
		return nil, fmt.Errorf("%s: %w", tf.Suffix, err)
	}
	if tf.Locations != nil {
		l, err := newLocations(*tf.Locations)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", tf.Suffix, err)
		}
		t.locations = l
	}
	// A table of location rules keeps every row as it is, so it needs no
	// column rule (M-005 D-26), nor does a table with an action (M-006
	// D-01), nor one whose forms blocks read its rows (M-008 D-05), as a
	// table of form definitions.
	if len(tf.Columns) == 0 && t.locations == nil && t.action == "" && len(tf.Forms) == 0 {
		return nil, fmt.Errorf("%s: no column rules", tf.Suffix)
	}
	// In sorted order, so that the error of a column named twice is the
	// same on every load.
	for _, column := range slices.Sorted(maps.Keys(tf.Columns)) {
		node := tf.Columns[column]
		if column == "" {
			return nil, fmt.Errorf("%s: a column without a name", tf.Suffix)
		}
		rule, err := ruleOf(&node, false)
		if err != nil {
			return nil, fmt.Errorf("%s: column %s: %w", tf.Suffix, column, err)
		}
		key := strings.ToLower(column)
		if _, dup := t.rules[key]; dup {
			return nil, fmt.Errorf("%s: column %s is named twice", tf.Suffix, column)
		}
		t.rules[key] = rule
	}
	if err := slugSources(t.rules); err != nil {
		return nil, fmt.Errorf("%s: %w", tf.Suffix, err)
	}
	if tf.Keys != nil {
		k, err := t.newKeys(*tf.Keys)
		if err != nil {
			return nil, fmt.Errorf("%s: keys: %w", tf.Suffix, err)
		}
		t.keys = k
	}
	// A table with an action may name no match columns, and they need no
	// rule: its suffix alone can cover a table (M-006 D-01).
	if len(tf.Match) == 0 && t.action == "" {
		return nil, fmt.Errorf("%s: no match columns", tf.Suffix)
	}
	// The columns that a forms block names need no rule (M-008 D-05):
	// addForms checks them against the table.
	forms, err := decodeForms(tf.Suffix, tf.Forms)
	if err != nil {
		return nil, err
	}
	formsCols := map[string]bool{}
	for _, f := range forms {
		for _, c := range f.columns() {
			formsCols[c[1]] = true
		}
	}
	for _, m := range tf.Match {
		key := strings.ToLower(m)
		_, ok := t.rules[key]
		if !ok && t.action == "" && (t.keys == nil || key != t.keys.value) && (t.locations == nil || !slices.Contains(t.locations.columns(), key)) && !formsCols[key] {
			return nil, fmt.Errorf("%s: match column %s has no rule", tf.Suffix, m)
		}
		t.match = append(t.match, key)
	}
	// The columns that the rows' rules read must be in every matched
	// table: the user and order columns, the keys' columns, and each
	// column that a when block tests.
	need := func(what, column string) error {
		if !slices.Contains(t.match, column) {
			return fmt.Errorf("%s: %s column %s is not a match column", tf.Suffix, what, column)
		}
		return nil
	}
	if t.keys != nil {
		if err := need("key", t.keys.key); err != nil {
			return nil, err
		}
		if err := need("value", t.keys.value); err != nil {
			return nil, err
		}
	}
	if err := t.addWhens(tf.Suffix, tf.When); err != nil {
		return nil, err
	}
	for _, c := range t.whenCols {
		if err := need("when", c); err != nil {
			return nil, err
		}
	}
	if t.order != "" {
		if err := need("order", t.order); err != nil {
			return nil, err
		}
	}
	if t.customer != "" {
		// The run reads the original user ID, and the output keeps it.
		switch {
		case t.order == "":
			return nil, fmt.Errorf("%s: customer column %s: %w", tf.Suffix, tf.Customer, errNoOrder)
		case t.rules[t.customer].Rule != Keep:
			return nil, fmt.Errorf("%s: customer column %s: its column rule must be keep", tf.Suffix, tf.Customer)
		}
		if err := need("customer", t.customer); err != nil {
			return nil, err
		}
	}
	if err := t.addAddresses(tf.Suffix, tf.Address); err != nil {
		return nil, err
	}
	if err := t.addForms(tf.Suffix, forms); err != nil {
		return nil, err
	}
	// first-name and last-name take the name of the row's user, else of
	// its order's customer, else a name of their own (D-21); nickname is
	// the user's new login, so only a user column gives it.
	switch {
	case t.user != "":
		if err := need("user", t.user); err != nil {
			return nil, err
		}
	case t.uses(userOnlyRules):
		return nil, fmt.Errorf("%s: nickname without a user column", tf.Suffix)
	}
	if t.locations != nil {
		if err := t.checkLocations(tf.Suffix); err != nil {
			return nil, err
		}
	}
	return t, nil
}

// checkAction reports whether a table's action is known and fits its
// other keys (M-006 D-01): a keep or empty table has no column, key,
// when, address, or locations rules, and no user, order, or customer
// column, since no rule applies to its rows; a sweep table has no
// locations key, whose rows stay as they are. The error of an unknown
// action is at the action's line.
func checkAction(tf tableFile) error {
	a := Action(tf.Action)
	switch a {
	case "":
		return nil
	case ActionKeep, ActionEmpty:
	case ActionSweep:
		if tf.Locations != nil {
			return fmt.Errorf("action %s: no locations key, as the rows of a table of location rules stay as they are", a)
		}
		return nil
	default:
		return withLine(tf.actionLine, fmt.Errorf("action: unknown, want %s, %s, or %s", ActionKeep, ActionSweep, ActionEmpty))
	}
	for _, other := range []struct {
		what string
		has  bool
	}{
		{"column rules", len(tf.Columns) > 0}, {"keys", tf.Keys != nil}, {"when blocks", len(tf.When) > 0},
		{"address", len(tf.Address) > 0}, {"locations key", tf.Locations != nil}, {"forms blocks", len(tf.Forms) > 0},
		{"user column", tf.User != ""}, {"order column", tf.Order != ""}, {"customer column", tf.Customer != ""},
	} {
		if other.has {
			return fmt.Errorf("action %s: no %s, as no rule applies to the rows", a, other.what)
		}
	}
	return nil
}

// errNotColumn is the error of an email-slug rule outside a column's
// rules: a key, a field, or a field type has no other column of its row
// to read (M-008 D-03).
var errNotColumn = fmt.Errorf("%s is a rule of a column only", EmailSlug)

// checkRule reports whether rule is a rule of a column or a field.
func checkRule(rule Rule) error {
	if rule == Literal {
		return fmt.Errorf("%s is written as the map {%s: <text>}", Literal, Literal)
	}
	if rule == Remove {
		return errors.New("remove is a rule of a key only")
	}
	if rule == EmptyAll {
		return errors.New("empty-all is a rule of a serialized or JSON field only")
	}
	if !rules[rule] {
		return fmt.Errorf("unknown rule %q", rule)
	}
	return nil
}

// slugSources sets the source of each email-slug rule of cols, the
// column rules of a table or of a when block (M-008 D-03): the one
// other column that cols rules email, by its name in lower case in
// KeyRule.Value. A map with an email-slug rule and no or several email
// columns fails, so a slug never depends on the order of the columns.
func slugSources(cols map[string]KeyRule) error {
	var emails []string
	for _, c := range slices.Sorted(maps.Keys(cols)) {
		if cols[c].Rule == Email {
			emails = append(emails, c)
		}
	}
	for _, c := range slices.Sorted(maps.Keys(cols)) {
		r := cols[c]
		if r.Rule != EmailSlug {
			continue
		}
		if len(emails) != 1 {
			return fmt.Errorf("column %s: %s needs exactly one column ruled %s beside it, found %d", c, EmailSlug, Email, len(emails))
		}
		r.Value = emails[0]
		cols[c] = r
	}
	return nil
}

// SlugSources returns the columns, in lower case and sorted, whose
// values an email-slug rule of the table or of its when blocks reads
// (M-008 D-03): the run holds a row until it has read them.
func (t *Table) SlugSources() []string {
	var out []string
	add := func(r KeyRule) {
		if r.Rule == EmailSlug && !slices.Contains(out, r.Value) {
			out = append(out, r.Value)
		}
	}
	for _, r := range t.rules {
		add(r)
	}
	for _, b := range t.whens {
		for _, r := range b.cols {
			add(r)
		}
	}
	slices.Sort(out)
	return out
}

// uses reports whether a rule of the table, of a column, a field, a when
// block, a key, or a forms block's field type or input (M-008), is one of
// set.
func (t *Table) uses(set map[Rule]bool) bool {
	in := func(kr KeyRule) bool {
		return set[kr.Rule] || slices.ContainsFunc(kr.Fields, func(f Field) bool { return set[f.Rule] })
	}
	for _, kr := range t.rules {
		if in(kr) {
			return true
		}
	}
	for _, b := range t.whens {
		for _, r := range b.cols {
			if in(r) {
				return true
			}
		}
	}
	for _, f := range t.forms {
		for _, ft := range f.types {
			if set[ft.rule] || slices.ContainsFunc(slices.Collect(maps.Values(ft.inputs)), func(r Rule) bool { return set[r] }) {
				return true
			}
		}
	}
	return t.keys != nil && slices.ContainsFunc(t.keys.all(), in)
}

// addWhens adds the when blocks of a table (M-005 D-47). A block tests
// one column for a value, or several (match), each of which a row must
// hold, and names columns that the table rules, each with a rule or the
// rules of its value's fields (M-005 D-30). One row can meet several
// blocks, so two blocks that one row can meet (no column that both test
// holds two values) must not rule a column differently: no rule wins by
// the order of the blocks or of the packs.
func (t *Table) addWhens(suffix string, blocks []whenFile) error {
	tested := map[string]bool{}
	for i, w := range blocks {
		if err := w.checkTests(i + 1); err != nil {
			return fmt.Errorf("%s: %w", suffix, err)
		}
		for _, wt := range w.tests() {
			tested[strings.ToLower(wt[0])] = true
		}
	}
	t.whenCols = slices.Sorted(maps.Keys(tested))
	for i, w := range blocks {
		label := w.label()
		if slices.ContainsFunc(blocks[:i], w.sameTests) {
			return fmt.Errorf("%s: %s: named twice", suffix, label)
		}
		if len(w.Columns) == 0 {
			return fmt.Errorf("%s: %s: no column rules", suffix, label)
		}
		b := whenBlock{cols: make(map[string]KeyRule, len(w.Columns)), label: label, ext: w.ext}
		t.extWhen = t.extWhen || w.ext
		for _, wt := range w.tests() {
			column := strings.ToLower(wt[0])
			b.tests = append(b.tests, whenTest{at: slices.Index(t.whenCols, column), column: column, value: LowerASCII(wt[1])})
		}
		slices.SortFunc(b.tests, func(x, y whenTest) int { return strings.Compare(x.column, y.column) })
		for _, c := range slices.Sorted(maps.Keys(w.Columns)) {
			node := w.Columns[c]
			key := strings.ToLower(c)
			if _, ok := t.rules[key]; !ok {
				return fmt.Errorf("%s: %s: column %s has no table rule", suffix, label, c)
			}
			rule, err := ruleOf(&node, false)
			if err != nil {
				return fmt.Errorf("%s: %s: column %s: %w", suffix, label, c, err)
			}
			if _, dup := b.cols[key]; dup {
				return fmt.Errorf("%s: %s: column %s is named twice", suffix, label, c)
			}
			b.cols[key] = rule
		}
		if err := slugSources(b.cols); err != nil {
			return fmt.Errorf("%s: %s: %w", suffix, label, err)
		}
		t.whens = append(t.whens, b)
	}
	slices.SortFunc(t.whens, func(x, y whenBlock) int {
		return slices.CompareFunc(x.tests, y.tests, func(a, b whenTest) int {
			return cmp.Or(strings.Compare(a.column, b.column), strings.Compare(a.value, b.value))
		})
	})
	for i := range t.whens {
		for j := i + 1; j < len(t.whens); j++ {
			a, b := &t.whens[i], &t.whens[j]
			if !a.meets(b) {
				continue
			}
			for _, c := range slices.Sorted(maps.Keys(a.cols)) {
				if r, ok := b.cols[c]; ok && !r.equal(a.cols[c]) {
					return fmt.Errorf("%s: %s and %s: column %s: one row can meet both blocks, which rule it differently", suffix, a.label, b.label, c)
				}
			}
		}
	}
	return nil
}

// checkTests returns an error, which starts with the block's number i,
// when the block tests no column or no value, or gives column and value
// beside match, or match names a column twice in another case.
func (w whenFile) checkTests(i int) error {
	if len(w.Match) == 0 {
		switch {
		case w.Column == "":
			return fmt.Errorf("when %d: no column", i)
		case w.Value == "":
			return fmt.Errorf("when %s: no value", w.Column)
		}
		return nil
	}
	if w.Column != "" || w.Value != "" {
		return fmt.Errorf("when %d: column and value beside match: a block tests one column, or several in match", i)
	}
	seen := map[string]bool{}
	for _, wt := range w.tests() {
		switch c := strings.ToLower(wt[0]); {
		case c == "":
			return fmt.Errorf("when %d: match: no column", i)
		case wt[1] == "":
			return fmt.Errorf("when %d: match: column %s: no value", i, wt[0])
		case seen[c]:
			return fmt.Errorf("when %d: match: column %s is named twice", i, wt[0])
		default:
			seen[c] = true
		}
	}
	return nil
}

// LowerASCII maps A to Z to a to z and keeps every other byte, so that
// a name that is not UTF-8 is never changed into another.
func LowerASCII(s string) string {
	for i := 0; i < len(s); i++ {
		if c := s[i]; 'A' <= c && c <= 'Z' {
			b := []byte(s)
			for j := i; j < len(b); j++ {
				if 'A' <= b[j] && b[j] <= 'Z' {
					b[j] += 'a' - 'A'
				}
			}
			return string(b)
		}
	}
	return s
}
