package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/dump"
	"github.com/stefanoginella/wanonymizer/internal/testutil"
)

// The differences that M-005.AC-09 (D-28, D-44) allows between a run
// with the built-in packs and the M-009 base of M-010.AC-06 and the core
// report of M-004.AC-07, and nothing more: the billing_* user meta keys
// that the WooCommerce pack rules (spec Scope), checked by their kind in
// the dump (wooUserMetaKinds; billing_phone in the default mode is the
// base's own sweep value, D-44) and moved from the keys without a rule
// to the rewritten rows in the report, with their sweep counts;
// post_excerpt of a posts table, which the pack replaces in a shop_order
// (D-06), in the replaced class of the report (the base fixtures and
// mixes hold no shop_order, so no excerpt value may change); since
// M-008.AC-06 (D-19), post_content of a posts table, which the WPForms pack
// replaces inside a form post's JSON and the Contact Form 7 and Flamingo
// packs replace in their posts (spec Scope), moved from the emptied
// class (the core pack's privacy requests) to the replaced class of the
// report, as a column is classed by every rule that can change it, the
// strongest first (M-003 F-06; the base fixtures and mixes hold no form
// post, so no content value may change); since M-008.AC-06 (D-20),
// post_name of a posts table, which the Contact Form 7 pack makes again
// from a Flamingo contact's replaced email (D-03), moved from the kept
// to the replaced class of the report, by the same rule (the base
// fixtures and mixes hold no Flamingo contact, so no slug value may
// change); the line of
// the addresses kept by a rule (AC-05; the base dumps hold no tax or
// shipping table, so no stdin advice, D-44); and the not-checked line
// that names the packs with rules (wooBaseReport), which M-007.AC-06
// (superseding M-005.AC-09) changes: the line of the run, the one line
// that names every built-in pack, the five extension packs among them
// (packsLineError), takes the place of the base's; since M-008.AC-06 the
// five form packs are among them too. The base dumps hold no row of an
// extension, so no line on the kept gateway IDs and dates, and no form
// entry, so no count of form values.

// baseLineOtherTables is the base's not-checked line on the tables with
// rules.
const baseLineOtherTables = "Only the tables of the core pack have rules: every other table, " +
	"the tables of plugins and themes included, is a table without a rule."

// gotPacksLine returns the not-checked line on the packs with rules of
// got, a text report (text true) or a --report JSON of a run, and fails
// the test unless got holds one such line and it names every built-in
// pack (M-007.AC-06, M-008.AC-06); a line that names fewer still takes the base's
// place, so that the compare goes on to the rest of the report.
func gotPacksLine(t *testing.T, what string, got []byte, text bool) string {
	t.Helper()
	var lines []string
	if text {
		for _, l := range strings.Split(string(got), "\n") {
			if s, ok := strings.CutPrefix(l, "  - "); ok && isPacksLine(s) {
				lines = append(lines, s)
			}
		}
	} else {
		for _, l := range decodeReport(t, got).NotChecked {
			if isPacksLine(l) {
				lines = append(lines, l)
			}
		}
	}
	if len(lines) != 1 {
		t.Fatalf("%s: %d not-checked lines on the packs with rules, want 1: %q", what, len(lines), lines)
	}
	if why := packsLineError(lines[0], false); why != "" {
		t.Errorf("%s: the not-checked line %q does not name every built-in pack: %s", what, lines[0], why)
	}
	return lines[0]
}

// wooLineAddrKept is the address line of the report on the addresses
// whose postcode or city a tax or shipping rule kept (AC-05; D-12). The
// line of the addresses replaced before the rules were read, with the
// advice of a FILE (AC-07), is only for a dump whose location rows come
// after its addresses; the base dumps hold no tax or shipping table, so
// it is not in their reports, on stdin too (D-44, F-09).
const wooLineAddrKept = "addresses whose postcode or city a tax or shipping rule kept: "

// wooFixedCity is the fixed city of D-11 and report D-17: Example City,
// as no tax rate of the base fixtures and mixes names it (they hold no
// tax rates, so no Sample City).
const wooFixedCity = "Example City"

// The kinds of the replacement of a billing_* user meta key that the
// base dumps hold: the user's new first or last name (D-05), the run's
// email replacement, the phone replacement of the sweep, the fixed city.
const (
	wooKindFirst = "first_name"
	wooKindLast  = "last_name"
	wooKindEmail = "email"
	wooKindPhone = "phone"
	wooKindCity  = "city"
)

// wooUserMetaKinds are the billing_* user meta keys of the generator
// dumps, which the WooCommerce pack rules, by the kind of their
// replacement; the base swept them (default) or removed them (--strict)
// as keys without a rule.
var wooUserMetaKinds = map[string]string{
	"billing_first_name": wooKindFirst,
	"billing_last_name":  wooKindLast,
	"billing_email":      wooKindEmail,
	"billing_phone":      wooKindPhone,
	"billing_city":       wooKindCity,
}

// The row layouts of the usermeta and users tables of WordPress, for an
// INSERT without a column list.
var (
	usermetaLayout = []string{"umeta_id", "user_id", "meta_key", "meta_value"}
	usersLayout    = []string{"ID", "user_login", "user_pass", "user_nicename", "user_email", "user_url",
		"user_registered", "user_activation_key", "user_status", "display_name"}
	// wpPostsColumns are the columns of posts in their order (WordPress
	// 7.1 schema.php), the order of the report's class lists.
	wpPostsColumns = []string{"ID", "post_author", "post_date", "post_date_gmt", "post_content", "post_title",
		"post_excerpt", "post_status", "comment_status", "ping_status", "post_password", "post_name", "to_ping",
		"pinged", "post_modified", "post_modified_gmt", "post_content_filtered", "post_parent", "guid",
		"menu_order", "post_type", "post_mime_type", "comment_count"}
)

// dumpRow is a row of an INSERT: its table, the indexes of its
// TokRowOpen and TokRowClose tokens, and the index of the token of each
// value by column name.
type dumpRow struct {
	table       string
	open, close int
	vals        map[string]int
}

// text returns the value of the row's column as text: a string's
// decoded bytes, any other value's raw bytes.
func (r dumpRow) text(toks []baseToken, col string) string {
	i, ok := r.vals[col]
	if !ok {
		return ""
	}
	if toks[i].typ == dump.TokString {
		return string(toks[i].val)
	}
	return string(toks[i].raw)
}

// dumpRows returns the rows of the tables whose name ends in suffix,
// their values named by the INSERT's column list or else by layout.
func dumpRows(toks []baseToken, suffix string, layout []string) []dumpRow {
	var rows []dumpRow
	cur := -1
	for i, tk := range toks {
		if tk.row < 0 || !strings.HasSuffix(tk.table, suffix) {
			continue
		}
		switch {
		case tk.typ == dump.TokRowOpen:
			rows = append(rows, dumpRow{table: tk.table, open: i, vals: map[string]int{}})
			cur = len(rows) - 1
		case tk.typ == dump.TokRowClose && cur >= 0:
			rows[cur].close = i
			cur = -1
		case tk.col >= 0 && cur >= 0:
			names := tk.columns
			if names == nil {
				names = layout
			}
			if tk.col < len(names) {
				rows[cur].vals[names[tk.col]] = i
			}
		}
	}
	return rows
}

// allowWooUserMeta returns the tokens of got, an output dump, with the
// differences from base that AC-09 allows for the billing_* user meta
// keys of wooUserMetaKinds: each such row of got must be the input's row
// of the same umeta_id with its value replaced by its kind
// (checkWooUserMeta). A row that the base holds too (the default mode,
// which swept it) keeps its place, and only its meta_value is exempt
// from the compare with the base, but for billing_phone: the base holds
// the sweep's replacement of the same number under the same seeded run
// key, and the compare pins it (D-44, F-16); a row that the base does
// not hold is one that --strict removed as a key without a rule, and
// leaves the compare with its comma, with --strict only, where the phone
// is checked by its shape (wooPhoneError).
func allowWooUserMeta(t *testing.T, what string, base, got []baseToken, input []byte, strict bool) []baseToken {
	t.Helper()
	var ruled []dumpRow
	for _, r := range dumpRows(got, "usermeta", usermetaLayout) {
		if _, ok := wooUserMetaKinds[r.text(got, "meta_key")]; ok {
			ruled = append(ruled, r)
		}
	}
	if len(ruled) == 0 {
		return got
	}
	checkWooUserMeta(t, what, dumpTokens(t, what+" (input)", input), got, ruled)
	inBase := map[string]bool{}
	for _, r := range dumpRows(base, "usermeta", usermetaLayout) {
		inBase[r.table+"/"+r.text(base, "umeta_id")] = true
	}
	drop := map[int]bool{}
	for _, r := range ruled {
		id := r.table + "/" + r.text(got, "umeta_id")
		switch {
		case inBase[id] && wooUserMetaKinds[r.text(got, "meta_key")] == wooKindPhone:
			// Pinned to the base's sweep value by the compare (D-44).
		case inBase[id]:
			got[r.vals["meta_value"]].allowed = true
		case !strict:
			t.Errorf("%s: the base holds no row %s (%s), which the default mode keeps", what, id, r.text(got, "meta_key"))
		default:
			for i := r.open; i <= r.close; i++ {
				drop[i] = true
			}
			dropSeparator(got, r, drop)
		}
	}
	out := make([]baseToken, 0, len(got)-len(drop))
	for i, tk := range got {
		if !drop[i] {
			out = append(out, tk)
		}
	}
	return out
}

// dropSeparator adds to drop the comma between the row r and the row
// before it, or, when none is left, the one after it, with the spaces
// between.
func dropSeparator(toks []baseToken, r dumpRow, drop map[int]bool) {
	comma := func(i int) bool {
		return i >= 0 && i < len(toks) && !drop[i] && toks[i].typ == dump.TokPunct && string(toks[i].raw) == ","
	}
	j := r.open - 1
	for j >= 0 && toks[j].typ == dump.TokSpace {
		j--
	}
	if comma(j) {
		for k := j; k < r.open; k++ {
			drop[k] = true
		}
		return
	}
	j = r.close + 1
	for j < len(toks) && toks[j].typ == dump.TokSpace {
		j++
	}
	if comma(j) {
		for k := r.close + 1; k <= j; k++ {
			drop[k] = true
		}
	}
}

// charsetClass returns the testutil charset class of a statement's
// connection charset.
func charsetClass(cs dump.Charset) string {
	switch cs {
	case dump.CharsetUTF8:
		return testutil.CharsetUTF8
	case dump.CharsetLatin1:
		return testutil.CharsetLatin1
	}
	return testutil.CharsetASCII
}

// checkWooUserMeta checks each ruled billing_* row of got against the
// input row of the same table and umeta_id: the same user and key, and a
// value of its kind. A billing name equal to the user's original account
// name is the user's new account name of got (D-05), else a name of the
// en lists; an email equal to a user's original email is that user's new
// email of got, the run's one replacement of an original (AC-02); a
// phone has the original's shape with other digits and keeps its
// country code; a non-empty city is the fixed city, an empty one stays
// empty.
func checkWooUserMeta(t *testing.T, what string, in, got []baseToken, ruled []dumpRow) {
	t.Helper()
	type metaVal struct{ user, key, value string }
	inByID := map[string]metaVal{}
	inAccount, gotAccount := map[string]string{}, map[string]string{}
	for _, r := range dumpRows(in, "usermeta", usermetaLayout) {
		v := metaVal{r.text(in, "user_id"), r.text(in, "meta_key"), r.text(in, "meta_value")}
		inByID[r.table+"/"+r.text(in, "umeta_id")] = v
		inAccount[r.table+"/"+v.user+"/"+v.key] = v.value
	}
	for _, r := range dumpRows(got, "usermeta", usermetaLayout) {
		gotAccount[r.table+"/"+r.text(got, "user_id")+"/"+r.text(got, "meta_key")] = r.text(got, "meta_value")
	}
	inUserOf, gotEmail := map[string]string{}, map[string]string{}
	for _, r := range dumpRows(in, "users", usersLayout) {
		inUserOf[r.table+"/"+strings.ToLower(r.text(in, "user_email"))] = r.text(in, "ID")
	}
	for _, r := range dumpRows(got, "users", usersLayout) {
		gotEmail[r.table+"/"+r.text(got, "ID")] = r.text(got, "user_email")
	}
	for _, r := range ruled {
		key, user, id := r.text(got, "meta_key"), r.text(got, "user_id"), r.text(got, "umeta_id")
		where := fmt.Sprintf("%s: %s, row %s, %s of user %s", what, r.table, id, key, user)
		orig, ok := inByID[r.table+"/"+id]
		if !ok || orig.user != user || orig.key != key {
			t.Errorf("%s: the input holds no such row (%+v)", where, orig)
			continue
		}
		v := r.text(got, "meta_value")
		cs := charsetClass(got[r.vals["meta_value"]].cs)
		switch kind := wooUserMetaKinds[key]; kind {
		case wooKindCity:
			want := wooFixedCity
			if orig.value == "" {
				want = ""
			}
			if v != want {
				t.Errorf("%s: %q, want the fixed city %q (D-11, report D-17)", where, v, want)
			}
		case wooKindFirst, wooKindLast:
			account := r.table + "/" + user + "/" + kind
			if orig.value == inAccount[account] && v != gotAccount[account] {
				t.Errorf("%s: %q, want the user's new %s %q (D-05)", where, v, kind, gotAccount[account])
			}
			isName := testutil.GivenNameOf(testutil.LocaleEN, v, cs)
			if kind == wooKindLast {
				isName = testutil.LastNameOf(testutil.LocaleEN, v, cs)
			}
			if !isName {
				t.Errorf("%s: %q is not a %s of the en lists", where, v, kind)
			}
		case wooKindEmail:
			users := strings.TrimSuffix(r.table, "usermeta") + "users"
			if u, ok := inUserOf[users+"/"+strings.ToLower(orig.value)]; ok && v != gotEmail[users+"/"+u] {
				t.Errorf("%s: %q, want %q, the replacement of the same original in %s (AC-02)", where, v, gotEmail[users+"/"+u], users)
			}
			if !testutil.ReRealisticEmail.MatchString(v) {
				t.Errorf("%s: %q is not a realistic email replacement", where, v)
			}
		case wooKindPhone:
			if msg := wooPhoneError(v, orig.value); msg != "" {
				t.Errorf("%s: %q, %s %q", where, v, msg, orig.value)
			}
		}
	}
}

// wooPhoneError returns why got is not a phone replacement of orig (the
// sweep's, M-004 D-06): the original's length and shape, a digit for
// each digit and every other byte as it is, not the original, and an
// international prefix and its country code kept when a separator ends
// them; "" when it is one.
func wooPhoneError(got, orig string) string {
	if got == orig {
		return "the original phone number"
	}
	if len(got) != len(orig) {
		return "not of the length of the original"
	}
	isDigit := func(c byte) bool { return c >= '0' && c <= '9' }
	for i := 0; i < len(orig); i++ {
		if isDigit(orig[i]) != isDigit(got[i]) || !isDigit(orig[i]) && got[i] != orig[i] {
			return "not of the shape of the original"
		}
	}
	if rest, ok := strings.CutPrefix(orig, "+"); ok {
		n := 0
		for n < len(rest) && isDigit(rest[n]) {
			n++
		}
		if n < len(rest) && !strings.HasPrefix(got, orig[:n+1]) {
			return "not with the country code of the original"
		}
	}
	return ""
}

// wooBaseReport returns base, the text report (text true) or the
// --report JSON of the M-009 base of a case, with the differences that
// AC-09 allows applied: the not-checked line that names the packs with
// rules, which M-007.AC-06 takes from got, the run's report of the same
// form, once it names every built-in pack (gotPacksLine); post_excerpt
// and post_name (M-008.AC-06, D-20) of each posts table moved from kept,
// and its post_content from emptied (M-008.AC-06, D-19), to replaced
// (movePostsClasses); the keys of
// wooUserMetaKinds out of each usermeta table's keys without a rule,
// their rows rewritten, and their sweep counts out of the table's; and,
// when the dump holds addresses (a billing_city
// row each), the address counters: none kept by a rule and none replaced
// before the rules were read, as a FILE and on stdin alike, since the
// base dumps hold no tax or shipping table (D-44, F-09): the text report
// holds no line on the addresses replaced before the rules and no advice
// of a FILE.
func wooBaseReport(t *testing.T, what string, base, got []byte, text, strict bool) []byte {
	t.Helper()
	line := gotPacksLine(t, what, got, text)
	if text {
		return wooBaseText(t, what, string(base), line, strict)
	}
	return wooBaseJSON(t, what, base, line, strict)
}

// movePostsColumn returns the from and replaced lists of a posts table
// with col moved from from, the base's class class, to replaced, at its
// column's place; the base must list col in class.
func movePostsColumn(t *testing.T, what, col, class string, from, replaced []string) ([]string, []string) {
	t.Helper()
	i := slices.Index(from, col)
	if i < 0 {
		t.Fatalf("%s: the base does not list %s as %s: %q", what, col, class, from)
	}
	from = slices.Delete(slices.Clone(from), i, i+1)
	at := slices.IndexFunc(replaced, func(c string) bool {
		return slices.Index(wpPostsColumns, c) > slices.Index(wpPostsColumns, col)
	})
	if at < 0 {
		at = len(replaced)
	}
	return from, slices.Insert(slices.Clone(replaced), at, col)
}

// movePostsClasses returns the kept, emptied, and replaced lists of a
// posts table with post_excerpt (M-005.AC-09) and post_name
// (M-008.AC-06, D-20) moved from kept and post_content from emptied
// (M-008.AC-06, D-19) to replaced.
func movePostsClasses(t *testing.T, what string, kept, emptied, replaced []string) ([]string, []string, []string) {
	t.Helper()
	kept, replaced = movePostsColumn(t, what, "post_excerpt", "kept", kept, replaced)
	kept, replaced = movePostsColumn(t, what, "post_name", "kept", kept, replaced)
	emptied, replaced = movePostsColumn(t, what, "post_content", "emptied", emptied, replaced)
	return kept, emptied, replaced
}

// The detectors of the sweep counts in the order of the report.
var countWords = []string{"email", "phone", "IP", "token", "known user", "name hint"}

var reCountsText = regexp.MustCompile(`^([0-9]+) email, ([0-9]+) phone, ([0-9]+) IP, ([0-9]+) token, ` +
	`([0-9]+) known user, ([0-9]+) name hint$`)

func parseCounts(t *testing.T, what, s string) [6]int {
	t.Helper()
	m := reCountsText.FindStringSubmatch(s)
	if m == nil {
		t.Fatalf("%s: the base counts %q do not read", what, s)
	}
	var c [6]int
	for i := range c {
		c[i], _ = strconv.Atoi(m[i+1])
	}
	return c
}

func formatCounts(c [6]int) string {
	parts := make([]string, len(c))
	for i, n := range c {
		parts[i] = strconv.Itoa(n) + " " + countWords[i]
	}
	return strings.Join(parts, ", ")
}

func plural(n int, one, many string) string {
	if n == 1 {
		return "1 " + one
	}
	return strconv.Itoa(n) + " " + many
}

var (
	reRuledPosts = regexp.MustCompile(`^ruled table \S*posts: `)
	reKeysHead   = regexp.MustCompile(`^table of keys (\S*usermeta): ([0-9]+ rows?): ([0-9]+) kept, ([0-9]+) rewritten, ` +
		`([0-9]+) removed by a rule, ([0-9]+) swept without a rule, ([0-9]+) removed without a rule$`)
	reKeyItem    = regexp.MustCompile(`^    ([^ :]+): ([0-9]+) rows?(?: removed|; values changed: (.*))$`)
	reMetaKeyCol = regexp.MustCompile(`^  swept column meta_key: ([0-9]+) rows?(;.*)$`)
)

// wooBaseText applies the differences of AC-09 to a base text report.
func wooBaseText(t *testing.T, what, base, packsLine string, strict bool) []byte {
	t.Helper()
	old := "  - " + baseLineOtherTables + "\n"
	if strings.Count(base, old) != 1 {
		t.Fatalf("%s: the base holds the not-checked line on the core pack %d times, want 1", what, strings.Count(base, old))
	}
	base = strings.Replace(base, old, "  - "+packsLine+"\n", 1)
	lines := strings.Split(base, "\n")
	addresses := 0
	var out []string
	for i := 0; i < len(lines); i++ {
		l := lines[i]
		j := i + 1
		for j < len(lines) && strings.HasPrefix(lines[j], " ") {
			j++
		}
		block := slices.Clone(lines[i+1 : j])
		switch {
		case reRuledPosts.MatchString(l):
			out = append(out, l)
			out = append(out, wooPostsBlock(t, what, block)...)
			i = j - 1
		case reKeysHead.MatchString(l):
			head, rest, n := wooUsermetaBlock(t, what, l, block, strict)
			addresses += n
			out = append(out, head)
			out = append(out, rest...)
			i = j - 1
		case l == "not checked by this run:" && addresses > 0:
			out = append(out, wooLineAddrKept+"0", l)
		default:
			out = append(out, l)
		}
	}
	return []byte(strings.Join(out, "\n"))
}

// wooPostsBlock moves post_excerpt and post_name from the kept line and
// post_content from the emptied line of a posts table's block to its
// replaced line.
func wooPostsBlock(t *testing.T, what string, block []string) []string {
	t.Helper()
	ki := slices.IndexFunc(block, func(l string) bool { return strings.HasPrefix(l, "  kept: ") })
	ei := slices.IndexFunc(block, func(l string) bool { return strings.HasPrefix(l, "  emptied: ") })
	ri := slices.IndexFunc(block, func(l string) bool { return strings.HasPrefix(l, "  replaced: ") })
	if ki < 0 || ei < 0 || ri < 0 {
		t.Fatalf("%s: a posts block of the base has no kept, emptied, or replaced line: %q", what, block)
	}
	list := func(l, prefix string) []string {
		s := strings.TrimPrefix(l, prefix)
		if s == "none" {
			return nil
		}
		return strings.Split(s, ", ")
	}
	kept, emptied, replaced := movePostsClasses(t, what,
		list(block[ki], "  kept: "), list(block[ei], "  emptied: "), list(block[ri], "  replaced: "))
	block[ki] = "  kept: " + cmpOrNone(strings.Join(kept, ", "))
	block[ei] = "  emptied: " + cmpOrNone(strings.Join(emptied, ", "))
	block[ri] = "  replaced: " + cmpOrNone(strings.Join(replaced, ", "))
	return block
}

func cmpOrNone(s string) string {
	if s == "" {
		return "none"
	}
	return s
}

// wooUsermetaBlock moves the keys of wooUserMetaKinds out of the keys
// without a rule of a usermeta table's block, and returns its head line,
// the rest of the block, and the addresses that its billing_city rows
// hold.
func wooUsermetaBlock(t *testing.T, what, head string, block []string, strict bool) (string, []string, int) {
	t.Helper()
	moved, addresses := 0, 0
	var sub [6]int
	var rest []string
	for _, l := range block {
		m := reKeyItem.FindStringSubmatch(l)
		if m == nil || wooUserMetaKinds[m[1]] == "" {
			rest = append(rest, l)
			continue
		}
		n, _ := strconv.Atoi(m[2])
		moved += n
		if m[1] == "billing_city" {
			addresses = n
		}
		if m[3] != "" {
			c := parseCounts(t, what, m[3])
			for i := range sub {
				sub[i] += c[i]
			}
		}
	}
	if moved == 0 {
		return head, block, 0
	}
	for i, l := range rest {
		switch {
		case strings.HasPrefix(l, "  whole table: values changed: "):
			c := parseCounts(t, what, strings.TrimPrefix(l, "  whole table: values changed: "))
			for k := range c {
				c[k] -= sub[k]
			}
			rest[i] = "  whole table: values changed: " + formatCounts(c)
		case strict && reMetaKeyCol.MatchString(l):
			m := reMetaKeyCol.FindStringSubmatch(l)
			n, _ := strconv.Atoi(m[1])
			rest[i] = "  swept column meta_key: " + plural(n+moved, "row", "rows") + m[2]
		}
	}
	// A list of keys without a rule that is left without a key loses its
	// head line.
	if k := len(rest) - 1; k >= 0 && strings.HasPrefix(rest[k], "  keys without a rule, ") {
		rest = rest[:k]
	}
	m := reKeysHead.FindStringSubmatch(head)
	num := func(i int) int { n, _ := strconv.Atoi(m[i]); return n }
	swept, removed := num(6), num(7)
	if strict {
		removed -= moved
	} else {
		swept -= moved
	}
	head = fmt.Sprintf("table of keys %s: %s: %d kept, %d rewritten, %d removed by a rule, %d swept without a rule, %d removed without a rule",
		m[1], m[2], num(3), num(4)+moved, num(5), swept, removed)
	return head, rest, addresses
}

// jsonNode is a JSON value that keeps the order of an object's keys, so
// that a base --report JSON can be edited and written again as the
// report writes it (json.MarshalIndent with two spaces).
type jsonNode struct {
	keys  []string
	vals  []*jsonNode // an object's values, by keys, or an array's items
	isObj bool
	isArr bool
	val   any // a scalar: string, json.Number, bool, or nil
}

func parseJSONNode(d *json.Decoder) (*jsonNode, error) {
	tok, err := d.Token()
	if err != nil {
		return nil, err
	}
	delim, ok := tok.(json.Delim)
	if !ok {
		return &jsonNode{val: tok}, nil
	}
	n := &jsonNode{isObj: delim == '{', isArr: delim == '['}
	for d.More() {
		if n.isObj {
			k, err := d.Token()
			if err != nil {
				return nil, err
			}
			n.keys = append(n.keys, k.(string)) //nolint:forcetypeassert // an object key is a string
		}
		v, err := parseJSONNode(d)
		if err != nil {
			return nil, err
		}
		n.vals = append(n.vals, v)
	}
	_, err = d.Token() // the closing delimiter
	return n, err
}

func (n *jsonNode) MarshalJSON() ([]byte, error) {
	if !n.isObj && !n.isArr {
		return json.Marshal(n.val)
	}
	var b bytes.Buffer
	b.WriteByte("[{"[btoi(n.isObj)])
	for i, v := range n.vals {
		if i > 0 {
			b.WriteByte(',')
		}
		if n.isObj {
			k, _ := json.Marshal(n.keys[i])
			b.Write(k)
			b.WriteByte(':')
		}
		vb, err := v.MarshalJSON()
		if err != nil {
			return nil, err
		}
		b.Write(vb)
	}
	b.WriteByte("]}"[btoi(n.isObj)])
	return b.Bytes(), nil
}

func btoi(b bool) int {
	if b {
		return 1
	}
	return 0
}

// get returns the value of an object's key, nil when it has none.
func (n *jsonNode) get(key string) *jsonNode {
	if i := slices.Index(n.keys, key); i >= 0 {
		return n.vals[i]
	}
	return nil
}

func (n *jsonNode) str() string {
	s, _ := n.val.(string)
	return s
}

func (n *jsonNode) num() int {
	v, _ := n.val.(json.Number)
	i, _ := strconv.Atoi(string(v))
	return i
}

func numNode(i int) *jsonNode { return &jsonNode{val: json.Number(strconv.Itoa(i))} }

func (n *jsonNode) strings() []string {
	var out []string
	for _, v := range n.vals {
		out = append(out, v.str())
	}
	return out
}

func strNodes(ss []string) []*jsonNode {
	out := []*jsonNode{}
	for _, s := range ss {
		out = append(out, &jsonNode{val: s})
	}
	return out
}

// jsonCountKeys are the keys of a values_changed object in its order.
var jsonCountKeys = []string{"email", "phone", "ip", "token", "known_user", "name_hint"}

// wooBaseJSON applies the differences of AC-09 to a base --report JSON.
func wooBaseJSON(t *testing.T, what string, base []byte, packsLine string, strict bool) []byte {
	t.Helper()
	d := json.NewDecoder(bytes.NewReader(base))
	d.UseNumber()
	root, err := parseJSONNode(d)
	if err != nil {
		t.Fatalf("%s: the base JSON does not read: %v", what, err)
	}
	if _, err := d.Token(); err != io.EOF {
		t.Fatalf("%s: the base JSON holds more than one value", what)
	}
	if again, err := json.MarshalIndent(root, "", "  "); err != nil || !bytes.Equal(append(again, '\n'), base) {
		t.Fatalf("%s: the base JSON does not write back as it is (%v): the edit of AC-09 would not be exact", what, err)
	}

	nc := root.get("not_checked")
	found := 0
	for _, v := range nc.vals {
		if v.str() == baseLineOtherTables {
			v.val = packsLine
			found++
		}
	}
	if found != 1 {
		t.Fatalf("%s: not_checked holds the line on the core pack %d times, want 1", what, found)
	}

	for _, r := range root.get("ruled_tables").vals {
		if !strings.HasSuffix(r.get("name").str(), "posts") {
			continue
		}
		kept, emptied, replaced := movePostsClasses(t, what,
			r.get("kept").strings(), r.get("emptied").strings(), r.get("replaced").strings())
		r.get("kept").vals, r.get("emptied").vals = strNodes(kept), strNodes(emptied)
		r.get("replaced").vals = strNodes(replaced)
	}

	addresses := 0
	for _, k := range root.get("key_tables").vals {
		name := k.get("name").str()
		if !strings.HasSuffix(name, "usermeta") {
			continue
		}
		moved := 0
		var sub [6]int
		list := k.get("keys_without_rule")
		var left []*jsonNode
		for _, e := range list.vals {
			key := e.get("name").str()
			if wooUserMetaKinds[key] == "" {
				left = append(left, e)
				continue
			}
			n := e.get("rows").num()
			moved += n
			if key == "billing_city" {
				addresses = n
			}
			for i, ck := range jsonCountKeys {
				sub[i] += e.get("values_changed").get(ck).num()
			}
		}
		if moved == 0 {
			continue
		}
		list.vals = left
		if list.vals == nil {
			list.vals = []*jsonNode{}
		}
		set := func(n *jsonNode, key string, v int) { n.vals[slices.Index(n.keys, key)] = numNode(v) }
		set(k, "rows_rewritten", k.get("rows_rewritten").num()+moved)
		if strict {
			set(k, "rows_removed_without_rule", k.get("rows_removed_without_rule").num()-moved)
			for _, s := range root.get("swept_columns").vals {
				if s.get("table").str() == name && s.get("column").str() == "meta_key" {
					set(s, "rows", s.get("rows").num()+moved)
				}
			}
		}
		vc := k.get("values_changed")
		for i, ck := range jsonCountKeys {
			set(vc, ck, vc.get(ck).num()-sub[i])
		}
	}
	if addresses > 0 {
		root.keys = append(root.keys, "addresses_kept_by_rule", "addresses_replaced_before_rules")
		root.vals = append(root.vals, numNode(0), numNode(0))
	}
	b, err := json.MarshalIndent(root, "", "  ")
	if err != nil {
		t.Fatalf("%s: %v", what, err)
	}
	return append(b, '\n')
}
