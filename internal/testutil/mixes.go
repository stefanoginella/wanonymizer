package testutil

// The mixes of the dump generator, scripts/gendump (M-009.AC-07, I-001
// D-21), as its -mix flag names them: PhoneDenseMix holds a plugin table
// with a phone number in every row and dates in every post, and
// NoPluginMix is the same mix without its plugin table. The speed
// section of docs/usage.md names both (Q-013.AC-02).
const (
	PhoneDenseMix = "phone-dense"
	NoPluginMix   = "phone-dense-no-plugin"
)
