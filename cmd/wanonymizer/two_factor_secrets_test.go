package main

import "testing"

// twoFactorNames are the two-factor names of Q-020 D-06.
var twoFactorNames = []string{
	"backup_code", "backup_codes", "recovery_code", "recovery_codes", "emergency_codes", "totp_key", "totp_pending_key",
	"two_factor_key", "gauth_key", "priv_key", "2fa_qr", "ga_qr_code",
}

// Q-020.AC-01 (D-01, D-04, D-06): a value under a name that ends in a
// two-factor name is empty, also a code of digits only and the link of a
// QR image, in every place where the sweep meets it; a flag there stays,
// and so does a value whose name only holds a two-factor name before its
// end.
func TestAnonymizeEmptiesTwoFactorSecretsAndKeepsTheirFlags(t *testing.T) {
	var emptied, kept []secretField
	for _, n := range twoFactorNames {
		emptied = append(emptied, secretField{n, "Scnry code 77"}, secretField{"acme_" + n, "48213907"})
		for _, f := range secretFlags {
			kept = append(kept, secretField{"acme_" + n, f})
		}
	}
	emptied = append(emptied,
		secretField{"mo2f_2fa_qr", "https://chart.kcnry.it/chart?chs=200x200&cht=qr&chl=otpauth%3A%2F%2Ftotp%2FKcnry%3Fsecret%3DSCNRYJBSWY3DP"},
		secretField{"acme-backup-codes", "scnry-1a2b"}, secretField{"acmeRecoveryCodes", "scnry-3c4d"})
	kept = append(kept,
		secretField{"acme_backup_codes_state", "kcnry-7d3f9a1c"}, secretField{"simba_tfa_priv_key_format", "base32"},
		secretField{"acme_recovery_codes_left", "kcnry 7"})
	checkSecretFields(t, emptied, kept)
}

// Q-020.AC-01 (D-04, D-06): docs/sweep.md lists each two-factor name.
func TestTheSweepPageListsTheTwoFactorNames(t *testing.T) {
	checkDocsNames(t, twoFactorNames)
}
