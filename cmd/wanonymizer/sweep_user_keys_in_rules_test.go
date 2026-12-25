package main

import (
	"testing"
)

// Q-021.AC-04 (Q-021 F-25, D-11; M-004 D-27): a login that is a key under a name of a
// user stays in a value that a rule keeps, of a key and of a column, and
// in a value whose fields have rules, serialized and JSON, also inside a
// field that is ruled keep. The same value with no rule gets the user's
// new login, and a field ruled email its new address.
func TestAnonymizeKeepsALoginThatIsAKeyInsideAValueWithARule(t *testing.T) {
	cfg := writeFile(t, t.TempDir(), "wanonymizer.yaml", []byte(`format: 1
tables:
  - suffix: options
    keys:
      rules:
        acme_keep: keep
        acme_keep_json: keep
        acme_login_ruled:
          serialized:
            mail: email
            inner: keep
        acme_login_json:
          json:
            mail: email
            inner: keep
  - suffix: acme_seen
    match: [kept_log, ruled_log]
    columns:
      kept_log: keep
      ruled_log:
        serialized:
          mail: email
          inner: keep
`))
	log := func(login string) string { return phpArr([]phpElem{{"users", phpArr([]phpElem{{login, "i:3;"}})}}) }
	logJSON := func(login string) string { return `{"users":{"` + login + `":3}}` }
	ruled := func(login, mail string) string {
		return phpArr([]phpElem{{"mail", phpStr(mail)}, {"inner", phpStr(log(login))}, {"users", phpArr([]phpElem{{login, "i:3;"}})}})
	}
	ruledJSON := func(login, mail string) string {
		return `{"mail":"` + mail + `","inner":"kcnry","users":{"` + login + `":3}}`
	}
	ada := sweptAda
	in := stopHeader + optionsDDL("wp_options") + insert("wp_options",
		"(1,'acme_free',"+sqlStr(log(ada.login))+",'no')",
		"(2,'acme_free_json',"+sqlStr(logJSON(ada.login))+",'no')",
		"(3,'acme_keep',"+sqlStr(log(ada.login))+",'no')",
		"(4,'acme_keep_json',"+sqlStr(logJSON(ada.login))+",'no')",
		"(5,'acme_login_ruled',"+sqlStr(ruled(ada.login, ada.email))+",'no')",
		"(6,'acme_login_json',"+sqlStr(ruledJSON(ada.login, ada.email))+",'no')") +
		ddl("wp_acme_seen", []string{"`id` int NOT NULL", "`kept_log` longtext NOT NULL", "`ruled_log` longtext NOT NULL", "`free_log` longtext NOT NULL"}) +
		insert("wp_acme_seen", "(1,"+sqlStr(log(ada.login))+","+sqlStr(ruled(ada.login, ada.email))+","+sqlStr(log(ada.login))+")") +
		stopUsersTable + usersInsert(ada)
	r, _, _ := anonymizeDump(t, in, "--config", cfg)

	n := newUsers(t, r.stdout, ada)[0]
	got := keyValues(t, r.stdout, "wp_options", 1, 2)
	rows := rowCells(t, r.stdout, "wp_acme_seen")
	if len(rows) != 1 || len(rows[0]) != 4 {
		t.Fatalf("wp_acme_seen has rows %v, want its one row of 4 values", rows)
	}
	for _, c := range []struct{ where, got, want string }{
		{"option acme_free, no rule", got["acme_free"], log(n.login)},
		{"option acme_free_json, no rule", got["acme_free_json"], logJSON(n.login)},
		{"option acme_keep", got["acme_keep"], log(ada.login)},
		{"option acme_keep_json", got["acme_keep_json"], logJSON(ada.login)},
		{"option acme_login_ruled", got["acme_login_ruled"], ruled(ada.login, n.email)},
		{"option acme_login_json", got["acme_login_json"], ruledJSON(ada.login, n.email)},
		{"column kept_log", rows[0][1].val, log(ada.login)},
		{"column ruled_log", rows[0][2].val, ruled(ada.login, n.email)},
		{"column free_log, no rule", rows[0][3].val, log(n.login)},
	} {
		if c.got != c.want {
			t.Errorf("%s = %q, want %q", c.where, c.got, c.want)
		}
	}
}
