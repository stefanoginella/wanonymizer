package sweep_test

import (
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/pseudo"
	"github.com/stefanoginella/wanonymizer/internal/sweep"
)

// M-004 F-85: a nested name that names a setting must not keep a personal
// name or an address part under an address- or email-hinted container
// (AC-04).
func TestReproF85OuterHintCoversSettingNamedFields(t *testing.T) {
	s, _ := newSweeper(t, pseudo.Realistic, "repro f85")
	for _, c := range []struct {
		path  []string
		value string
	}{
		{[]string{"acme_address", "0", "name"}, "Marguerite"},
		{[]string{"billing_address", "name"}, "Marguerite Vandersloot"},
		{[]string{"paypal_payment", "shipping_address", "recipient_name"}, "Marguerite Vandersloot"},
		{[]string{"easypost_shipment", "to_address", "name"}, "Marguerite Vandersloot"},
		{[]string{"acme_email_list", "0", "name"}, "Marguerite"},
		{[]string{"acme_address", "default", "line1"}, "12 Rue de la Paix"},
		{[]string{"acme_address_book", "default_shipping", "street1"}, "12 Rue de la Paix"},
		{[]string{"acme_address", "label", "x"}, "Lyon"},
	} {
		got, cnt := s.Sweep(c.value, sweep.Field{Path: c.path})
		t.Logf("%v: %q -> %q %+v", c.path, c.value, got, cnt)
		if got == c.value {
			t.Errorf("%v: %q kept, want the outer hint's replacement", c.path, c.value)
		}
	}
}
