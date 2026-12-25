package sweep_test

import "testing"

// Q-020 F-26, F-28 and (review, Low) the spellings of the listed names:
// pass and tokens count when they are joined to another word, but for the
// common words and settings that end in them; a public key keeps its
// value inside a group with a name of the lists that keep a flag.
func TestSweepReadsJoinedPassAndTokensAndPublicKeysInAGroup(t *testing.T) {
	var emptied, kept []hintedField
	for _, n := range []string{
		"smtppass", "dbpass", "acme_ftppass", "accesstokens", "refreshtokens",
		"encryptionPhrase", "localKeys", "acme2faQr", "google2fa_qr",
	} {
		emptied = append(emptied, hintedField{[]string{n}, "Scnry-77"})
		kept = append(kept, hintedField{[]string{n}, "1"})
	}
	for _, n := range []string{
		"bypass", "compass", "encompass", "surpass", "trespass", "overpass", "underpass", "lowpass", "highpass",
		"maxtokens", "totaltokens", "inputtokens", "outputtokens", "prompttokens", "completiontokens",
	} {
		kept = append(kept, hintedField{[]string{n}, "Kcnry-77"})
	}
	for _, n := range []string{"site_key", "public_key", "publishable_key", "acmePublicKey", "public_key_2"} {
		kept = append(kept, hintedField{[]string{"credentials", n}, "Kcnry7f3a9c2e"},
			hintedField{[]string{"acme_credentials", "live", n, "0"}, "Kcnry7f3a9c2e"})
		emptied = append(emptied, hintedField{[]string{"acme_secret", n}, "Scnry7f3a9c2e"},
			hintedField{[]string{n, "credentials"}, "Scnry7f3a9c2e"})
	}
	emptied = append(emptied, hintedField{[]string{"credentials", "secret_key"}, "Scnry7f3a9c2e"},
		hintedField{[]string{"credentials", "id"}, "Scnry7f3a9c2e"})
	checkHintedFields(t, emptied, kept)
}
