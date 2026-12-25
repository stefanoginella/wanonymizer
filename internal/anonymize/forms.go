package anonymize

import (
	"bytes"
	"crypto/sha512"
	"encoding/hex"
	"errors"
	"fmt"
	"math"
	"slices"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/stefanoginella/wanonymizer/internal/cp1252"
	"github.com/stefanoginella/wanonymizer/internal/dump"
	"github.com/stefanoginella/wanonymizer/internal/forms"
	"github.com/stefanoginella/wanonymizer/internal/pseudo"
	"github.com/stefanoginella/wanonymizer/internal/report"
	"github.com/stefanoginella/wanonymizer/internal/rewrite"
	"github.com/stefanoginella/wanonymizer/internal/wcloc"
	"github.com/stefanoginella/wanonymizer/packs"
)

// The run's form state (M-008 D-05, D-11): the forms blocks of a pack
// name where a form plugin keeps its form definitions and its entry
// values, and each entry value takes the rule of its field's type.
//
//   - Per site (database and table prefix, as the shop's locations) and
//     per reader, a field table of internal/forms, which grows with the
//     forms and fields of the site, never with its entries; the
//     submitter of each entry with a user, from the blocks that read no
//     value (gf_entry's created_by), about 25 to 75 B per logged-in
//     entry, as a Go map holds it; and the entry of each payment, from
//     the blocks that read no value and name a payment
//     (wpforms_payments, D-17), the same per payment. Per site, the type
//     of each post of a type that a block names (D-25), about as much
//     per such post (form entries, never the site's other posts), and
//     the IDs of the posts read, 16 B per gap between them (D-32).
//   - The first pass reads the definitions and submitters, so that every
//     entry finds its definition, also where the dump writes it after the
//     entries (Gravity Forms, Fluent Forms). WPForms' entry fields take
//     their types from the field objects of the entries of their form,
//     which the dump writes first (forms times fields, not entries).
//   - An entry value is a row's value (a column per row: a field's row
//     or a whole entry's JSON), a key's value, or, inside a serialized
//     or JSON value, each string by its keys (rewrite.Rule with the
//     empty path and All, whose Keys give the array indices of JSON
//     too). A string that the reader gives no field takes the rules of
//     the column's or key's fields, else the sweep, as a kept field.
//   - A value of no known type (a deleted field, an unmapped type, a
//     form with no definition) is filler (D-12), counted. Definitions
//     keep every byte, not swept, but for the fields that the json: rules
//     of their column name, and the email addresses in the rest of their
//     top-level properties (Q-022 D-05, D-13).
//   - Names follow the entry's submitter (D-02): a first, last, or full
//     name equal to the user's account name takes the user's new name;
//     inside a serialized or JSON value with no submitter, the user whom
//     an email of the value names. A row that names a payment and no
//     entry takes the entry of its payment (D-17), and the name rules of
//     a row's columns and key follow its entry's submitter too. A key
//     set with no submitter (a Flamingo contact, post_author 0) takes,
//     for its keys after its key ruled email, the user whose original
//     email that key holds.
//     Addresses keep their country and state, get the fixed street and
//     city, and a postcode drawn again valid for the country, or each
//     digit drawn again with no country (D-13); a postcode row or key
//     before its country waits in the output held for a key set
//     (address.go, bounded at maxHeld) until the country comes or the
//     entry ends.

// formSiteKey names the field table of one reader on one site: the
// database (USE statements before) and the table prefix.
type formSiteKey struct {
	seg    int
	prefix string
	reader packs.FormReader
}

// formSite is what the run knows of one reader on one site: its field
// table, the submitter user ID of each entry with one, and the entry ID
// of each payment.
type formSite struct {
	table    *forms.Table
	users    map[uint64]uint64
	payments map[uint64]uint64
}

// postSite names the posts of one site: the database (USE statements
// before) and the table prefix.
type postSite struct {
	seg    int
	prefix string
}

// pendingDef is a definition that the first pass read before the type
// of its post (D-25: a postmeta key, written before the posts): the
// site, the block's post types, the post, the form, and its fields,
// added at the end of the first pass if its post is of those types.
type pendingDef struct {
	site   formSiteKey
	types  []string
	post   uint64
	form   string
	fields []forms.Field
}

// formsState is what the run knows of the form plugins of the dump,
// from the first pass, which reads every definition and submitter of
// the dump before the run, so no definition comes after an entry.
type formsState struct {
	sites map[formSiteKey]*formSite
	// types are the post types that the forms blocks name (D-25), and
	// posts, per site, the type of each post of one of them, as its
	// index in types, from the first pass; it grows with the posts of
	// those types (form entries), never with the site's other posts.
	// read: per site, the ID of every post that the first pass read, as
	// runs of consecutive IDs, so that a post of another type is known as
	// one (D-32); it grows with the gaps between the IDs, not with the
	// posts (idRuns). pending: the definitions of the first pass that
	// wait for the type of their post.
	types   []string
	posts   map[postSite]map[uint64]uint32
	read    map[postSite]*idRuns
	pending []pendingDef
}

func newFormsState(types []string) *formsState {
	return &formsState{sites: map[formSiteKey]*formSite{}, types: types,
		posts: map[postSite]map[uint64]uint32{}, read: map[postSite]*idRuns{}}
}

// notePost records a post of the site that the run reads, and its type
// when the forms blocks name it.
func (s *formsState) notePost(site postSite, post uint64, typ string) {
	ids := s.read[site]
	if ids == nil {
		ids = &idRuns{}
		s.read[site] = ids
	}
	ids.add(post)
	i := slices.Index(s.types, packs.LowerASCII(typ))
	if i < 0 {
		return
	}
	m := s.posts[site]
	if m == nil {
		m = map[uint64]uint32{}
		s.posts[site] = m
	}
	m[post] = uint32(i) //nolint:gosec // G115: a pack names far fewer post types
}

// postType returns the type of a post of the site, if the run has read
// it: a type that the forms blocks name, or "" for a post of another
// type (D-32).
func (s *formsState) postType(site postSite, post uint64) (string, bool) {
	if i, ok := s.posts[site][post]; ok {
		return s.types[i], true
	}
	if ids := s.read[site]; ids != nil && ids.has(post) {
		return "", true
	}
	return "", false
}

// idRuns is a set of post IDs, as sorted runs of consecutive IDs that
// neither overlap nor touch. A dump writes a posts table in ID order, so
// an ID mostly extends the last run, and the set takes 16 B per gap
// between the IDs read, whatever the number of posts.
type idRuns []idRun

// idRun is the IDs from lo to hi, both included.
type idRun struct{ lo, hi uint64 }

// at returns the index of the first run that ends at or after id.
func (s idRuns) at(id uint64) int {
	if n := len(s); n == 0 || s[n-1].hi < id {
		return n
	}
	lo, hi := 0, len(s)-1
	for lo < hi {
		m := int(uint(lo+hi) >> 1)
		if s[m].hi < id {
			lo = m + 1
		} else {
			hi = m
		}
	}
	return lo
}

// has reports whether the set holds id.
func (s idRuns) has(id uint64) bool {
	i := s.at(id)
	return i < len(s) && s[i].lo <= id
}

// add puts id in the set, joining it to the run before or after it.
func (s *idRuns) add(id uint64) {
	rs := *s
	i := rs.at(id)
	if i < len(rs) && rs[i].lo <= id {
		return
	}
	// Here every run before i ends before id, and the run at i starts
	// after it.
	left := i > 0 && rs[i-1].hi+1 == id
	right := i < len(rs) && rs[i].lo-1 == id
	switch {
	case left && right:
		rs[i-1].hi = rs[i].hi
		*s = slices.Delete(rs, i, i+1)
	case left:
		rs[i-1].hi = id
	case right:
		rs[i].lo = id
	default:
		*s = slices.Insert(rs, i, idRun{id, id})
	}
}

// resolvePending adds, at the end of the first pass, each definition
// that waited for the type of its post, if the post is of its block's
// types; the others are another plugin's.
func (s *formsState) resolvePending() {
	for _, p := range s.pending {
		if t, ok := s.postType(postSite{p.site.seg, p.site.prefix}, p.post); ok && slices.Contains(p.types, t) {
			s.site(p.site).table.Add(p.form, p.fields)
		}
	}
	s.pending = nil
}

// site returns the state of the reader on the site k, made empty at its
// first use.
func (s *formsState) site(k formSiteKey) *formSite {
	st := s.sites[k]
	if st == nil {
		st = &formSite{table: forms.NewTable(k.reader), users: map[uint64]uint64{}, payments: map[uint64]uint64{}}
		s.sites[k] = st
	}
	return st
}

// perSite reports whether the reader keeps one field table per site,
// whatever the form: Ninja Forms (a field ID is unique on its site) and
// Contact Form 7 (a Flamingo message names no form).
func perSite(r packs.FormReader) bool {
	return r == packs.NinjaForms || r == packs.ContactForm7
}

// formBlock is a forms block of the current INSERT, with the positions
// of the columns that it names, -1 for one that it does not name or the
// INSERT leaves out; value is -1 for a block on keys, which reads the
// table's value column; post is the position of the post column of a
// block with post types (D-25).
type formBlock struct {
	f                                                     packs.Forms
	site                                                  formSiteKey
	form, entry, user, payment, field, input, value, post int
}

// newFormBlock returns the block f of an INSERT of the table into the
// dump table of the prefix with the value columns names.
func (r *run) newFormBlock(f packs.Forms, prefix string, names []string) formBlock {
	return formBlock{f: f, site: formSiteKey{r.segment, prefix, f.Reader}, form: indexOf(names, f.Form),
		entry: indexOf(names, f.Entry), user: indexOf(names, f.User), payment: indexOf(names, f.Payment),
		field: indexOf(names, f.Field), input: indexOf(names, f.Input), value: indexOf(names, f.Value),
		post: indexOf(names, f.PostColumn())}
}

// postApplies reports whether the block reads a row whose post column
// holds post (D-25): every row of a block with no post types; else a
// row of a post of one of its types, and typed tells that the run knows
// the post's type. A post known to be of another type (its posts row
// read in the first pass) is not read. An entries block that reads
// values reads a post whose type the run does not know (a FILE without
// the post's row, or with a USE between the tables): its keys fail
// closed, read as the plugin's entry values (D-32). Any other block
// does not read such a post.
func (r *run) postApplies(b *formBlock, post string) (applies, typed bool) {
	if len(b.f.PostTypes) == 0 {
		return true, false
	}
	p, ok := id([]byte(post))
	if !ok {
		return false, false
	}
	if t, ok := r.forms.postType(postSite{b.site.seg, b.site.prefix}, p); ok {
		return b.f.ReadsPostType(t), true
	}
	return b.f.Role == packs.FormEntries && !b.submitter(), false
}

// submitter reports whether the block reads no value: it gives the
// submitter of each entry, or the entry of each payment.
func (b *formBlock) submitter() bool {
	return b.f.Role == packs.FormEntries && b.f.Value == ""
}

// entryOf returns the entry ID of a row of the block on the site st,
// whose entry and payment columns hold entry and payment: the entry
// column's, else the entry of the payment that the payment column names
// (D-17).
func (b *formBlock) entryOf(st *formSite, entry, payment string) (uint64, bool) {
	if b.entry >= 0 {
		return id([]byte(entry))
	}
	if b.payment < 0 {
		return 0, false
	}
	p, ok := id([]byte(payment))
	if !ok {
		return 0, false
	}
	e, ok := st.payments[p]
	return e, ok
}

// carriesTypes reports whether the block reads a WPForms fields JSON,
// whose field objects carry their types.
func (b *formBlock) carriesTypes() bool {
	return b.f.Reader == packs.WPForms && b.f.Field == ""
}

// formCols are the forms blocks of the current INSERT of a pack table.
type formCols struct {
	active bool
	blocks []formBlock
	// byValue: by position, the entries block that reads the column's
	// values, -1 for none; asIs: the value column of a definitions
	// block, written as it is unless its rules name fields of it
	// (fieldsColumn).
	byValue []int
	asIs    []bool
	// need: the positions whose values a row's decision needs.
	need []int
	// keyEntries and keyDefs: the entries and definitions blocks that
	// read keys, by index of blocks.
	keyEntries, keyDefs []int
	// sets: the entries blocks that read values and name their entry
	// column, in order; setBlock: of the current row, the first of them
	// that reads it, whose entry ID is the key set of the row's
	// addresses; -1 for none.
	sets     []int
	setBlock int
	// payBlock: the first entries block that names its payment column,
	// whose payment's entry gives the row its submitter where no setBlock
	// does (D-17); -1 for none.
	payBlock int
	// entries: a block reads entry values of the current row.
	entries bool
	// people and names: the users and account names of the table's site
	// from the first pass, for the submitters' names (D-02).
	people *people
	names  map[uint64]accountName
}

// formVals are the values of a row that a block reads beside its value,
// and the entry's submitter, nil for none; applies: the block reads the
// row, by its post's type (postApplies), and typed: the run knows that
// type.
type formVals struct {
	form, entry, field, input string
	person                    *customer
	applies, typed            bool
}

// formsInsert sets the forms blocks of an INSERT of the pack table into
// the dump table name with the value columns names, after r.cols: each
// column that a block names and no rule rules is kept (and swept), and
// the value column of a definitions block is written as it is, unless its
// rules name fields of it (fieldsColumn).
func (r *run) formsInsert(name string, table *packs.Table, names []string) {
	fc := &r.fcols
	fc.blocks, fc.need, fc.keyEntries, fc.keyDefs = fc.blocks[:0], fc.need[:0], fc.keyEntries[:0], fc.keyDefs[:0]
	fc.sets, fc.setBlock, fc.payBlock, fc.people, fc.names, fc.entries = fc.sets[:0], -1, -1, nil, nil, false
	blocks := table.Forms()
	fc.active = len(blocks) > 0
	if !fc.active {
		return
	}
	fc.byValue, fc.asIs = make([]int, len(names)), make([]bool, len(names))
	for i := range fc.byValue {
		fc.byValue[i] = -1
	}
	prefix := table.Prefix(name)
	for _, f := range blocks {
		b := r.newFormBlock(f, prefix, names)
		b.value = -1
		i := len(fc.blocks)
		for _, c := range []int{b.form, b.entry, b.user, b.payment, b.field, b.input, b.post} {
			if c < 0 {
				continue
			}
			fc.need = append(fc.need, c)
			if col := &r.cols[c]; col.rule == "" && col.fields.Fields == nil {
				col.rule = packs.Keep
			}
		}
		switch {
		case len(f.Keys) > 0 && f.Role == packs.FormDefinitions:
			fc.keyDefs = append(fc.keyDefs, i)
		case len(f.Keys) > 0:
			fc.keyEntries = append(fc.keyEntries, i)
			if f.Reader == packs.GravityForms && r.valueCol >= 0 {
				// A file row's new key comes from its value (fileRowKey),
				// so the row waits for it.
				fc.need = append(fc.need, r.valueCol)
			}
		case f.Value != "":
			b.value = indexOf(names, f.Value)
			if b.value >= 0 && f.Role == packs.FormDefinitions {
				fc.asIs[b.value] = true
			} else if b.value >= 0 {
				fc.byValue[b.value] = i
			}
		}
		if f.Role == packs.FormEntries && b.entry >= 0 && !b.submitter() {
			fc.sets = append(fc.sets, i)
		}
		if f.Role == packs.FormEntries && b.payment >= 0 && fc.payBlock < 0 {
			fc.payBlock = i
		}
		fc.blocks = append(fc.blocks, b)
	}
	fc.people, fc.names = r.linkOf(prefix), r.shop.namesOf(r.segment, prefix)
}

// indexOf returns the position of column in names, compared in lower
// case, or -1; -1 for "".
func indexOf(names []string, column string) int {
	if column == "" {
		return -1
	}
	return slices.IndexFunc(names, func(n string) bool { return strings.ToLower(n) == column })
}

// fileRowKey returns the new key of a row whose key, a file row's
// (forms.FileRowKey), is the SHA-512 of its file's URL (M-008 D-23): the
// SHA-512, in lower-case hex, of the url of the row's serialized value
// under the file-url rule, as the value's own url gets it, so that the
// row stays the file's and no kept key confirms a guessed original
// name. A row whose value has no such url gets the hash rule's draw of
// the key, from the run key, never a plain hash of an original.
func (r *run) fileRowKey(key string) ([]byte, error) {
	var url []byte
	if r.valueCol >= 0 {
		if v := r.heldValue(r.valueCol); rewrite.LooksSerialized(v) {
			_, _ = rewrite.WalkWith(v, rewrite.Visitor{Leaf: func(path []string, old []byte) []byte {
				if len(path) == 1 && path[0] == "url" && url == nil {
					url = bytes.Clone(old)
				}
				return old
			}})
		}
	}
	if len(url) == 0 {
		v, err := r.gen.Hash(key)
		return []byte(v), err
	}
	v, err := r.gen.FileURL(string(url), 0)
	if err != nil {
		return nil, err
	}
	sum := sha512.Sum512([]byte(v))
	return []byte(hex.EncodeToString(sum[:])), nil
}

// formsClass returns the report's class of a column of the pack table
// that a forms block names, and false for another column: an entries
// block's value column is replaced, and so is a definitions block's whose
// fields have rules; every other column of a block is kept.
func formsClass(table *packs.Table, column string) (report.Class, bool) {
	lower := strings.ToLower(column)
	for _, f := range table.Forms() {
		if len(f.Keys) == 0 && f.Value == lower {
			if kr, _ := table.Column(column); f.Role == packs.FormEntries || kr.Fields != nil {
				return report.Replaced, true
			}
			return report.Kept, true
		}
		if slices.Contains([]string{f.Form, f.Entry, f.User, f.Payment, f.Field, f.Input}, lower) {
			kr, ok := table.Column(column)
			if !ok || kr.Rule == packs.Keep {
				return report.Kept, true
			}
		}
	}
	return 0, false
}

// classFor returns the report's class of a column of a pack table: by
// its forms block (formsClass), else by its rules (columnClass).
func classFor(table *packs.Table, column string, strict bool) report.Class {
	if c, ok := formsClass(table, column); ok {
		return c
	}
	return columnClass(table, column, strict)
}

// formRowVals reads, as a row is decided, the values that each block
// reads beside its value, and the entry's submitter: the block's user
// column, else the user of the entry that a block with no value gave,
// the entry of a row with no entry column that of its payment (D-17).
func (r *run) formRowVals() {
	fc := &r.fcols
	r.frow = slices.Grow(r.frow[:0], len(fc.blocks))[:len(fc.blocks)]
	text := func(c int) string {
		if c < 0 {
			return ""
		}
		return string(r.heldValue(c))
	}
	fc.setBlock, fc.entries = -1, false
	for i := range fc.blocks {
		b := &fc.blocks[i]
		v := formVals{form: text(b.form), entry: text(b.entry), field: text(b.field), input: text(b.input)}
		v.applies, v.typed = r.postApplies(b, text(b.post))
		if v.applies && b.f.Role == packs.FormEntries && !b.submitter() {
			fc.entries = true
			if fc.setBlock < 0 && slices.Contains(fc.sets, i) {
				fc.setBlock = i
			}
		}
		if v.applies && b.f.Role == packs.FormEntries && (!b.submitter() || b.payment >= 0) && fc.people != nil {
			uid := text(b.user)
			st := r.forms.site(b.site)
			if e, ok := b.entryOf(st, v.entry, text(b.payment)); b.user < 0 && ok {
				if u, ok := st.users[e]; ok {
					uid = strconv.FormatUint(u, 10)
				}
			}
			v.person = r.formPerson(uid)
		}
		r.frow[i] = v
	}
}

// formPerson returns the user of the ID uid whose new names a name of
// an entry takes where it is the user's account name (D-02), or nil.
func (r *run) formPerson(uid string) *customer {
	fc := &r.fcols
	if fc.people == nil || uid == "" || uid == "0" {
		return nil
	}
	c := &customer{}
	c.person, c.hasPerson = fc.people.byID[uid]
	if !c.hasPerson {
		return nil
	}
	if n, ok := id([]byte(uid)); ok {
		c.name = fc.names[n]
	}
	return c
}

// formSetPerson returns, for a row of a table of keys whose key set has
// no submitter, the user whose original email a key ruled email of the
// set before the row holds, or nil: a Flamingo contact's name takes the
// user's new name where it is the account name (M-008 D-02), as
// Flamingo writes a contact's _email before its _name and _props.
func (r *run) formSetPerson() *customer {
	if r.fset.email == "" {
		return nil
	}
	return r.formEmailPerson(r.fset.email)
}

// formEmailPerson returns the user whose original email is email, as a
// serialized or JSON entry value with no submitter names it, or nil.
func (r *run) formEmailPerson(email string) *customer {
	if r.fcols.people == nil {
		return nil
	}
	uid, ok := r.fcols.people.byEmail[packs.LowerASCII(email)]
	if !ok {
		return nil
	}
	return r.formPerson(uid)
}

// The kinds of a formDecision.
const (
	fdNotEntry = iota // no entry value of the reader: the column's or key's own rules
	fdRule            // the rule of its field's type
	fdCountry         // the country of its address: kept and swept
	fdState           // the state of its address: kept and swept
	fdUntyped         // no known type: filler, counted (D-12)
)

// formDecision is what an entry value takes: its kind, the rule of its
// field's type, and the group of its address (the field, or "" for a
// reader whose entry's fields make one address). choice tells that the
// value is a choice of its field; other, that it is none and the rule is
// the one of the input other (forms.OtherInput), or, with no known type,
// that it is no choice of any definition of a field of several types that
// each have choices (forms.Mixed); and list, of such a value, that it is
// a list whose strings are each decided alone (forms.ChoiceList). amount
// tells that the value is a plain amount in a field for a visitor's price,
// which its rule keeps: it is not swept, as a large one can have the form
// of a phone number (Q-022 D-03).
type formDecision struct {
	kind                        int
	rule                        packs.Rule
	group                       string
	choice, other, list, amount bool
}

// whole reports whether an entry value takes its rule as a whole, not
// string by string where it is serialized or JSON: a value that its
// field's type empties (a signature's data); a choice, which can itself
// be such a text (Q-008 D-05); and a value that is no choice and takes
// filler or filler-or-id, as the rewrite of its strings would keep its
// numbers and property names, which a visitor can type (Q-008 D-01).
func (d formDecision) whole() bool {
	switch {
	case d.list:
		return false
	case d.kind == fdUntyped:
		return d.other
	case d.kind != fdRule:
		return false
	}
	return d.choice || d.rule == packs.Empty || d.rule == packs.EmptyList || d.other && (d.rule == packs.Filler || d.rule == packs.FillerOrID)
}

// formLookup returns what the value that block b reads at w takes, in
// the row's form, from the site's field table, or from table, the
// fields of a WPForms entry value itself. A value that is no choice of
// its field has the input other only where its type's map names other;
// with any other map, or one rule for the type, it keeps its own input
// (Q-008 D-04). w holds its Value only for a field with choices
// (formHasChoices).
func (r *run) formLookup(b *formBlock, fv *formVals, w forms.Where, table *forms.Table) formDecision {
	form := fv.form
	if table == nil {
		table = r.forms.site(b.site).table
	} else {
		form = ""
	}
	f, st := table.Lookup(form, w)
	list := func() bool {
		return forms.ChoiceList(b.f.Reader, f.Type, w.Value) || w.Alt != "" && forms.ChoiceList(b.f.Reader, f.Type, w.Alt)
	}
	switch st {
	case forms.NotEntry:
		return formDecision{kind: fdNotEntry}
	case forms.NoForm, forms.NoField:
		// No definition of its form in the dump, or none that its reader
		// could read, or no field of it: filler, counted (D-12).
		return formDecision{kind: fdUntyped}
	case forms.Mixed:
		// No one type: filler, counted too. w holds a Value only where each
		// definition of the field has choices, and the value is none.
		return formDecision{kind: fdUntyped, other: w.Value != "", list: list()}
	}
	none := f.Input == forms.OtherInput
	named := b.f.NamesInput(f.Type, forms.OtherInput)
	other := none && named
	if none && !other {
		f.Input = f.Own
	}
	rule, ok := b.f.Type(f.Type, f.Input)
	if !ok {
		return formDecision{kind: fdUntyped}
	}
	group := f.Key
	if perSite(b.f.Reader) {
		group = ""
	}
	switch rule {
	case packs.FormCountry:
		return formDecision{kind: fdCountry, group: group}
	case packs.FormState:
		return formDecision{kind: fdState, group: group}
	}
	return formDecision{kind: fdRule, rule: rule, group: group, choice: w.Value != "" && !none, other: other,
		list: other && list(), amount: f.Amount && named && rule == packs.Keep}
}

// formHasChoices reports whether the value that block b reads at w, in
// the row's form, is of a field whose values are compared with its
// choices. A WPForms value, whose fields are its own, never is.
func (r *run) formHasChoices(b *formBlock, fv *formVals, w forms.Where) bool {
	return r.forms.site(b.site).table.HasChoices(fv.form, w)
}

// formKey returns, as a row of a table of keys is decided, the entries
// block that reads the value of its key, -1 for none, and whether a
// definitions block reads it. A key of an entries block whose reader
// takes it as no entry value (another plugin's) is no form key: it takes
// its key rule, if any.
func (r *run) formKey(key []byte) (int, bool) {
	fc := &r.fcols
	k := string(key)
	for _, i := range fc.keyDefs {
		if r.frow[i].applies && fc.blocks[i].f.ReadsKey(r.stmt.Table, k) {
			return -1, true
		}
	}
	closed := -1 // the first block that takes the key with no type
	for _, i := range fc.keyEntries {
		b := &fc.blocks[i]
		if !r.frow[i].applies || !b.f.ReadsKey(r.stmt.Table, k) {
			continue
		}
		if b.carriesTypes() {
			return i, false
		}
		switch d := r.formLookup(b, &r.frow[i], forms.Where{Key: k}, nil); {
		case d.kind == fdNotEntry:
		case r.frow[i].typed || d.kind != fdUntyped:
			return i, false
		case closed < 0:
			closed = i
		}
	}
	// A key of a post whose type the run does not know that no block
	// types: the first block that reads it fails closed (D-32), so a
	// Ninja Forms _field_<id> keeps its type where a Contact Form 7 block
	// comes first.
	return closed, false
}

// formColumnValue writes the value of column c of a decided row that
// the entries block bi reads: by its field's type, or, as no entry value,
// by the rules of the column's fields, else swept as a kept value.
func (r *run) formColumnValue(tok dump.Token, c, bi int) error {
	col := r.cols[c]
	p := place{name: col.name, limit: col.length, kept: true, unique: col.unique}
	counts, done, err := r.formValue(tok, &r.fcols.blocks[bi], &r.frow[bi], "", col.fields, col.name, p,
		func() { r.rep.UnreadableColumn(r.stmt.Table, col.name) })
	if err != nil {
		return err
	}
	if !done {
		switch {
		case col.fields.Fields != nil:
			return r.fieldsColumn(tok, c, col.fields)
		case r.tableStrict:
			// No rule names the value: --strict empties it (M-004 D-02).
			return r.emptyColumn(tok, c)
		}
		return r.sweepColumn(tok, c, packs.Keep)
	}
	s := &r.sweptCols[c]
	s.changed.Add(counts)
	return nil
}

// formKeyValue writes the value of a kept row of a table of keys whose
// key an entries block reads: by its field's type, or, as no entry value
// (a value that is no WPForms fields JSON), by its key's rule, if any.
func (r *run) formKeyValue(tok dump.Token) error {
	row := &r.row
	bi := row.fkey
	col := r.cols[r.valueCol]
	p := place{name: string(row.keyName), limit: col.length, kept: true, unique: col.unique}
	kr := row.key
	if kr.Fields == nil {
		kr = packs.KeyRule{}
	}
	counts, done, err := r.formValue(tok, &r.fcols.blocks[bi], &r.frow[bi], string(row.keyName), kr, col.name, p,
		func() { r.rep.Unreadable(r.stmt.Table, row.keyName) })
	if err != nil {
		return err
	}
	if !done {
		row.fkey = -1
		if _, ok := r.table.Keys().Rule(r.stmt.Table, string(row.keyName)); !ok {
			if r.tableStrict {
				// No rule names the value: --strict, which removes the row
				// of a key without a rule, empties it, as the row is
				// already written (M-004 D-02).
				return r.writeValue(nil)
			}
			// Kept and swept, counted with the key's table.
			row.sweptInside = true
			return r.sweepKeyValue(tok)
		}
		return r.keyValue(tok)
	}
	row.swept.Add(counts)
	row.sweptInside = true
	return nil
}

// formValue writes an entry value that block b reads, with fv, the
// row's other values of the block: key is the key of a table of keys
// that holds it, "" for a column; kr the rules of the fields of the
// column or key, for the strings that the reader gives no field; column
// the value's column, and p where it sits, for the sweep. A serialized
// or JSON value is rewritten string by string (formStructured), but one
// that takes its rule whole (formDecision.whole). It returns what the
// sweep changed, and done false, having written nothing, for a value
// that is no entry value of the reader.
func (r *run) formValue(tok dump.Token, b *formBlock, fv *formVals, key string, kr packs.KeyRule, column string,
	p place, unreadable func()) (report.Counts, bool, error) {
	r.rep.FormValues()
	if tok.Type == dump.TokNull || tok.Empty() {
		return report.Counts{}, true, r.writeToken(tok)
	}
	orig := tok.Decode()
	var table *forms.Table
	if b.carriesTypes() {
		// The field objects of a WPForms entry carry their types: the
		// value is its own field table, and gives its form's field types
		// to the entry fields that come after it.
		fields, err := forms.Read(packs.WPForms, forms.Definition{Value: orig})
		if err != nil {
			// A value that the reader rejects (a cut JSON, a serialized
			// array) is emptied and counted as unreadable, as a value that
			// its rules cannot read is, also without --strict (D-05, F-40).
			unreadable()
			return report.Counts{}, true, r.writeValue(nil)
		}
		table = forms.NewTable(packs.WPForms)
		table.Add("", fields)
		if b.form >= 0 {
			r.forms.site(b.site).table.Add(fv.form, fields)
		}
	}
	text := formText{b: orig, cs: tok.Charset(r.stmt.Charset())}
	var d formDecision
	if table == nil {
		w := forms.Where{Key: key, Field: fv.field, Input: fv.input}
		if r.formHasChoices(b, fv, w) {
			w.Value, w.Alt = choiceText(orig, text.cs)
			if b.f.Reader == packs.ContactForm7 && w.Alt != "" &&
				!forms.ChoiceList(b.f.Reader, "", w.Alt) && forms.ChoiceList(b.f.Reader, "", w.Value) {
				text = formText{b: []byte(w.Value), cs: dump.CharsetUTF8, latin1: true}
			}
		}
		d = r.formLookup(b, fv, w, nil)
	}
	serialized := rewrite.LooksSerialized(orig)
	if !d.whole() && (serialized || looksJSON(orig)) {
		counts, done, err := r.formStructured(tok, text, b, fv, key, kr, column, p, unreadable, table)
		if done || err != nil {
			return counts, true, err
		}
	}
	if table != nil {
		// Fields that the reader read but the rewrite cannot (a lone
		// \ud800 escape): emptied, counted as unreadable, as a value that
		// its rules cannot read is, so that no name or message stays.
		unreadable()
		return report.Counts{}, true, r.writeValue(nil)
	}
	if d.kind == fdRule && d.other && serialized && b.f.Reader == packs.ContactForm7 {
		if _, err := rewrite.Rewrite(orig, nil); err != nil {
			// A list of values that cannot be read: emptied, counted as
			// unreadable, as every value that the run cannot read (Q-008 D-05).
			unreadable()
			return report.Counts{}, true, r.writeValue(nil)
		}
	}
	return r.formPlain(tok, orig, d, fv, column, p, unreadable)
}

// formPlain writes an entry value as a whole by its decision d
// (formLookup): a value that a rule keeps, a country, and a state are
// swept as a kept value is, with no name (M-004 D-15), but not a plain
// amount (formDecision.amount).
func (r *run) formPlain(tok dump.Token, orig []byte, d formDecision, fv *formVals, column string, p place,
	unreadable func()) (report.Counts, bool, error) {
	kept := p
	kept.name = ""
	switch d.kind {
	case fdNotEntry:
		return report.Counts{}, false, nil
	case fdUntyped:
		r.rep.FormValueWithoutType()
		return report.Counts{}, true, r.writeValue([]byte(r.gen.Filler(string(orig), p.limit)))
	case fdCountry, fdState:
		counts, err := r.sweepToken(tok, kept, unreadable)
		if err != nil {
			return counts, true, err
		}
		return counts, true, r.formAddressPart(d, string(orig))
	}
	switch d.rule {
	case packs.Keep:
		if d.amount {
			return report.Counts{}, true, r.writeToken(tok)
		}
		counts, err := r.sweepToken(tok, kept, unreadable)
		return counts, true, err
	case packs.Postcode:
		return report.Counts{}, true, r.formSetPostcode(d.group, string(orig), p.limit)
	case packs.EmailsInText, packs.NameAndEmail:
		// WriteValue drops an introducer: the value is read in the
		// connection charset. A name with no user of its own address
		// follows the entry's submitter (D-02).
		kept.cs = r.stmt.Charset()
		user, names := r.valueUser, r.formNames
		r.valueUser, r.formNames = fv.person, true
		v, counts, err := r.sweptText(d.rule, orig, kept, unreadable)
		r.valueUser, r.formNames = user, names
		if err != nil {
			return counts, true, r.stop(r.reasonReplace(), fmt.Errorf("column %s: %w", r.errName(column), err))
		}
		return counts, true, r.writeValue(v)
	}
	// WriteValue drops an introducer: the value is read in the connection
	// charset.
	v, err := r.formReplace(d.rule, orig, p.limit, r.stmt.Charset(), fv.person)
	if err != nil {
		return report.Counts{}, true, r.stop(r.reasonReplace(), fmt.Errorf("column %s: %w", r.errName(column), err))
	}
	return report.Counts{}, true, r.writeValue(v)
}

// formReplace returns the replacement of a decoded entry value under the
// rule of its field's type, written as cs holds it: a name follows the
// entry's submitter c where it is the user's account name (D-02), a city
// is the fixed city (a form has no tax rule, D-13), and every other rule
// gives what it gives a column.
func (r *run) formReplace(rule packs.Rule, orig []byte, limit int, cs dump.Charset, c *customer) ([]byte, error) {
	if len(orig) == 0 {
		return orig, nil
	}
	switch rule {
	case packs.NameOrEmail:
		if bytes.IndexByte(orig, '@') >= 0 {
			return r.replace(packs.Email, orig, limit, cs)
		}
		return r.formReplace(packs.Name, orig, limit, cs, c)
	case packs.FirstName, packs.LastName, packs.Name, packs.Nickname:
		v, err := r.formName(rule, string(orig), limit, c)
		if err != nil {
			return nil, err
		}
		return []byte(nameIn(v, cs, limit)), nil
	case packs.City:
		v, _ := pseudo.City(wcloc.Address{City: string(orig)}, nil, limit)
		return []byte(v), nil
	}
	return r.replace(rule, orig, limit, cs)
}

// formName returns the name of a form entry under the rule: the new
// first name, last name, or display name of the submitter c where orig
// is the user's original first name, last name, or both joined by a
// space (D-02), else a name of its own, as a name given for someone
// else on a logged-in entry is; a nickname is always one of its own,
// never the submitter's new login.
func (r *run) formName(rule packs.Rule, orig string, limit int, c *customer) (string, error) {
	var p *pseudo.Person
	if c != nil {
		n := c.name
		switch {
		case rule == packs.FirstName && orig == n.first,
			rule == packs.LastName && orig == n.last,
			rule == packs.Name && n.first != "" && n.last != "" && orig == n.first+" "+n.last:
			p = &c.person
		}
	}
	switch rule {
	case packs.FirstName:
		return r.gen.FirstName(orig, p, limit)
	case packs.LastName:
		return r.gen.LastName(orig, p, limit)
	case packs.Nickname:
		return r.gen.Nickname(orig, nil, limit)
	}
	return r.fullName(orig, p, limit)
}

// fullName returns the name rule's value of orig: the new display name
// of the person p, or with p nil a name of its own. A full name of its
// own, two words or more, is the first name's replacement of its first
// word and the last name's of the rest, joined by a space, so that one
// person's name is one name wherever a form or a payment stores it,
// whole or in its parts (a WPForms name's value, first, and last; M-008
// AC-02); a single word is a name of its own whole.
func (r *run) fullName(orig string, p *pseudo.Person, limit int) (string, error) {
	first, last, two := strings.Cut(orig, " ")
	if p != nil || !two || first == "" || last == "" {
		return r.gen.Name(orig, p, limit)
	}
	f, err := r.gen.FirstName(first, nil, 0)
	if err != nil {
		return "", err
	}
	l, err := r.gen.LastName(last, nil, 0)
	if err != nil {
		return "", err
	}
	return cutName(f+" "+l, limit), nil
}

// cutName returns name cut to limit characters, zero for none, with no
// space at its end.
func cutName(name string, limit int) string {
	if limit <= 0 || utf8.RuneCountInString(name) <= limit {
		return name
	}
	r := []rune(name)[:limit]
	return strings.TrimRight(string(r), " ")
}

// formSet is the entry whose rows or keys the run reads, as a key set
// (address.go): the rows of one entry ID in the INSERTs of one table
// that follow one another. A postcode before its address's country
// waits in the output held (pending) until the country comes or the
// entry ends.
type formSet struct {
	open   bool
	id     string
	table  string // the dump table's name, and its database, segment
	seg    int
	cs     dump.Charset
	addrs  []formAddr
	groups map[string]int // the index in addrs of each address group
	forced bool           // the output held outgrew its bound: no more holding
	// email: the original value of the set's first key ruled email, ""
	// before it (formSetPerson).
	email string
}

// formAddr is an address of a form entry as read so far: its country and
// state, and whether the country was read.
type formAddr struct {
	country, state string
	located        bool
}

// continues reports whether st, the statement after the set's rows,
// goes on with the set: an INSERT into the same table of the same
// database.
func (s *formSet) continues(st *dump.Statement, seg int) bool {
	return st.Class == dump.ClassInsert && seg == s.seg && strings.EqualFold(st.Table, s.table)
}

// formRowSet ends the entry set before a row of another entry, and
// begins the row's.
func (r *run) formRowSet() error {
	id := r.frow[r.fcols.setBlock].entry
	if r.fset.open && r.fset.id == id {
		return nil
	}
	if err := r.endFormSet(); err != nil {
		return err
	}
	s := &r.fset
	s.open, s.id, s.forced, s.email = true, id, false, ""
	s.table, s.seg, s.cs = r.stmt.Table, r.segment, r.stmt.Charset()
	s.addrs = s.addrs[:0]
	if s.groups == nil {
		s.groups = map[string]int{}
	}
	clear(s.groups)
	return nil
}

// endFormSet ends the entry set: each postcode held is drawn with what
// its address has read, and the output held is written once no key set
// holds it.
func (r *run) endFormSet() error {
	if !r.fset.open {
		return nil
	}
	r.resolveForms(-1)
	r.fset.open = false
	if r.pend.waiting() || !r.pend.active() {
		return nil
	}
	return r.pend.flush(r.out)
}

// formAddrOf returns the index of the address group of the entry set,
// made at its first use; -1 when no set is open.
func (r *run) formAddrOf(group string) int {
	s := &r.fset
	if !s.open {
		return -1
	}
	i, ok := s.groups[group]
	if !ok {
		i = len(s.addrs)
		s.addrs = append(s.addrs, formAddr{})
		s.groups[group] = i
	}
	return i
}

// formAddressPart records the country or state of an address of the
// entry set, once written: a country draws the postcodes of its address
// that wait, and the output held is written once nothing waits.
func (r *run) formAddressPart(d formDecision, v string) error {
	i := r.formAddrOf(d.group)
	if i < 0 {
		return nil
	}
	a := &r.fset.addrs[i]
	if d.kind == fdState {
		a.state = v
		return nil
	}
	a.country, a.located = v, true
	r.resolveForms(i)
	if r.pend.active() && !r.pend.waiting() {
		return r.pend.flush(r.out)
	}
	return nil
}

// formSetPostcode writes a postcode that is a whole row or key value:
// drawn for its address's country when that is read, or with no
// country (D-13) when the entry has no set; else held until the country
// comes or the entry ends.
func (r *run) formSetPostcode(group, orig string, limit int) error {
	i := r.formAddrOf(group)
	if i < 0 || r.fset.addrs[i].located || r.fset.forced {
		var a *formAddr
		if i >= 0 {
			a = &r.fset.addrs[i]
		}
		return r.writeValue([]byte(r.formPostcode(orig, a)))
	}
	r.pend.add(pendOp{kind: opForm, addr: int32(i), role: rolePostcode, //nolint:gosec // G115: an entry's address groups, a few
		limit: int32(min(limit, math.MaxInt32)), tok: r.pend.keep([]byte(orig))}) //nolint:gosec // G115: capped
	return r.bound()
}

// resolveForms draws each postcode held of the address i of the entry
// set, or of every address with i -1, with what its address has read.
func (r *run) resolveForms(i int) {
	p := &r.pend
	for _, c := range p.ops {
		for j := range c {
			op := &c[j]
			if op.kind != opForm || op.done || i >= 0 && int(op.addr) != i {
				continue
			}
			v := r.formPostcode(string(p.bytes(op.tok)), &r.fset.addrs[op.addr])
			op.val, op.done = p.keep(r.final([]byte(v), r.fset.cs)), true
		}
	}
}

// formPostcode returns the postcode orig of the address a (nil for none)
// drawn again (D-13). Its country is a name of countryNames, a country
// with a postcode pattern, or any two ASCII letters, read as a code
// (formCountry): a postcode that passes its country's pattern is drawn
// again so that it still does, one that does not pass it, or of a code
// with no pattern, keeps its shape; a postcode whose pattern allows no
// other value stays as it is, and no form report counts it. With no
// country, or a name that countryNames lacks, each digit is drawn again
// and every other character kept.
func (r *run) formPostcode(orig string, a *formAddr) string {
	if orig == "" {
		return ""
	}
	country := ""
	if a != nil {
		country = formCountry(a.country)
	}
	if country == "" {
		return r.gen.PostcodeDigits(orig)
	}
	v, _ := r.gen.Postcode(wcloc.Address{Country: country, State: a.state, Postcode: orig}, nil)
	return v
}

// formString is a string of a serialized or JSON entry value: the keys
// of the levels that hold it, and its decoded bytes.
type formString struct {
	path []string
	old  []byte
}

// formText is a serialized or JSON value of a form plugin as the run reads
// it: its bytes, in the charset cs. latin1 tells that they are the
// value's latin1 bytes turned into UTF-8, whose bytes its s: lengths
// count, as a WordPress that reads latin1 tables over a UTF-8 connection
// writes them (M-010 D-22): the new value is turned back, so that each
// kept string has its old bytes and each s: counts as before. byteLengths
// is place.byteLengths.
type formText struct {
	b                   []byte
	cs                  dump.Charset
	latin1, byteLengths bool
}

// stored returns v, the new value of t, as the dump stores it, and false
// for one that latin1 does not hold.
func (t formText) stored(v []byte) ([]byte, bool) {
	if !t.latin1 {
		return v, true
	}
	s, ok := cp1252.Encode(string(v))
	return []byte(s), ok
}

// serializedText returns b, a PHP-serialized form definition that the
// server reads in cs, in the reading in which its s: lengths fit: its bytes
// as they are, or else, under latin1, turned into UTF-8 (formText). A value
// that fits neither is returned as it is.
func serializedText(b []byte, cs dump.Charset) formText {
	t := formText{b: b, cs: cs}
	if cs != dump.CharsetLatin1 {
		return t
	}
	s, alt := choiceText(b, cs)
	if _, err := rewrite.Rewrite(b, nil); err == nil {
		t.byteLengths = alt != ""
		return t
	}
	if _, err := rewrite.Rewrite([]byte(s), nil); err != nil {
		return t
	}
	return formText{b: []byte(s), cs: dump.CharsetUTF8, latin1: true}
}

// definitionText returns b, a form definition that the server reads in cs,
// as its reader takes it: a PHP-serialized one under latin1 with its
// strings in UTF-8, as those of a JSON definition are, so that an entry
// value is compared with its choices (choiceText); any other as it is.
func definitionText(b []byte, cs dump.Charset) []byte {
	if cs != dump.CharsetLatin1 || !rewrite.LooksSerialized(b) {
		return b
	}
	t := serializedText(b, cs)
	if t.latin1 {
		return t.b
	}
	v, err := rewrite.RewriteWith(b, nil, rewrite.Visitor{Leaf: func(_ []string, old []byte) []byte {
		s, _ := choiceText(old, cs)
		return []byte(s)
	}})
	if err != nil {
		return b // the reader cannot read it either
	}
	return v
}

// pathKey returns the keys of a string's levels as one map key.
func pathKey(path []string) string { return strings.Join(path, "\x00") }

// formStructured writes a serialized or JSON entry value, text, that
// block b reads, each string by its decision at its keys: the strings
// that the rules of kr, the column's or key's fields, name take those
// rules; each other string the rule of its field's type, filler with no known type,
// counted once, and the sweep as a kept field when it is no entry
// value. An address in it takes its country and state from the value
// itself, else from the entry set; a name follows the entry's
// submitter, else the user whom an email of it names. The value keeps
// its structure: s: lengths and escapes rewritten (ruledValue). It
// returns done false, having written nothing, when the value does not
// read whole as serialized or JSON, so it is text. A value that the rules
// of kr cannot read is emptied as unreadable, as fieldsValue does.
func (r *run) formStructured(tok dump.Token, text formText, b *formBlock, fv *formVals, key string, kr packs.KeyRule,
	column string, p place, unreadable func(), table *forms.Table) (report.Counts, bool, error) {
	orig, cs := text.b, text.cs
	json := !rewrite.LooksSerialized(orig)
	if kr.Fields != nil && kr.JSON != json {
		kr = packs.KeyRule{}
	}
	var seen []formString
	var cur []string
	read := func(withFields bool) error {
		var rules []rewrite.Rule
		if withFields {
			for _, f := range kr.Fields {
				rules = append(rules, rewrite.Rule{Path: f.Path, All: f.Rule == packs.EmptyAll, Numbers: fieldNumbers(kr, f.Rule),
					Replace: func(old []byte) []byte { return old }})
			}
		}
		rules = append(rules, rewrite.Rule{All: true, Keys: func(k []string) { cur = append(cur[:0], k...) },
			Replace: func(old []byte) []byte {
				seen = append(seen, formString{path: slices.Clone(cur), old: bytes.Clone(old)})
				return old
			}})
		var err error
		if json {
			_, err = rewrite.RewriteJSON(orig, rules)
		} else {
			_, err = rewrite.Rewrite(orig, rules)
		}
		return err
	}
	// fieldsRead reports whether the rules of kr's fields alone read the
	// value: beside the rule of every string, a field's path that meets a
	// string where it reads an object would not tell.
	fieldsRead := func() bool {
		var rules []rewrite.Rule
		for _, f := range kr.Fields {
			rules = append(rules, rewrite.Rule{Path: f.Path, All: f.Rule == packs.EmptyAll, Numbers: fieldNumbers(kr, f.Rule),
				Replace: func(old []byte) []byte { return old }})
		}
		var err error
		if json {
			_, err = rewrite.RewriteJSON(orig, rules)
		} else {
			_, err = rewrite.Rewrite(orig, rules)
		}
		return err == nil
	}
	if err := read(true); err != nil || kr.Fields != nil && !fieldsRead() {
		seen = seen[:0]
		if kr.Fields == nil || read(false) != nil {
			return report.Counts{}, false, nil // text
		}
		// It reads whole, but not with the rules of its fields (D-05).
		unreadable()
		return report.Counts{}, true, r.writeValue(nil)
	}
	// A decision by the keys and, in a field with choices, by the value: one
	// that is no choice has the input other (forms.OtherInput), also
	// where a JSON object holds its key twice. The value is compared as
	// UTF-8 text: a JSON string is read in UTF-8 also under latin1, and a
	// serialized one in the charset of the value (choiceText), with its
	// second reading, if any.
	where := func(path []string, old []byte) forms.Where {
		w := forms.Where{Key: key, Field: fv.field, Input: fv.input, Path: path}
		switch {
		case !r.formHasChoices(b, fv, w):
		case json:
			w.Value = string(old)
		case text.latin1:
			w.Value = string(old)
			w.Alt, _ = cp1252.Encode(w.Value)
		default:
			w.Value, w.Alt = choiceText(old, cs)
		}
		return w
	}
	type at struct{ path, value string }
	decisions := make(map[at]formDecision, len(seen))
	addrs := map[string]*formAddr{}
	person := fv.person
	for _, s := range seen {
		w := where(s.path, s.old)
		d := r.formLookup(b, fv, w, table)
		decisions[at{pathKey(s.path), w.Value}] = d
		switch d.kind {
		case fdUntyped:
			if len(s.old) > 0 {
				// A non-empty string with no known type (D-12).
				r.rep.FormValueWithoutType()
			}
		case fdCountry, fdState:
			a := addrs[d.group]
			if a == nil {
				a = &formAddr{}
				addrs[d.group] = a
			}
			if d.kind == fdState {
				a.state = string(s.old)
			} else {
				a.country, a.located = string(s.old), true
			}
		case fdRule:
			if person == nil && d.rule == packs.Email {
				person = r.formEmailPerson(string(s.old))
			}
		}
	}
	addrOf := func(group string) *formAddr {
		if a := addrs[group]; a != nil && a.located {
			return a
		}
		if i := r.formAddrOf(group); i >= 0 && r.fset.addrs[i].located {
			return &r.fset.addrs[i]
		}
		return nil
	}
	p.cs = cs
	var kept keptFields
	var ferr error
	// The name rules of the column's or key's fields follow the entry's
	// submitter too, where a name is the user's account name (M-005 D-35),
	// and give a full name of its own as the entry's parts (formName).
	r.valueUser, r.formNames = person, true
	defer func() { r.valueUser, r.formNames = nil, false }()
	var vaddrs *valueAddresses
	if len(kr.Addresses) > 0 {
		// The addresses of the column's or key's fields (M-005 D-25).
		vaddrs = r.readValueAddresses(orig, kr)
	}
	rules := r.fieldRules(kr, cs, vaddrs, &kept, &ferr)
	rules = append(rules, r.formRule(json, cs, &kept, &ferr, func(path []string, old []byte) formDecision {
		w := where(path, old)
		if d, ok := decisions[at{pathKey(path), w.Value}]; ok {
			return d
		}
		return r.formLookup(b, fv, w, table)
	}, addrOf, person))
	v, did, err := ruledValue(r.sw, orig, rules, json, p)
	did.counts = either(did.counts, kept.total())
	did.unreadable += len(kept.unreadable)
	if err != nil && !errors.Is(err, errNoRoom) {
		unreadable()
		return report.Counts{}, true, r.writeValue(nil)
	}
	if ferr == nil {
		ferr = err
	}
	if ferr != nil {
		return report.Counts{}, true, r.stop(r.reasonReplace(), fmt.Errorf("column %s: %w", r.errName(column), ferr))
	}
	for range did.unreadable {
		unreadable()
	}
	r.neverN += did.counts.Never
	if vaddrs != nil {
		for i := range vaddrs.found {
			r.count(&vaddrs.found[i])
		}
	}
	if bytes.Equal(v, orig) {
		return countsOf(did.counts), true, r.writeToken(tok)
	}
	v, ok := text.stored(v)
	if !ok {
		// A new name with a character that latin1 does not hold.
		unreadable()
		return report.Counts{}, true, r.writeValue(nil)
	}
	return countsOf(did.counts), true, r.writeValueLike(tok, v)
}

// formRule returns the rewrite rule of the strings of a serialized or
// JSON entry value that no rule of its fields names: the empty path with
// All, so every string with its keys (JSON array indices included), each
// taking what decide gives at its keys and value. As fieldRules writes a
// field: in a JSON value under latin1 a name stays UTF-8 with \u
// escapes, and in a serialized one under latin1 a name in cp1252 bytes
// has an s: that counts its UTF-8 bytes (M-010 D-22). A string of a JSON
// value that is itself a JSON list of choices is rewritten string by
// string too, so that only the ones that are no choice become filler.
func (r *run) formRule(json bool, cs dump.Charset, kept *keptFields, ferr *error,
	decide func(path []string, old []byte) formDecision,
	addrOf func(string) *formAddr, person *customer) fieldRule {
	rcs := cs
	rr := rewrite.Rule{All: true}
	if json && cs == dump.CharsetLatin1 {
		rcs, rr.ASCII = dump.CharsetUTF8, true
	}
	var path []string
	rr.Keys = func(k []string) { path = append(path[:0], k...) }
	cp := false // the last string drawn is a name in cp1252 bytes
	if !json && cs == dump.CharsetLatin1 {
		rr.Count = func(b []byte) int {
			if cp {
				return cp1252Len(b)
			}
			return len(b)
		}
	}
	var draw func(old []byte, limit int) ([]byte, error)
	// drawList draws each string of the JSON list old at path; false for a
	// list that the rewrite cannot read, which is then drawn whole.
	drawList := func(old []byte, limit int) ([]byte, bool, error) {
		outer := path
		defer func() { path = outer }()
		var derr error
		v, err := rewrite.RewriteJSON(old, []rewrite.Rule{{All: true, ASCII: rr.ASCII,
			Keys: func(k []string) { path = slices.Concat(outer, k) },
			Replace: func(e []byte) []byte {
				v, err := draw(e, limit)
				if err != nil {
					derr = err
					return e
				}
				return v
			}}})
		return v, err == nil, derr
	}
	draw = func(old []byte, limit int) ([]byte, error) {
		cp = false
		d := decide(path, old)
		if json && d.list {
			if v, ok, err := drawList(old, limit); ok {
				return v, err
			}
		}
		switch {
		case d.kind == fdUntyped:
			return []byte(r.gen.Filler(string(old), limit)), nil
		case d.amount:
			return old, nil
		case d.kind != fdRule || d.rule == packs.Keep:
			return kept.sweep(r.sw, old, limit, rcs), nil
		case d.rule == packs.Postcode:
			return []byte(r.formPostcode(string(old), addrOf(d.group))), nil
		case d.rule == packs.EmailsInText || d.rule == packs.NameAndEmail:
			// A name with no user of its own address follows the entry's
			// submitter (D-02), in cp1252 bytes under latin1 as a name.
			cp = rr.Count != nil && d.rule == packs.NameAndEmail
			user, names := r.valueUser, r.formNames
			r.valueUser, r.formNames = person, true
			defer func() { r.valueUser, r.formNames = user, names }()
			return r.sweptField(d.rule, old, limit, rcs, kept)
		}
		v, err := r.formReplace(d.rule, old, limit, rcs, person)
		cp = rr.Count != nil && nameRule(d.rule)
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
	return fieldRule{rule: rr, draw: draw}
}

// formReading reads, from the rows of an INSERT, the form definitions,
// the submitters of the entries, and the entries of the payments that
// the table's forms blocks name, in the first pass. In a posts table
// (suffix posts) it also reads the type of each post of a type that the
// forms blocks name (D-25), and the ID of every post (D-32).
type formReading struct {
	blocks           []formBlock
	keyCol, valueCol int // of a table of keys, -1 for none
	// idCol and typeCol: the ID and post_type columns of a posts table,
	// -1 for none.
	idCol, typeCol int
	want           []bool
	vals           [][]byte
	charsets       []dump.Charset // of each value of vals
	got            []bool
	posts          postSite
}

// newFormReading returns the reading of the definitions, submitter, and
// payment blocks of an INSERT of the pack table into the dump table name
// with the value columns names, and of its posts' types, or nil when the
// table has none of them.
func (r *run) newFormReading(name string, table *packs.Table, names []string) *formReading {
	prefix := table.Prefix(name)
	fr := &formReading{keyCol: -1, valueCol: -1, idCol: -1, typeCol: -1, want: make([]bool, len(names)),
		posts: postSite{r.segment, prefix}}
	if k := table.Keys(); k != nil {
		fr.keyCol, fr.valueCol = indexOf(names, k.Key()), indexOf(names, k.Value())
	}
	if table.Suffix() == "posts" && len(r.forms.types) > 0 {
		fr.idCol, fr.typeCol = indexOf(names, "id"), indexOf(names, "post_type")
		if fr.idCol < 0 || fr.typeCol < 0 {
			fr.idCol, fr.typeCol = -1, -1
		} else {
			fr.want[fr.idCol], fr.want[fr.typeCol] = true, true
		}
	}
	for _, f := range table.Forms() {
		b := r.newFormBlock(f, prefix, names)
		switch {
		case f.Role == packs.FormDefinitions && b.value >= 0:
			if len(f.Keys) > 0 && fr.keyCol < 0 {
				continue
			}
		case b.submitter() && b.entry >= 0 && (b.user >= 0 || b.payment >= 0):
		default:
			continue
		}
		for _, c := range []int{b.form, b.entry, b.user, b.payment, b.field, b.value, b.post, fr.keyCol} {
			if c >= 0 && (c != fr.keyCol || len(f.Keys) > 0) {
				fr.want[c] = true
			}
		}
		fr.blocks = append(fr.blocks, b)
	}
	if len(fr.blocks) == 0 && fr.idCol < 0 {
		return nil
	}
	fr.vals, fr.got, fr.charsets = make([][]byte, len(names)), make([]bool, len(names)), make([]dump.Charset, len(names))
	return fr
}

// reads reports whether a definitions block of the reading reads the
// value of key.
func (fr *formReading) reads(table, key string) bool {
	return slices.ContainsFunc(fr.blocks, func(b formBlock) bool {
		return b.f.Role == packs.FormDefinitions && len(b.f.Keys) > 0 && b.f.ReadsKey(table, key)
	})
}

// token reads a token of a row of the current INSERT, and adds what the
// row gives at its end: the value column of a table of keys only in a
// row whose key a definitions block reads, once the key is known.
func (fr *formReading) token(tok dump.Token, r *run) {
	switch {
	case tok.Type == dump.TokRowOpen:
		clear(fr.got)
		clear(fr.vals)
	case tok.Column >= 0 && tok.Column < len(fr.want) && fr.want[tok.Column]:
		c := tok.Column
		if c == fr.valueCol && fr.keyCol >= 0 && fr.got[fr.keyCol] && !fr.reads(r.stmt.Table, string(fr.vals[fr.keyCol])) &&
			!slices.ContainsFunc(fr.blocks, func(b formBlock) bool { return b.value == c && len(b.f.Keys) == 0 }) {
			return
		}
		fr.vals[c], fr.got[c], fr.charsets[c] = bytes.Clone(tok.Decode()), true, tok.Charset(r.stmt.Charset())
	case tok.Type == dump.TokRowClose:
		fr.row(r)
	}
}

// row adds the post's type, the definitions, the submitter, and the
// payment's entry of a row.
func (fr *formReading) row(r *run) {
	val := func(c int) []byte {
		if c < 0 || !fr.got[c] {
			return nil
		}
		return fr.vals[c]
	}
	if fr.idCol >= 0 {
		if p, ok := id(val(fr.idCol)); ok {
			r.forms.notePost(fr.posts, p, string(val(fr.typeCol)))
		}
	}
	for i := range fr.blocks {
		b := &fr.blocks[i]
		site := r.forms.site(b.site)
		post, typed := uint64(0), false
		if len(b.f.PostTypes) > 0 {
			var ok bool
			if post, ok = id(val(b.post)); !ok {
				continue
			}
			var t string
			if t, typed = r.forms.postType(fr.posts, post); typed && !b.f.ReadsPostType(t) {
				continue
			}
			if !typed && b.submitter() {
				// A post of no type that the blocks name: no submitter. A
				// definition waits for its post's type (pendingDef).
				continue
			}
		}
		if b.submitter() {
			e, ok := id(val(b.entry))
			if !ok {
				continue
			}
			if u, ok := id(val(b.user)); ok && u != 0 {
				site.users[e] = u
			}
			if p, ok := id(val(b.payment)); ok {
				site.payments[p] = e
			}
			continue
		}
		key := ""
		if len(b.f.Keys) > 0 {
			key = string(val(fr.keyCol))
			if !fr.got[fr.keyCol] || !b.f.ReadsKey(r.stmt.Table, key) {
				continue
			}
		}
		if !fr.got[b.value] {
			continue
		}
		value := val(b.value)
		if b.f.Reader == packs.GravityForms {
			value = definitionText(value, fr.charsets[b.value])
		}
		fields, err := forms.Read(b.f.Reader, forms.Definition{Key: key, Field: string(val(b.field)), Value: value})
		if err != nil {
			// A definition that its reader cannot read gives its form no
			// field types: its entry values have no known type.
			continue
		}
		form := string(val(b.form))
		if len(b.f.PostTypes) > 0 && !typed {
			if len(fields) > 0 {
				r.forms.pending = append(r.forms.pending, pendingDef{site: b.site, types: b.f.PostTypes, post: post,
					form: form, fields: fields})
			}
			continue
		}
		site.table.Add(form, fields)
	}
}
