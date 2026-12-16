package wcloc

import (
	"strings"
	"sync"
)

// continentCountries are the ISO 3166-1 country codes of each continent
// code of WooCommerce's shipping zones (AF, AN, AS, EU, NA, OC, SA), from
// the common geographic reading, not from WooCommerce. A country that
// spans two continents, or that one source puts in another continent
// than the next, is in each of them (TR, RU, CY, EG, the Caucasus, the
// Caribbean islands off South America, ...): a zone of either continent
// then fits it, so its postcode locations count in the rule set.
var continentCountries = map[string]string{
	"AF": "AO BF BI BJ BW CD CF CG CI CM CV DJ DZ EG EH ER ET GA GH GM GN GQ GW " +
		"IO KE KM LR LS LY MA MG ML MR MU MW MZ NA NE NG RE RW SC SD SH SL SN " +
		"SO SS ST SZ TD TF TG TN TZ UG YT ZA ZM ZW",
	"AN": "AQ BV GS HM TF",
	"AS": "AE AF AM AZ BD BH BN BT CC CN CX CY EG GE HK ID IL IN IO IQ IR JO JP " +
		"KG KH KP KR KW KZ LA LB LK MM MN MO MV MY NP OM PH PK PS QA RU SA SG " +
		"SY TH TJ TL TM TR TW UZ VN YE",
	"EU": "AD AL AM AT AX AZ BA BE BG BY CH CY CZ DE DK EE ES FI FO FR GB GE GG " +
		"GI GR HR HU IE IM IS IT JE KZ LI LT LU LV MC MD ME MK MT NL NO PL PT " +
		"RO RS RU SE SI SJ SK SM TR UA VA XK",
	"NA": "AG AI AW BB BL BM BQ BS BZ CA CR CU CW DM DO GD GL GP GT HN HT JM " +
		"KN KY LC MF MQ MS MX NI PA PM PR SV SX TC TT UM US VC VG VI",
	"OC": "AS AU CK FJ FM GU KI MH MP NC NF NR NU NZ PF PG PN PW SB TK TL TO " +
		"TV UM VU WF WS",
	"SA": "AR AW BO BQ BR CL CO CW EC FK GF GS GY PA PE PY SR TT UY VE",
}

// continentsByCountry maps a country code to its continent codes.
var continentsByCountry = sync.OnceValue(func() map[string][]string {
	out := map[string][]string{}
	for _, cont := range []string{"AF", "AN", "AS", "EU", "NA", "OC", "SA"} {
		for _, cc := range strings.Fields(continentCountries[cont]) {
			out[cc] = append(out[cc], cont)
		}
	}
	return out
})

// continentsOf returns the continent codes of a country code in upper
// case.
func continentsOf(country string) []string { return continentsByCountry()[country] }
