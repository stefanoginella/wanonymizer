package main

import "testing"

// oneKeyedRow is a table without a rule that has one row, whose text
// columns are cols, with the SQL values vals.
func oneKeyedRow(name string, cols, vals []string) string {
	defs, row := []string{"`id` int NOT NULL"}, "(1"
	for i, c := range cols {
		defs = append(defs, "`"+c+"` longtext")
		row += "," + vals[i]
	}
	return ddl(name, defs) + insert(name, row+")")
}

// Q-019.AC-05 (D-21; F-39): another key column between the key and the
// value of a row does not cancel a key that names a user.
func TestAnonymizeReadsAUserKeyBesideAnotherKeyColumn(t *testing.T) {
	const word = "marketing"
	k, o, w := sqlStr("user_login"), sqlStr("acme_topic"), sqlStr(word)
	for _, c := range []struct {
		name       string
		cols, vals []string
		user       bool
	}{
		{"control, no other column", []string{"meta_key", "meta_value"}, []string{k, w}, true},
		{"control, no key names a user", []string{"key", "name", "value"}, []string{o, o, w}, false},
		{"name in the meta pair", []string{"meta_key", "name", "meta_value"}, []string{k, o, w}, true},
		{"key in the option pair", []string{"option_name", "key", "option_value"}, []string{k, o, w}, true},
		{"key names a user, then name", []string{"key", "name", "value"}, []string{k, o, w}, true},
		{"key names a user, then a NULL name", []string{"key", "name", "value"}, []string{k, "NULL", w}, true},
		{"key, then name names a user", []string{"key", "name", "value"}, []string{o, k, w}, true},
		{"name names a user, then key", []string{"name", "key", "value"}, []string{k, o, w}, true},
	} {
		t.Run(c.name, func(t *testing.T) {
			r, _, _ := anonymizeDump(t, stopHeader+stopUsersTable+
				insert("wp_users", userRow(1, word, "rcnry.1@scnry-mail.it", "", "Rcnry Display"))+oneKeyedRow("wp_acme_rows", c.cols, c.vals))
			want := word
			if c.user {
				want = rowCells(t, r.stdout, "wp_users")[0][colLogin].val
			}
			if got := rowCells(t, r.stdout, "wp_acme_rows")[0][len(c.cols)].val; got != want {
				t.Errorf("the value = %q, want %q", got, want)
			}
		})
	}
}

// Q-019.AC-04 (F-39): another key column between option_name and
// option_value does not cancel the key cron.
func TestAnonymizeKeepsACronScheduleBesideAnotherKeyColumn(t *testing.T) {
	const digest, schedule = "40cd750bba9870f18aada2478b24840a", "acme_schedule"
	cron := "a:1:{i:1764547200;" + phpArr([]phpElem{{"acme_send_email", phpArr([]phpElem{{digest, phpArr([]phpElem{{"schedule", phpStr(schedule)}})}})}}) + "}"
	for _, cols := range [][]string{{"option_name", "option_value"}, {"option_name", "name", "option_value"}, {"option_name", "key", "option_value"}} {
		t.Run(cols[1], func(t *testing.T) {
			vals := []string{sqlStr("cron"), sqlStr(cron)}
			if len(cols) == 3 {
				vals = []string{sqlStr("cron"), sqlStr("acme"), sqlStr(cron)}
			}
			r, _, _ := anonymizeDump(t, stopHeader+oneKeyedRow("wp_acme_rows", cols, vals))
			got := plainLeaves(t, "cron", rowCells(t, r.stdout, "wp_acme_rows")[0][len(cols)].val)["1764547200/acme_send_email/"+digest+"/schedule"]
			if got != schedule {
				t.Errorf("the schedule = %q, want %q", got, schedule)
			}
		})
	}
}
