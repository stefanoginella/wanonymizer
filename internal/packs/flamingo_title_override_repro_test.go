package packs_test

import (
	"strings"
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/packs"
)

// F-19: a config that rules the Flamingo contact's post_title in its
// own flamingo_contact when block, and leaves post_name alone, loads:
// the slug, which the title's email made, has no email to read any
// more, so it is emptied and listed as replaced (as an address's city
// and postcode are when a config takes its country, M-006 D-14).
func TestAConfigOverridingTheFlamingoContactTitleLoads(t *testing.T) {
	cfg := "format: 1\ntables:\n  - suffix: posts\n    when:\n      - column: post_type\n        value: flamingo_contact\n        columns:\n          post_title: keep\n"
	p, overrides, err := packs.BuiltinWithConfig([]byte(cfg))
	if err != nil {
		t.Fatalf("BuiltinWithConfig: %v", err)
	}
	listed := false
	for _, o := range overrides {
		listed = listed || o.Suffix == "posts" && strings.Contains(o.What, "column post_name")
	}
	if !listed {
		t.Errorf("overrides %+v name no post_name", overrides)
	}
	table, _ := p.Match("wp_posts", "", strings.Fields("ID post_author post_date post_date_gmt post_content post_title "+
		"post_excerpt post_status comment_status ping_status post_password post_name to_ping pinged post_modified "+
		"post_modified_gmt post_content_filtered post_parent guid menu_order post_type post_mime_type comment_count"))
	if table == nil {
		t.Fatal("no posts table")
	}
	values := make([]string, len(table.WhenColumns()))
	for i, c := range table.WhenColumns() {
		if c == "post_type" {
			values[i] = "flamingo_contact"
		}
	}
	if kr, _ := table.RowColumn(values, "post_name"); kr.Rule != packs.Empty {
		t.Errorf("a flamingo_contact's post_name: rule %q, want %q", kr.Rule, packs.Empty)
	}
}
