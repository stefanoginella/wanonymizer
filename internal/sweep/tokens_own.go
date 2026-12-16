package sweep

// ownTokenRules are the token rules of this project, beside the
// generated Betterleaks rules of tokens_gen.go: they are not from
// Betterleaks, and its notice does not cover them (M-004 D-30).
var ownTokenRules = [...]tokenRule{
	// A Stripe webhook signing secret: D-08 names whsec_, and the
	// fixed-prefix rules of Betterleaks v1.10.1 have none.
	{"stripe-webhook-secret", []string{"whsec_"}, 0, `\bwhsec_[A-Za-z0-9+/]{24,128}`},
}
