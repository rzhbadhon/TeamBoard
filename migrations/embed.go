// Package migrations embeds the goose SQL migrations so the binary can
// migrate itself without shipping loose files.
package migrations

import "embed"

// FS contains every SQL migration in this directory.
//
//go:embed *.sql
var FS embed.FS
