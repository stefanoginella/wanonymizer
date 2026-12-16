package main

import (
	"fmt"
	"maps"
	"math/rand/v2"
	"strconv"
	"strings"
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/testutil"
)

// wooSelection is what the reference matcher selects for an address: the
// tax rate ID of each priority and the shipping zone ID.
type wooSelection struct {
	rates map[int]int
	zone  int
}

// wooInputSelections are the selections of the fixture's input addresses,
// by postcode: which rules each case of AC-04 exercises. They pin the
// fixture and the reference matcher, so that the AC-04 comparison of input
// and output is never between two empty selections.
var wooInputSelections = map[string]wooSelection{
	"CB1 2AB":     {map[int]int{1: 1, 2: 2}, 1},   // CB1* rate, CB* zone: wildcards at two depths
	"cb1 2ab":     {map[int]int{1: 1, 2: 2}, 1},   // the same, lower case and spaced
	"CB2 1TN":     {map[int]int{1: 1}, 1},         // the store base address (tax based on base)
	"SW1A 1AA":    {map[int]int{1: 1, 2: 3}, 4},   // an exact postcode rate; the country zone
	"90012-3456":  {map[int]int{1: 4, 2: 5}, 5},   // a ZIP+4 in a 5-digit range, a city rate; a state zone
	"10001":       {map[int]int{}, 6},             // no rate; a continent zone (NA)
	"K1A 0B1":     {map[int]int{1: 6}, 3},         // a letter range; a country and postcode zone
	"1012 AB":     {map[int]int{1: 7}, 7},         // a rate with postcode and city rows; the EU zone
	"D02 X285":    {map[int]int{1: 8}, 7},         // an exact Eircode
	"H91 E2K3":    {map[int]int{}, 7},             // an Eircode that no rule names
	"10117":       {map[int]int{1: 9, 2: 11}, 2},  // a numeric range, in a rate and a zone
	"80331":       {map[int]int{1: 10, 2: 11}, 7}, // a wildcard with no free character
	"GA-183-8164": {map[int]int{}, 0},             // a country without a pattern; Rest of the world
}

// wooKeptPostcodes are the postcodes of the fixture that a rule names
// exactly (SW1A 1AA, D02 X285) or so narrowly that no other postcode of
// their shape matches the same rules (80331 under 80331*): kept (D-12).
// Every other non-empty postcode is drawn again.
var wooKeptPostcodes = map[string]bool{"SW1A 1AA": true, "D02 X285": true, "80331": true}

// sameSelection reports whether two selections are equal.
func sameSelection(a, b wooSelection) bool { return a.zone == b.zone && maps.Equal(a.rates, b.rates) }

func (w wooRules) selection(a wooAddress) wooSelection {
	return wooSelection{w.taxRates(a), w.zone(a)}
}

// M-005.AC-04 (D-09, D-10, D-12, D-14): run from a FILE, for every
// billing, shipping, customer, session, and store address of the fixture,
// WooCommerce's matching (the reference matcher of R-009) selects the
// same tax rate for each priority and the same shipping zone from the
// output as from the input; each redrawn postcode differs from its
// original, keeps its letters, digits, and separators in place, and
// passes its country's postcode-validator pattern (GB, US with ZIP+4, CA,
// NL, IE, DE; GH has none, so only its shape counts). Cases: exact
// postcodes, wildcards at two depths, numeric and letter ranges, a ZIP+4
// against a 5-digit range, a city rate, a rate with postcode and city
// rows, zones by continent, country, state, and postcode, the store base
// address with woocommerce_tax_based_on base; edge: a lower-case, spaced
// original (cb1 2ab).
func TestWooCommerceAddressesKeepTheirTaxRatesAndShippingZone(t *testing.T) {
	in := readTestdata(t, wooFixture+".sql")
	r, _ := wooRun(t, in, testutil.Realistic, testutil.FileInput, "woo matching")
	mustExit(t, r, 0)
	rulesIn, rulesOut := wooRulesOf(t, in), wooRulesOf(t, r.stdout)
	inAddr, outAddr := wooAddresses(t, in), wooAddresses(t, r.stdout)
	if wooOptions(t, in)["woocommerce_tax_based_on"] != "base" {
		t.Fatal("the fixture's taxes are not based on the store base address")
	}
	redrawn := 0
	for _, key := range sortedKeys(inAddr) {
		a := inAddr[key]
		if a.Postcode == "" {
			continue
		}
		want, ok := wooInputSelections[a.Postcode]
		if !ok {
			t.Fatalf("%s: the postcode %q has no expected selection", key, a.Postcode)
		}
		if got := rulesIn.selection(a); !sameSelection(got, want) {
			t.Fatalf("%s: the reference matcher selects %v for the input %+v, want %v", key, got, a, want)
		}
		b, ok := outAddr[key]
		if !ok {
			t.Errorf("%s: the address is gone from the output", key)
			continue
		}
		if got := rulesOut.selection(b); !sameSelection(got, want) {
			t.Errorf("%s: the output address %+v selects rates %v and zone %d; the input %+v selects %v and %d",
				key, b, got.rates, got.zone, a, want.rates, want.zone)
		}
		if b.Country != a.Country || b.State != a.State {
			t.Errorf("%s: country and state %q %q became %q %q", key, a.Country, a.State, b.Country, b.State)
		}
		if wooKeptPostcodes[a.Postcode] {
			continue
		}
		redrawn++
		if why := testutil.PostcodeRedrawError(a.Country, a.Postcode, b.Postcode); why != "" {
			t.Errorf("%s: postcode %q is not one drawn again from %q in %s: %s", key, b.Postcode, a.Postcode, a.Country, why)
		}
	}
	if len(outAddr) != len(inAddr) {
		t.Errorf("the output holds %d addresses, the input %d", len(outAddr), len(inAddr))
	}
	if redrawn != 26 {
		t.Errorf("%d addresses of the fixture had a postcode to draw again, want 26", redrawn)
	}
}

// genPostcode returns a postcode of country cc that passes its pattern:
// in GB and CA sometimes in lower case.
func genPostcode(r *rand.Rand, cc string) string {
	pick := func(set string) string { return string(set[r.IntN(len(set))]) }
	digit := func() string { return strconv.Itoa(r.IntN(10)) }
	fill := func(shape string) string {
		var b strings.Builder
		for _, c := range shape {
			switch c {
			case 'A':
				b.WriteString(pick("ABCDEFGHIJKLMNOPQRSTUVWXYZ"))
			case '9':
				b.WriteString(digit())
			default:
				b.WriteRune(c)
			}
		}
		return b.String()
	}
	var p string
	switch cc {
	case "GB":
		p = fill([]string{"A9 9AA", "A99 9AA", "AA9 9AA", "AA99 9AA", "A9A 9AA", "AA9A 9AA"}[r.IntN(6)])
	case "US":
		p = fill("99999")
		if r.IntN(3) == 0 {
			p += fill("-9999")
		}
	case "CA":
		const second = "ABCEGHJKLMNPRSTVWXYZ"
		p = pick("ABCEGHJKLMNPRSTVXY") + digit() + pick(second) + " " + digit() + pick(second) + digit()
	case "NL":
		p = strconv.Itoa(1+r.IntN(9)) + fill("999 AA")
	case "IE":
		const set = "ACDEFHKNPRTVWXY"
		p = pick(set) + digit() + digit() + " "
		for range 4 {
			p += pick(set + "0123456789")
		}
	case "DE":
		p = fill("99999")
	case "GH":
		p = fill("AA-999-9999")
	}
	if (cc == "GB" || cc == "CA") && r.IntN(4) == 0 {
		p = strings.ToLower(p)
	}
	return p
}

// genRule returns a postcode rule for the original of country cc, or ""
// for none.
func genRule(r *rand.Rand, cc, orig string) string {
	norm, f := normalizePostcode(orig), formatPostcode(orig, cc)
	switch r.IntN(5) {
	case 1:
		return norm
	case 2:
		return f[:1+r.IntN(len(f)-1)] + "*"
	case 3:
		return f + "*"
	case 4:
		if z := zipPlus4(norm, cc); z != "" || cc == "DE" || cc == "US" {
			v, _ := strconv.Atoi(norm[:5])
			lo, hi := max(0, v-r.IntN(40)), min(99999, v+r.IntN(40))
			return fmt.Sprintf("%05d...%05d", lo, hi)
		}
		m := 1 + r.IntN(len(norm)-1)
		low, high := []byte(norm[:m]), []byte(norm[:m])
		for i := m; i < len(norm); i++ {
			if norm[i] >= '0' && norm[i] <= '9' {
				low, high = append(low, '0'), append(high, '9')
			} else {
				low, high = append(low, 'A'), append(high, 'Z')
			}
		}
		return string(low) + "..." + string(high)
	}
	return ""
}

// narrowRule reports whether rule names the postcode p of country cc
// exactly, or so narrowly that no other postcode of its shape matches it
// (D-12): p normalized or formatted, p formatted with *, or a range of p
// alone.
func narrowRule(rule, p, cc string) bool {
	norm, f := normalizePostcode(p), formatPostcode(p, cc)
	return rule == norm || rule == f || rule == f+"*" || rule == norm+"..."+norm
}

// M-005.AC-04 (D-09, D-10, D-12), property: on generated shops (four
// customers each, their countries, postcodes, and tax and zone postcode
// rules drawn at random: none, exact, a wildcard with free characters or
// with none, a numeric or letter range), each redrawn postcode passes its
// country's pattern and keeps its shape, and the output selects the same
// rates and zone as the input; a postcode that no rule matches is always
// drawn again, a postcode that a rule names exactly or leaves no free
// character of is always kept, and the report counts each kept postcode.
func TestWooCommerceRedrawnPostcodesKeepTheirRulesOnGeneratedShops(t *testing.T) {
	fixture := readTestdata(t, wooFixture+".sql")
	ddls := map[string]string{}
	for _, table := range []string{"wp_usermeta", "wp_woocommerce_tax_rates", "wp_woocommerce_tax_rate_locations",
		"wp_woocommerce_shipping_zones", "wp_woocommerce_shipping_zone_locations"} {
		ddls[table] = createTableOf(t, fixture, table)
	}
	countries := []string{"GB", "US", "CA", "NL", "IE", "DE", "GH"}
	rng := rand.New(rand.NewPCG(5, 2026)) //nolint:gosec // G404: test shops drawn from a seed, no secret
	for shop := range 30 {
		var meta, rates, rateLocs, zones, zoneLocs []string
		addrs := map[string]wooAddress{}
		for u := 1; u <= 4; u++ {
			cc := countries[rng.IntN(len(countries))]
			pc := genPostcode(rng, cc)
			if re, ok := testutil.PostcodePatterns[cc]; ok && !re.MatchString(pc) {
				t.Fatalf("the generated %s postcode %q does not pass its own pattern", cc, pc)
			}
			addrs[fmt.Sprintf("user %d billing", u)] = wooAddress{cc, "", pc, "Rcnry-Town"}
			id := 100*shop + 10*u
			for i, kv := range [][2]string{{"billing_country", cc}, {"billing_state", ""}, {"billing_postcode", pc},
				{"billing_city", "Rcnry-Town"}} {
				meta = append(meta, fmt.Sprintf("(%d,%d,%s,%s)", id+i, u, sqlStr(kv[0]), sqlStr(kv[1])))
			}
			rates = append(rates, fmt.Sprintf("(%d,%s,'','10.0000','Rate %d',%d,0,1,%d,'')", u, sqlStr(cc), u, 1+rng.IntN(2), u))
			if rule := genRule(rng, cc, pc); rule != "" {
				rateLocs = append(rateLocs, fmt.Sprintf("(%d,%s,%d,'postcode')", u, sqlStr(rule), u))
			}
			zones = append(zones, fmt.Sprintf("(%d,'Zone %d',%d)", u, u, u))
			zoneLocs = append(zoneLocs, fmt.Sprintf("(%d,%d,%s,'country')", 2*u, u, sqlStr(cc)))
			if rule := genRule(rng, cc, pc); rule != "" {
				zoneLocs = append(zoneLocs, fmt.Sprintf("(%d,%d,%s,'postcode')", 2*u+1, u, sqlStr(rule)))
			}
		}
		dump := stopHeader + ddls["wp_usermeta"] + insert("wp_usermeta", meta...) +
			ddls["wp_woocommerce_tax_rates"] + insert("wp_woocommerce_tax_rates", rates...) +
			ddls["wp_woocommerce_shipping_zones"] + insert("wp_woocommerce_shipping_zones", zones...) +
			ddls["wp_woocommerce_shipping_zone_locations"] + insert("wp_woocommerce_shipping_zone_locations", zoneLocs...)
		if len(rateLocs) > 0 {
			dump += ddls["wp_woocommerce_tax_rate_locations"] + insert("wp_woocommerce_tax_rate_locations", rateLocs...)
		}
		t.Run(strconv.Itoa(shop), func(t *testing.T) {
			r, raw := wooRun(t, []byte(dump), testutil.Realistic, testutil.FileInput, "woo shop "+strconv.Itoa(shop))
			mustExit(t, r, 0)
			rulesIn, rulesOut := wooRulesOf(t, []byte(dump)), wooRulesOf(t, r.stdout)
			outAddr := wooAddresses(t, r.stdout)
			kept := 0
			for _, key := range sortedKeys(addrs) {
				a, b := addrs[key], outAddr[key]
				matched := rulesIn.postcodeRulesMatching(a, false)
				mustKeep := false
				for _, m := range rulesIn.postcodeRulesMatching(a, true) {
					mustKeep = mustKeep || narrowRule(m, a.Postcode, a.Country)
				}
				if want, got := rulesIn.selection(a), rulesOut.selection(b); !sameSelection(want, got) {
					t.Errorf("%s %q in %s (rules %q): the output %q selects %v, the input %v", key, a.Postcode, a.Country,
						matched, b.Postcode, got, want)
				}
				if b.Postcode == a.Postcode {
					kept++
					if len(matched) == 0 {
						t.Errorf("%s %q in %s: no rule matches it, but it was kept", key, a.Postcode, a.Country)
					}
					continue
				}
				if mustKeep {
					t.Errorf("%s %q in %s: the rules %q name it exactly or leave no free character, but it became %q",
						key, a.Postcode, a.Country, matched, b.Postcode)
				}
				if why := testutil.PostcodeRedrawError(a.Country, a.Postcode, b.Postcode); why != "" {
					t.Errorf("%s: %q is not a postcode drawn again from %q in %s: %s", key, b.Postcode, a.Postcode, a.Country, why)
				}
			}
			rep := decodeReport(t, raw)
			if got := derefInt(rep.AddressesKeptByRule); got != kept {
				t.Errorf("addresses_kept_by_rule %d, want the %d addresses whose postcode was kept", got, kept)
			}
		})
	}
}

// derefInt returns *p, or 0 for nil.
func derefInt(p *int) int {
	if p == nil {
		return 0
	}
	return *p
}

// wooKeptAddresses are the addresses of the fixture whose postcode or city
// a rule keeps on a FILE run (D-11, D-12): the postcodes D02 X285 (exact),
// 80331 (no free character), and SW1A 1AA (exact), and the cities Los
// Angeles and Amsterdam, which a tax rate names.
var wooKeptAddresses = []string{
	"hpos 104 billing", "legacy 104 billing", "lookup 3",
	"hpos 106 billing", "legacy 106 billing", "user 24 billing", "lookup 2",
	"session " + guestSessionKey + " billing",
	"hpos 102 shipping", "legacy 102 shipping",
	"hpos 101 shipping", "legacy 101 shipping", "user 23 shipping", "session 23 shipping",
}

// guestSessionKey is the session_key of the fixture's guest session.
const guestSessionKey = "t_kcnry0123456789abcdefghijklmno"

// M-005.AC-05 (D-11, D-12): run from a FILE, a postcode that a rule
// names exactly (SW1A 1AA, D02 X285) or so narrowly that no other
// postcode of its shape matches the same rules (80331 under 80331*), and
// a city that a tax rate names (Los Angeles, Amsterdam), keep their bytes
// wherever they sit, and the JSON report's addresses_kept_by_rule and a
// line of the text report count the 14 addresses kept that way.
func TestWooCommerceKeepsPostcodesAndCitiesThatRulesNameAndCountsThem(t *testing.T) {
	in := readTestdata(t, wooFixture+".sql")
	for _, style := range wooStyles {
		t.Run(style, func(t *testing.T) {
			r, raw := wooRun(t, in, style, testutil.FileInput, "woo kept "+style)
			mustExit(t, r, 0)
			inAddr, outAddr := wooAddresses(t, in), wooAddresses(t, r.stdout)
			for _, key := range wooKeptAddresses {
				a, b := inAddr[key], outAddr[key]
				switch {
				case wooKeptPostcodes[a.Postcode]:
					if b.Postcode != a.Postcode {
						t.Errorf("%s: postcode %q, want %q as it is: a rule names it (D-12)", key, b.Postcode, a.Postcode)
					}
				case a.City == "Los Angeles" || a.City == "Amsterdam":
					if b.City != a.City {
						t.Errorf("%s: city %q, want %q as it is: a tax rate names it (D-11)", key, b.City, a.City)
					}
				default:
					t.Fatalf("%s: %+v has no postcode or city that a rule names", key, a)
				}
			}
			kept := len(wooKeptAddresses)
			rep := decodeReport(t, raw)
			if rep.AddressesKeptByRule == nil || *rep.AddressesKeptByRule != kept {
				t.Errorf("the JSON report's addresses_kept_by_rule is %v, want %d", rep.AddressesKeptByRule, kept)
			}
			if lines := reportLines(r.stderr, "address", "rule"); !countsLine(lines, []string{strconv.Itoa(kept)}, nil, -1, nil) {
				t.Errorf("no line of the text report counts the %d addresses whose postcode or city a rule kept:\n%s", kept, r.stderr)
			}
		})
	}
}

// wooRuleTables are the tables that hold the tax and shipping rules.
var wooRuleTables = []string{"wp_woocommerce_shipping_zone_locations", "wp_woocommerce_tax_rate_locations",
	"wp_woocommerce_tax_rates"}

// M-005.AC-07 (D-02): on stdin, in mysqldump order, every address comes
// before the tax and shipping tables: each gets the postcode and city
// that a run with no rule gives the same original (the FILE run of the
// fixture without its rule rows, with the same seed), so a postcode that
// a rule names is drawn again and every non-empty city is Example City;
// the run exits 0; the JSON report's addresses_replaced_before_rules
// and a line of the text report count the 34 addresses with a postcode
// or a city, and a line advises a FILE. The FILE run of the same fixture
// (AC-04) is the contrast: it counts none and gives no such advice.
func TestWooCommerceOnStdinAddressesBeforeTheRulesGetReplacementsOfNoRule(t *testing.T) {
	in := readTestdata(t, wooFixture+".sql")
	const seed = "woo stdin"
	r, raw := wooRun(t, in, testutil.Realistic, testutil.StdinInput, seed)
	mustExit(t, r, 0)
	noRules, _ := wooRun(t, withoutInserts(t, in, wooRuleTables...), testutil.Realistic, testutil.FileInput, seed)
	mustExit(t, noRules, 0)
	inAddr, outAddr, want := wooAddresses(t, in), wooAddresses(t, r.stdout), wooAddresses(t, noRules.stdout)
	filled := 0
	for _, key := range sortedKeys(inAddr) {
		a, b, w := inAddr[key], outAddr[key], want[key]
		if !a.filled() {
			continue
		}
		filled++
		if b.Postcode != w.Postcode || b.City != w.City {
			t.Errorf("%s: postcode and city %q %q on stdin, want %q %q, those of a run with no rule", key, b.Postcode, b.City,
				w.Postcode, w.City)
		}
		if a.City != "" && b.City != exampleCity {
			t.Errorf("%s: city %q, want %q: no rule was known when it was read", key, b.City, exampleCity)
		}
		if a.Postcode != "" {
			if why := testutil.PostcodeRedrawError(a.Country, a.Postcode, b.Postcode); why != "" {
				t.Errorf("%s: postcode %q is not drawn again from %q in %s: %s", key, b.Postcode, a.Postcode, a.Country, why)
			}
		}
	}
	const before = 34
	if filled != before {
		t.Fatalf("the fixture holds %d addresses with a postcode or a city, want %d", filled, before)
	}
	rep := decodeReport(t, raw)
	if rep.AddressesReplacedBeforeRules == nil || *rep.AddressesReplacedBeforeRules != before {
		t.Errorf("the JSON report's addresses_replaced_before_rules is %v, want %d", rep.AddressesReplacedBeforeRules, before)
	}
	if lines := reportLines(r.stderr, "address"); !countsLine(lines, []string{strconv.Itoa(before)}, nil, -1, nil) {
		t.Errorf("no line of the text report counts the %d addresses replaced before the rules:\n%s", before, r.stderr)
	}
	advice := func(stderr []byte) []string {
		var out []string
		for _, l := range reportLines(stderr, "FILE") {
			if lower := strings.ToLower(l); strings.Contains(lower, "postcode") || strings.Contains(lower, "tax") {
				out = append(out, l)
			}
		}
		return out
	}
	if len(advice(r.stderr)) == 0 {
		t.Errorf("no line of the text report advises a FILE for the postcodes and tax rules:\n%s", r.stderr)
	}

	file, fileRaw := wooRun(t, in, testutil.Realistic, testutil.FileInput, seed)
	mustExit(t, file, 0)
	if got := derefInt(decodeReport(t, fileRaw).AddressesReplacedBeforeRules); got != 0 {
		t.Errorf("a FILE run counts %d addresses replaced before the rules, want 0", got)
	}
	if lines := advice(file.stderr); len(lines) > 0 {
		t.Errorf("a FILE run advises a FILE: %q", lines)
	}
}
