package anonymize

import (
	"bytes"
	"crypto/sha512"
	"encoding/hex"
	"errors"
	"fmt"
	"hash/maphash"
	"math"
	"slices"
	"strconv"
	"strings"
	"unicode/utf8"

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
//     value (gf_entry's created_by), about 16 B per logged-in entry; and
//     the entry of each payment, from the blocks that read no value and
//     name a payment (wpforms_payments, D-17), about 16 B per payment.
//   - On a FILE the first pass reads the definitions and submitters, so
//     that every entry finds its definition, also where the dump writes
//     it after the entries (Gravity Forms, Fluent Forms). On stdin they
//     are learned as they come, and an entry value before its form's
//     definition is filler (D-06), counted: as filled before its
//     definition once the definition comes, else, at the end, as having
//     no known type. WPForms' entry fields take their types from the
//     field objects of the entries of their form, which the dump writes
//     first (forms times fields, not entries).
//   - An entry value is a row's value (a column per row: a field's row
//     or a whole entry's JSON), a key's value, or, inside a serialized
//     or JSON value, each string by its keys (rewrite.Rule with the
//     empty path and All, whose Keys give the array indices of JSON
//     too). A string that the reader gives no field takes the rules of
//     the column's or key's fields, else the sweep, as a kept field.
//   - A value of no known type (a deleted field, an unmapped type, a
//     form with no definition) is filler (D-12), counted. Definitions
//     keep every byte, not swept.
//   - Names follow the entry's submitter (D-02): a first, last, or full
//     name equal to the user's account name takes the user's new name;
//     inside a serialized or JSON value with no submitter, the user whom
//     an email of the value names. A row that names a payment and no
//     entry takes the entry of its payment (D-17), and the name rules of
//     a row's columns and key follow its entry's submitter too. A key
//     set with no submitter (a Flamingo contact, post_author 0) takes the
//     user whose original email its key ruled email holds, which the
//     first pass of a FILE reads, about 16 B per set with such a key.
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
// table, the submitter user ID of each entry with one, the entry ID of
// each payment, and the digest of the original email (formsState.digest)
// that a key ruled email holds in the key set of each entry, from the
// first pass.
type formSite struct {
	table    *forms.Table
	users    map[uint64]uint64
	payments map[uint64]uint64
	emails   map[uint64]uint64
}

// formWait is a form of a site whose entry values were filled on stdin
// before any definition of it was read (D-06): the form ID, "" for a
// reader with one table per site.
type formWait struct {
	site formSiteKey
	form string
}

// formsState is what the run knows of the form plugins of the dump.
type formsState struct {
	sites map[formSiteKey]*formSite
	// complete: the first pass read every definition and submitter of
	// the dump (a FILE), so no definition comes after an entry.
	complete bool
	// waiting: on stdin, the strings filled per form before any
	// definition of it was read.
	waiting map[formWait]int
	// seed digests the emails of the key sets (formSite.emails), and
	// byDigest maps, per users table, the digest of each user's original
	// email to the user's ID, made at its first use.
	seed     maphash.Seed
	byDigest map[*people]map[uint64]string
}

func newFormsState() *formsState {
	return &formsState{sites: map[formSiteKey]*formSite{}, waiting: map[formWait]int{}, seed: maphash.MakeSeed(),
		byDigest: map[*people]map[uint64]string{}}
}

// digest returns the digest of an original email, compared without
// ASCII case, as the users' emails are (people.byEmail).
func (s *formsState) digest(email []byte) uint64 {
	return maphash.String(s.seed, packs.LowerASCII(string(email)))
}

// userOfDigest returns the ID of the user of p whose original email has
// the digest d, and false for none.
func (s *formsState) userOfDigest(p *people, d uint64) (string, bool) {
	m, ok := s.byDigest[p]
	if !ok {
		m = make(map[uint64]string, len(p.byEmail))
		for email, uid := range p.byEmail {
			m[maphash.String(s.seed, email)] = uid
		}
		s.byDigest[p] = m
	}
	uid, ok := m[d]
	return uid, ok
}

// site returns the state of the reader on the site k, made empty at its
// first use.
func (s *formsState) site(k formSiteKey) *formSite {
	st := s.sites[k]
	if st == nil {
		st = &formSite{table: forms.NewTable(k.reader), users: map[uint64]uint64{}, payments: map[uint64]uint64{},
			emails: map[uint64]uint64{}}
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

// waitOf returns the key of the form of the site in waiting.
func waitOf(k formSiteKey, form string) formWait {
	if perSite(k.reader) {
		form = ""
	}
	return formWait{site: k, form: form}
}

// formLearned records that a definition of the form of the site was
// read: the values of it that wait were filled before their definition.
func (r *run) formLearned(k formSiteKey, form string) {
	w := waitOf(k, form)
	if n := r.forms.waiting[w]; n > 0 {
		r.rep.FormValuesBeforeDefinition(n)
	}
	delete(r.forms.waiting, w)
}

// finishForms counts, at the end of the run, the values that still wait
// for a definition: none came, so they have no known type.
func (r *run) finishForms() {
	n := 0
	for _, c := range r.forms.waiting {
		n += c
	}
	clear(r.forms.waiting)
	if n > 0 {
		r.rep.FormValuesWithoutType(n)
	}
}

// formBlock is a forms block of the current INSERT, with the positions
// of the columns that it names, -1 for one that it does not name or the
// INSERT leaves out; value is -1 for a block on keys, which reads the
// table's value column.
type formBlock struct {
	f                                               packs.Forms
	site                                            formSiteKey
	form, entry, user, payment, field, input, value int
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
	// block, written as it is.
	byValue []int
	asIs    []bool
	// need: the positions whose values a row's decision needs.
	need []int
	// keyEntries and keyDefs: the entries and definitions blocks that
	// read keys, by index of blocks.
	keyEntries, keyDefs []int
	// setBlock: the first entries block that names its entry column,
	// whose entry ID is the key set of a row's addresses; -1 for none.
	setBlock int
	// payBlock: the first entries block that names its payment column,
	// whose payment's entry gives the row its submitter where no setBlock
	// does (D-17); -1 for none.
	payBlock int
	// entries: a block reads entry values.
	entries bool
	// people and names: the users and account names of the table's site
	// from the first pass, for the submitters' names (D-02); nil on
	// stdin.
	people *people
	names  map[uint64]accountName
}

// formVals are the values of a row that a block reads beside its value,
// and the entry's submitter, nil for none.
type formVals struct {
	form, entry, field, input string
	person                    *customer
}

// formsInsert sets the forms blocks of an INSERT of the pack table into
// the dump table name with the value columns names, after r.cols: each
// column that a block names and no rule rules is kept (and swept), and
// the value column of a definitions block is written as it is.
func (r *run) formsInsert(name string, table *packs.Table, names []string) {
	fc := &r.fcols
	fc.blocks, fc.need, fc.keyEntries, fc.keyDefs = fc.blocks[:0], fc.need[:0], fc.keyEntries[:0], fc.keyDefs[:0]
	fc.setBlock, fc.payBlock, fc.people, fc.names, fc.entries = -1, -1, nil, nil, false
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
		b := formBlock{f: f, site: formSiteKey{r.segment, prefix, f.Reader}, form: indexOf(names, f.Form),
			entry: indexOf(names, f.Entry), user: indexOf(names, f.User), payment: indexOf(names, f.Payment),
			field: indexOf(names, f.Field), input: indexOf(names, f.Input), value: -1}
		i := len(fc.blocks)
		for _, c := range []int{b.form, b.entry, b.user, b.payment, b.field, b.input} {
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
		if f.Role == packs.FormEntries && b.entry >= 0 && fc.setBlock < 0 && !b.submitter() {
			fc.setBlock = i
		}
		if f.Role == packs.FormEntries && b.payment >= 0 && fc.payBlock < 0 {
			fc.payBlock = i
		}
		fc.entries = fc.entries || f.Role == packs.FormEntries && !b.submitter()
		fc.blocks = append(fc.blocks, b)
	}
	if r.users != nil {
		fc.people, fc.names = r.linkOf(prefix), r.shop.namesOf(r.segment, prefix)
	}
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
// block's value column is replaced, every other column of a block kept.
func formsClass(table *packs.Table, column string) (report.Class, bool) {
	lower := strings.ToLower(column)
	for _, f := range table.Forms() {
		if len(f.Keys) == 0 && f.Value == lower {
			if f.Role == packs.FormEntries {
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
	for i := range fc.blocks {
		b := &fc.blocks[i]
		v := formVals{form: text(b.form), entry: text(b.entry), field: text(b.field), input: text(b.input)}
		if b.f.Role == packs.FormEntries && (!b.submitter() || b.payment >= 0) && fc.people != nil {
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
// no submitter, the user whose original email the set's key ruled email
// holds, from the first pass, or nil: a Flamingo contact's name takes
// the user's new name where it is the account name (M-008 D-02).
func (r *run) formSetPerson() *customer {
	fc := &r.fcols
	if fc.people == nil || fc.setBlock < 0 {
		return nil
	}
	e, ok := id([]byte(r.frow[fc.setBlock].entry))
	if !ok {
		return nil
	}
	d, ok := r.forms.site(fc.blocks[fc.setBlock].site).emails[e]
	if !ok {
		return nil
	}
	uid, ok := r.forms.userOfDigest(fc.people, d)
	if !ok {
		return nil
	}
	return r.formPerson(uid)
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
	fdWait            // on stdin, before its form's definition: filler, counted (D-06)
)

// formDecision is what an entry value takes: its kind, the rule of its
// field's type, and the group of its address (the field, or "" for a
// reader whose entry's fields make one address).
type formDecision struct {
	kind  int
	rule  packs.Rule
	group string
}

// formLookup returns what the value that block b reads at w takes, in
// the row's form, from the site's field table, or from table, the
// fields of a WPForms entry value itself.
func (r *run) formLookup(b *formBlock, fv *formVals, w forms.Where, table *forms.Table) formDecision {
	form := fv.form
	if table == nil {
		table = r.forms.site(b.site).table
	} else {
		form = ""
	}
	f, st := table.Lookup(form, w)
	switch st {
	case forms.NotEntry:
		return formDecision{kind: fdNotEntry}
	case forms.NoForm:
		if r.forms.complete {
			// No definition of its form in the dump, or none that its
			// reader could read: filler, counted (D-12).
			return formDecision{kind: fdUntyped}
		}
		return formDecision{kind: fdWait}
	case forms.NoField:
		if b.f.Reader == packs.ContactForm7 {
			// A _field_ key of a name that no form tag of the site has:
			// maybe another plugin's.
			return formDecision{kind: fdNotEntry}
		}
		return formDecision{kind: fdUntyped}
	case forms.Mixed:
		return formDecision{kind: fdUntyped}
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
	return formDecision{kind: fdRule, rule: rule, group: group}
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
		if fc.blocks[i].f.ReadsKey(r.stmt.Table, k) {
			return -1, true
		}
	}
	for _, i := range fc.keyEntries {
		b := &fc.blocks[i]
		if !b.f.ReadsKey(r.stmt.Table, k) {
			continue
		}
		if b.carriesTypes() || r.formLookup(b, &r.frow[i], forms.Where{Key: k}, nil).kind != fdNotEntry {
			return i, false
		}
	}
	return -1, false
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
// or JSON value is rewritten string by string (formStructured). It
// returns what the sweep changed, and done false, having written
// nothing, for a value that is no entry value of the reader.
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
			return report.Counts{}, false, nil
		}
		table = forms.NewTable(packs.WPForms)
		table.Add("", fields)
		if b.form >= 0 {
			r.forms.site(b.site).table.Add(fv.form, fields)
			r.formLearned(b.site, fv.form)
		}
	}
	if table == nil {
		// A value that its field's type empties is emptied whole, also a
		// serialized or JSON one (a signature's data).
		d := r.formLookup(b, fv, forms.Where{Key: key, Field: fv.field, Input: fv.input}, nil)
		if d.kind == fdRule && (d.rule == packs.Empty || d.rule == packs.EmptyList) {
			return r.formPlain(tok, orig, b, fv, key, column, p, unreadable)
		}
	}
	if rewrite.LooksSerialized(orig) || looksJSON(orig) {
		counts, done, err := r.formStructured(tok, orig, b, fv, key, kr, column, p, unreadable, table)
		if done || err != nil {
			return counts, true, err
		}
	}
	if table != nil {
		return report.Counts{}, false, nil
	}
	return r.formPlain(tok, orig, b, fv, key, column, p, unreadable)
}

// formPlain writes an entry value that is no serialized or JSON value
// by its decision (formLookup): a value that a rule keeps, a country, and
// a state are swept as a kept value is, with no name (M-004 D-15).
func (r *run) formPlain(tok dump.Token, orig []byte, b *formBlock, fv *formVals, key, column string, p place,
	unreadable func()) (report.Counts, bool, error) {
	d := r.formLookup(b, fv, forms.Where{Key: key, Field: fv.field, Input: fv.input}, nil)
	kept := p
	kept.name = ""
	switch d.kind {
	case fdNotEntry:
		return report.Counts{}, false, nil
	case fdUntyped, fdWait:
		r.countFilled(d, b, fv)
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
			return counts, true, r.stop(r.reasonReplace(), fmt.Errorf("column %s: %w", column, err))
		}
		return counts, true, r.writeValue(v)
	}
	// WriteValue drops an introducer: the value is read in the connection
	// charset.
	v, err := r.formReplace(d.rule, orig, p.limit, r.stmt.Charset(), fv.person)
	if err != nil {
		return report.Counts{}, true, r.stop(r.reasonReplace(), fmt.Errorf("column %s: %w", column, err))
	}
	return report.Counts{}, true, r.writeValue(v)
}

// countFilled counts a non-empty string that the decision d fills: with
// no known type (D-12), or, on stdin, before its form's definition
// (D-06), which waits for the definition to tell.
func (r *run) countFilled(d formDecision, b *formBlock, fv *formVals) {
	if d.kind == fdUntyped {
		r.rep.FormValuesWithoutType(1)
		return
	}
	r.forms.waiting[waitOf(b.site, fv.form)]++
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
// else on a logged-in entry is.
func (r *run) formName(rule packs.Rule, orig string, limit int, c *customer) (string, error) {
	if r.users == nil {
		// With no first pass, an entry's names are drawn on their own, and
		// the report says so (M-003 D-09).
		r.rep.OwnNames()
	}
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
	s.open, s.id, s.forced = true, id, false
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
// drawn again (D-13): valid for its country, a code or a name that the
// run knows, else with each digit drawn again and its letters kept.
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

// pathKey returns the keys of a string's levels as one map key.
func pathKey(path []string) string { return strings.Join(path, "\x00") }

// formStructured writes a serialized or JSON entry value that block b
// reads, each string by its decision at its keys: the strings that the
// rules of kr, the column's or key's fields, name take those rules; each
// other string the rule of its field's type, filler with no known type,
// counted once, and the sweep as a kept field when it is no entry
// value. An address in it takes its country and state from the value
// itself, else from the entry set; a name follows the entry's
// submitter, else the user whom an email of it names. The value keeps
// its structure: s: lengths and escapes rewritten (ruledValue). It
// returns done false, having written nothing, when the value does not
// read whole as serialized or JSON, so it is text. A value that the rules
// of kr cannot read is emptied as unreadable, as fieldsValue does.
func (r *run) formStructured(tok dump.Token, orig []byte, b *formBlock, fv *formVals, key string, kr packs.KeyRule,
	column string, p place, unreadable func(), table *forms.Table) (report.Counts, bool, error) {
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
				rules = append(rules, rewrite.Rule{Path: f.Path, All: f.Rule == packs.EmptyAll,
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
	if err := read(true); err != nil {
		seen = seen[:0]
		if kr.Fields == nil || read(false) != nil {
			return report.Counts{}, false, nil // text
		}
		// It reads whole, but not with the rules of its fields (D-05).
		unreadable()
		return report.Counts{}, true, r.writeValue(nil)
	}
	decisions := make(map[string]formDecision, len(seen))
	addrs := map[string]*formAddr{}
	person := fv.person
	for _, s := range seen {
		d := r.formLookup(b, fv, forms.Where{Key: key, Field: fv.field, Input: fv.input, Path: s.path}, table)
		decisions[pathKey(s.path)] = d
		switch d.kind {
		case fdUntyped, fdWait:
			if len(s.old) > 0 {
				r.countFilled(d, b, fv)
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
	cs := tok.Charset(r.stmt.Charset())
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
	rules = append(rules, r.formRule(json, cs, &kept, &ferr, func(path []string) formDecision {
		if d, ok := decisions[pathKey(path)]; ok {
			return d
		}
		return r.formLookup(b, fv, forms.Where{Key: key, Field: fv.field, Input: fv.input, Path: path}, table)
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
		return report.Counts{}, true, r.stop(r.reasonReplace(), fmt.Errorf("column %s: %w", column, ferr))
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
	return countsOf(did.counts), true, r.writeValueLike(tok, v)
}

// formRule returns the rewrite rule of the strings of a serialized or
// JSON entry value that no rule of its fields names: the empty path with
// All, so every string with its keys (JSON array indices included), each
// taking what decide gives at its keys. As fieldRules writes a field: in
// a JSON value under latin1 a name stays UTF-8 with \u escapes, and in a
// serialized one under latin1 a name in cp1252 bytes has an s: that
// counts its UTF-8 bytes (M-010 D-22).
func (r *run) formRule(json bool, cs dump.Charset, kept *keptFields, ferr *error, decide func([]string) formDecision,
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
	draw := func(old []byte, limit int) ([]byte, error) {
		cp = false
		d := decide(path)
		switch {
		case d.kind == fdUntyped || d.kind == fdWait:
			return []byte(r.gen.Filler(string(old), limit)), nil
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
// the table's forms blocks name: in the first pass of a FILE, and in the
// run on stdin as the rows come. In the first pass it also reads, in a
// table of keys whose key sets are entries, the email of each set's key
// ruled email.
type formReading struct {
	blocks           []formBlock
	keyCol, valueCol int // of a table of keys, -1 for none
	want             []bool
	vals             [][]byte
	got              []bool
	// table is the pack table; set is the block whose entry column
	// makes the key sets, as formCols.setBlock, whose emails the reading
	// keeps, or nil.
	table *packs.Table
	set   *formBlock
}

// newFormReading returns the reading of the definitions, submitter, and
// payment blocks of an INSERT of the pack table into the dump table name with
// the value columns names, or nil when the table has none.
func (r *run) newFormReading(name string, table *packs.Table, names []string) *formReading {
	fr := &formReading{keyCol: -1, valueCol: -1, want: make([]bool, len(names)), table: table}
	if k := table.Keys(); k != nil {
		fr.keyCol, fr.valueCol = indexOf(names, k.Key()), indexOf(names, k.Value())
	}
	prefix := table.Prefix(name)
	for _, f := range table.Forms() {
		b := formBlock{f: f, site: formSiteKey{r.segment, prefix, f.Reader}, form: indexOf(names, f.Form),
			entry: indexOf(names, f.Entry), user: indexOf(names, f.User), payment: indexOf(names, f.Payment),
			field: indexOf(names, f.Field), value: indexOf(names, f.Value)}
		if r.first && fr.set == nil && f.Role == packs.FormEntries && b.entry >= 0 && !b.submitter() &&
			fr.keyCol >= 0 && fr.valueCol >= 0 {
			// The block of the key sets, as formsInsert's setBlock: the
			// first pass keeps the email of each set.
			set := b
			fr.set = &set
			fr.want[b.entry], fr.want[fr.keyCol], fr.want[fr.valueCol] = true, true, true
		}
		switch {
		case f.Role == packs.FormDefinitions && b.value >= 0:
			if len(f.Keys) > 0 && fr.keyCol < 0 {
				continue
			}
		case b.submitter() && b.entry >= 0 && (b.user >= 0 || b.payment >= 0):
		default:
			continue
		}
		for _, c := range []int{b.form, b.entry, b.user, b.payment, b.field, b.value, fr.keyCol} {
			if c >= 0 && (c != fr.keyCol || len(f.Keys) > 0) {
				fr.want[c] = true
			}
		}
		fr.blocks = append(fr.blocks, b)
	}
	if len(fr.blocks) == 0 && fr.set == nil {
		return nil
	}
	fr.vals, fr.got = make([][]byte, len(names)), make([]bool, len(names))
	return fr
}

// emailKey reports whether the reading keeps the emails of the key
// sets and the rule of key is email, as a plain value.
func (fr *formReading) emailKey(table, key string) bool {
	if fr.set == nil {
		return false
	}
	kr, ok := fr.table.Keys().Rule(table, key)
	return ok && kr.Fields == nil && kr.Rule == packs.Email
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
			!fr.emailKey(r.stmt.Table, string(fr.vals[fr.keyCol])) &&
			!slices.ContainsFunc(fr.blocks, func(b formBlock) bool { return b.value == c && len(b.f.Keys) == 0 }) {
			return
		}
		fr.vals[c], fr.got[c] = bytes.Clone(tok.Decode()), true
	case tok.Type == dump.TokRowClose:
		fr.row(r)
	}
}

// row adds the definitions, the submitter, the payment's entry, and the
// email of the key set of a row.
func (fr *formReading) row(r *run) {
	val := func(c int) []byte {
		if c < 0 || !fr.got[c] {
			return nil
		}
		return fr.vals[c]
	}
	if fr.set != nil && fr.got[fr.keyCol] && fr.emailKey(r.stmt.Table, string(val(fr.keyCol))) {
		if e, ok := id(val(fr.set.entry)); ok && len(val(fr.valueCol)) > 0 {
			r.forms.site(fr.set.site).emails[e] = r.forms.digest(val(fr.valueCol))
		}
	}
	for i := range fr.blocks {
		b := &fr.blocks[i]
		site := r.forms.site(b.site)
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
		fields, err := forms.Read(b.f.Reader, forms.Definition{Key: key, Field: string(val(b.field)), Value: val(b.value)})
		if err != nil {
			// A definition that its reader cannot read gives its form no
			// field types: its entry values have no known type.
			continue
		}
		form := string(val(b.form))
		site.table.Add(form, fields)
		r.formLearned(b.site, form)
	}
}
