package main

import (
	"bytes"
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/testutil"
)

// F-05 (M-005 D-03, D-16): a product review whose author calls herself
// woocommerce keeps the core comment rules: its body becomes filler and
// its agent is emptied. Only an order note that WooCommerce wrote keeps
// its body and agent.
func TestReviewByAnAuthorNamedWooCommerceKeepsTheCoreRules(t *testing.T) {
	in := readTestdata(t, wooFixture+".sql")
	from := []byte("(5,200,'Rcnry Reviewer',")
	if bytes.Count(in, from) != 1 {
		t.Fatal("the fixture's review not found once")
	}
	in = bytes.Replace(in, from, []byte("(5,200,'woocommerce',"), 1)
	r, _ := wooRun(t, in, testutil.Realistic, testutil.FileInput, "f05 review author")
	mustExit(t, r, 0)
	row := wooRowByID(t, r.stdout, "wp_comments", "5")
	const content, agent = 8, 11
	if row[content] == "Rcnry loves this mug, bought two" {
		t.Errorf("the review's body was kept: %q", row[content])
	}
	if row[agent] != "" {
		t.Errorf("the review's agent was kept: %q", row[agent])
	}
}
