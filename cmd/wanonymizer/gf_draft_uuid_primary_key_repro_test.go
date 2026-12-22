package main

import (
	"strings"
	"testing"
)

// M-008 F-03 reproduction: Gravity Forms 3.2.3.1 creates wp_gf_draft_submissions
// with PRIMARY KEY (uuid), so two drafts must come out with two key values.
// The pack used to empty uuid: both drafts got the same key value, and the
// import stopped on a duplicate entry.
func TestGravityDraftUUIDsStayDistinct(t *testing.T) {
	q := strings.NewReplacer("^", "\x27", "~", "\x60").Replace
	dump := stopBase + q("CREATE TABLE ~wp_gf_draft_submissions~ (\n"+
		"  ~uuid~ char(32) NOT NULL,\n"+
		"  ~email~ varchar(255) DEFAULT NULL,\n"+
		"  ~form_id~ mediumint unsigned NOT NULL,\n"+
		"  ~date_created~ datetime NOT NULL,\n"+
		"  ~ip~ varchar(45) NOT NULL,\n"+
		"  ~source_url~ longtext NOT NULL,\n"+
		"  ~submission~ longtext NOT NULL,\n"+
		"  PRIMARY KEY (~uuid~)\n"+
		") ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;\n"+
		"INSERT INTO ~wp_gf_draft_submissions~ VALUES "+
		"(^0123456789abcdef0123456789abcde1^,^rcnry.d1@mail.test^,1,^2026-11-30 09:00:00^,^192.0.2.10^,^https://kcnry-forms.test/contact/^,^{\"submitted_values\":{},\"partial_entry\":{\"ip\":\"192.0.2.10\"}}^),"+
		"(^0123456789abcdef0123456789abcde2^,^rcnry.d2@mail.test^,1,^2026-11-30 09:05:00^,^192.0.2.11^,^https://kcnry-forms.test/contact/^,^{\"submitted_values\":{},\"partial_entry\":{\"ip\":\"192.0.2.11\"}}^);\n")
	r, _, _ := anonymizeDump(t, dump)
	rows := wooRows(t, r.stdout, "wp_gf_draft_submissions")
	if len(rows) != 2 {
		t.Fatalf("got %d draft rows, want 2", len(rows))
	}
	if rows[0][0] == rows[1][0] {
		t.Errorf("both drafts hold the PRIMARY KEY uuid %q: the import stops on a duplicate entry for key PRIMARY", rows[0][0])
	}
}
