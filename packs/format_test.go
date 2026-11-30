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
