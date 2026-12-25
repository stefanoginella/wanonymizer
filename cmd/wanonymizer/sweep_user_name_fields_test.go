package main

import (
	"fmt"
	"regexp"
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/testutil"
)

// hintLogin is the form of a new login of each style.
var hintLogin = map[string]*regexp.Regexp{
	testutil.Realistic: testutil.ReRealisticLogin,
	testutil.Synthetic: regexp.MustCompile(`^user-[a-z2-7]{4,}$`),
}

// Q-021.AC-02 (D-02): under a name that holds user_name or username, as
// a column, a key, an array key, and a JSON property, a value that
// equals a value of a user, in any case, holds that user's new value; an
// email address of no user a new email address; a text with a space, a
// phone number with spaces included, a new full name; and every other
// value a new login. One original gets one replacement in each place.
func TestAnonymizeReplacesAValueUnderAUserNameByItsForm(t *testing.T) {
	names := []string{"user_name", "username", "last_user_name", "billing_username", "userName", "username_2"}
	is := func(want func(u sweptUser) string) func(style, got string, u sweptUser) string {
		return func(_, got string, u sweptUser) string {
			if w := want(u); got != w {
				return fmt.Sprintf("not %q, the user's new value", w)
			}
			return ""
		}
	}
	form := func(check func(style, got string) string) func(style, got string, u sweptUser) string {
		return func(style, got string, _ sweptUser) string { return check(style, got) }
	}
	cases := []struct {
		value string
		check func(style, got string, u sweptUser) string
	}{
		{"Rcnry_ADA", is(func(u sweptUser) string { return u.login })},
		{"Rcnry.Ada@mail.test", is(func(u sweptUser) string { return u.email })},
		{"rcnry ada lovelace", is(func(u sweptUser) string { return u.name })},
		{"rcnry-ada-mail-test", is(func(u sweptUser) string { return u.nicename })},
		{"bob@scnry-mail.it", form(formCheck(reHintEmail))},
		{"Scnry Mario Rossi", form(nameCheck(hintFull))},
		{"312 555 0147", form(nameCheck(hintFull))},
		{"scnry_bob", form(formCheck(hintLogin))},
		{"Scnry-Bob.77", form(formCheck(hintLogin))},
		{"admin", form(formCheck(hintLogin))},
		{"3125550147", form(formCheck(hintLogin))},
	}
	rows := make([][]string, len(cases))
	for i, c := range cases {
		for range names {
			rows[i] = append(rows[i], c.value)
		}
	}
	for _, style := range []string{testutil.Realistic, testutil.Synthetic} {
		t.Run(style, func(t *testing.T) {
			r, got := anonymizeFields(t, stopUsersTable+usersInsert(sweptAda), names, rows, styleFlag(style)...)
			assertNoCanary(t, "stdout", r.stdout, sweptCanary, ruledCanary)
			ada := newUsers(t, r.stdout, sweptAda)[0]
			for i, c := range cases {
				first := got[i][0][0]
				for _, places := range got[i] {
					for _, p := range places {
						if why := c.check(style, p.value, ada); why != "" {
							t.Errorf("%s = %q: %q is %s", p.where, c.value, p.value, why)
						}
						if p.value != first.value {
							t.Errorf("%s = %q: %q, but %s of the same original holds %q", p.where, c.value, p.value, first.where, first.value)
						}
					}
				}
			}
		})
	}
}

// Q-021.AC-02: a value under a name that names a setting stays, though
// the name holds user_name or username.
func TestAnonymizeKeepsASettingWhoseNameHoldsAUserName(t *testing.T) {
	assertFieldsKept(t, "", "Kcnry setting",
		"username_label", "user_name_format", "username_field", "generate_username", "require_user_name", "hide_username")
}

// Q-021.AC-02 (D-01), the main real case: the log of failed logins of a
// security plugin keeps what a visitor typed as the user name: a login,
// an email address, a name, or a phone number. Each is replaced, and the
// other columns of the row stay.
func TestAnonymizeReplacesTheUserNamesOfALogOfFailedLogins(t *testing.T) {
	typed := []struct {
		value string
		check func(style, got string) string
	}{
		{"RCNRY_ADA", nil}, // a user: checked below
		{"scnry-root", formCheck(hintLogin)},
		{"bob@scnry-mail.it", formCheck(reHintEmail)},
		{"Scnry Mario Rossi", nameCheck(hintFull)},
		{"+39 312 345 6789", nameCheck(hintFull)},
	}
	rows := make([]string, len(typed))
	for i, v := range typed {
		rows[i] = fmt.Sprintf("(%d,1764547200.%06d,1,'loginFailInvalidUsername',%s,0,'Kcnry agent')", i+1, i, sqlStr(v.value))
	}
	in := stopHeader + stopUsersTable + usersInsert(sweptAda) + ddl("wp_acme_failed_logins", []string{
		"`id` int unsigned NOT NULL AUTO_INCREMENT", "`ctime` double(17,6) unsigned NOT NULL", "`fail` tinyint unsigned NOT NULL",
		"`action` varchar(40) NOT NULL", "`username` varchar(255) NOT NULL", "`userID` int unsigned NOT NULL", "`UA` text",
	}) + insert("wp_acme_failed_logins", rows...)
	r, _, _ := anonymizeDump(t, in)
	assertNoCanary(t, "stdout", r.stdout, sweptCanary, ruledCanary)
	assertNoValue(t, "stdout", r.stdout, sweptValues)

	ada := newUsers(t, r.stdout, sweptAda)[0]
	got := rowCells(t, r.stdout, "wp_acme_failed_logins")
	if len(got) != len(typed) {
		t.Fatalf("wp_acme_failed_logins: %d rows, want %d", len(got), len(typed))
	}
	for i, v := range typed {
		row := got[i]
		if len(row) != 7 {
			t.Fatalf("row %d: %d values, want 7", i+1, len(row))
		}
		if v.check == nil {
			if row[4].val != ada.login {
				t.Errorf("username %q became %q, want %q, the user's new login", v.value, row[4].val, ada.login)
			}
		} else if why := v.check(testutil.Realistic, row[4].val); why != "" {
			t.Errorf("username %q became %q: %s", v.value, row[4].val, why)
		}
		if row[1].raw != fmt.Sprintf("1764547200.%06d", i) || row[3].val != "loginFailInvalidUsername" || row[5].raw != "0" || row[6].val != "Kcnry agent" {
			t.Errorf("row %d = %v, want every column but username as it is", i+1, row)
		}
	}
}
