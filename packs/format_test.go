package packs_test

import (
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
		{"* inside a path part", "image_meta.keywords.*", "image_meta.key*", "key*"},
		{"paths that name one field", "image_meta.credit: empty", "image_meta.credit: empty\n            image_meta.*: empty", "image_meta.*"},
		{"patterns of one length that match one name", "_transient_*: remove", "_transient_*: remove\n        \"*transient_x\": keep", "*transient_x"},
		{"{prefix} not at the start", "first_name: first-name", "first_name: first-name\n        \"x{prefix}y\": keep", "x{prefix}y"},
		{"no key column", "      key: meta_key\n", "", "key column"},
		{"no value column", "      value: meta_value\n", "", "value column"},
		{"key column is the value column", "      value: meta_value\n", "      value: meta_key\n", "meta_key"},
		{"key column not kept", "      meta_key: keep\n", "      meta_key: empty\n", "meta_key"},
		{"value column with a column rule", "      umeta_id: keep\n", "      umeta_id: keep\n      meta_value: keep\n", "meta_value"},
		{"value column not a match column", "[umeta_id, user_id, meta_key, meta_value]", "[umeta_id, user_id, meta_key]", "meta_value"},
		{"user rule without a user column", "    user: user_id\n", "", "user column"},
		{"user column not a match column", "user: user_id", "user: owner_id", "owner_id"},
		{"when without a column", "column: post_type", `column: ""`, "no column"},
		{"when column not a match column", "column: post_type", "column: post_status", "post_status"},
		{"when without a value", "value: user_request", `value: ""`, "no value"},
		{"when without column rules", whenColumns, "        columns: {}\n", "no column rules"},
		{"when column without a table rule", "post_title: email", "post_excerpt: email", "post_excerpt"},
		{"unknown when rule", "post_password: empty", "post_password: wipe", "wipe"},
		{"when value named twice", whenColumns, whenColumns + "      - column: post_type\n        value: User_Request\n" + whenColumns, "User_Request"},
		{"when blocks on two columns", whenColumns, whenColumns + "      - column: ID\n        value: \"1\"\n" + whenColumns, "ID"},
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
	if m != packs.Matched || posts.When() != "post_type" {
		t.Fatalf("Match(wp_posts) = %d with when %q, want post_type", m, posts.When())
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
		if got, ok := posts.RowRule(c.value, c.column); !ok || got != c.want {
			t.Errorf("RowRule(%q, %q) = %q, %v; want %q", c.value, c.column, got, ok, c.want)
		}
	}
	if got, ok := posts.RowRule("user_request", "post_excerpt"); ok {
		t.Errorf("RowRule(user_request, post_excerpt) = %q, want no rule", got)
	}
}

// shopPack is a pack with the additions of M-005 (D-05, D-15) that Load
// accepts; each case of the rejection test changes one part of it.
const shopPack = `format: 1
tables:
  - suffix: wc_order_addresses
    match: [id, order_id, first_name, phone]
    order: order_id
    columns:
      id: keep
      order_id: keep
      first_name: first-name
      last_name: last-name
      company: company
      address_1: street
      city: city
      postcode: postcode
      phone: phone
  - suffix: actionscheduler_actions
    match: [action_id, args]
    columns:
      action_id: keep
      args:
        json:
          1.*.customer_note: filler
          1.*.user_email: email
      session:
        serialized:
          customer.billing_postcode: postcode
  - suffix: postmeta
    match: [meta_id, post_id, meta_key, meta_value]
    order: post_id
    columns: {meta_id: keep, post_id: keep, meta_key: keep}
    keys:
      key: meta_key
      value: meta_value
      rules:
        _billing_last_name: last-name
        _args:
          json:
            order.note: empty-all
`

// M-005 D-05, D-15, risk "a pack misses a column or a key": a column or
// a key takes the rules of the fields of a JSON or serialized value, a
// table names the column of its rows' order, which lets first-name and
// last-name go without a user column, and the address rules are rules.
func TestLoadReadsJSONFieldsTheOrderColumnAndTheAddressRules(t *testing.T) {
	p, err := packs.Load([]byte(shopPack))
	if err != nil {
		t.Fatalf("Load of the pack: %v", err)
	}
	addresses, m := p.Match("wp_wc_order_addresses", "", []string{"id", "order_id", "first_name", "phone"})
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
	if actions == nil {
		t.Fatalf("the pack does not match its actions table")
	}
	if rule, ok := actions.Rule("ARGS"); !ok || rule != "" {
		t.Errorf("Rule(ARGS) = %q, %v; want no rule of its own, as its fields hold them", rule, ok)
	}
	for _, c := range []struct {
		column string
		want   packs.KeyRule
	}{
		{"Args", packs.KeyRule{JSON: true, Fields: []packs.Field{{Path: "1.*.customer_note", Rule: packs.Filler}, {Path: "1.*.user_email", Rule: packs.Email}}}},
		{"session", packs.KeyRule{Fields: []packs.Field{{Path: "customer.billing_postcode", Rule: packs.Postcode}}}},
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
	const args = "        json:\n          1.*.customer_note: filler\n          1.*.user_email: email\n"
	for _, c := range []struct {
		name, old, new, word string // word: what the error names
	}{
		{"unknown key of a column's rule", "        json:\n", "        jsn:\n", "jsn"},
		{"json without fields", args, "        json: {}\n", "json"},
		{"json and serialized at once", args, args + "        serialized:\n          a: empty\n", "serialized"},
		{"remove inside a JSON value", "customer_note: filler", "customer_note: remove", "remove"},
		{"remove as a column rule", "      city: city\n", "      city: remove\n", "remove"},
		{"JSON paths that name one field", "1.*.user_email: email", "1.*.user_email: email\n          \"*.*.customer_note.x\": empty", "*.*.customer_note.x"},
		{"nickname with an order column only", "      last_name: last-name\n", "      last_name: nickname\n", "nickname"},
		{"user rule with no user or order column", "    order: post_id\n", "", "user column"},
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

// mergePack adds to the tables of formatPack, as a second built-in pack
// adds to the core pack (M-005), and adds a table of its own.
const mergePack = `format: 1
tables:
  - suffix: usermeta
    keys:
      rules:
        billing_phone: phone
        First_Name: first-name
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
    match: [id, customer_note]
    order: id
    columns:
      id: keep
      customer_note: filler
`

// M-005 (plan: the merge of a second pack), risk "a pack misses a
// column or a key": a later pack's keys, columns, order column, and when
// blocks join the rules of an earlier pack's table of the same suffix,
// a rule that both name the same is no conflict, and the earlier rules
// stay.
func TestLoadMergesALaterPackIntoTheTablesOfAnEarlierOne(t *testing.T) {
	p, err := packs.Load([]byte(formatPack), []byte(mergePack))
	if err != nil {
		t.Fatalf("Load of the two packs: %v", err)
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
		if got, ok := posts.RowRule(c.value, c.column); !ok || got != c.want {
			t.Errorf("posts RowRule(%q, %q) = %q, %v; want %q", c.value, c.column, got, ok, c.want)
		}
	}

	if orders, m := p.Match("wp_wc_orders", "", []string{"id", "customer_note"}); m != packs.Matched || orders.Order() != "id" {
		t.Errorf("Match(wp_wc_orders) = %d, want the later pack's own table", m)
	}
}

// M-005 (plan: the merge never picks a winner silently), risk "a pack
// misses a column or a key": a third pack that rules a key, a column, a
// when value's column, or a table's own columns otherwise than the
// packs before it fails the load, and the error names the pack.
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
