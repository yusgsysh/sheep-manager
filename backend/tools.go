//go:build tools

// Package tools pins the code-generation toolchain. Ent's CLI uses
// golang.org/x/tools to load packages; keeping a current version here lets
// `go generate ./ent` work on the Go version declared in go.mod.
package tools

import _ "golang.org/x/tools/go/packages"
