package main

import (
	"path/filepath"
	"slices"
	"testing"
)

// The build reads these secrets from the finished site. When one leaves the
// list, nothing else says so: a value that is not searched looks like one
// that is gone.
//
// M-002.AC-03 (F-54)
func TestEachSecretThatWordPressMakesIsRecorded(t *testing.T) {
	want := []string{
		"secret.app_password",
		"secret.email_change.site",
		"secret.email_change.user",
		"secret.keys.auth_key",
		"secret.keys.auth_salt",
		"secret.keys.logged_in_key",
		"secret.keys.logged_in_salt",
		"secret.keys.nonce_key",
		"secret.keys.nonce_salt",
		"secret.keys.secure_auth_key",
		"secret.keys.secure_auth_salt",
		"secret.pass.admin",
		"secret.pass.japan",
		"secret.pass.mail",
		"secret.pass.reset",
		"secret.pass.rose",
		"secret.pass.rose2",
		"secret.pass.zoe",
		"secret.recovery_key.hash",
		"secret.recovery_key.token",
		"secret.request_key.erase",
		"secret.request_key.export",
		"secret.reset_key",
		"secret.session",
	}
	for _, build := range builds {
		file := "secrets-" + build + ".json"
		var list struct {
			Values []planted `json:"values"`
		}
		readJSON(t, filepath.Join(coreSite, file), &list)
		var names []string
		for _, v := range list.Values {
			names = append(names, v.Name)
		}
		slices.Sort(names)
		if !slices.Equal(names, want) {
			t.Errorf("%s holds %q, want %q", file, names, want)
		}
	}
}
