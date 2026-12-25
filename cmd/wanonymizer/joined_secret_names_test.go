package main

import "testing"

// secretKeyNames are the key names of Q-020 D-06.
var secretKeyNames = []string{
	"service_key", "potential_key", "communication_key", "communication_keys", "nossl_key", "activate_key", "production_key",
	"sandbox_key", "transaction_key", "signature_key", "api_signature", "merchant_key", "consumer_key", "oauth_key", "encrypt_key",
	"licence_key", "lic_key", "purchase_code", "purchase_key", "cron_job_key", "accesskey", "localkeys", "encryptionphrase",
	"cloudflare_key", "protect_key", "unblock_key", "credentials",
}

// Q-020.AC-03 (D-01, D-04, D-06): a value is empty under a name that ends
// in a secret word written together with another word, or in a key name of
// the list, whatever the value, in every place where the sweep meets it;
// a flag there stays, and so do a public key and a value whose name only
// holds such a name before its end.
func TestAnonymizeEmptiesJoinedSecretWordsAndKeyNamesAndKeepsPublicKeys(t *testing.T) {
	var emptied, kept []secretField
	joined := []string{"twiliotoken", "clientsecret", "purchasecode", "smtppassword", "webhooksecret"}
	for _, n := range append(joined, secretKeyNames...) {
		emptied = append(emptied, secretField{n, "Scnry value 77"}, secretField{"acme_" + n, "48213907"})
		for _, f := range secretFlags {
			kept = append(kept, secretField{"acme_" + n, f})
		}
	}
	for _, n := range []string{"PayPal Transaction Key", "acme-purchase-code", "acmeConsumerKey"} {
		emptied = append(emptied, secretField{n, "Scnry7f3a9c2e"})
	}
	for _, n := range []string{
		"site_key", "public_key", "publishable_key", "recaptcha_site_key", "acme_public_key", "acme_publishable_key",
		"mwp_potential_key_time", "lic_key_id", "acme_service_key_state", "clientsecret_id", "twiliotoken_expiry",
	} {
		kept = append(kept, secretField{n, "Kcnry7f3a9c2e51d8b604"})
	}
	checkSecretFields(t, emptied, kept)
}

// Q-020.AC-03 (D-04, D-06): docs/sweep.md lists each key name.
func TestTheSweepPageListsTheSecretKeyNames(t *testing.T) {
	checkDocsNames(t, secretKeyNames)
}
