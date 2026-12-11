// Package migrations embeds the versioned SQL migration files so a single
// binary can initialise an empty database without external tooling.
package migrations

import "embed"

// SQLite holds migrations/sqlite/*.sql in lexical (timestamp) order.
//
//go:embed sqlite/*.sql
var SQLite embed.FS
