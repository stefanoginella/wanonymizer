package main_test

import (
	"strings"
	"testing"
)

// WordPress saves the login of a connector with the method
// application_password in connectors_{type}_{id}_application_password, as a
// serialized list with a username and a password.
//
// M-004.AC-01 (F-04)
func TestLoginOfAConnectorIsNotInTheOutput(t *testing.T) {
	dump := withUsers(
		createCore("options", "wp_options"), insertCore("options", "wp_options",
			option("connectors_mail_service_acme_mail_api_key", "made-up-key-f04"),
			option("connectors_mail_service_acme_mail_application_password",
				string(php("username", "vlasta.made-up", "password", "f04x made upxx pass word")))),
	)

	copied, printed := anonymize(t, dump)

	for _, secret := range []string{"made-up-key-f04", "vlasta.made-up", "f04x made upxx pass word"} {
		if strings.Contains(copied, secret) {
			t.Errorf("the output still has %q", secret)
		}
	}
	if t.Failed() {
		t.Logf("the report:\n%s", printed)
	}
}
