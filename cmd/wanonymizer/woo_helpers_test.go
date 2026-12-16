package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/testutil"
)

// wooFixture is the synthetic WooCommerce 11.3.1 shop of testdata/,
// written by hand from R-008 and R-009 in mysqldump order: the core tables
// it needs, every WooCommerce and Action Scheduler table of R-008 (but the
// fulfillment tables, which only a feature flag creates, and
// wc_email_unsubscribes, no longer created), orders in HPOS and in posts
// at once (data sync on), and a canary in every field that M-005 Scope
// replaces, empties, or turns into filler. Its people:
//
//   - user 23 (login group ada): orders 101 (billing in GB, shipping to
//     Amsterdam), 102 (billing with the lower-case cb1 2ab, a gift that
//     ships to Los Angeles under another name), and 103 (a billing name
//     other than the account's, no shipping address); her user meta,
//     customer lookup row, session with a cart, persistent cart, download
//     permission, the coupon's _used_by_email, and a pending
//     woocommerce_created_customer email whose args are over 191 bytes;
//   - user 24 (bob): order 106, paid with PayPal Standard (its Payer
//     keys), billing at a postcode a wildcard leaves no free character of,
//     shipping to a country without a postcode pattern (GH);
//   - guests: order 104 (billing at a postcode a rate names exactly) and
//     order 107 (an IPv6 address, a ZIP code, an Eircode), a guest session
//     at a postcode a rate names exactly; the refund 105 of order 101;
//   - the store's address options, with woocommerce_tax_based_on base.
const wooFixture = "woocommerce-11.3"

// The fixed values of M-005 (report D-17): every non-empty street line
// and company becomes one, and every city that no tax rate names (D-11).
// sampleCity is the city value when a rate of the shop names exampleCity.
const (
	exampleStreet  = "1 Example Street"
	exampleCompany = "Example Company"
	exampleCity    = "Example City"
	sampleCity     = "Sample City"
)

// wooValues are the original values of the fixture that hold no canary
// marker and that the run replaces: IP addresses, phone numbers, the
// postcodes that it draws again, the hashes of IPs and emails in rate
// limit keys, and card fragments. None may be in the output or a report.
var wooValues = []string{
	"192.0.2.10", "192.0.2.20", "198.51.100.7", "2001:db8:cafe::17", "198.51.100.99", "203.0.113.5",
	"+1 201-555-0142", "(310) 555-0164", "+1 613-555-0133", "+1 202-555-0110", "+1 312-555-0190",
	"(212) 555-0187", "+1 416-555-0175",
	"CB1 2AB", "cb1 2ab", "CB2 1TN", "K1A 0B1", "10001", "90012-3456", "10117", "H91 E2K3", "GA-183-8164", "1012 AB",
	"70f9add596561e9e62a198c34fb2a76c",
	"2d459f9e8eb3f880e28a2b04c5749f4802511d3ecb07d83472ce9af6c7a60ebf",
	"e006e915d063015a9ee1852d229fb0c1c71d8ed202f20d28eb5ca16013eb8949",
	"7381", "2031",
}

// wholeValue matches v not next to a letter or a digit: an IP address,
// a phone number, a postcode, or a hash, also after a _ of a key.
func wholeValue(v string) wordMatcher { return wordMatcher{v: []byte(v)} }

// wordMatcher finds v as the regexp
// (^|[^0-9A-Za-z])QuoteMeta(v)([^0-9A-Za-z]|$) does, with bytes.Index
// in place of the regexp: a pattern with no literal prefix runs its
// engine at every byte of a dump, slow under -race. For an ASCII v the
// rune next to a match is an ASCII letter or digit only when its byte
// next to v is one, so both find the same matches; a non-ASCII v uses
// the regexp.
type wordMatcher struct{ v []byte }

// Match reports whether b holds v not next to a letter or a digit.
func (m wordMatcher) Match(b []byte) bool { return m.FindIndex(b) != nil }

// FindIndex returns the start and end in b of the first v not next to a
// letter or a digit, or nil.
func (m wordMatcher) FindIndex(b []byte) []int {
	if !isASCII(m.v) {
		return regexp.MustCompile(`(^|[^0-9A-Za-z])` + regexp.QuoteMeta(string(m.v)) + `([^0-9A-Za-z]|$)`).FindIndex(b)
	}
	for from := 0; from <= len(b); {
		i := bytes.Index(b[from:], m.v)
		if i < 0 {
			return nil
		}
		start, end := from+i, from+i+len(m.v)
		if (start == 0 || !isAlnumByte(b[start-1])) && (end == len(b) || !isAlnumByte(b[end])) {
			return []int{start, end}
		}
		from = start + 1
	}
	return nil
}

func isASCII(b []byte) bool {
	for _, c := range b {
		if c >= 0x80 {
			return false
		}
	}
	return true
}

func isAlnumByte(c byte) bool {
	return '0' <= c && c <= '9' || 'A' <= c && c <= 'Z' || 'a' <= c && c <= 'z'
}

// assertNoWords fails when b holds one of the values, not next to a letter
// or a digit.
func assertNoWords(t *testing.T, what string, b []byte, values []string) {
	t.Helper()
	for _, v := range values {
		if loc := wholeValue(v).FindIndex(b); loc != nil {
			t.Errorf("%s holds the dump value %q: %q", what, v, b[max(0, loc[0]-40):min(len(b), loc[1]+40)])
		}
	}
}

// wooRun runs anonymize on dump with --report, from a FILE or on stdin,
// and returns the result and the JSON report as it is.
func wooRun(t *testing.T, dump []byte, style, input, seed string, extra ...string) (result, []byte) {
	t.Helper()
	dir := t.TempDir()
	reportFile := filepath.Join(dir, "report.json")
	args := append(append([]string{"anonymize", "--report", reportFile}, styleFlag(style)...), extra...)
	var r result
	if input == testutil.FileInput {
		r = runCLI(t, append(args, writeFile(t, dir, "shop.sql", dump)), nil, testutil.SeededReader(seed))
	} else {
		r = runCLI(t, args, bytes.NewReader(dump), testutil.SeededReader(seed))
	}
	if r.code != 0 {
		return r, nil
	}
	return r, readFile(t, reportFile)
}

// wooRows returns the decoded values of each row of table in dump, a NULL
// as "".
func wooRows(t *testing.T, dump []byte, table string) [][]string {
	t.Helper()
	var out [][]string
	for _, r := range rowCells(t, dump, table) {
		row := make([]string, len(r))
		for i, c := range r {
			if !strings.EqualFold(c.raw, "NULL") {
				row[i] = c.val
			}
		}
		out = append(out, row)
	}
	return out
}

// wooMeta returns the values of a table of keys in dump by owner and key:
// meta[owner][key], the owner at column 1, key at 2, value at 3. A key
// with two rows keeps the last.
func wooMeta(t *testing.T, dump []byte, table string) map[string]map[string]string {
	t.Helper()
	m := map[string]map[string]string{}
	for _, r := range wooRows(t, dump, table) {
		if m[r[1]] == nil {
			m[r[1]] = map[string]string{}
		}
		m[r[1]][r[2]] = r[3]
	}
	return m
}

// wooOptions returns the options of dump by name.
func wooOptions(t *testing.T, dump []byte) map[string]string {
	t.Helper()
	return keyValues(t, dump, "wp_options", 1, 2)
}

// wooRowByID returns the row of table whose first column is id.
func wooRowByID(t *testing.T, dump []byte, table, id string) []string {
	t.Helper()
	for _, r := range wooRows(t, dump, table) {
		if r[0] == id {
			return r
		}
	}
	t.Fatalf("%s has no row %s", table, id)
	return nil
}

// The columns of wp_wc_order_addresses, of wp_wc_customer_lookup, and of
// wp_wc_orders in the fixture, by position.
const (
	addrOrder, addrType, addrFirst, addrLast, addrCompany, addrA1, addrA2 = 1, 2, 3, 4, 5, 6, 7
	addrCity, addrState, addrPostcode, addrCountry, addrEmail, addrPhone  = 8, 9, 10, 11, 12, 13

	lookupUser, lookupUsername, lookupFirst, lookupLast, lookupEmail = 1, 2, 3, 4, 5
	lookupCountry, lookupPostcode, lookupCity, lookupState           = 8, 9, 10, 11
	lookupBillingPhone, lookupShippingPhone                          = 12, 13

	orderBillingEmail, orderIP, orderUserAgent, orderNote = 7, 14, 15, 16
)

// wooAddress is the part of an address that tax and shipping match on
// (R-009).
type wooAddress struct {
	Country, State, Postcode, City string
}

// filled reports whether the address has a postcode or a city: the
// addresses that the counters of M-005.AC-05 and AC-07 count.
func (a wooAddress) filled() bool { return a.Postcode != "" || a.City != "" }

// wooAddresses returns every billing, shipping, customer, and store
// address of dump by where it sits:
//
//	hpos <order> <billing|shipping>     a row of wp_wc_order_addresses
//	legacy <order> <billing|shipping>   the _billing_* or _shipping_* keys of an order post
//	user <id> <billing|shipping>        the billing_* or shipping_* user meta
//	lookup <customer_id>                a row of wp_wc_customer_lookup
//	session <key> <billing|shipping>    the customer inside a session
//	store                               the store's address options
//
// Each address of the dump is one entry, also one whose fields are empty.
func wooAddresses(t *testing.T, dump []byte) map[string]wooAddress {
	t.Helper()
	out := map[string]wooAddress{}
	for _, r := range wooRows(t, dump, "wp_wc_order_addresses") {
		out["hpos "+r[addrOrder]+" "+r[addrType]] = wooAddress{r[addrCountry], r[addrState], r[addrPostcode], r[addrCity]}
	}
	fromMeta := func(prefix, owner string, m map[string]string, field string) {
		for _, kind := range []string{"billing", "shipping"} {
			if _, ok := m[field+kind+"_country"]; !ok {
				continue
			}
			p := field + kind + "_"
			out[prefix+" "+owner+" "+kind] = wooAddress{m[p+"country"], m[p+"state"], m[p+"postcode"], m[p+"city"]}
		}
	}
	for post, m := range wooMeta(t, dump, "wp_postmeta") {
		fromMeta("legacy", post, m, "_")
	}
	for user, m := range wooMeta(t, dump, "wp_usermeta") {
		fromMeta("user", user, m, "")
	}
	for _, r := range wooRows(t, dump, "wp_wc_customer_lookup") {
		out["lookup "+r[0]] = wooAddress{r[lookupCountry], r[lookupState], r[lookupPostcode], r[lookupCity]}
	}
	for _, r := range wooRows(t, dump, "wp_woocommerce_sessions") {
		fromMeta("session", r[1], sessionCustomer(t, r[2]), "")
	}
	opts := wooOptions(t, dump)
	country, state, _ := strings.Cut(opts["woocommerce_default_country"], ":")
	out["store"] = wooAddress{country, state, opts["woocommerce_store_postcode"], opts["woocommerce_store_city"]}
	return out
}

// sessionCustomer returns the string fields of the customer inside a
// session value: a serialized array whose "customer" is a serialized
// array of its own (R-008).
func sessionCustomer(t *testing.T, value string) map[string]string {
	t.Helper()
	outer := mustPHP(t, "a session value", value)
	inner, ok := outer.get("customer")
	if !ok || inner.kind != 's' {
		t.Fatalf("a session value has no customer string: %q", value)
	}
	customer := mustPHP(t, "a session customer", inner.str)
	m := map[string]string{}
	for i, k := range customer.keys {
		if v := customer.vals[i]; v.kind == 's' {
			m[k.str] = v.str
		}
	}
	return m
}

// phpValue is a value that PHP's unserialize() reads: kind is one of
// N b i d s a O; an array or object holds its keys and values in order.
type phpValue struct {
	kind  byte
	str   string // a string's bytes, an object's class, a scalar's text
	keys  []phpValue
	vals  []phpValue
	start int // where the value starts in its text
}

// get returns the value of the string key k of an array.
func (v phpValue) get(k string) (phpValue, bool) {
	for i, key := range v.keys {
		if key.kind == 's' && key.str == k {
			return v.vals[i], true
		}
	}
	return phpValue{}, false
}

// mustPHP reads text whole as PHP's unserialize() does, with each s:
// length the byte count of its string, and fails the test when it does
// not read.
func mustPHP(t *testing.T, what, text string) phpValue {
	t.Helper()
	v, err := readPHP(text)
	if err != nil {
		t.Fatalf("%s does not read as PHP reads it (%v): %q", what, err, text)
	}
	return v
}

// readPHP reads text whole as PHP's unserialize() does.
func readPHP(text string) (phpValue, error) {
	p := &phpReader{s: text}
	v, err := p.value()
	if err == nil && p.i != len(p.s) {
		err = fmt.Errorf("data after the end at byte %d", p.i)
	}
	return v, err
}

type phpReader struct {
	s string
	i int
}

func (p *phpReader) upTo(c byte) (string, error) {
	j := strings.IndexByte(p.s[p.i:], c)
	if j < 0 {
		return "", fmt.Errorf("no %q after byte %d", c, p.i)
	}
	v := p.s[p.i : p.i+j]
	p.i += j + 1
	return v, nil
}

func (p *phpReader) count() (int, error) {
	v, err := p.upTo(':')
	if err != nil {
		return 0, err
	}
	n, err := strconv.Atoi(v)
	if err != nil || n < 0 {
		return 0, fmt.Errorf("a bad count %q at byte %d", v, p.i)
	}
	return n, nil
}

// quoted reads "..." of n bytes.
func (p *phpReader) quoted(n int) (string, error) {
	if p.i+n+2 > len(p.s) || p.s[p.i] != '"' || p.s[p.i+1+n] != '"' {
		return "", fmt.Errorf("a string of %d bytes at byte %d does not end there", n, p.i)
	}
	v := p.s[p.i+1 : p.i+1+n]
	p.i += n + 2
	return v, nil
}

func (p *phpReader) expect(c byte) error {
	if p.i >= len(p.s) || p.s[p.i] != c {
		return fmt.Errorf("want %q at byte %d", c, p.i)
	}
	p.i++
	return nil
}

func (p *phpReader) value() (phpValue, error) {
	v := phpValue{start: p.i}
	if p.i+2 > len(p.s) {
		return v, fmt.Errorf("cut at byte %d", p.i)
	}
	v.kind = p.s[p.i]
	if v.kind == 'N' {
		p.i++
		return v, p.expect(';')
	}
	p.i++
	if err := p.expect(':'); err != nil {
		return v, err
	}
	var err error
	switch v.kind {
	case 'b', 'i', 'd':
		v.str, err = p.upTo(';')
		return v, err
	case 's':
		n, err := p.count()
		if err != nil {
			return v, err
		}
		if v.str, err = p.quoted(n); err != nil {
			return v, err
		}
		return v, p.expect(';')
	case 'a', 'O':
		if v.kind == 'O' {
			n, err := p.count()
			if err != nil {
				return v, err
			}
			if v.str, err = p.quoted(n); err != nil {
				return v, err
			}
			if err := p.expect(':'); err != nil {
				return v, err
			}
		}
		n, err := p.count()
		if err != nil {
			return v, err
		}
		if err := p.expect('{'); err != nil {
			return v, err
		}
		for range n {
			k, err := p.value()
			if err != nil {
				return v, err
			}
			if k.kind != 'i' && k.kind != 's' {
				return v, fmt.Errorf("a key that is not an integer or a string at byte %d", k.start)
			}
			val, err := p.value()
			if err != nil {
				return v, err
			}
			v.keys, v.vals = append(v.keys, k), append(v.vals, val)
		}
		return v, p.expect('}')
	}
	return v, fmt.Errorf("an unknown token %q at byte %d", v.kind, v.start)
}

// reSerializedArray is a string that WordPress reads as a serialized
// array: a value inside a value (double serialization).
var reSerializedArray = regexp.MustCompile(`(?s)^a:[0-9]+:\{.*\}$`)

// comparePHP walks in and out, two serialized values, at path: they must
// have the same structure, kinds, keys, and scalars, and the same
// strings but at the paths that changed allows (a path is the keys from
// the top, joined by /; a string that holds a serialized array is
// walked as that array, at the same path). It returns each difference.
func comparePHP(in, out phpValue, path string, changed func(path string) bool) []string {
	at := path
	if at == "" {
		at = "(top)"
	}
	if in.kind != out.kind {
		return []string{fmt.Sprintf("%s: a %c became a %c", at, in.kind, out.kind)}
	}
	switch in.kind {
	case 's':
		if reSerializedArray.MatchString(in.str) {
			iv, err1 := readPHP(in.str)
			ov, err2 := readPHP(out.str)
			if err1 == nil {
				if err2 != nil {
					return []string{fmt.Sprintf("%s: the serialized string inside does not read (%v)", at, err2)}
				}
				return comparePHP(iv, ov, path, changed)
			}
		}
		if in.str != out.str && !changed(path) {
			return []string{fmt.Sprintf("%s: %q became %q, but no rule or detector changes it", at, in.str, out.str)}
		}
		return nil
	case 'a', 'O':
		if in.str != out.str || len(in.keys) != len(out.keys) {
			return []string{fmt.Sprintf("%s: %d members became %d", at, len(in.keys), len(out.keys))}
		}
		var diffs []string
		for i := range in.keys {
			if in.keys[i].kind != out.keys[i].kind || in.keys[i].str != out.keys[i].str {
				diffs = append(diffs, fmt.Sprintf("%s: key %q became %q", at, in.keys[i].str, out.keys[i].str))
				continue
			}
			sub := in.keys[i].str
			if path != "" {
				sub = path + "/" + sub
			}
			diffs = append(diffs, comparePHP(in.vals[i], out.vals[i], sub, changed)...)
		}
		return diffs
	}
	if in.str != out.str {
		return []string{fmt.Sprintf("%s: %c:%s became %c:%s", at, in.kind, in.str, out.kind, out.str)}
	}
	return nil
}

// jsonLeaf is one token of a JSON text in order: a { [ } ] at a path, an
// object's key, or a value.
type jsonLeaf struct {
	path string
	tok  any
	key  bool
}

// jsonLeaves reads text as one JSON value and returns its tokens in order,
// each value with its path (object keys and array indexes from the top,
// joined by /).
func jsonLeaves(text string) ([]jsonLeaf, error) {
	dec := json.NewDecoder(strings.NewReader(text))
	dec.UseNumber()
	var out []jsonLeaf
	var walk func(path string) error
	walk = func(path string) error {
		tok, err := dec.Token()
		if err != nil {
			return err
		}
		out = append(out, jsonLeaf{path: path, tok: tok})
		d, ok := tok.(json.Delim)
		if !ok {
			return nil
		}
		join := func(k string) string {
			if path == "" {
				return k
			}
			return path + "/" + k
		}
		for i := 0; dec.More(); i++ {
			sub := join(strconv.Itoa(i))
			if d == '{' {
				k, err := dec.Token()
				if err != nil {
					return err
				}
				out = append(out, jsonLeaf{path: path, tok: k, key: true})
				sub = join(k.(string))
			}
			if err := walk(sub); err != nil {
				return err
			}
		}
		end, err := dec.Token()
		if err != nil {
			return err
		}
		out = append(out, jsonLeaf{path: path, tok: end})
		return nil
	}
	if err := walk(""); err != nil {
		return nil, err
	}
	if _, err := dec.Token(); err == nil {
		return nil, fmt.Errorf("more than one JSON value")
	}
	return out, nil
}

// compareJSON compares two JSON texts as comparePHP compares serialized
// values: the same tokens in the same order, but strings at the paths
// that changed allows.
func compareJSON(in, out string, changed func(path string) bool) []string {
	il, err := jsonLeaves(in)
	if err != nil {
		return []string{fmt.Sprintf("the input is not JSON: %v", err)}
	}
	ol, err := jsonLeaves(out)
	if err != nil {
		return []string{fmt.Sprintf("the output is not JSON (%v): %q", err, out)}
	}
	if len(il) != len(ol) {
		return []string{fmt.Sprintf("%d tokens became %d: %q", len(il), len(ol), out)}
	}
	var diffs []string
	for i := range il {
		a, b := il[i], ol[i]
		if a.path != b.path || a.key != b.key {
			return append(diffs, fmt.Sprintf("token %d at %q became one at %q", i, a.path, b.path))
		}
		if a.tok == b.tok {
			continue
		}
		_, as := a.tok.(string)
		_, bs := b.tok.(string)
		if as && bs && !a.key && changed(a.path) {
			continue
		}
		diffs = append(diffs, fmt.Sprintf("%s: %v became %v, but no rule or detector changes it", a.path, a.tok, b.tok))
	}
	return diffs
}

// pathsIn returns a func that allows the given paths.
func pathsIn(paths ...string) func(string) bool {
	set := map[string]bool{}
	for _, p := range paths {
		set[p] = true
	}
	return func(p string) bool { return set[p] }
}

// phpLeaves adds each string of v to leaves by its path, as comparePHP
// walks them: a string that holds a serialized array is walked as that
// array.
func phpLeaves(v phpValue, path string, leaves map[string]string) {
	switch v.kind {
	case 's':
		if reSerializedArray.MatchString(v.str) {
			if inner, err := readPHP(v.str); err == nil {
				phpLeaves(inner, path, leaves)
				return
			}
		}
		leaves[path] = v.str
	case 'a', 'O':
		for i, k := range v.keys {
			sub := k.str
			if path != "" {
				sub = path + "/" + sub
			}
			phpLeaves(v.vals[i], sub, leaves)
		}
	}
}

// jsonStrings returns the string values of a JSON text by path.
func jsonStrings(t *testing.T, text string) map[string]string {
	t.Helper()
	ls, err := jsonLeaves(text)
	if err != nil {
		t.Fatalf("not JSON (%v): %q", err, text)
	}
	out := map[string]string{}
	for _, l := range ls {
		if s, ok := l.tok.(string); ok && !l.key {
			out[l.path] = s
		}
	}
	return out
}

// Where a rule leaves a value inside a serialized or JSON value (AC-06):
// replaced (a value of the rule's kind, never empty for a non-empty
// original; a postcode or city that a rule names stays) or emptied.
const (
	ruleReplaced = "replaced"
	ruleEmptied  = "emptied"
)

// checkRuled checks the strings of out at the paths of ruled against
// their rule: an emptied one is empty, a replaced one is not empty when
// its original in in is not.
func checkRuled(t *testing.T, what string, in, out map[string]string, ruled map[string]string) {
	t.Helper()
	for _, path := range sortedKeys(ruled) {
		before, ok1 := in[path]
		after, ok2 := out[path]
		switch {
		case !ok1 || !ok2:
			t.Errorf("%s: no string at %s", what, path)
		case ruled[path] == ruleEmptied && after != "":
			t.Errorf("%s: %s is %q, want it emptied", what, path, after)
		case ruled[path] == ruleReplaced && before != "" && after == "":
			t.Errorf("%s: %s is empty, want its rule's replacement of %q", what, path, before)
		}
	}
}

// pathsOf returns the paths of ruled.
func pathsOf(ruled map[string]string) []string { return sortedKeys(ruled) }

// sortedKeys returns the keys of m in order.
func sortedKeys[V any](m map[string]V) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}

// insertOf returns the INSERT statement of table in dump, as its bytes.
func insertOf(t *testing.T, dump []byte, table string) []byte {
	t.Helper()
	start := bytes.Index(dump, []byte("INSERT INTO `"+table+"` VALUES "))
	if start < 0 {
		t.Fatalf("the dump has no INSERT into %s", table)
	}
	end := bytes.Index(dump[start:], []byte(");\n"))
	if end < 0 {
		t.Fatalf("the INSERT into %s does not end", table)
	}
	return dump[start : start+end+3]
}

// withoutInserts returns dump with the INSERT statements of tables taken
// out: their tables stay, empty.
func withoutInserts(t *testing.T, dump []byte, tables ...string) []byte {
	t.Helper()
	out := dump
	for _, table := range tables {
		out = bytes.Replace(out, insertOf(t, out, table), nil, 1)
	}
	return out
}

// createTableOf returns the CREATE TABLE statement of table in dump.
func createTableOf(t *testing.T, dump []byte, table string) string {
	t.Helper()
	start := bytes.Index(dump, []byte("CREATE TABLE `"+table+"` ("))
	if start < 0 {
		t.Fatalf("the dump has no CREATE TABLE of %s", table)
	}
	end := bytes.Index(dump[start:], []byte(";\n"))
	return string(dump[start : start+end+2])
}

// reportLines returns the lines of a text report that hold each of parts,
// in any case.
func reportLines(stderr []byte, parts ...string) []string {
	var out []string
	for _, l := range strings.Split(string(stderr), "\n") {
		ok := true
		for _, p := range parts {
			ok = ok && strings.Contains(strings.ToLower(l), strings.ToLower(p))
		}
		if ok {
			out = append(out, l)
		}
	}
	return out
}
