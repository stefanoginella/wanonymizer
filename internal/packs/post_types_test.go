package packs_test

import (
	"slices"
	"strings"
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/packs"
)

// postTypesPack is a postmeta and a posts table whose forms blocks read
// the keys and rows of the posts of their types only (M-008 D-25).
const postTypesPack = `format: 1
tables:
  - suffix: postmeta
    match: [meta_id, post_id, meta_key, meta_value]
    columns: {meta_id: keep, post_id: keep, meta_key: keep}
    keys: {key: meta_key, value: meta_value, rules: {}}
    forms:
      - {role: definitions, reader: contact-form-7, form: post_id, keys: ["_form"], post_types: [WPCF7_Contact_Form]}
      - {role: entries, reader: contact-form-7, entry: post_id, keys: ["_field_*"], post_types: [flamingo_inbound],
         types: {email: email}}
  - suffix: posts
    match: [ID, post_author, post_type]
    columns: {ID: keep, post_type: keep}
    forms:
      - {role: entries, reader: contact-form-7, entry: ID, user: post_author, post_types: [flamingo_inbound]}
`

// M-008 D-25: a forms block names the post types it reads, in ASCII
// lower case, by its post column (entry, or a definition's form); the
// pack lists each type once.
func TestFormsBlocksReadThePostsOfTheirTypes(t *testing.T) {
	p, err := packs.Load([]byte(postTypesPack))
	if err != nil {
		t.Fatal(err)
	}
	table, _ := p.Match("wp_postmeta", "", []string{"meta_id", "post_id", "meta_key", "meta_value"})
	blocks := table.Forms()
	if len(blocks) != 2 || !slices.Equal(blocks[0].PostTypes, []string{"wpcf7_contact_form"}) || blocks[0].PostColumn() != "post_id" ||
		blocks[1].PostColumn() != "post_id" || !blocks[1].ReadsPostType("Flamingo_Inbound") || blocks[1].ReadsPostType("page") {
		t.Errorf("postmeta blocks: %+v", blocks)
	}
	if got := p.FormPostTypes(); !slices.Equal(got, []string{"wpcf7_contact_form", "flamingo_inbound"}) {
		t.Errorf("FormPostTypes: %v", got)
	}
	posts, _ := p.Match("wp_posts", "", []string{"ID", "post_author", "post_type"})
	if posts.Suffix() != "posts" {
		t.Errorf("Suffix: %q", posts.Suffix())
	}
}

// M-008 D-25: the load errors of post_types.
func TestPostTypesLoadErrors(t *testing.T) {
	for _, c := range []struct{ block, want string }{
		{`{role: entries, reader: contact-form-7, entry: post_id, keys: ["_field_*"], post_types: [""], types: {email: email}}`,
			"a post type without a name"},
		{`{role: entries, reader: contact-form-7, entry: post_id, keys: ["_field_*"], post_types: [a, A], types: {email: email}}`,
			"A is named twice"},
		{`{role: entries, reader: contact-form-7, keys: ["_field_*"], post_types: [a], types: {email: email}}`,
			"no entry column"},
		{`{role: definitions, reader: contact-form-7, keys: ["_form"], post_types: [a]}`, "no form column"},
		{`{role: entries, reader: fluent-forms, form: post_id, value: meta_key, post_types: [a], types: {email: email}}`,
			"only on a block that reads keys or no value"},
	} {
		data := `format: 1
tables:
  - suffix: postmeta
    match: [meta_id, post_id, meta_key, meta_value]
    columns: {meta_id: keep, post_id: keep}
    forms:
      - ` + c.block + "\n"
		if _, err := packs.Load([]byte(data)); err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%s: error %v, want one with %q", c.block, err, c.want)
		}
	}
}
