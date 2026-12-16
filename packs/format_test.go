package packs_test

import (
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/stefanoginella/wanonymizer/packs"
)

// formatPack is a pack with every addition of M-003 D-06 that Load
// accepts; each case of the rejection test changes one part of it.
const formatPack = `format: 1
tables:
  - suffix: usermeta
    match: [umeta_id, user_id, meta_key, meta_value]
    user: user_id
    columns:
      umeta_id: keep
      user_id: keep
      meta_key: keep
    keys:
      key: meta_key
      value: meta_value
      rules:
        first_name: first-name
        nickname: nickname
        session_tokens: remove
        "{prefix}*capabilities": keep
        _transient_*: remove
        _transient_timeout_*: keep
        _transient_kept: empty
        _wp_attachment_metadata:
          serialized:
            image_meta.credit: empty
            image_meta.keywords.*: empty
  - suffix: posts
    match: [ID, post_type, post_title]
    columns:
      ID: keep
      post_type: keep
      post_title: keep
      post_password: post-password
    when:
      - column: post_type
        value: user_request
        columns:
          post_title: email
          post_password: empty
  - suffix: termmeta
    match: [meta_id, meta_key, meta_value]
    columns: {meta_id: keep, meta_key: keep}
    keys: {key: meta_key, value: meta_value}
`

// M-003 D-06, risk "a pack misses a column or a key": a keys, when,
// user, or serialized block that is mistyped, or two key patterns whose
// order would decide a key's rule, fail the load instead of leaving a
// key or a column without its rule.
func TestLoadRejectsAMalformedKeysWhenOrSerializedBlock(t *testing.T) {
	if _, err := packs.Load([]byte(formatPack)); err != nil {
		t.Fatalf("Load of the valid pack: %v", err)
	}
	const attachment = "          serialized:\n            image_meta.credit: empty\n            image_meta.keywords.*: empty\n"
	const whenColumns = "        columns:\n          post_title: email\n          post_password: empty\n"
	for _, c := range []struct {
		name, old, new, word string // word: what the error names
	}{
		{"unknown keys key", "      rules:\n", "      rulez:\n", "rulez"},
		{"unknown when key", "value: user_request", "valeu: user_request", "valeu"},
		{"unknown key rule", "session_tokens: remove", "session_tokens: delete", "delete"},
		{"key rule that is a list", "session_tokens: remove", "session_tokens: [remove]", "session_tokens"},
		{"key without a name", "first_name: first-name", `first_name: first-name` + "\n        \"\": keep", "without a name"},
		{"key named twice in another case", "first_name: first-name", "first_name: first-name\n        FIRST_NAME: empty", "first_name"},
		{"remove as a column rule", "post_password: post-password", "post_password: remove", "remove"},
		{"unknown key of a key's rule", "serialized:", "serialised:", "serialised"},
		{"serialized without fields", attachment, "          serialized: {}\n", "serialized"},
		{"remove inside a serialized value", "image_meta.credit: empty", "image_meta.credit: remove", "remove"},
		{"path with an empty part", "image_meta.credit", "image_meta..credit", "image_meta..credit"},
		{"* inside a path part but the last", "image_meta.keywords.*", "image_meta.key*.*", "key*"},
		{"a key-name pattern that meets a name", "image_meta.credit: empty", "image_meta.credit: empty\n            image_meta.cred*: empty", "cred*"},
		{"paths that name one field", "image_meta.credit: empty", "image_meta.credit: empty\n            image_meta.*: empty", "image_meta.*"},
		{"patterns of one length that match one name", "_transient_*: remove", "_transient_*: remove\n        \"*transient_x\": keep", "*transient_x"},
		{"{prefix} not at the start", "first_name: first-name", "first_name: first-name\n        \"x{prefix}y\": keep", "x{prefix}y"},
		{"no key column", "      key: meta_key\n", "", "key column"},
		{"no value column", "      value: meta_value\n", "", "value column"},
		{"key column is the value column", "      value: meta_value\n", "      value: meta_key\n", "meta_key"},
		{"key column not kept", "      meta_key: keep\n", "      meta_key: empty\n", "meta_key"},
		{"value column with a column rule", "      umeta_id: keep\n", "      umeta_id: keep\n      meta_value: keep\n", "meta_value"},
		{"value column not a match column", "[umeta_id, user_id, meta_key, meta_value]", "[umeta_id, user_id, meta_key]", "meta_value"},
		{"nickname without a user column", "    user: user_id\n", "", "user column"},
		{"user column not a match column", "user: user_id", "user: owner_id", "owner_id"},
		{"when without a column", "column: post_type", `column: ""`, "no column"},
		{"when column not a match column", "column: post_type", "column: post_status", "post_status"},
		{"when without a value", "value: user_request", `value: ""`, "no value"},
		{"when without column rules", whenColumns, "        columns: {}\n", "no column rules"},
		{"when column without a table rule", "post_title: email", "post_excerpt: email", "post_excerpt"},
		{"unknown when rule", "post_password: empty", "post_password: wipe", "wipe"},
		{"when value named twice", whenColumns, whenColumns + "      - column: post_type\n        value: User_Request\n" + whenColumns, "User_Request"},
		{"when blocks that one row can meet, ruling a column differently", whenColumns, whenColumns + "      - column: ID\n        value: \"1\"\n        columns:\n          post_title: keep\n", "post_title"},
		{"when match beside a column", "        value: user_request\n", "        value: user_request\n        match: {ID: \"1\"}\n", "match"},
		{"when match without a value", "- column: post_type\n        value: user_request", "- match: {post_type: user_request, ID: \"\"}", "no value"},
		{"when match column not a match column", "- column: post_type\n        value: user_request", "- match: {post_type: user_request, post_status: x}", "post_status"},
		{"when match column named twice", "- column: post_type\n        value: user_request", "- match: {post_type: user_request, POST_TYPE: x}", "named twice"},
		{"when match of the tests of a column block", whenColumns, whenColumns + "      - match: {POST_TYPE: User_Request}\n" + whenColumns, "named twice"},
	} {
		t.Run(c.name, func(t *testing.T) {
			data := strings.Replace(formatPack, c.old, c.new, 1)
			if data == formatPack {
				t.Fatalf("the case does not change the pack")
			}
			_, err := packs.Load([]byte(data))
			if err == nil {
				t.Fatalf("Load accepted the pack:\n%s", data)
			}
			if !strings.Contains(err.Error(), c.word) {
				t.Errorf("Load error %q does not name %q", err, c.word)
			}
		})
	}
}

func loadFormatPack(t *testing.T) *packs.Pack {
	t.Helper()
	p, err := packs.Load([]byte(formatPack))
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	return p
}

// M-003 D-06, D-16, D-17, D-18, risk "a pack misses a key": a key finds
// its rule by its exact name before a pattern and by the longer of two
// patterns, {prefix} is the table's own prefix, so the network's
// usermeta keeps the keys of other sites (wp_2_capabilities), a key
// without a rule has none, and a table of keys may name no key at all.
func TestKeysRuleOfAKey(t *testing.T) {
	p := loadFormatPack(t)
	columns := []string{"umeta_id", "user_id", "meta_key", "meta_value"}
	for _, c := range []struct {
		table, key string
		want       packs.Rule
		ok         bool
	}{
		{"wp_usermeta", "first_name", packs.FirstName, true},
		{"wp_usermeta", "First_Name", packs.FirstName, true},
		{"wp_usermeta", "session_tokens", packs.Remove, true},
		{"wp_usermeta", "_transient_kept", packs.Empty, true},
		{"wp_usermeta", "_transient_timeout_feed", packs.Keep, true},
		{"wp_usermeta", "_transient_feed", packs.Remove, true},
		{"wp_usermeta", "wp_capabilities", packs.Keep, true},
		{"wp_usermeta", "wp_2_capabilities", packs.Keep, true},
		{"WP_usermeta", "wp_capabilities", packs.Keep, true},
		{"wp_2_usermeta", "wp_2_capabilities", packs.Keep, true},
		{"wp_2_usermeta", "wp_capabilities", "", false},
		{"wp_usermeta", "blog_capabilities", "", false},
		{"wp_usermeta", "acme_key", "", false},
	} {
		table, m := p.Match(c.table, "", columns)
		if m != packs.Matched || table.Keys() == nil {
			t.Fatalf("Match(%q) = %d with keys %v, want a table of keys", c.table, m, table.Keys())
		}
		got, ok := table.Keys().Rule(c.table, c.key)
		if got.Rule != c.want || ok != c.ok || got.Fields != nil {
			t.Errorf("Rule(%q, %q) = %+v, %v; want %q, %v", c.table, c.key, got, ok, c.want, c.ok)
		}
	}

	usermeta, _ := p.Match("wp_usermeta", "", columns)
	if k := usermeta.Keys(); k.Key() != "meta_key" || k.Value() != "meta_value" || usermeta.User() != "user_id" {
		t.Errorf("key %q, value %q, user %q; want meta_key, meta_value, user_id", k.Key(), k.Value(), usermeta.User())
	}
	got, ok := usermeta.Keys().Rule("wp_usermeta", "_wp_attachment_metadata")
	want := []packs.Field{{Path: "image_meta.credit", Rule: packs.Empty}, {Path: "image_meta.keywords.*", Rule: packs.Empty}}
	if !ok || got.Rule != "" || !slices.Equal(got.Fields, want) {
		t.Errorf("Rule(_wp_attachment_metadata) = %+v, %v; want the fields %+v", got, ok, want)
	}

	termmeta, m := p.Match("wp_termmeta", "", []string{"meta_id", "meta_key", "meta_value"})
	if m != packs.Matched || termmeta.Keys() == nil {
		t.Fatalf("Match(wp_termmeta) = %d, want a table of keys", m)
	}
	if got, ok := termmeta.Keys().Rule("wp_termmeta", "acme_key"); ok {
		t.Errorf("termmeta Rule(acme_key) = %+v, want no rule", got)
	}
}

// M-003 D-06 (D-10): in a row whose when column holds the block's value,
// in any case, the block's rules replace the table's rules of its
// columns; the other columns, and every column of other rows, keep the
// table's rules.
func TestRowRuleAppliesTheWhenBlockOfTheRowsValue(t *testing.T) {
	p := loadFormatPack(t)
	posts, m := p.Match("wp_posts", "", []string{"ID", "post_type", "post_title"})
	if m != packs.Matched || !slices.Equal(posts.WhenColumns(), []string{"post_type"}) {
		t.Fatalf("Match(wp_posts) = %d with when columns %q, want post_type", m, posts.WhenColumns())
	}
	for _, c := range []struct {
		value, column string
		want          packs.Rule
	}{
		{"user_request", "post_title", packs.Email},
		{"User_Request", "POST_PASSWORD", packs.Empty},
		{"user_request", "ID", packs.Keep},
		{"post", "post_title", packs.Keep},
		{"post", "post_password", packs.PostPassword},
	} {
		if got, ok := posts.RowRule([]string{c.value}, c.column); !ok || got != c.want {
			t.Errorf("RowRule(%q, %q) = %q, %v; want %q", c.value, c.column, got, ok, c.want)
		}
	}
	if got, ok := posts.RowRule([]string{"user_request"}, "post_excerpt"); ok {
		t.Errorf("RowRule(user_request, post_excerpt) = %q, want no rule", got)
	}
}

// M-005 D-47, risk "a pack misses a column": a when block that tests
// several columns (match) rules a row only when the row holds each of
// its values, in any case; a later pack's block of several columns joins
// an earlier pack's block of one column on the same table when no row
// can meet both, or when they rule their shared columns alike, and fails
// the load, naming its pack and the column, when one row can meet both
// and they rule a column differently.
func TestWhenBlockOfSeveralColumnsRulesOnlyRowsThatHoldEachValue(t *testing.T) {
	later := func(blocks string) []byte {
		return []byte("format: 1\ntables:\n  - suffix: posts\n    when:\n" + blocks)
	}
	p, err := packs.Load([]byte(formatPack), later(
		"      - match: {post_type: page, ID: \"7\"}\n        columns: {post_title: empty}\n"+
			"      - match: {post_type: user_request, post_title: x}\n        columns: {post_password: empty}\n"))
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	posts, _ := p.Match("wp_posts", "", []string{"ID", "post_type", "post_title"})
	if got, want := posts.WhenColumns(), []string{"id", "post_title", "post_type"}; !slices.Equal(got, want) {
		t.Fatalf("WhenColumns() = %q, want %q", got, want)
	}
	for _, c := range []struct {
		id, title, typ, column string
		want                   packs.Rule
	}{
		{"7", "a", "page", "post_title", packs.Empty},
		{"7", "a", "PAGE", "post_title", packs.Empty},
		{"8", "a", "page", "post_title", packs.Keep},
		{"7", "a", "post", "post_title", packs.Keep},
		{"7", "a", "page", "post_password", packs.PostPassword},
		{"1", "x", "user_request", "post_title", packs.Email},
		{"1", "x", "user_request", "post_password", packs.Empty},
	} {
		if got, ok := posts.RowRule([]string{c.id, c.title, c.typ}, c.column); !ok || got != c.want {
			t.Errorf("RowRule(ID %s, title %s, type %s, %s) = %q, %v; want %q", c.id, c.title, c.typ, c.column, got, ok, c.want)
		}
	}
	_, err = packs.Load([]byte(formatPack), later("      - match: {post_type: user_request, ID: \"1\"}\n        columns: {post_title: keep}\n"))
	if err == nil || !strings.HasPrefix(err.Error(), "pack 2: ") || !strings.Contains(err.Error(), "post_title") {
		t.Errorf("Load of a block that a user_request row can meet and that rules post_title otherwise: %v, want an error of pack 2 that names post_title", err)
	}
}

// shopPack is a pack with the additions of M-005 (D-05, D-15, D-20,
// D-21, D-22) that Load accepts, an address in each of the four
// WooCommerce carriers: the columns of an address row, the keys of an
// order post, the fields of a session's serialized customer, and the
// store options with their one country-and-state value. Each case of
// the rejection tests changes one part of it.
const shopPack = `format: 1
tables:
  - suffix: wc_order_addresses
    match: [id, order_id, first_name, phone, country]
    order: order_id
    address:
      - {country: Country, state: state, city: city, postcode: postcode}
    columns:
      id: keep
      order_id: keep
      first_name: first-name
      last_name: last-name
      company: company
      address_1: street
      city: city
      state: keep
      postcode: postcode
      country: keep
      phone: phone
  - suffix: wc_orders
    match: [id, customer_id]
    order: id
    customer: Customer_ID
    columns:
      id: keep
      customer_id: keep
  - suffix: actionscheduler_actions
    match: [action_id, args]
    columns:
      action_id: keep
      args:
        json:
          1.*.customer_note: filler
          1.*.user_email: email
          1.*.first_name: first-name
  - suffix: woocommerce_sessions
    match: [session_id, session_value]
    columns:
      session_id: keep
      session_value:
        serialized:
          customer.billing_postcode: postcode
          customer.billing_city: city
          customer.billing_country: keep
        address:
          - {country: customer.billing_country, city: customer.billing_city, postcode: customer.billing_postcode}
  - suffix: postmeta
    match: [meta_id, post_id, meta_key, meta_value]
    order: post_id
    columns: {meta_id: keep, post_id: keep, meta_key: keep}
    keys:
      key: meta_key
      value: meta_value
      customer: _Customer_User
      address:
        - country: _billing_country
          state: _billing_state
          city: _billing_city
          postcode: _billing_postcode
      rules:
        _customer_user: keep
        _billing_last_name: last-name
        _billing_country: keep
        _billing_state: keep
        _billing_city: city
        _billing_postcode: postcode
        _args:
          json:
            order.note: empty-all
  - suffix: options
    match: [option_id, option_name, option_value]
    columns: {option_id: keep, option_name: keep}
    keys:
      key: option_name
      value: option_value
      address:
        - {country-state: woocommerce_default_country, city: woocommerce_store_city, postcode: woocommerce_store_postcode}
      rules:
        woocommerce_default_country: keep
        woocommerce_store_city: city
        woocommerce_store_postcode: postcode
`

// M-005 D-05, D-15, D-21, risk "a pack misses a column or a key": a
// column or a key takes the rules of the fields of a JSON or serialized
// value, a table names the column of its rows' order, first-name and
// last-name need neither a user nor an order column, and the address
// rules are rules.
func TestLoadReadsJSONFieldsTheOrderColumnAndTheAddressRules(t *testing.T) {
	p, err := packs.Load([]byte(shopPack))
	if err != nil {
		t.Fatalf("Load of the pack: %v", err)
	}
	addresses, m := p.Match("wp_wc_order_addresses", "", []string{"id", "order_id", "first_name", "phone", "country"})
	if m != packs.Matched || addresses.Order() != "order_id" || addresses.User() != "" {
		t.Fatalf("Match(wp_wc_order_addresses) = %d with order %q, user %q; want order_id and no user", m, addresses.Order(), addresses.User())
	}
	for column, want := range map[string]packs.Rule{
		"first_name": packs.FirstName, "company": packs.Company, "address_1": packs.Street,
		"city": packs.City, "postcode": packs.Postcode, "phone": packs.Phone,
	} {
		if got, ok := addresses.Rule(column); !ok || got != want {
			t.Errorf("Rule(%q) = %q, %v; want %q", column, got, ok, want)
		}
	}

	actions, _ := p.Match("wp_actionscheduler_actions", "", []string{"action_id", "args"})
	if actions == nil || actions.User() != "" || actions.Order() != "" {
		t.Fatalf("the pack's actions table: %v, want one with no user or order column", actions)
	}
	if rule, ok := actions.Rule("ARGS"); !ok || rule != "" {
		t.Errorf("Rule(ARGS) = %q, %v; want no rule of its own, as its fields hold them", rule, ok)
	}
	for _, c := range []struct {
		column string
		want   packs.KeyRule
	}{
		{"Args", packs.KeyRule{JSON: true, Fields: []packs.Field{
			{Path: "1.*.customer_note", Rule: packs.Filler}, {Path: "1.*.first_name", Rule: packs.FirstName}, {Path: "1.*.user_email", Rule: packs.Email},
		}}},
		{"action_id", packs.KeyRule{Rule: packs.Keep}},
	} {
		got, ok := actions.Column(c.column)
		if !ok || got.Rule != c.want.Rule || got.JSON != c.want.JSON || !slices.Equal(got.Fields, c.want.Fields) {
			t.Errorf("Column(%q) = %+v, %v; want %+v", c.column, got, ok, c.want)
		}
	}

	postmeta, _ := p.Match("wp_postmeta", "", []string{"meta_id", "post_id", "meta_key", "meta_value"})
	if postmeta == nil || postmeta.Order() != "post_id" {
		t.Fatalf("the pack's postmeta: %v, want a table with the order column post_id", postmeta)
	}
	got, ok := postmeta.Keys().Rule("wp_postmeta", "_args")
	if want := []packs.Field{{Path: "order.note", Rule: packs.EmptyAll}}; !ok || !got.JSON || got.Rule != "" || !slices.Equal(got.Fields, want) {
		t.Errorf("Rule(_args) = %+v, %v; want the JSON fields %+v", got, ok, want)
	}
}

// M-005 D-05, D-15, risk "a pack misses a column or a key": a mistyped
// json block, a rule that the order column cannot give, or an order
// column that a matched table may lack fails the load.
func TestLoadRejectsAMalformedJSONBlockOrOrderColumn(t *testing.T) {
	const args = "        json:\n          1.*.customer_note: filler\n          1.*.user_email: email\n          1.*.first_name: first-name\n"
	for _, c := range []struct {
		name, old, new, word string // word: what the error names
	}{
		{"unknown key of a column's rule", "        json:\n", "        jsn:\n", "jsn"},
		{"json without fields", args, "        json: {}\n", "json"},
		{"json and serialized at once", args, args + "        serialized:\n          a: empty\n", "serialized"},
		{"remove inside a JSON value", "customer_note: filler", "customer_note: remove", "remove"},
		{"JSON paths that name one field", "1.*.user_email: email", "1.*.user_email: email\n          \"*.*.customer_note.x\": empty", "*.*.customer_note.x"},
		{"nickname with an order column only", "      last_name: last-name\n", "      last_name: nickname\n", "nickname"},
		{"order column not a match column", "order: order_id", "order: parent_id", "parent_id"},
	} {
		t.Run(c.name, func(t *testing.T) {
			data := strings.Replace(shopPack, c.old, c.new, 1)
			if data == shopPack {
				t.Fatalf("the case does not change the pack")
			}
			_, err := packs.Load([]byte(data))
			if err == nil {
				t.Fatalf("Load accepted the pack:\n%s", data)
			}
			if !strings.Contains(err.Error(), c.word) {
				t.Errorf("Load error %q does not name %q", err, c.word)
			}
		})
	}
}

// M-005 D-20, D-22, AC-04, risk "a pack misses a column or a key": each
// carrier of an address gives the fields of each address in it (a row's
// columns, an order post's keys, a serialized value's paths, and the
// store options, whose country and state are one value), and an order
// row or an order post names the column or key of its customer.
func TestLoadReadsTheAddressesAndTheCustomerOfATableKeysAndFields(t *testing.T) {
	p, err := packs.Load([]byte(shopPack))
	if err != nil {
		t.Fatalf("Load of the pack: %v", err)
	}
	match := func(name string, columns ...string) *packs.Table {
		t.Helper()
		table, m := p.Match(name, "", columns)
		if m != packs.Matched {
			t.Fatalf("Match(%s) = %d, want Matched", name, m)
		}
		return table
	}
	rows := match("wp_wc_order_addresses", "id", "order_id", "first_name", "phone", "country")
	if want := []packs.Address{{Country: "country", State: "state", City: "city", Postcode: "postcode"}}; !slices.Equal(rows.Addresses(), want) {
		t.Errorf("wc_order_addresses Addresses() = %+v, want %+v", rows.Addresses(), want)
	}
	if orders := match("wp_wc_orders", "id", "customer_id"); orders.Customer() != "customer_id" || orders.Addresses() != nil {
		t.Errorf("wc_orders Customer() = %q, Addresses() = %+v; want customer_id and none", orders.Customer(), orders.Addresses())
	}

	postmeta := match("wp_postmeta", "meta_id", "post_id", "meta_key", "meta_value").Keys()
	if want := []packs.Address{{Country: "_billing_country", State: "_billing_state", City: "_billing_city", Postcode: "_billing_postcode"}}; !slices.Equal(postmeta.Addresses(), want) {
		t.Errorf("postmeta Addresses() = %+v, want %+v", postmeta.Addresses(), want)
	}
	if postmeta.Customer() != "_customer_user" {
		t.Errorf("postmeta Customer() = %q, want _customer_user", postmeta.Customer())
	}

	options := match("wp_options", "option_id", "option_name", "option_value").Keys()
	if want := []packs.Address{{Country: "woocommerce_default_country", CountryState: true, City: "woocommerce_store_city", Postcode: "woocommerce_store_postcode"}}; !slices.Equal(options.Addresses(), want) {
		t.Errorf("options Addresses() = %+v, want %+v", options.Addresses(), want)
	}
	if options.Customer() != "" {
		t.Errorf("options Customer() = %q, want none", options.Customer())
	}

	session, _ := match("wp_woocommerce_sessions", "session_id", "session_value").Column("session_value")
	if want := []packs.Address{{Country: "customer.billing_country", City: "customer.billing_city", Postcode: "customer.billing_postcode"}}; !slices.Equal(session.Addresses, want) {
		t.Errorf("session_value Addresses = %+v, want %+v", session.Addresses, want)
	}
}

// M-005 D-20, D-22, AC-04, risk "a pack misses a column or a key": an
// address that names no country, a field that its place does not rule
// as its part of an address (a kept country or state, a city ruled city,
// a postcode ruled postcode), a field of two addresses, a country column
// that a matched table may lack, a key pattern or a path in another
// array, a city or postcode rule outside an address, a when block on an
// address, and a customer without an order column or not kept fail the
// load, so that no postcode or city is drawn without its country.
func TestLoadRejectsAnAddressOrCustomerThatLeavesAFieldWithoutItsCountry(t *testing.T) {
	const session = "{country: customer.billing_country, city: customer.billing_city, postcode: customer.billing_postcode}"
	for _, c := range []struct {
		name string
		edit []string // old and new text, in pairs
		word string   // what the error names
	}{
		{"unknown key of an address", []string{"          postcode: _billing_postcode", "          postcod: _billing_postcode"}, "postcod"},
		{"unknown key of a value's address", []string{"{country: customer.", "{countri: customer."}, "countri"},
		{"address without a country", []string{"{country: Country, ", "{"}, "no country"},
		{"country and country-state at once", []string{"{country-state: woocommerce_default_country, ", "{country-state: woocommerce_default_country, country: woocommerce_default_country, "}, "country-state at once"},
		{"state beside country-state", []string{"{country-state: woocommerce_default_country, ", "{country-state: woocommerce_default_country, state: woocommerce_store_state, "}, "holds the state"},
		{"address without a city or postcode", []string{session, "{country: customer.billing_country}"}, "no city or postcode"},
		{"country not kept", []string{"      country: keep\n", "      country: empty\n"}, "must be keep"},
		{"state not ruled", []string{"        _billing_state: keep\n", ""}, "_billing_state"},
		{"postcode key ruled otherwise", []string{"_billing_postcode: postcode", "_billing_postcode: keep"}, "must be postcode"},
		{"city field ruled otherwise", []string{"customer.billing_city: city", "customer.billing_city: empty"}, "must be city"},
		{"field of two addresses", []string{"      rules:\n        _customer_user", "        - {country: _billing_country, city: _billing_city}\n      rules:\n        _customer_user"}, "_billing_country"},
		{"country column not a match column", []string{"[id, order_id, first_name, phone, country]", "[id, order_id, first_name, phone]"}, "match column"},
		{"address key that is a pattern", []string{"postcode: _billing_postcode\n", "postcode: _billing_post*\n"}, "_billing_post*"},
		{"address field that is not a field of the value", []string{"city: customer.billing_city,", "city: customer.city,"}, "customer.city"},
		{"address fields in two arrays", []string{
			"customer.billing_city: city", "customer.billing_city: keep\n          other.billing_city: city",
			"city: customer.billing_city,", "city: other.billing_city,",
		}, "other.billing_city"},
		{"postcode column outside an address", []string{"      phone: phone\n", "      phone: phone\n      shipping_postcode: postcode\n"}, "shipping_postcode"},
		{"postcode key outside an address", []string{"        _billing_last_name: last-name\n", "        _billing_last_name: last-name\n        _shipping_postcode: postcode\n"}, "_shipping_postcode"},
		{"city key pattern", []string{"        _billing_last_name: last-name\n", "        _billing_last_name: last-name\n        _shipping_*: city\n"}, "_shipping_*"},
		{"postcode field outside an address", []string{"          customer.billing_country: keep\n", "          customer.billing_country: keep\n          customer.shipping_postcode: postcode\n"}, "customer.shipping_postcode"},
		{"when block on an address column", []string{"    order: order_id\n", "    order: order_id\n    when: [{column: id, value: \"1\", columns: {city: keep}}]\n"}, "field of an address"},
		{"when block with a postcode rule", []string{"    order: order_id\n", "    order: order_id\n    when: [{column: id, value: \"1\", columns: {company: postcode}}]\n"}, "company"},
		{"customer column without an order column", []string{"    order: id\n", ""}, "order:"},
		{"customer column not a match column", []string{"match: [id, customer_id]", "match: [id]"}, "customer column customer_id"},
		{"customer column not kept", []string{"      customer_id: keep\n", "      customer_id: empty\n"}, "must be keep"},
		{"customer key without an order column", []string{"    order: post_id\n", ""}, "_Customer_User"},
		{"customer key not kept", []string{"        _customer_user: keep\n", "        _customer_user: empty\n"}, "_Customer_User"},
	} {
		t.Run(c.name, func(t *testing.T) {
			data := shopPack
			for i := 0; i < len(c.edit); i += 2 {
				changed := strings.Replace(data, c.edit[i], c.edit[i+1], 1)
				if changed == data {
					t.Fatalf("edit %q does not change the pack", c.edit[i])
				}
				data = changed
			}
			_, err := packs.Load([]byte(data))
			if err == nil {
				t.Fatalf("Load accepted the pack:\n%s", data)
			}
			if !strings.Contains(err.Error(), c.word) {
				t.Errorf("Load error %q does not name %q", err, c.word)
			}
		})
	}
}

// mergePack adds to the tables of formatPack, as a second built-in pack
// adds to the core pack (M-005), and adds a table of its own.
const mergePack = `format: 1
tables:
  - suffix: usermeta
    keys:
      address:
        - {country: billing_country, postcode: billing_postcode}
      rules:
        billing_phone: phone
        First_Name: first-name
        billing_country: keep
        billing_postcode: postcode
  - suffix: posts
    order: ID
    columns:
      post_excerpt: filler
    when:
      - column: post_type
        value: shop_order
        columns:
          post_password: keep
      - column: POST_TYPE
        value: User_Request
        columns:
          post_excerpt: empty
  - suffix: wc_orders
    match: [id, customer_note, customer_id]
    order: id
    customer: customer_id
    columns:
      id: keep
      customer_id: keep
      customer_note: filler
`

// M-005 (plan: the merge of a second pack; D-20, D-22), risk "a pack
// misses a column or a key": a later pack's keys, columns, order and
// customer columns, addresses, and when blocks join the rules of an
// earlier pack's table of the same suffix, a rule or an address that
// both name the same is no conflict, and the earlier rules stay.
func TestLoadMergesALaterPackIntoTheTablesOfAnEarlierOne(t *testing.T) {
	const sameAddress = "format: 1\ntables:\n  - suffix: usermeta\n    keys: {address: [{country: BILLING_COUNTRY, postcode: billing_postcode}]}\n"
	p, err := packs.Load([]byte(formatPack), []byte(mergePack), []byte(sameAddress))
	if err != nil {
		t.Fatalf("Load of the three packs: %v", err)
	}
	usermeta, _ := p.Match("wp_usermeta", "", []string{"umeta_id", "user_id", "meta_key", "meta_value"})
	if usermeta == nil {
		t.Fatalf("the merged pack does not match usermeta")
	}
	for key, want := range map[string]packs.Rule{
		"billing_phone": packs.Phone, "first_name": packs.FirstName, "session_tokens": packs.Remove,
	} {
		if got, ok := usermeta.Keys().Rule("wp_usermeta", key); !ok || got.Rule != want {
			t.Errorf("usermeta Rule(%q) = %+v, %v; want %q", key, got, ok, want)
		}
	}
	if got, want := usermeta.Keys().Addresses(), []packs.Address{{Country: "billing_country", Postcode: "billing_postcode"}}; !slices.Equal(got, want) {
		t.Errorf("usermeta Addresses() = %+v, want %+v", got, want)
	}

	posts, _ := p.Match("wp_posts", "", []string{"ID", "post_type", "post_title"})
	if posts == nil || posts.Order() != "id" {
		t.Fatalf("the merged posts: %v, want a table with the order column id", posts)
	}
	for _, c := range []struct {
		value, column string
		want          packs.Rule
	}{
		{"shop_order", "post_password", packs.Keep},
		{"shop_order", "post_excerpt", packs.Filler},
		{"user_request", "post_excerpt", packs.Empty},
		{"user_request", "post_title", packs.Email},
		{"post", "post_password", packs.PostPassword},
	} {
		if got, ok := posts.RowRule([]string{c.value}, c.column); !ok || got != c.want {
			t.Errorf("posts RowRule(%q, %q) = %q, %v; want %q", c.value, c.column, got, ok, c.want)
		}
	}

	if orders, m := p.Match("wp_wc_orders", "", []string{"id", "customer_note", "customer_id"}); m != packs.Matched || orders.Order() != "id" || orders.Customer() != "customer_id" {
		t.Errorf("Match(wp_wc_orders) = %d, want the later pack's own table with its customer column", m)
	}
}

// M-005 (plan: the merge never picks a winner silently), risk "a pack
// misses a column or a key": a third pack that rules a key, a column, a
// when value's column, a table's own columns, or an address field
// otherwise than the packs before it fails the load, and the error
// names the pack.
func TestLoadRejectsAPackThatRulesAnEarlierPacksTableDifferently(t *testing.T) {
	for _, c := range []struct {
		name, table, word string // table: the third pack's table; word: what the error names
	}{
		{"a key", "suffix: usermeta\n    keys: {rules: {BILLING_PHONE: empty}}", "BILLING_PHONE"},
		{"a key's serialized fields", "suffix: usermeta\n    keys: {rules: {_wp_attachment_metadata: {serialized: {image_meta.credit: keep}}}}", "_wp_attachment_metadata"},
		{"a key pattern that meets one of an earlier pack", "suffix: usermeta\n    keys: {rules: {\"*transient_x\": keep}}", "*transient_x"},
		{"a column", "suffix: posts\n    columns: {post_excerpt: keep}", "post_excerpt"},
		{"a when value's column", "suffix: posts\n    when: [{column: post_type, value: SHOP_ORDER, columns: {post_password: empty}}]", "post_password"},
		{"a when block on another column", "suffix: posts\n    when: [{column: post_title, value: x, columns: {post_title: keep}}]", "post_title"},
		{"the order column", "suffix: wc_orders\n    order: customer_note", "customer_note"},
		{"the customer column", "suffix: wc_orders\n    customer: customer_note", "customer_note"},
		{"an address with a field of an earlier pack's address", "suffix: usermeta\n    keys: {address: [{country: shipping_country, postcode: billing_postcode}], rules: {shipping_country: keep}}", "billing_postcode"},
		{"the user column", "suffix: usermeta\n    user: umeta_id", "umeta_id"},
		{"the key column", "suffix: usermeta\n    keys: {key: umeta_id}", "umeta_id"},
		{"match columns", "suffix: posts\n    match: [ID]", "match"},
	} {
		t.Run(c.name, func(t *testing.T) {
			third := "format: 1\ntables:\n  - " + c.table + "\n"
			_, err := packs.Load([]byte(formatPack), []byte(mergePack), []byte(third))
			if err == nil {
				t.Fatalf("Load accepted the third pack:\n%s", third)
			}
			if !strings.Contains(err.Error(), c.word) || !strings.HasPrefix(err.Error(), "pack 3: ") {
				t.Errorf("Load error %q does not name pack 3 and %q", err, c.word)
			}
		})
	}
}

// locationsPack holds a table of each role of M-005 D-26: tax rates, tax
// rate locations, and shipping zone locations.
const locationsPack = `format: 1
tables:
  - suffix: woocommerce_tax_rates
    match: [tax_rate_id, tax_rate_country, tax_rate_state]
    locations: {role: tax-rate, id: Tax_Rate_ID, country: tax_rate_country, state: tax_rate_state}
    columns:
      tax_rate: keep
  - suffix: woocommerce_tax_rate_locations
    match: [tax_rate_id, location_code, location_type]
    locations: {role: tax-rate-location, id: tax_rate_id, code: location_code, type: location_type}
  - suffix: woocommerce_shipping_zone_locations
    match: [zone_id, location_code, location_type]
    locations: {role: zone-location, id: zone_id, code: location_code, type: location_type}
`

// M-005 D-26, AC-04 (risk: tax or shipping rules stop matching): a table
// names the role of its location rows and the columns the run reads from
// them, in lower case; its match columns need no rule, and a table
// without the key has none.
func TestLoadReadsTheLocationsOfATable(t *testing.T) {
	p, err := packs.Load([]byte(locationsPack), []byte(shopPack))
	if err != nil {
		t.Fatalf("Load of the packs: %v", err)
	}
	for _, c := range []struct {
		name    string
		columns []string
		want    packs.Locations
	}{
		{"wp_woocommerce_tax_rates", []string{"tax_rate_id", "tax_rate_country", "tax_rate_state", "tax_rate"},
			packs.Locations{Role: packs.TaxRate, ID: "tax_rate_id", Country: "tax_rate_country", State: "tax_rate_state"}},
		{"wp_woocommerce_tax_rate_locations", []string{"location_id", "location_code", "tax_rate_id", "location_type"},
			packs.Locations{Role: packs.TaxRateLocation, ID: "tax_rate_id", Code: "location_code", Type: "location_type"}},
		{"wp_woocommerce_shipping_zone_locations", []string{"location_id", "zone_id", "location_code", "location_type"},
			packs.Locations{Role: packs.ZoneLocation, ID: "zone_id", Code: "location_code", Type: "location_type"}},
	} {
		table, m := p.Match(c.name, "", c.columns)
		if m != packs.Matched || table.Locations() == nil || *table.Locations() != c.want {
			t.Errorf("Match(%s) = %d with locations %+v, want %+v", c.name, m, table.Locations(), c.want)
		}
	}
	if orders, _ := p.Match("wp_wc_orders", "", []string{"id", "customer_id"}); orders == nil || orders.Locations() != nil {
		t.Errorf("wc_orders Locations() = %+v, want none", orders.Locations())
	}
}

// M-005 D-26 (risk: tax or shipping rules stop matching, or a pack
// misses a column): a locations key with an unknown or missing role, a
// column that its role does not read or that it leaves out, a column
// that a matched table may lack, a rule that would change a row, a rule
// of another kind on the table, or a second pack that names other
// locations fails the load.
func TestLoadRejectsALocationsKeyThatCannotBeReadOrWouldChangeARow(t *testing.T) {
	const zone = "{role: zone-location, id: zone_id, code: location_code, type: location_type}"
	for _, c := range []struct {
		name, old, new, word string // word: what the error names
	}{
		{"unknown key", "{role: tax-rate, id:", "{role: tax-rate, rate:", "rate"},
		{"unknown role", "role: tax-rate,", "role: tax_rate,", "tax_rate"},
		{"no role", zone, "{id: zone_id, code: location_code, type: location_type}", "no role"},
		{"a column the role does not read", zone, "{role: zone-location, id: zone_id, code: location_code, type: location_type, country: zone_id}", "country"},
		{"a column the role reads left out", zone, "{role: zone-location, id: zone_id, code: location_code}", "type"},
		{"one column in two roles", zone, "{role: zone-location, id: zone_id, code: zone_id, type: location_type}", "zone_id"},
		{"a column that is not a match column", "match: [zone_id, location_code, location_type]", "match: [zone_id, location_code]", "location_type"},
		{"a rule other than keep", "      tax_rate: keep\n", "      tax_rate: empty\n", "tax_rate"},
		{"keys", zone + "\n", zone + "\n    columns: {location_code: keep}\n    keys: {key: location_code, value: location_type}\n", "no keys"},
		{"an order column", zone + "\n", zone + "\n    order: zone_id\n", "no order column"},
		{"a when block", zone + "\n", zone + "\n    columns: {zone_id: keep}\n    when: [{column: zone_id, value: \"1\", columns: {zone_id: keep}}]\n", "no when"},
	} {
		t.Run(c.name, func(t *testing.T) {
			data := strings.Replace(locationsPack, c.old, c.new, 1)
			if data == locationsPack {
				t.Fatalf("edit %q does not change the pack", c.old)
			}
			_, err := packs.Load([]byte(data))
			if err == nil {
				t.Fatalf("Load accepted the pack:\n%s", data)
			}
			if !strings.Contains(err.Error(), c.word) {
				t.Errorf("Load error %q does not name %q", err, c.word)
			}
		})
	}
	t.Run("a later pack with other locations", func(t *testing.T) {
		later := "format: 1\ntables:\n  - suffix: woocommerce_tax_rate_locations\n" +
			"    locations: {role: zone-location, id: tax_rate_id, code: location_code, type: location_type}\n"
		_, err := packs.Load([]byte(locationsPack), []byte(later))
		if err == nil || !strings.HasPrefix(err.Error(), "pack 2: ") || !strings.Contains(err.Error(), "locations") {
			t.Errorf("Load error %v, want one of pack 2 that names the locations", err)
		}
	})
}

// whenFieldsPack rules the fields of a column's JSON value in a when
// block (M-005 report D-30), with else: hash for the MD5 that a long
// action keeps in args.
const whenFieldsPack = `format: 1
tables:
  - suffix: actionscheduler_actions
    match: [action_id, hook, args]
    columns:
      action_id: keep
      hook: keep
      args: hash
    when:
      - column: hook
        value: woocommerce_send_queued_transactional_email
        columns:
          args:
            json:
              1.0.customer_note: filler
            else: hash
`

// M-005 report D-30, risk "a pack misses a column or a key": a when
// block gives a column the rules of its JSON fields, with else: hash, in
// the rows of its value only; every other row keeps the table's rule.
func TestWhenBlockRulesTheFieldsOfAColumnInItsRowsOnly(t *testing.T) {
	p, err := packs.Load([]byte(whenFieldsPack))
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	actions, m := p.Match("wp_actionscheduler_actions", "", []string{"action_id", "hook", "args"})
	if m != packs.Matched {
		t.Fatalf("Match = %d, want Matched", m)
	}
	got, ok := actions.RowColumn([]string{"WooCommerce_Send_Queued_Transactional_Email"}, "ARGS")
	want := []packs.Field{{Path: "1.0.customer_note", Rule: packs.Filler}}
	if !ok || got.Rule != "" || !got.JSON || got.Else != packs.Hash || !slices.Equal(got.Fields, want) {
		t.Errorf("RowColumn(queued email, args) = %+v, %v; want the JSON fields %+v with else hash", got, ok, want)
	}
	if rule, ok := actions.RowRule([]string{"woocommerce_send_queued_transactional_email"}, "args"); !ok || rule != "" {
		t.Errorf("RowRule(queued email, args) = %q, %v; want no rule of its own, as its fields hold them", rule, ok)
	}
	if got, ok := actions.RowColumn([]string{"track_partial_download"}, "args"); !ok || got.Rule != packs.Hash || got.Fields != nil {
		t.Errorf("RowColumn(track_partial_download, args) = %+v, %v; want the table's hash", got, ok)
	}
}

// M-005 report D-30, risk "a pack misses a column or a key": a mistyped
// field block in a when block, an else rule other than hash or without
// fields, or a later pack that rules a when value's fields otherwise
// fails the load.
func TestLoadRejectsAMalformedWhenFieldBlockOrElse(t *testing.T) {
	const fields = "            json:\n              1.0.customer_note: filler\n            else: hash\n"
	for _, c := range []struct {
		name, old, new, word string // word: what the error names
	}{
		{"when json without fields", fields, "            json: {}\n", "json"},
		{"remove inside a when JSON value", "customer_note: filler", "customer_note: remove", "remove"},
		{"postcode field outside an address", "customer_note: filler", "customer_note: postcode", "customer_note"},
		{"unknown key of a when field block", "            else: hash\n", "            otherwise: hash\n", "otherwise"},
		{"else other than hash", "else: hash", "else: keep", "else"},
		{"else without fields", fields, "            else: hash\n", "one of serialized and json"},
		{"else that is a list", "      args: hash\n", "      args: {json: {a: empty}, else: [hash]}\n", "else"},
	} {
		t.Run(c.name, func(t *testing.T) {
			data := strings.Replace(whenFieldsPack, c.old, c.new, 1)
			if data == whenFieldsPack {
				t.Fatalf("the case does not change the pack")
			}
			_, err := packs.Load([]byte(data))
			if err == nil {
				t.Fatalf("Load accepted the pack:\n%s", data)
			}
			if !strings.Contains(err.Error(), c.word) {
				t.Errorf("Load error %q does not name %q", err, c.word)
			}
		})
	}
	later := func(rule string) []byte {
		return []byte("format: 1\ntables:\n  - suffix: actionscheduler_actions\n    when:\n" +
			"      - {column: hook, value: woocommerce_send_queued_transactional_email, columns: {args: " + rule + "}}\n")
	}
	if _, err := packs.Load([]byte(whenFieldsPack), later("{json: {1.0.customer_note: filler}, else: hash}")); err != nil {
		t.Errorf("Load of a later pack with the same when fields: %v", err)
	}
	for _, rule := range []string{"{json: {1.0.customer_note: empty}, else: hash}", "{json: {1.0.customer_note: filler}}", "filler"} {
		_, err := packs.Load([]byte(whenFieldsPack), later(rule))
		if err == nil || !strings.HasPrefix(err.Error(), "pack 2: ") || !strings.Contains(err.Error(), "args") {
			t.Errorf("Load of a later pack whose when block rules args %s: %v, want an error of pack 2 that names args", rule, err)
		}
	}
}

// recursivePack rules a JSON property wherever it sits (M-005 report
// D-32), beside a fixed path that it cannot meet.
const recursivePack = `format: 1
tables:
  - suffix: actionscheduler_actions
    match: [action_id, args]
    columns:
      action_id: keep
      args:
        json:
          '**.customer_note': filler
          0.order_id: keep
`

// M-005 report D-32, risks "a pack misses a column or a key" and "a
// rewritten value breaks the dump": a recursive path **.<property> loads
// in a json: block only (with empty-all, in a serialized: one too:
// TestLoadTakesEmptyAllOnARecursivePath), in that one form, never as an
// address field, and never beside a path that can name its strings.
func TestLoadReadsARecursiveJSONPathAndRejectsItElsewhere(t *testing.T) {
	p, err := packs.Load([]byte(recursivePack))
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	actions, _ := p.Match("wp_actionscheduler_actions", "", []string{"action_id", "args"})
	got, ok := actions.Column("args")
	want := []packs.Field{{Path: "**.customer_note", Rule: packs.Filler}, {Path: "0.order_id", Rule: packs.Keep}}
	if !ok || !got.JSON || !slices.Equal(got.Fields, want) {
		t.Errorf("Column(args) = %+v, %v; want the JSON fields %+v", got, ok, want)
	}
	const field = "'**.customer_note': filler"
	for _, c := range []struct {
		name, old, new, word string // word: what the error names
	}{
		{"in a serialized value", "json:", "serialized:", "only in a json: path"},
		{"not first", field, "'a.**.customer_note': filler", "**.<property>"},
		{"two parts after it", field, "'**.a.customer_note': filler", "**.<property>"},
		{"alone", field, "'**': filler", "**.<property>"},
		{"a * property", field, "'**.*': filler", "**.<property>"},
		{"an index", field, "'**.12': filler", "index"},
		{"a fixed path through its property", "0.order_id", "0.customer_note.x", "can name one field"},
		{"a fixed path ending at its property", "0.order_id", "0.customer_note", "can name one field"},
		{"an empty-all path", "0.order_id: keep", "0.order_id: empty-all", "can name one field"},
		{"twice", "0.order_id: keep", "'**.customer_note': empty", "can name one field"},
		{"an address field", "          0.order_id: keep\n",
			"          '**.country': keep\n          '**.city': city\n        address:\n          - {country: '**.country', city: '**.city'}\n",
			"recursive"},
	} {
		t.Run(c.name, func(t *testing.T) {
			data := strings.Replace(recursivePack, c.old, c.new, 1)
			if data == recursivePack {
				t.Fatalf("the case does not change the pack")
			}
			_, err := packs.Load([]byte(data))
			if err == nil {
				t.Fatalf("Load accepted the pack:\n%s", data)
			}
			if !strings.Contains(err.Error(), c.word) {
				t.Errorf("Load error %q does not name %q", err, c.word)
			}
		})
	}
}

// recursiveAllPack empties each value of a property wherever it sits,
// in a JSON and in a serialized value, beside a recursive path of
// another property that can sit inside it (M-007 record D-16).
const recursiveAllPack = `format: 1
tables:
  - suffix: actionscheduler_actions
    match: [action_id, args, extended_args]
    columns:
      action_id: keep
      args:
        json:
          '**.source': empty-all
          '**.name': name
          0.order_id: keep
      extended_args:
        serialized:
          '**.source': empty-all
          0.order_id: keep
`

// M-007 record D-16 (F-12), risk "a pack misses a column or a key":
// empty-all stands on a recursive path, in a json: and a serialized:
// value, beside a recursive path of another property; a fixed path that
// holds its property, a second recursive path of its property, or a
// recursive path of another rule in a serialized: value fails the load.
func TestLoadTakesEmptyAllOnARecursivePath(t *testing.T) {
	p, err := packs.Load([]byte(recursiveAllPack))
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	actions, _ := p.Match("wp_actionscheduler_actions", "", []string{"action_id", "args", "extended_args"})
	for col, want := range map[string][]packs.Field{
		"args":          {{Path: "**.name", Rule: packs.Name}, {Path: "**.source", Rule: packs.EmptyAll}, {Path: "0.order_id", Rule: packs.Keep}},
		"extended_args": {{Path: "**.source", Rule: packs.EmptyAll}, {Path: "0.order_id", Rule: packs.Keep}},
	} {
		if got, ok := actions.Column(col); !ok || !slices.Equal(got.Fields, want) {
			t.Errorf("Column(%s) = %+v, %v; want the fields %+v", col, got, ok, want)
		}
	}
	for _, c := range []struct {
		name, old, new, word string // word: what the error names
	}{
		{"a fixed path ending at its property", "          0.order_id: keep\n      extended_args",
			"          0.source: keep\n      extended_args", "can name one field"},
		{"a fixed path through its property", "          0.order_id: keep\n      extended_args",
			"          0.source.id: keep\n      extended_args", "can name one field"},
		{"its property twice", "'**.name': name", "'**.source': empty", "can name one field"},
		{"another rule in a serialized value", "          '**.source': empty-all\n          0.order_id: keep\n",
			"          '**.source': empty\n          0.order_id: keep\n", "only in a json: path"},
	} {
		t.Run(c.name, func(t *testing.T) {
			data := strings.Replace(recursiveAllPack, c.old, c.new, 1)
			if data == recursiveAllPack {
				t.Fatalf("the case does not change the pack")
			}
			_, err := packs.Load([]byte(data))
			if err == nil {
				t.Fatalf("Load accepted the pack:\n%s", data)
			}
			if !strings.Contains(err.Error(), c.word) {
				t.Errorf("Load error %q does not name %q", err, c.word)
			}
		})
	}
}

// actionPack has a table of each whole-table choice of M-006 D-01: keep
// and empty with no match columns, and sweep with match columns that
// need no rule, a column rule, and key rules.
const actionPack = `format: 1
tables:
  - suffix: acme_log
    action: keep
  - suffix: acme_cache
    action: empty
  - suffix: acme_queue
    action: sweep
    match: [id, opt_name, opt_value]
    columns: {opt_name: keep, email: email}
    keys:
      key: opt_name
      value: opt_value
      rules: {acme_secret: remove}
`

// M-006 D-01, risk "a pack misses a column or a key": a table loads with
// its action, a keep or empty table with no match columns matches by its
// name alone, also where the dump gives no column names, a sweep table
// keeps its rules, and a table with match columns or column rules whose
// columns are unknown is still ColumnsUnknown, so the run stops rather
// than leave a ruled column unruled.
func TestATableWithAnActionLoadsAndMatchesByItsName(t *testing.T) {
	p, err := packs.Load([]byte(actionPack))
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	for _, c := range []struct {
		name    string
		columns []string
		match   packs.Match
		action  packs.Action
	}{
		{"wp_acme_log", nil, packs.Matched, packs.ActionKeep},
		{"wp_acme_log", []string{"id", "message"}, packs.Matched, packs.ActionKeep},
		{"wp_acme_cache", nil, packs.Matched, packs.ActionEmpty},
		{"wp_acme_queue", []string{"id", "opt_name", "opt_value", "email"}, packs.Matched, packs.ActionSweep},
		{"wp_acme_queue", nil, packs.ColumnsUnknown, packs.ActionSweep},
	} {
		tbl, m := p.Match(c.name, "", c.columns)
		if m != c.match || tbl == nil || tbl.Action() != c.action {
			t.Errorf("Match(%s, %v) = %v; want %v with action %s", c.name, c.columns, m, c.match, c.action)
		}
	}
	if tbl, m := p.Match("wp_2_acme_log", "wp_", nil); m != packs.ColumnsUnknown || tbl == nil {
		t.Errorf("Match(wp_2_acme_log, prefix wp_) = %v; want ColumnsUnknown, as the prefix does not fit", m)
	}
	queue, _ := p.Match("wp_acme_queue", "", []string{"id", "opt_name", "opt_value"})
	if r, _ := queue.Rule("email"); r != packs.Email {
		t.Errorf("sweep table: column email rule %q, want email", r)
	}
	if r, _ := queue.Keys().Rule("wp_acme_queue", "acme_secret"); r.Rule != packs.Remove {
		t.Errorf("sweep table: key acme_secret rule %q, want remove", r.Rule)
	}
}

// M-006 D-01, risk "a pack misses a column or a key": a keep or empty
// table that also gives rules, a user, order, or customer column, or a
// locations key, a sweep table with a locations key, and two packs that
// give one table different actions fail to load and name the table, so
// that no rule is silently left out.
func TestLoadRejectsAnActionBesideWhatItDoesNotTake(t *testing.T) {
	for _, c := range []struct{ name, table string }{
		{"keep with a when block", "action: keep\n    match: [kind]\n    when: [{column: kind, value: x, columns: {kind: keep}}]"},
		{"keep with an address", "action: keep\n    match: [c]\n    address: [{country: c, city: t}]"},
		{"empty with a user column", "action: empty\n    match: [uid]\n    user: uid"},
		{"empty with an order column", "action: empty\n    match: [oid]\n    order: oid"},
		{"keep with a locations key", "action: keep\n    match: [i, c, s]\n    locations: {role: tax-rate, id: i, country: c, state: s}"},
		{"sweep with a locations key", "action: sweep\n    match: [i, c, s]\n    locations: {role: tax-rate, id: i, country: c, state: s}"},
	} {
		t.Run(c.name, func(t *testing.T) {
			data := "format: 1\ntables:\n  - suffix: acme_t\n    " + c.table + "\n"
			_, err := packs.Load([]byte(data))
			if err == nil || !strings.Contains(err.Error(), "acme_t") || !strings.Contains(err.Error(), "action") {
				t.Errorf("Load error %v of\n%s\ndoes not reject the action of acme_t", err, data)
			}
		})
	}
	other := []byte("format: 1\ntables:\n  - suffix: acme_log\n    action: empty\n")
	if _, err := packs.Load([]byte(actionPack), other); err == nil || !strings.HasPrefix(err.Error(), "pack 2: ") || !strings.Contains(err.Error(), "action") {
		t.Errorf("Load of two packs with two actions for acme_log: %v; want an error of pack 2 that names the action", err)
	}
}

// M-006 AC-07 (an error at its line), risk "an original value appears in
// a log, a report, or an error": a document that the YAML library cannot
// read fails with the line of the fault and a reason of the packs' own,
// never the library's message, which quotes the value.
func TestALoadErrorNamesItsLineAndNoValue(t *testing.T) {
	for _, c := range []struct {
		name, doc string
		line      int
		word      string // what the reason names
	}{
		{"a format that is no number", "format: planted\n", 1, "wrong type"},
		{"match columns that are no list", "format: 1\ntables:\n  - suffix: t\n    match: planted\n", 4, "wrong type"},
		{"a value's address that is no list", "format: 1\ntables:\n  - suffix: t\n    match: [id]\n    columns:\n      id: keep\n      v:\n        serialized: {a: keep}\n        address: planted\n", 9, "wrong type"},
		{"a key named twice", "format: 1\ntables:\n  - suffix: t\n    match: [id]\n    match: [planted]\n", 5, "match"},
		{"a broken list", "format: 1\ntables:\n  - suffix: [planted\n", 4, "not valid YAML"},
	} {
		t.Run(c.name, func(t *testing.T) {
			_, _, err := packs.LoadWithConfig([]byte(c.doc))
			var le *packs.LoadError
			if !errors.As(err, &le) {
				t.Fatalf("LoadWithConfig error %v, want a *LoadError", err)
			}
			if le.Pack != "" || le.Line != c.line || !strings.Contains(le.Err.Error(), c.word) {
				t.Errorf("LoadError %q of pack %q at line %d; want the config at line %d naming %q", le.Err, le.Pack, le.Line, c.line, c.word)
			}
			if strings.Contains(err.Error(), "planted") {
				t.Errorf("the error %q quotes a value of the document", err)
			}
		})
	}
}

// overrideKindsBase and overrideKindsConfig: a config that rules
// otherwise the order and customer columns, a JSON column's fields by a
// path that meets them, the customer key, and a locations key of a pack,
// the M-006 D-02 kinds that config_test.go leaves out, and an action on a
// pack's table, which takes the table whole (D-19).
const (
	overrideKindsBase = `format: 1
tables:
  - suffix: orders
    match: [id, ref, cust, cust2, meta_key, meta_value]
    order: id
    customer: cust
    columns:
      id: keep
      ref: keep
      cust: keep
      cust2: keep
      meta_key: keep
      data: {json: {a.b: empty, a.c: empty}}
    keys:
      key: meta_key
      value: meta_value
      customer: _customer
      rules: {_customer: keep, _customer2: keep}
  - suffix: rates
    match: [rid, rc, rs]
    locations: {role: tax-rate, id: rid, country: rc, state: rs}
  - suffix: acme_log
    action: sweep
`
	overrideKindsConfig = `format: 1
tables:
  - suffix: orders
    order: ref
    customer: cust2
    columns:
      data: {json: {a.*: keep}}
    keys: {customer: _customer2}
  - suffix: rates
    locations: {role: tax-rate, id: rid, country: rs, state: rc}
  - suffix: acme_log
    action: keep
`
)

// M-006 D-02, D-19 (AC-04), risk "a pack misses a column or a key": the
// config replaces the order and customer columns, the customer key, and
// a locations key, and its action takes the pack's table acme_log whole;
// a field path of the config that can name a field of the pack's
// replaces it, so no two paths meet; and each replaced rule and the
// table taken are listed word for word, sorted by suffix, then by rule.
func TestAConfigReplacesTheOtherKindsOfRules(t *testing.T) {
	p, overrides, err := packs.LoadWithConfig([]byte(overrideKindsConfig), []byte(overrideKindsBase))
	if err != nil {
		t.Fatalf("LoadWithConfig: %v", err)
	}
	orders, _ := p.Match("wp_orders", "", []string{"id", "ref", "cust", "cust2", "meta_key", "meta_value"})
	data, _ := orders.Column("data")
	if orders.Order() != "ref" || orders.Customer() != "cust2" || orders.Keys().Customer() != "_customer2" ||
		!slices.Equal(data.Fields, []packs.Field{{Path: "a.*", Rule: packs.Keep}}) {
		t.Errorf("orders: order %q, customer %q, customer key %q, data fields %v; want the config's ref, cust2, _customer2, and a.* keep",
			orders.Order(), orders.Customer(), orders.Keys().Customer(), data.Fields)
	}
	rates, _ := p.Match("wp_rates", "", []string{"rid", "rc", "rs"})
	if l := rates.Locations(); l == nil || l.Country != "rs" || l.State != "rc" {
		t.Errorf("rates: locations %+v, want the config's", l)
	}
	if log, _ := p.Match("wp_acme_log", "", nil); log == nil || log.Action() != packs.ActionKeep {
		t.Errorf("acme_log: want the config's action keep")
	}
	want := []packs.Override{
		{Suffix: "acme_log", What: "table, taken by acme_log"},
		{Suffix: "orders", What: "customer column cust"},
		{Suffix: "orders", What: "customer key _customer"},
		{Suffix: "orders", What: "field data.a.b"},
		{Suffix: "orders", What: "field data.a.c"},
		{Suffix: "orders", What: "order column id"},
		{Suffix: "rates", What: "locations"},
	}
	if !slices.Equal(overrides, want) {
		t.Errorf("replaced rules %+v, want %+v", overrides, want)
	}
}

// M-006 D-02, risk "a pack misses a column or a key": a config rule that
// changes the city rule of a pack's address takes the city out of the
// address, so the config loads; a config that names one suffix twice
// fails, so that no config rule replaces another silently; a config with
// an empty table list loads, and a pack with none still fails.
func TestAConfigChangesAnAddressFieldAndNamesEachSuffixOnce(t *testing.T) {
	const base = "format: 1\ntables:\n  - suffix: shops\n    match: [id, country, city]\n    address: [{country: country, city: city}]\n    columns: {id: keep, country: keep, city: city}\n"
	p, overrides, err := packs.LoadWithConfig([]byte("format: 1\ntables:\n  - suffix: shops\n    columns: {city: keep}\n"), []byte(base))
	if err != nil {
		t.Fatalf("LoadWithConfig of a config that keeps an address's city: %v", err)
	}
	shops, _ := p.Match("wp_shops", "", []string{"id", "country", "city"})
	if r, _ := shops.Rule("city"); r != packs.Keep || len(shops.Addresses()) != 0 ||
		!slices.Equal(overrides, []packs.Override{{Suffix: "shops", What: "column city"}}) {
		t.Errorf("city %q, addresses %+v, replaced %+v; want keep, no address, and column city", r, shops.Addresses(), overrides)
	}

	twice := "format: 1\ntables:\n  - suffix: acme_log\n    action: keep\n  - suffix: ACME_LOG\n    action: empty\n"
	if _, _, err := packs.LoadWithConfig([]byte(twice), []byte(base)); err == nil || !strings.Contains(err.Error(), "table 2") {
		t.Errorf("LoadWithConfig of a config with one suffix twice: %v; want an error of table 2", err)
	}
	if _, _, err := packs.LoadWithConfig([]byte("format: 1\ntables: []\n"), []byte(base)); err != nil {
		t.Errorf("LoadWithConfig of a config with an empty table list: %v", err)
	}
	if _, err := packs.Load([]byte(base), []byte("format: 1\ntables: []\n")); err == nil {
		t.Errorf("Load accepted a pack with an empty table list")
	}
}

// literalBase rules a column, a when block's column, a key, and a
// serialized and a JSON field with the literal rule of M-007 D-07.
const literalBase = `format: 1
tables:
  - suffix: things
    match: [id, kind, lock]
    columns:
      id: keep
      kind: keep
      lock: {value: "https://example.invalid/é"}
      data:
        serialized: {site.url: {value: "lock A"}, site.name: empty}
      payload:
        json: {"**.url": {value: "lock B"}}
    when:
      - column: kind
        value: copy
        columns:
          lock: {value: "lock C"}
  - suffix: thingmeta
    match: [meta_id, meta_key, meta_value]
    columns: {meta_id: keep, meta_key: keep}
    keys:
      key: meta_key
      value: meta_value
      rules:
        siteurl: {value: "lock D"}
`

// M-007 D-07, AC-04, risk "a pack misses a column or a key": the literal
// rule {value: "<text>"} loads on a column, a when block's column, a key,
// and a serialized and a JSON field, each with its text, UTF-8 included.
func TestLoadReadsTheLiteralRuleOfAColumnAKeyAndAField(t *testing.T) {
	p, err := packs.Load([]byte(literalBase))
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	things, _ := p.Match("wp_things", "", []string{"id", "kind", "lock"})
	if r, _ := things.Column("lock"); r.Rule != packs.Literal || r.Value != "https://example.invalid/é" {
		t.Errorf("column lock: %+v, want the literal rule of its text", r)
	}
	if r, _ := things.RowColumn([]string{"COPY"}, "lock"); r.Rule != packs.Literal || r.Value != "lock C" {
		t.Errorf("column lock where kind is copy: %+v, want the when block's literal rule", r)
	}
	if r, _ := things.Column("data"); !slices.Equal(r.Fields, []packs.Field{{Path: "site.name", Rule: packs.Empty}, {Path: "site.url", Rule: packs.Literal, Value: "lock A"}}) {
		t.Errorf("column data: fields %+v, want site.url the literal rule beside site.name empty", r.Fields)
	}
	if r, _ := things.Column("payload"); !r.JSON || !slices.Equal(r.Fields, []packs.Field{{Path: "**.url", Rule: packs.Literal, Value: "lock B"}}) {
		t.Errorf("column payload: %+v, want the JSON field **.url the literal rule", r)
	}
	meta, _ := p.Match("wp_thingmeta", "", []string{"meta_id", "meta_key", "meta_value"})
	if r, ok := meta.Keys().Rule("wp_thingmeta", "SiteURL"); !ok || r.Rule != packs.Literal || r.Value != "lock D" {
		t.Errorf("key siteurl: %+v, %v; want the literal rule", r, ok)
	}
}

// M-007 D-07, risk "a pack misses a column or a key": a literal rule
// whose value is no text, is empty, sits beside another key, or is
// written as a rule name fails the load, on a column, a key, and a
// field, and the error names the rule but quotes no value.
func TestLoadRejectsALiteralRuleThatIsNoText(t *testing.T) {
	for _, c := range []struct {
		name, old, new, word string // word: what the error names
	}{
		{"a number", `lock: {value: "https://example.invalid/é"}`, "lock: {value: 1234}", "not a text"},
		{"a boolean", `lock: {value: "https://example.invalid/é"}`, "lock: {value: true}", "not a text"},
		{"a null", `lock: {value: "https://example.invalid/é"}`, "lock: {value: null}", "not a text"},
		{"a list", `lock: {value: "https://example.invalid/é"}`, "lock: {value: [planted]}", "not a text"},
		{"a map", `lock: {value: "https://example.invalid/é"}`, "lock: {value: {planted: x}}", "not a text"},
		{"an empty text", `lock: {value: "https://example.invalid/é"}`, `lock: {value: ""}`, "empty text"},
		{"a rule name", `lock: {value: "https://example.invalid/é"}`, "lock: value", "map"},
		{"another key beside it", `lock: {value: "https://example.invalid/é"}`, `lock: {value: "planted", json: {a: empty}}`, "one key"},
		{"a key's number", `siteurl: {value: "lock D"}`, "siteurl: {value: 42}", "not a text"},
		{"a field's number", `site.url: {value: "lock A"}`, "site.url: {value: 7.5}", "not a text"},
		{"a JSON field's empty text", `"**.url": {value: "lock B"}`, `"**.url": {value: ''}`, "empty text"},
		{"a when column's list", `lock: {value: "lock C"}`, "lock: {value: [planted]}", "not a text"},
	} {
		t.Run(c.name, func(t *testing.T) {
			data := strings.Replace(literalBase, c.old, c.new, 1)
			if data == literalBase {
				t.Fatalf("the case does not change the pack")
			}
			_, err := packs.Load([]byte(data))
			if err == nil {
				t.Fatalf("Load accepted the pack:\n%s", data)
			}
			if !strings.Contains(err.Error(), c.word) || !strings.Contains(err.Error(), "value") {
				t.Errorf("Load error %q does not name the rule value and %q", err, c.word)
			}
			if strings.Contains(err.Error(), "planted") || strings.Contains(err.Error(), "example.invalid") {
				t.Errorf("Load error %q quotes a value of the pack", err)
			}
		})
	}
}

// M-007 D-07 (the merge never picks a winner silently), M-006 D-02: a
// later pack that rules a column, a key, or a field with another
// literal text fails the load, and the same text loads; a config with
// another text replaces the pack's rule and lists it.
func TestTwoPacksWhoseLiteralTextsDifferFailAndAConfigReplacesOne(t *testing.T) {
	for _, c := range []struct {
		name, table, word string // table: the later pack's table; word: what the error names
	}{
		{"a column", `suffix: things
    columns: {lock: {value: "https://example.invalid/e"}}`, "lock"},
		{"a key", `suffix: thingmeta
    keys: {rules: {SITEURL: {value: "lock E"}}}`, "SITEURL"},
		{"a field", `suffix: things
    columns: {data: {serialized: {site.url: {value: "lock E"}, site.name: empty}}}`, "data"},
		{"a literal against a rule name", `suffix: things
    columns: {lock: url}`, "lock"},
	} {
		t.Run(c.name, func(t *testing.T) {
			later := "format: 1\ntables:\n  - " + c.table + "\n"
			_, err := packs.Load([]byte(literalBase), []byte(later))
			if err == nil {
				t.Fatalf("Load accepted the later pack:\n%s", later)
			}
			if !strings.Contains(err.Error(), c.word) || !strings.HasPrefix(err.Error(), "pack 2: ") || strings.Contains(err.Error(), "lock E") {
				t.Errorf("Load error %q does not name pack 2 and %q, or quotes a text", err, c.word)
			}
		})
	}
	same := "format: 1\ntables:\n  - suffix: things\n    columns: {lock: {value: \"https://example.invalid/é\"}}\n"
	if _, err := packs.Load([]byte(literalBase), []byte(same)); err != nil {
		t.Errorf("Load of a later pack with the same literal text: %v", err)
	}

	config := "format: 1\ntables:\n  - suffix: things\n    columns: {lock: {value: \"lock E\"}, data: {serialized: {site.url: {value: \"lock F\"}}}}\n"
	p, overrides, err := packs.LoadWithConfig([]byte(config), []byte(literalBase))
	if err != nil {
		t.Fatalf("LoadWithConfig: %v", err)
	}
	things, _ := p.Match("wp_things", "", []string{"id", "kind", "lock"})
	if r, _ := things.Column("lock"); r.Rule != packs.Literal || r.Value != "lock E" {
		t.Errorf("column lock: %+v, want the config's text", r)
	}
	if r, _ := things.Column("data"); !slices.Contains(r.Fields, packs.Field{Path: "site.url", Rule: packs.Literal, Value: "lock F"}) {
		t.Errorf("column data: fields %+v, want site.url the config's text", r.Fields)
	}
	want := []packs.Override{{Suffix: "things", What: "column lock"}, {Suffix: "things", What: "field data.site.url"}}
	if !slices.Equal(overrides, want) {
		t.Errorf("replaced %+v, want %+v", overrides, want)
	}
}
