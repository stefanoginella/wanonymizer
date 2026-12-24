// Package packs embeds the YAML files of the built-in rule packs, which
// lie in this folder because Go embeds no file from outside the folder of
// the Go file. The code that loads them is in internal/packs. This
// package is for this module only, and it can change in any release.
package packs

import "embed"

// Files holds the built-in packs: core.yaml and the packs that merge
// into it (M-005, M-007).
//
//go:embed *.yaml
var Files embed.FS
