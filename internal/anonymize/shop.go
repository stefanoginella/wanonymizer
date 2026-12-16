package anonymize

import (
	"slices"
	"strconv"
	"strings"

	"github.com/stefanoginella/wanonymizer/internal/dump"
	"github.com/stefanoginella/wanonymizer/internal/pseudo"
	"github.com/stefanoginella/wanonymizer/internal/rewrite"
	"github.com/stefanoginella/wanonymizer/internal/wcloc"
	"github.com/stefanoginella/wanonymizer/packs"
)

// shop is what the run knows of a shop's rules and orders (M-005): the
// location rows of the tables with a locations key, read per site as one
// wcloc.Rules (D-26); each order's customer, from a customer column or
// key (D-20); and each user's original account name, from the first_name
// and last_name keys of a table of keys with a user column, so that a
// billing or shipping name equal to it takes the customer's new name
// (D-05). On a FILE the first pass reads all of it before the run; on
// stdin the run reads the location rows as they come, and no order or
// name (D-02).
//
// It holds the location rows, about 16 B per order, and the two names of
// each user: the IDs are numbers, which the run keeps as they are, and a
// name is held only to compare it, never written.
type shop struct {
	// sites: per database (the USE statements before) and per table
	// prefix of the locations tables, the location rules of that site
	// (report D-27): the rows of two sites or databases never join, and
	// an address matches only its own site's rules.
	sites map[int]map[string]*site
	// complete: the first pass read every location row of the dump, so
	// no address of the run comes before them.
	complete bool
	// waiting: on stdin, per site, the addresses counted since the last
	// location rows of the site, or since the start (D-44). Once rows of
	// the site come, they were replaced before the rules; at the end of
	// the run, those of a site that got no more rows were not.
	waiting map[siteKey]int
	// links: per database and per table prefix, the customer user ID of
	// each order ID.
	links map[int]map[string]map[uint64]uint64
	// names: per database and per prefix of the table of keys, the
	// original account name of each user ID.
	names map[int]map[string]map[uint64]accountName
}

// site is the location rules of one site of the dump: the rows of its
// locations tables read so far.
type site struct {
	rules wcloc.Rules
}

// siteKey names a site: its database (the USE statements before) and
// the table prefix of its tables.
type siteKey struct {
	seg    int
	prefix string
}

// longestPrefix returns the value of m whose key is the longest that
// prefix starts with, the first by key of two of one length, as a table
// takes the people of its users table (linkOf), and false when none is:
// the account names of a table of keys (namesOf).
func longestPrefix[V any](m map[string]V, prefix string) (V, bool) {
	best, found := "", false
	for p := range m {
		if strings.HasPrefix(prefix, p) && (!found || len(p) > len(best) || len(p) == len(best) && p < best) {
			best, found = p, true
		}
	}
	return m[best], found
}

// siteOf returns the site whose rules an address of a table of prefix
// in database seg matches: the site of that very prefix (wp_2_postmeta
// takes wp_2_'s rules, the network's wp_usermeta wp_'s), or nil when the
// run has read no rule of one. A site's rules are its own: a prefix
// without location rows matches no rule, never those of a shorter
// prefix that it starts with (F-39).
func (s *shop) siteOf(seg int, prefix string) *site {
	return s.sites[seg][prefix]
}

// wait notes an address of the site k, counted on stdin: whether it was
// replaced before the rules is told when rows of the site come, or not
// at all (rowsCome). On a FILE the first pass read every rule, so no
// address waits.
func (s *shop) wait(k siteKey) {
	if !s.complete {
		s.waiting[k]++
	}
}

// rowsCome returns the addresses of the site k that wait, now that an
// INSERT of one of its locations tables begins on stdin: they were
// replaced before the rules, as rules of their site come after them
// (D-02, D-44). An address whose site gets no more location rows, an
// empty locations table's included, is never returned.
func (s *shop) rowsCome(k siteKey) int {
	n := s.waiting[k]
	delete(s.waiting, k)
	return n
}

// siteFor returns the site of the locations tables of prefix in database
// seg, made empty at its first use.
func (s *shop) siteFor(seg int, prefix string) *site {
	byPrefix := s.sites[seg]
	if byPrefix == nil {
		byPrefix = map[string]*site{}
		s.sites[seg] = byPrefix
	}
	st := byPrefix[prefix]
	if st == nil {
		st = &site{}
		byPrefix[prefix] = st
	}
	return st
}

// accountName is a user's original first_name and last_name.
type accountName struct{ first, last string }

// The keys of a user's account name in a table of keys with a user
// column (usermeta): WordPress's profile fields, which a pack rules
// first-name and last-name (M-005 plan: the first pass reads each
// user's original first_name and last_name).
const (
	keyFirstName = "first_name"
	keyLastName  = "last_name"
)

func newShop() *shop {
	return &shop{
		sites:   map[int]map[string]*site{},
		waiting: map[siteKey]int{},
		links:   map[int]map[string]map[uint64]uint64{},
		names:   map[int]map[string]map[uint64]accountName{},
	}
}

// link records that order is an order of the customer user ID, in the
// tables of prefix of database seg. A value that is not a number, and a
// customer 0 (a guest), are no link.
func (s *shop) link(seg int, prefix string, order, customer []byte) {
	o, ok1 := id(order)
	c, ok2 := id(customer)
	if !ok1 || !ok2 || c == 0 {
		return
	}
	byPrefix := s.links[seg]
	if byPrefix == nil {
		byPrefix = map[string]map[uint64]uint64{}
		s.links[seg] = byPrefix
	}
	m := byPrefix[prefix]
	if m == nil {
		m = map[uint64]uint64{}
		byPrefix[prefix] = m
	}
	m[o] = c
}

// name records the original first or last name of the user ID, in the
// table of keys of prefix of database seg.
func (s *shop) name(seg int, prefix string, user []byte, last bool, value []byte) {
	u, ok := id(user)
	if !ok {
		return
	}
	byPrefix := s.names[seg]
	if byPrefix == nil {
		byPrefix = map[string]map[uint64]accountName{}
		s.names[seg] = byPrefix
	}
	m := byPrefix[prefix]
	if m == nil {
		m = map[uint64]accountName{}
		byPrefix[prefix] = m
	}
	n := m[u]
	if last {
		n.last = string(value)
	} else {
		n.first = string(value)
	}
	m[u] = n
}

// namesOf returns the account names of the table of keys of database seg
// whose prefix is the longest that prefix starts with, as a table takes
// the people of its users table (linkOf), or nil when none is.
func (s *shop) namesOf(seg int, prefix string) map[uint64]accountName {
	m, _ := longestPrefix(s.names[seg], prefix)
	return m
}

// addLocation adds a row of a locations table of prefix of database seg
// to the rules of its site: vals holds the decoded values of the key's
// columns by their role's names.
func (s *shop) addLocation(seg int, prefix string, l *packs.Locations, vals map[string]string) {
	rules := &s.siteFor(seg, prefix).rules
	switch l.Role {
	case packs.TaxRate:
		rules.AddTaxRate(vals[l.ID], vals[l.Country], vals[l.State])
	case packs.TaxRateLocation:
		rules.AddTaxRateLocation(vals[l.ID], vals[l.Code], vals[l.Type])
	case packs.ZoneLocation:
		rules.AddZoneLocation(vals[l.ID], vals[l.Code], vals[l.Type])
	}
}

// id returns the decimal ID of a value, and false for any other value.
func id(v []byte) (uint64, bool) {
	if len(v) == 0 {
		return 0, false
	}
	n, err := strconv.ParseUint(string(v), 10, 64)
	return n, err == nil
}

// customer is the customer of a row's order (D-05): the new names of the
// user, when the first pass kept them, and the original account name.
type customer struct {
	person    pseudo.Person
	hasPerson bool
	name      accountName
}

// readValueUser returns the user whom v, a decoded serialized or JSON
// value whose rules are kr, names by its ruled login, else by its ruled
// email (M-005 D-35): a first or last name of v equal to that user's
// original account name takes the user's new name, as in the queued
// email of a created customer, and a full name equal to the account's
// first and last name joined by a space takes the user's new display
// name, as in a Stripe event's billing name (M-007). It returns nil when
// kr rules no first, last, or full name, or no login or email, when
// there was no first pass, or when no user of the table's users table
// has that login or email.
func (r *run) readValueUser(v []byte, kr packs.KeyRule) *customer {
	if r.users == nil || !slices.ContainsFunc(kr.Fields, func(f packs.Field) bool {
		return f.Rule == packs.FirstName || f.Rule == packs.LastName || f.Rule == packs.Name || f.Rule == packs.NameOrEmail || f.Rule == packs.SenderName ||
			f.Rule == packs.NameAndEmail
	}) {
		return nil
	}
	var login, email string
	var rules []rewrite.Rule
	for _, f := range kr.Fields {
		var to *string
		switch f.Rule {
		case packs.Login:
			to = &login
		case packs.Email:
			to = &email
		default:
			continue
		}
		rules = append(rules, rewrite.Rule{Path: f.Path, Replace: func(old []byte) []byte {
			if *to == "" {
				*to = string(old)
			}
			return old
		}})
	}
	if len(rules) == 0 {
		return nil
	}
	var err error
	if kr.JSON {
		_, err = rewrite.RewriteJSON(v, rules)
	} else {
		_, err = rewrite.Rewrite(v, rules)
	}
	prefix := r.table.Prefix(r.stmt.Table)
	p := r.linkOf(prefix)
	if err != nil || p == nil {
		return nil
	}
	uid, ok := p.byLogin[login]
	if !ok || login == "" {
		uid, ok = p.byEmail[packs.LowerASCII(email)]
		ok = ok && email != ""
	}
	if !ok {
		return nil
	}
	c := &customer{}
	c.person, c.hasPerson = p.byID[uid]
	if n, ok := id([]byte(uid)); ok {
		c.name = r.shop.namesOf(r.segment, prefix)[n]
	}
	return c
}

// orderLink is what the current INSERT of a table with an order column
// reads its customers from: the links and the account names of its
// prefix, and the people of its users table.
type orderLink struct {
	links  map[uint64]uint64
	names  map[uint64]accountName
	people *people
}

// customerOf returns the customer of the order ID of the current row, or
// nil when the order has no customer whose account name the first pass
// read.
func (l *orderLink) customerOf(order []byte) *customer {
	o, ok := id(order)
	if !ok {
		return nil
	}
	c, ok := l.links[o]
	if !ok {
		return nil
	}
	name, ok := l.names[c]
	if !ok {
		return nil
	}
	out := &customer{name: name}
	if l.people != nil {
		out.person, out.hasPerson = l.people.byID[strconv.FormatUint(c, 10)]
	}
	return out
}

// reading is what the run reads from the rows of the current INSERT
// without rewriting them: in the first pass, the rows of a locations
// table, of a table with a customer column or key, and of a table of
// keys with a user's account name; in the run on stdin, the rows of a
// locations table, which it keeps as they are (D-26).
type reading struct {
	table  *packs.Table
	prefix string
	// The positions of the columns that the rows give, -1 for none.
	orderCol, customerCol, userCol, keyCol, valueCol int
	// locCols are the positions of the locations key's columns, by name.
	locCols map[string]int
	vals    [][]byte // by position, the values of the current row
	got     []bool
}

// newReading returns what the run reads from the rows of an INSERT of
// table into the dump table name with the value columns names, or nil
// when it reads nothing: locations rows always, the links and the
// account names only when withLinks.
func newReading(table *packs.Table, name string, names []string, withLinks bool) *reading {
	at := func(column string) int {
		if column == "" {
			return -1
		}
		for i, n := range names {
			if strings.ToLower(n) == column {
				return i
			}
		}
		return -1
	}
	rd := &reading{table: table, prefix: table.Prefix(name), orderCol: -1, customerCol: -1, userCol: -1, keyCol: -1, valueCol: -1}
	want := false
	if l := table.Locations(); l != nil {
		rd.locCols = map[string]int{}
		for _, c := range []string{l.ID, l.Country, l.State, l.Code, l.Type} {
			if c != "" {
				rd.locCols[c] = at(c)
			}
		}
		want = true
	}
	if withLinks {
		keys := table.Keys()
		switch {
		case table.Customer() != "":
			rd.orderCol, rd.customerCol = at(table.Order()), at(table.Customer())
			want = rd.orderCol >= 0 && rd.customerCol >= 0
		case keys != nil && keys.Customer() != "" && table.Order() != "":
			rd.orderCol, rd.keyCol, rd.valueCol = at(table.Order()), at(keys.Key()), at(keys.Value())
			want = rd.orderCol >= 0 && rd.keyCol >= 0 && rd.valueCol >= 0
		case keys != nil && table.User() != "" && accountKeys(table):
			rd.userCol, rd.keyCol, rd.valueCol = at(table.User()), at(keys.Key()), at(keys.Value())
			want = rd.userCol >= 0 && rd.keyCol >= 0 && rd.valueCol >= 0
		}
	}
	if !want {
		return nil
	}
	rd.vals, rd.got = make([][]byte, len(names)), make([]bool, len(names))
	return rd
}

// accountKeys reports whether a table of keys rules the account-name
// keys first-name and last-name.
func accountKeys(table *packs.Table) bool {
	f, okF := table.Keys().Rule("", keyFirstName)
	l, okL := table.Keys().Rule("", keyLastName)
	return okF && f.Rule == packs.FirstName || okL && l.Rule == packs.LastName
}

// accountKey returns whether key is an account-name key of the table,
// and whether it is the last name.
func (rd *reading) accountKey(key []byte) (ok, last bool) {
	k := packs.LowerASCII(string(key))
	switch k {
	case keyFirstName, keyLastName:
	default:
		return false, false
	}
	r, found := rd.table.Keys().Rule("", k)
	switch {
	case !found:
		return false, false
	case k == keyFirstName:
		return r.Rule == packs.FirstName, false
	}
	return r.Rule == packs.LastName, true
}

// wants reports whether the value at position c, never negative, is
// read, given the values of the row so far: a table of keys reads its
// value column only in a row whose key it reads, once that key is known.
func (rd *reading) wants(c int) bool {
	switch c {
	case rd.orderCol, rd.customerCol, rd.userCol, rd.keyCol:
		return true
	case rd.valueCol:
		return rd.keyCol < 0 || !rd.got[rd.keyCol] || rd.keyFits(rd.vals[rd.keyCol])
	}
	for _, at := range rd.locCols {
		if at == c {
			return true
		}
	}
	return false
}

// keyFits reports whether the run reads the value of a row with key.
func (rd *reading) keyFits(key []byte) bool {
	if rd.table.Customer() == "" && rd.table.Order() != "" && rd.table.Keys().Customer() != "" {
		return packs.LowerASCII(string(key)) == rd.table.Keys().Customer()
	}
	ok, _ := rd.accountKey(key)
	return ok
}

// token reads a token of a row of the current INSERT, and adds what the
// row gives to s at its end, in database seg.
func (rd *reading) token(tok dump.Token, s *shop, seg int) {
	switch {
	case tok.Type == dump.TokRowOpen:
		clear(rd.got)
		clear(rd.vals)
	case tok.Column >= 0 && tok.Column < len(rd.vals):
		if rd.wants(tok.Column) {
			rd.vals[tok.Column], rd.got[tok.Column] = tok.Decode(), true
		}
	case tok.Type == dump.TokRowClose:
		rd.row(s, seg)
	}
}

// row adds the values of a row to s.
func (rd *reading) row(s *shop, seg int) {
	val := func(c int) []byte {
		if c < 0 {
			return nil
		}
		return rd.vals[c]
	}
	if l := rd.table.Locations(); l != nil {
		vals := make(map[string]string, len(rd.locCols))
		for c, at := range rd.locCols {
			vals[c] = string(val(at))
		}
		s.addLocation(seg, rd.prefix, l, vals)
		return
	}
	switch {
	case rd.customerCol >= 0:
		s.link(seg, rd.prefix, val(rd.orderCol), val(rd.customerCol))
	case rd.orderCol >= 0:
		if rd.got[rd.keyCol] && rd.keyFits(val(rd.keyCol)) {
			s.link(seg, rd.prefix, val(rd.orderCol), val(rd.valueCol))
		}
	case rd.userCol >= 0:
		if ok, last := rd.accountKey(val(rd.keyCol)); ok && rd.got[rd.keyCol] {
			s.name(seg, rd.prefix, val(rd.userCol), last, val(rd.valueCol))
		}
	}
}
