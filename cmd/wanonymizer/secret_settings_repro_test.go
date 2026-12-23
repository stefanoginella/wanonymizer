package main

import (
	"fmt"
	"strings"
	"testing"
)

func f66ser(s string) string { return fmt.Sprintf("s:%d:\"%s\";", len(s), s) }

// M-004 F-66: plugin settings whose secret hint word is not the last word
// of their name, such as secret_key, lose their value (D-32), as
// M-004.AC-08 says (keys and passwords empty). They used to keep it.
// client_secret is the control: it ends with secret.
func TestSecretSettingsLoseTheirValue(t *testing.T) {
	const (
		wpformsCanary = "6LdRcnryProbeWpformsSecret00000000000001"
		ninjaCanary   = "6LdRcnryProbeNinjaSecret0000000000000002"
		sesCanary     = "RcnryProbeFluentSesSecret000000000000003"
		controlCanary = "RcnryProbeControlClientSecret0000000004"
	)
	q := "\x27"
	wpforms := "a:2:{" + f66ser("recaptcha-site-key") + f66ser("6LdRcnryProbeSiteKey") + f66ser("recaptcha-secret-key") + f66ser(wpformsCanary) + "}"
	ninja := "a:1:{" + f66ser("recaptcha_secret_key") + f66ser(ninjaCanary) + "}"
	fluent := "a:1:{" + f66ser("connections") + "a:1:{" + f66ser("rcnryconn") + "a:1:{" + f66ser("provider_settings") + "a:3:{" + f66ser("provider") + f66ser("ses") + f66ser("access_key") + f66ser("RcnryProbeAccessKey0") + f66ser("secret_key") + f66ser(sesCanary) + "}}}}"
	control := "a:1:{" + f66ser("client_secret") + f66ser(controlCanary) + "}"
	opts := []struct{ name, value string }{
		{"wpforms_settings", wpforms},
		{"ninja_forms_settings", ninja},
		{"fluentmail-settings", fluent},
		{"rcnry_smtp_control", control},
	}
	var rows []string
	for i, o := range opts {
		rows = append(rows, fmt.Sprintf("(%d,%s,%s,%s)", i+1, q+o.name+q, q+o.value+q, q+"no"+q))
	}
	dump := stopHeader + stopUsersTable + stopUsersRow + optionsTable +
		"INSERT INTO `wp_options` VALUES " + strings.Join(rows, ",") + ";\n"
	r, _, _ := anonymizeDump(t, dump)
	got := rowValues(t, r.stdout, "wp_options")
	if len(got) != len(opts) {
		t.Fatalf("%d rows of wp_options in the output, want %d", len(got), len(opts))
	}
	for i, row := range got {
		t.Logf("%s: in %s out %s", opts[i].name, opts[i].value, row[2])
	}
	for _, c := range []struct{ what, secret string }{
		{"WPForms recaptcha-secret-key", wpformsCanary},
		{"Ninja Forms recaptcha_secret_key", ninjaCanary},
		{"FluentSMTP SES secret_key", sesCanary},
		{"control client_secret", controlCanary},
	} {
		if strings.Contains(string(r.stdout), c.secret) {
			t.Errorf("%s keeps its value %q in the output", c.what, c.secret)
		}
	}
}
