package anonymize

import (
	"strings"
	"sync"
)

// countryNames are the English names of the countries that have a
// postcode pattern (internal/wcloc), by their ISO 3166-1 code, as the
// country lists of the form plugins write them: Gravity Forms stores a
// country's name, not its code ("United Kingdom", M-008 D-13), so that a
// postcode of its address is drawn again valid for its country. A list
// holds the usual name first, then other names in use, separated by |.
var countryNames = map[string]string{
	"AC": "Ascension Island", "AD": "Andorra", "AF": "Afghanistan", "AI": "Anguilla", "AL": "Albania",
	"AM": "Armenia", "AR": "Argentina", "AS": "American Samoa", "AT": "Austria", "AU": "Australia",
	"AX": "Åland Islands|Aland Islands", "AZ": "Azerbaijan", "BA": "Bosnia and Herzegovina|Bosnia & Herzegovina",
	"BB": "Barbados", "BD": "Bangladesh", "BE": "Belgium", "BG": "Bulgaria", "BH": "Bahrain",
	"BL": "Saint Barthélemy|Saint Barthelemy|St. Barthélemy", "BM": "Bermuda", "BN": "Brunei|Brunei Darussalam",
	"BR": "Brazil", "BT": "Bhutan", "BY": "Belarus", "CA": "Canada", "CC": "Cocos Islands|Cocos (Keeling) Islands",
	"CH": "Switzerland", "CK": "Cook Islands", "CL": "Chile", "CN": "China", "CO": "Colombia", "CR": "Costa Rica",
	"CS": "Serbia and Montenegro", "CU": "Cuba", "CV": "Cape Verde|Cabo Verde", "CX": "Christmas Island",
	"CY": "Cyprus", "CZ": "Czech Republic|Czechia", "DE": "Germany", "DK": "Denmark", "DO": "Dominican Republic",
	"DZ": "Algeria", "EC": "Ecuador", "EE": "Estonia", "EG": "Egypt", "EH": "Western Sahara", "ES": "Spain",
	"ET": "Ethiopia", "FI": "Finland", "FK": "Falkland Islands|Falkland Islands (Malvinas)",
	"FM": "Micronesia|Federated States of Micronesia|Micronesia, Federated States of", "FO": "Faroe Islands",
	"FR": "France", "GB": "United Kingdom|Great Britain|United Kingdom (UK)|UK", "GE": "Georgia",
	"GF": "French Guiana", "GG": "Guernsey", "GI": "Gibraltar", "GL": "Greenland", "GN": "Guinea",
	"GP": "Guadeloupe", "GR": "Greece", "GS": "South Georgia and the South Sandwich Islands|South Georgia/Sandwich Islands",
	"GT": "Guatemala", "GU": "Guam", "GW": "Guinea-Bissau", "HM": "Heard Island and McDonald Islands",
	"HN": "Honduras", "HR": "Croatia", "HT": "Haiti", "HU": "Hungary", "ID": "Indonesia", "IE": "Ireland",
	"IL": "Israel", "IM": "Isle of Man", "IN": "India", "IO": "British Indian Ocean Territory", "IQ": "Iraq",
	"IR": "Iran|Iran, Islamic Republic of", "IS": "Iceland", "IT": "Italy", "JE": "Jersey", "JO": "Jordan",
	"JP": "Japan", "KE": "Kenya", "KG": "Kyrgyzstan", "KH": "Cambodia", "KR": "South Korea|Korea, Republic of|Republic of Korea",
	"KW": "Kuwait", "KY": "Cayman Islands", "KZ": "Kazakhstan", "LA": "Laos|Lao People's Democratic Republic",
	"LB": "Lebanon", "LC": "Saint Lucia|St. Lucia", "LI": "Liechtenstein", "LK": "Sri Lanka", "LR": "Liberia",
	"LS": "Lesotho", "LT": "Lithuania", "LU": "Luxembourg", "LV": "Latvia", "MA": "Morocco", "MC": "Monaco",
	"MD": "Moldova|Moldova, Republic of", "ME": "Montenegro", "MF": "Saint Martin|Saint Martin (French part)",
	"MG": "Madagascar", "MH": "Marshall Islands", "MK": "North Macedonia|Macedonia", "MM": "Myanmar|Burma",
	"MN": "Mongolia", "MP": "Northern Mariana Islands", "MQ": "Martinique", "MS": "Montserrat", "MT": "Malta",
	"MU": "Mauritius", "MV": "Maldives", "MX": "Mexico", "MY": "Malaysia", "MZ": "Mozambique", "NA": "Namibia",
	"NC": "New Caledonia", "NE": "Niger", "NF": "Norfolk Island", "NG": "Nigeria", "NI": "Nicaragua",
	"NL": "Netherlands|The Netherlands", "NO": "Norway", "NP": "Nepal", "NZ": "New Zealand", "OM": "Oman",
	"PA": "Panama", "PE": "Peru", "PF": "French Polynesia", "PG": "Papua New Guinea", "PH": "Philippines",
	"PK": "Pakistan", "PL": "Poland", "PM": "Saint Pierre and Miquelon", "PN": "Pitcairn|Pitcairn Islands",
	"PR": "Puerto Rico", "PT": "Portugal", "PW": "Palau", "PY": "Paraguay", "RE": "Réunion|Reunion",
	"RO": "Romania", "RS": "Serbia", "RU": "Russia|Russian Federation", "SA": "Saudi Arabia", "SD": "Sudan",
	"SE": "Sweden", "SG": "Singapore", "SH": "Saint Helena|Saint Helena, Ascension and Tristan da Cunha",
	"SI": "Slovenia", "SJ": "Svalbard and Jan Mayen", "SK": "Slovakia", "SM": "San Marino", "SN": "Senegal",
	"SO": "Somalia", "SV": "El Salvador", "SZ": "Eswatini|Swaziland", "TA": "Tristan da Cunha",
	"TC": "Turks and Caicos Islands", "TH": "Thailand", "TJ": "Tajikistan", "TM": "Turkmenistan", "TN": "Tunisia",
	"TR": "Turkey|Türkiye|Turkiye", "TT": "Trinidad and Tobago", "TW": "Taiwan", "TZ": "Tanzania|Tanzania, United Republic of",
	"UA": "Ukraine", "UM": "United States Minor Outlying Islands|US Minor Outlying Islands",
	"US": "United States|United States of America|United States (US)|USA", "UY": "Uruguay", "UZ": "Uzbekistan",
	"VA": "Vatican|Holy See|Holy See (Vatican City State)|Vatican City", "VC": "Saint Vincent and the Grenadines",
	"VE": "Venezuela", "VG": "British Virgin Islands|Virgin Islands, British", "VI": "U.S. Virgin Islands|Virgin Islands, U.S.|US Virgin Islands",
	"VN": "Vietnam|Viet Nam", "WF": "Wallis and Futuna", "WS": "Samoa", "XK": "Kosovo", "YT": "Mayotte",
	"YU": "Yugoslavia", "ZA": "South Africa", "ZM": "Zambia",
}

// countryCodes returns the codes of countryNames by each name, in
// lower case, built once.
var countryCodes = sync.OnceValue(func() map[string]string {
	m := map[string]string{}
	for code, names := range countryNames {
		for n := range strings.SplitSeq(names, "|") {
			m[strings.ToLower(n)] = code
		}
	}
	return m
})

// formCountry returns the ISO code of a form address's country value:
// the code of a country's name (countryNames), compared without case,
// else a code of two ASCII letters as it is, in upper case; "" for a value
// that names no country that the run knows, which draws its postcode as
// one with no country (M-008 D-13).
func formCountry(v string) string {
	v = strings.TrimSpace(v)
	if code, ok := countryCodes()[strings.ToLower(v)]; ok {
		return code // a name, also one of two letters: UK is GB
	}
	if len(v) == 2 && isLetterASCII(v[0]) && isLetterASCII(v[1]) {
		// A code: one with no postcode pattern draws its postcode again
		// in its shape.
		return strings.ToUpper(v)
	}
	return ""
}

// isLetterASCII reports whether c is an ASCII letter.
func isLetterASCII(c byte) bool { return 'a' <= c|0x20 && c|0x20 <= 'z' }
