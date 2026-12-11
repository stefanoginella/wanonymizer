package pseudo

import (
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/wcloc"
)

// D-11: any other non-empty city becomes one fixed fake value that no rate
// of the shop names; "Emptied" is the rejected alternative.
func TestCityBothFixedValuesNamedRepro(t *testing.T) {
	r := &wcloc.Rules{}
	r.AddTaxRate("1", "US", "")
	r.AddTaxRateLocation("1", "Example City", "city")
	r.AddTaxRate("2", "US", "")
	r.AddTaxRateLocation("2", "Sample City", "city")
	a := wcloc.Address{Country: "US", City: "Springfield"}
	got, kept := City(a, r, 0)
	if got == "" || kept || r.NamesCity(got) {
		t.Fatalf("City(%q) = %q, kept %v; want a non-empty fixed value no rate names", a.City, got, kept)
	}
}
