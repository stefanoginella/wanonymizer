package testutil

// StringLiterals returns the decoded single-quoted string literals of a
// SQL text, in order, skipping comments and quoted identifiers as
// CheckSerializedValues reads them.
func StringLiterals(sql []byte) []string {
	lits := stringLiterals(sql)
	out := make([]string, len(lits))
	for i, l := range lits {
		out[i] = l.value
	}
	return out
}
