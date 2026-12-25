package main

import (
	"fmt"
	"testing"
)

// Q-021.AC-04 (Q-021 F-04, D-13): a login of only digits, which PHP stores
// as an integer when it is the key of an array, gets the new login of its
// user, as the same key of a JSON object does. The key becomes a string.
func TestAnonymizeReplacesALoginOfDigitsThatIsAnIntegerKey(t *testing.T) {
	const login = "12025550143"
	user := sweptUser{login, "rcnry-phone-nice", "rcnry.phone@mail.test", "Rcnry Phone Person"}
	array := "a:2:{i:" + login + ";i:3;" + phpStr("kcnry") + "i:1;}"
	object := fmt.Sprintf("{%q:3,%q:1}", login, "kcnry")
	in := stopHeader + optionsDDL("wp_options") + insert("wp_options",
		"(1,"+sqlStr("acme_login_log")+","+sqlStr(array)+","+sqlStr("no")+")",
		"(2,"+sqlStr("acme_login_json")+","+sqlStr(object)+","+sqlStr("no")+")") +
		stopUsersTable + usersInsert(user)
	r, _, _ := anonymizeDump(t, in)
	n := newUsers(t, r.stdout, user)[0]
	opts := keyValues(t, r.stdout, "wp_options", 1, 2)
	if got, want := opts["acme_login_json"], fmt.Sprintf("{%q:3,%q:1}", n.login, "kcnry"); got != want {
		t.Errorf("JSON option = %q, want %q", got, want)
	}
	want := "a:2:{" + phpStr(n.login) + "i:3;" + phpStr("kcnry") + "i:1;}"
	if got := opts["acme_login_log"]; got != want {
		t.Errorf("serialized option = %q, want %q", got, want)
	}
}
