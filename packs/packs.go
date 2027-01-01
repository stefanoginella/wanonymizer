// Package packs holds the built-in packs. It has no other code, because a Go
// file can embed only files of its own folder. internal/packs reads them.
package packs

import _ "embed" // for the line below

// WordPress is the text of wordpress.yaml.
//
//go:embed wordpress.yaml
var WordPress []byte
