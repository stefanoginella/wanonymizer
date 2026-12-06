package sweep_test

import (
	"net/netip"
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/pseudo"
)

// F-75 (D-32): the option, setting, and field names of real plugins get
// the outcome that the name-hint rule gives them: a setting keeps its
// value, and a field of personal data gets its hint's replacement. Each
// value is one that no value detector changes, so a changed value is
// the hint's work.
func TestSweepGivesRealPluginNamesTheirHintOutcome(t *testing.T) {
	const (
		kept      = "kept"
		emptied   = "emptied" // a secret or an address part
		email     = "email"
		phone     = "phone"
		ip        = "ip"
		fullName  = "full name"
		firstName = "first name"
		lastName  = "last name"
	)
	cases := []struct{ plugin, name, value, want string }{
		{"WooCommerce", "woocommerce_email_from_name", "Acme Probe Shop", kept},
		{"WooCommerce", "woocommerce_email_from_address", "Acme Orders", email},
		{"WooCommerce", "woocommerce_stock_email_recipient", "Acme Stock", email},
		{"WooCommerce", "woocommerce_myaccount_lost_password_endpoint", "lost-password", kept},
		{"WooCommerce", "woocommerce_myaccount_edit_address_endpoint", "edit-address", kept},
		{"WooCommerce", "woocommerce_email_base_color", "#7f54b3", kept},
		{"WooCommerce", "woocommerce_email_footer_text", "{site_title}", kept},
		{"WooCommerce", "woocommerce_checkout_phone_field", "required", kept},
		{"WooCommerce", "woocommerce_checkout_address_2_field", "optional", kept},
		{"WooCommerce", "woocommerce_store_address", "Via Acme 12", emptied},
		{"WooCommerce", "woocommerce_store_address_2", "Scala B", emptied},
		{"WooCommerce", "woocommerce_store_city", "Milano", emptied},
		{"WooCommerce", "woocommerce_store_postcode", "20121", emptied},
		{"WooCommerce", "billing_first_name", "Marguerite", firstName},
		{"WooCommerce", "billing_last_name", "Vandersloot", lastName},
		{"WooCommerce", "shipping_first_name", "Marguerite", firstName},
		{"WooCommerce", "billing_email", "Marguerite", email},
		{"WooCommerce", "billing_phone", "5550100", phone},
		{"WooCommerce", "billing_address_1", "Via Garibaldi 3", emptied},
		{"WooCommerce", "shipping_postcode", "20121", emptied},
		{"WooCommerce", "_billing_address_index", "Marguerite Vandersloot Via Garibaldi 3", emptied},
		{"WooCommerce", "_customer_ip_address", "n/a", ip},
		{"WooCommerce", "ip_address", "n/a", ip},
		{"WP Mail SMTP", "from_email", "Acme Orders", email},
		{"WP Mail SMTP", "from_name", "Acme Probe Shop", kept},
		{"WP Mail SMTP", "pass", "Kcnry-pass-1", emptied},
		{"WP Mail SMTP", "api_key", "Kcnry-key-1", emptied},
		{"WP Mail SMTP", "client_id", "Kcnry-client-1", kept},
		{"WP Mail SMTP", "client_secret", "Kcnry-secret-1", emptied},
		{"WP Mail SMTP", "wp_mail_smtp_mail_key", "Kcnry-mail-key-1", emptied},
		{"Post SMTP", "sender_email", "Acme Orders", email},
		{"Post SMTP", "sender_name", "Acme Probe Shop", kept},
		{"Post SMTP", "basic_auth_password", "Kcnry-pass-2", emptied},
		{"Post SMTP", "sendgrid_api_key", "Kcnry-key-2", emptied},
		{"Post SMTP", "mailgun_api_key", "Kcnry-key-3", emptied},
		{"Post SMTP", "oauth_client_secret", "Kcnry-secret-2", emptied},
		{"Post SMTP", "fallback_from_email", "Acme Orders", email},
		{"Post SMTP", "fallback_smtp_password", "Kcnry-pass-3", emptied},
		{"FluentSMTP", "force_from_name", "yes", kept},
		{"FluentSMTP", "password", "Kcnry-pass-4", emptied},
		{"FluentSMTP", "access_key", "Kcnry-key-4", emptied},
		{"FluentSMTP", "secret_key", "Kcnry-secret-3", emptied},
		{"Contact Form 7", "your-name", "Marguerite Vandersloot", fullName},
		{"Contact Form 7", "your-email", "Marguerite", email},
		{"Contact Form 7", "_field_your-name", "Marguerite Vandersloot", fullName},
		{"Contact Form 7", "_field_your-email", "Marguerite", email},
		{"Contact Form 7", "_from_email", "Marguerite", email},
		{"WPForms", "email-template", "default", kept},
		{"WPForms", "email-header-image", "logo.png", kept},
		{"WPForms", "email-background-color", "#e9eaec", kept},
		{"WPForms", "recaptcha-site-key", "Kcnry-site-1", kept},
		{"WPForms", "recaptcha-secret-key", "Kcnry-secret-4", emptied},
		{"Ninja Forms", "recaptcha_site_key", "Kcnry-site-2", kept},
		{"Ninja Forms", "recaptcha_secret_key", "Kcnry-secret-5", emptied},
		{"Ninja Forms", "email_subject", "New entry", kept},
		{"Ninja Forms", "email_message", "{all_fields_table}", kept},
		{"Ninja Forms", "firstname_1556901923457", "Marguerite", firstName},
		{"Ninja Forms", "email_1556901923458", "Marguerite", email},
		{"Limit Login Attempts", "limit_login_trusted_ip_origins", "REMOTE_ADDR", kept},
		{"Limit Login Attempts", "limit_login_admin_notify_email", "Acme Admin", email},
		{"Limit Login Attempts", "limit_login_notify_email_after", "3", kept},
		// F-77: a lead word before the hint, or a setting word at the end.
		// F-79, F-80: a secret or an address hint outranks a lead word and
		// the ends override, force, and only, until the packs of M-005
		// name these settings (default_password_nag: core.yaml keeps it).
		{"FluentSMTP", "force_from_email", "yes", kept},
		{"FluentSMTP", "sender_email", "Acme Orders", email},
		{"Post SMTP", "prevent_sender_email_override", "on", kept},
		{"WP Mail SMTP", "from_email_force", "1", kept},
		{"WP Mail SMTP", "send_to_email", "Acme Alerts", email},
		{"WooCommerce", "woocommerce_registration_generate_password", "yes", emptied},
		{"WooCommerce", "woocommerce_default_customer_address", "geolocation", emptied},
		{"WooCommerce", "woocommerce_ship_to_billing_address_only", "no", emptied},
		{"WooCommerce", "address_override", "no", emptied},
		{"WooCommerce", "receiver_email", "Acme Payments", email},
		{"WooCommerce", "identity_token", "Kcnry-token-1", emptied},
		{"WooCommerce", "test_secret_key", "Kcnry-secret-6", emptied},
		{"WPForms", "validation-email", "Please enter a valid email address.", kept},
		{"WPForms", "validation-email-suggestion", "Did you mean {suggestion}?", kept},
		{"WPForms", "validation-phone", "Please enter a valid phone number.", kept},
		{"Contact Form 7", "invalid_email", "Please enter an email address.", kept},
		{"Contact Form 7", "invalid_tel", "Please enter a telephone number.", kept},
		{"WordPress", "require_name_email", "1", kept},
		{"WordPress", "default_email_category", "1", kept},
		{"WordPress", "default_password_nag", "1", emptied},
		{"WordPress", "new_admin_email", "Acme Admin", email},
		{"WordPress", "mailserver_pass", "Kcnry-pass-5", emptied},
	}
	s, gen := newSweeper(t, pseudo.Realistic, "plugin names")
	draw := func(f func(string, *pseudo.Person, int) (string, error), v string) string {
		got, err := f(v, nil, 0)
		if err != nil {
			t.Fatal(err)
		}
		return got
	}
	for _, c := range cases {
		got, cnt := s.Value(c.value, c.name, 0)
		var why string
		switch c.want {
		case kept:
			if got != c.value {
				why = "not kept"
			}
		case emptied:
			if got != "" {
				why = "not empty"
			}
		case email:
			if want := emailRule(t, gen, c.value); got != want {
				why = "not the email rule's " + want
			}
		case phone:
			if why = samePhoneShape(got, c.value); why == "" && got == c.value {
				why = "not changed"
			}
		case ip:
			a, err := netip.ParseAddr(got)
			if err != nil || !netip.MustParsePrefix("2001:db8::/32").Contains(a) &&
				!netip.MustParsePrefix("192.0.2.0/24").Contains(a) &&
				!netip.MustParsePrefix("198.51.100.0/24").Contains(a) &&
				!netip.MustParsePrefix("203.0.113.0/24").Contains(a) {
				why = "not a documentation address"
			}
		case fullName:
			if want := draw(gen.Name, c.value); got != want {
				why = "not the full name " + want
			}
		case firstName:
			if want := draw(gen.FirstName, c.value); got != want {
				why = "not the first name " + want
			}
		case lastName:
			if want := draw(gen.LastName, c.value); got != want {
				why = "not the last name " + want
			}
		default:
			t.Fatalf("%s: unknown outcome %q", c.name, c.want)
		}
		if why != "" {
			t.Errorf("%s %s = %q gave %q, %+v (%s); want %s", c.plugin, c.name, c.value, got, cnt, why, c.want)
		}
	}
}
